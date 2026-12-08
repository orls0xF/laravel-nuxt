use laravel::axum::extract;
use laravel::container::Inject;
use laravel::http::header::{HeaderMap, HeaderValue};
use laravel::http::{File, IntoResponse, Method, Request, Response, header};

use crate::Nuxt;
use crate::dev::proxy;

/// The Nuxt app's pages, from `nuxt dev` while it runs, or else from the generated output: the
/// generated file at the path, or, for a browser opening a page, the SPA shell `200.html`.
///
/// The provider registers it as the fallback route under the prefix. With [`NuxtConfig::fallback`](crate::NuxtConfig::fallback) off,
/// route pages to it yourself, such as behind [`Authenticate`](laravel::auth::Authenticate), which
/// sends guests to the handler marked `#[laravel::auth::page(login)]`, here a Nuxt page too:
///
/// ```no_run
/// use laravel::auth::Authenticate;
/// use laravel::axum::extract::Request;
/// use laravel::container::Inject;
/// use laravel::http::Response;
/// use laravel::routing::Router;
/// use laravel_nuxt::Nuxt;
///
/// fn routes(route: &mut Router) {
///     route.get("/login", login);
///     route.middleware(Authenticate).group(|route| {
///         route.get("/dashboard", laravel_nuxt::pages);
///         route.get("/dashboard/{*path}", laravel_nuxt::pages);
///     });
/// }
///
/// #[laravel::auth::page(login)]
/// async fn login(nuxt: Inject<Nuxt>, request: Request) -> laravel::Result<Response> {
///     laravel_nuxt::pages(nuxt, request).await
/// }
/// ```
///
/// # Errors
///
/// Fails with `404` for a request that expects JSON or a path outside the prefix. While `nuxt dev`
/// runs, it sends every other request there, and fails with `502` when `nuxt dev` doesn't answer.
/// Otherwise, it also fails with `404` for a method other than `GET` or `HEAD`, a missing file
/// under `/_nuxt/`, or a path with no generated file when the request isn't a browser opening a
/// page, such as `$fetch('/api/typo')`.
pub async fn pages(nuxt: Inject<Nuxt>, request: extract::Request) -> laravel::Result<Response> {
    let request = Request::from_http(request);
    // Only browsers get pages. In development, `forward_not_found` still offers this 404 to
    // `nuxt dev`, for its server routes
    let path = nuxt.path(request.uri().path());
    if request.expects_json() || path.is_none() {
        return Err(laravel::abort(404));
    }
    if let Some(dev) = nuxt.dev().await {
        return proxy(&nuxt.client, &dev, request.into_http()).await;
    }

    if !matches!(*request.method(), Method::GET | Method::HEAD) {
        return Err(laravel::abort(404));
    }
    let file = path
        .and_then(|path| nuxt.output.page(&path, is_navigation(request.headers())))
        .ok_or_else(|| laravel::abort(404))?;

    Ok(File::new(file)
        .with_header(header::CACHE_CONTROL, "no-cache")
        .into_response())
}

/// Whether the request is a browser opening a page, rather than a script fetching something.
pub(crate) fn is_navigation(headers: &HeaderMap) -> bool {
    let header = |name| headers.get(name).and_then(|value: &HeaderValue| value.to_str().ok());

    match header("sec-fetch-mode") {
        Some(mode) => mode == "navigate",
        None => header("accept").is_some_and(|accept| accept.starts_with("text/html")),
    }
}
