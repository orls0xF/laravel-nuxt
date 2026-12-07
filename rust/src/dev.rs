use laravel::axum::body::{Body, HttpBody, to_bytes};
use laravel::axum::extract;
use laravel::container::Inject;
use laravel::http::client::reqwest;
use laravel::http::header::{self, HeaderMap, HeaderName, HeaderValue};
use laravel::http::{Next, Request, Response, StatusCode, middleware};
use serde::Deserialize;

use crate::Nuxt;
use crate::pages::is_navigation;

/// Where `nuxt dev` runs, from the hot file that the Nuxt module writes.
#[derive(Debug, Deserialize)]
pub(crate) struct Dev {
    /// The address of `nuxt dev`, such as `http://localhost:3000`.
    url: String,
    /// The path of Nuxt's build assets, such as `/_nuxt/`.
    assets: String,
}

/// Marks a response that came from `nuxt dev`, so [`forward_not_found`] doesn't send its request
/// again.
#[derive(Debug, Clone, Copy)]
struct Proxied;

/// The headers that describe one connection rather than the request, which a proxy drops.
const HOP_BY_HOP: [HeaderName; 8] = [
    header::CONNECTION,
    HeaderName::from_static("keep-alive"),
    header::PROXY_AUTHENTICATE,
    header::PROXY_AUTHORIZATION,
    header::TE,
    header::TRAILER,
    header::TRANSFER_ENCODING,
    header::UPGRADE,
];

/// In debug mode, while `nuxt dev` runs, gives the application's `404`s to `nuxt dev`, so Nuxt's
/// server routes work under paths that the application's routes also use, such as `/api`.
///
/// The middleware buffers the request's body to send it again. When `nuxt dev` answers `404` too,
/// the application's `404` stays, as it does for a browser opening a page: in production there is
/// no `nuxt dev`, so a page the application doesn't route is a `404` there too.
#[middleware]
pub async fn forward_not_found(nuxt: Inject<Nuxt>, request: Request, next: Next) -> laravel::Result<Response> {
    let Some(dev) = nuxt.dev().await else {
        return Ok(next.run(request).await);
    };

    let (parts, body) = request.into_http().into_parts();
    let body = to_bytes(body, usize::MAX).await?;
    let replay = || extract::Request::from_parts(parts.clone(), Body::from(body.clone()));

    let response = next.run(Request::from_http(replay())).await;
    if response.status() != StatusCode::NOT_FOUND
        || response.extensions().get::<Proxied>().is_some()
        || is_navigation(&parts.headers)
    {
        return Ok(response);
    }

    match proxy(&nuxt.client, &dev, replay()).await {
        Ok(answer) if answer.status() != StatusCode::NOT_FOUND => Ok(answer),
        _ => Ok(response),
    }
}

/// Send the request to `nuxt dev` and stream its answer back, pointing an HTML page's asset URLs
/// at `nuxt dev`.
pub(crate) async fn proxy(client: &reqwest::Client, dev: &Dev, request: extract::Request) -> laravel::Result<Response> {
    let request = Request::from_http(request);
    let origin = request.origin();
    let (scheme, host) = origin.split_once("://").unwrap_or(("http", &origin));

    let mut headers = without_hop_by_hop(request.headers());
    headers.remove(header::HOST);
    headers.insert("x-forwarded-for", HeaderValue::from_str(&request.ip().to_string())?);
    headers.insert("x-forwarded-host", HeaderValue::from_str(host)?);
    headers.insert("x-forwarded-proto", HeaderValue::from_str(scheme)?);

    let (parts, body) = request.into_http().into_parts();
    let path = parts.uri.path_and_query().map_or("/", |path| path.as_str());
    let mut upstream = client
        .request(parts.method, format!("{}{path}", dev.url))
        .headers(headers);
    if !body.is_end_stream() {
        upstream = upstream.body(reqwest::Body::wrap_stream(body.into_data_stream()));
    }
    let upstream = upstream.send().await.map_err(|error| {
        laravel::abort_with(
            502,
            format!(
                "`nuxt dev` didn't answer at {}; start it, or delete `.nuxt/laravel-hot`: {error}",
                dev.url
            ),
        )
    })?;

    let status = upstream.status();
    let mut headers = without_hop_by_hop(upstream.headers());
    let body = if is_html(&headers) {
        headers.remove(header::CONTENT_LENGTH);
        Body::from(rewrite(&upstream.text().await?, dev))
    } else {
        Body::from_stream(upstream.bytes_stream())
    };

    let mut response = Response::new(body).with_status(status);
    *response.headers_mut() = headers;
    response.extensions_mut().insert(Proxied);

    Ok(response)
}

fn without_hop_by_hop(headers: &HeaderMap) -> HeaderMap {
    let mut headers = headers.clone();
    // `Connection` names more headers of the connection...
    let listed: Vec<HeaderName> = headers
        .get_all(header::CONNECTION)
        .iter()
        .filter_map(|value| value.to_str().ok())
        .flat_map(|value| value.split(','))
        .filter_map(|name| HeaderName::from_bytes(name.trim().as_bytes()).ok())
        .collect();

    for name in HOP_BY_HOP.iter().chain(&listed) {
        headers.remove(name);
    }

    headers
}

/// Whether the body is an HTML page that isn't compressed, so its URLs can be rewritten.
fn is_html(headers: &HeaderMap) -> bool {
    let content_type = headers.get(header::CONTENT_TYPE).and_then(|value| value.to_str().ok());

    content_type.is_some_and(|value| value.trim_start().to_ascii_lowercase().starts_with("text/html"))
        && !headers.contains_key(header::CONTENT_ENCODING)
}

/// Point `src` and `href` URLs under the assets path at `nuxt dev`, so the browser loads every
/// module and the HMR socket straight from it.
fn rewrite(html: &str, dev: &Dev) -> String {
    let mut html = html.to_owned();
    for attribute in ["src", "href"] {
        for quote in ['"', '\''] {
            let from = format!("{attribute}={quote}{}", dev.assets);
            let to = format!("{attribute}={quote}{}{}", dev.url, dev.assets);
            html = html.replace(&from, &to);
        }
    }

    html
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rewrite_points_asset_urls_at_nuxt_dev() {
        let dev = Dev {
            url: "http://localhost:3000".to_owned(),
            assets: "/_nuxt/".to_owned(),
        };
        let html = r#"<script src="/_nuxt/entry.js"></script><link href='/_nuxt/app.css'>"#;

        assert_eq!(
            rewrite(html, &dev),
            r#"<script src="http://localhost:3000/_nuxt/entry.js"></script><link href='http://localhost:3000/_nuxt/app.css'>"#
        );
        assert_eq!(
            rewrite(r#"<a href="/about">/_nuxt/</a><img src="/images/a.png">"#, &dev),
            r#"<a href="/about">/_nuxt/</a><img src="/images/a.png">"#
        );
    }

    #[test]
    fn hop_by_hop_headers_are_dropped() {
        let mut headers = HeaderMap::new();
        headers.insert(header::CONNECTION, HeaderValue::from_static("keep-alive, x-private"));
        headers.insert("keep-alive", HeaderValue::from_static("timeout=5"));
        headers.insert("x-private", HeaderValue::from_static("1"));
        headers.insert(header::TRANSFER_ENCODING, HeaderValue::from_static("chunked"));
        headers.insert(header::ACCEPT, HeaderValue::from_static("text/html"));

        let headers = without_hop_by_hop(&headers);

        assert_eq!(headers.len(), 1);
        assert_eq!(headers[header::ACCEPT], "text/html");
    }
}
