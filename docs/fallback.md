# Using a fallback of your own

With the package's fallback on, a fallback of your own under the prefix takes its place: your fallback answers the pages, and only Nuxt's assets still come from the package. To keep a fallback, either serve Nuxt [under a prefix](prefix.md), so yours answers only outside it, or turn the package's fallback off and hand the pages to the package from yours:

```ini
# .env
NUXT_FALLBACK=false
```

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go
import nuxt "github.com/orls0xF/laravel-nuxt/go"

// inside Web
route.Fallback(func(r *web.Request) *web.Response {
	if r.URL.Path == "/old-page" {
		return web.Redirect("/dashboard") // your own logic
	}

	return nuxt.Pages(r) // everything else is Nuxt's
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/routes/web.rs
use laravel::axum::extract;
use laravel::container::Inject;
use laravel::http::{IntoResponse, Redirect, Response};
use laravel_nuxt::Nuxt;

async fn fallback(nuxt: Inject<Nuxt>, request: extract::Request) -> laravel::Result<Response> {
    if request.uri().path() == "/old-page" {
        return Ok(Redirect::to("/dashboard").into_response()); // your own logic
    }

    laravel_nuxt::pages(nuxt, request).await // everything else is Nuxt's
}

// in routes(): route.fallback(fallback);
```

</details>

The pages handler still decides as the package's fallback would: generated pages to any `GET` or `HEAD` that doesn't ask for JSON, the SPA shell only to a browser opening a page, and `404` to a script fetching a path that doesn't exist. Your fallback runs in the `web` group, with its middleware and its 30-second timeout, which `nuxt dev` can exceed while it compiles a page the first time: see [Routing pages yourself](routing-pages-yourself.md) for lifting it in development.
