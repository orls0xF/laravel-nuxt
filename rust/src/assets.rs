use laravel::container::Inject;
use laravel::http::{File, IntoResponse, Method, Next, Request, Response, header, middleware};

use crate::Nuxt;
use crate::output::{cache_control, content_type};

/// Serves the files of Nuxt's generated output that aren't pages, such as `/_nuxt/` scripts, with
/// Nitro's `Cache-Control`, under the prefix. It runs before the session, and does nothing while
/// `nuxt dev` runs.
#[middleware]
pub async fn serve_assets(nuxt: Inject<Nuxt>, request: Request, next: Next) -> Response {
    if matches!(*request.method(), Method::GET | Method::HEAD)
        && let Some(path) = nuxt.path(request.path())
        && nuxt.dev().await.is_none()
        && let Some(file) = nuxt.output.asset(&path)
    {
        let file = match content_type(&path) {
            Some(content_type) => File::new(file).content_type(content_type),
            None => File::new(file),
        };

        return file
            .with_header(header::CACHE_CONTROL, cache_control(&path))
            .into_response();
    }

    next.run(request).await
}
