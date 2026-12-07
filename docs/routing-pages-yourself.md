# Routing pages yourself

With `NUXT_FALLBACK=false`, the package serves no pages on its own. You route them to its pages handler, on the paths and with the middleware you choose. Route the public pages too, since nothing else serves them now. For example, everyone gets `/` and `/login`, and only signed-in users get the dashboard:

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go
import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

func Web(route *routing.Router, cfg *config.Config) {
	pages := route
	if cfg.App.Debug {
		// nuxt dev may take long to compile a page the first time.
		pages = route.Timeout(0)
	}

	pages.Get("/", nuxt.Pages)
	pages.Get("/login", nuxt.Pages).Name("login")

	dashboard := pages.Middleware(auth.Authenticate{})
	dashboard.Get("/dashboard", nuxt.Pages)
	dashboard.Get("/dashboard/{path...}", nuxt.Pages)
}
```

Guests are sent to the route named `login`, a Nuxt page here.

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/routes/web.rs
use laravel::auth::Authenticate;
use laravel::axum::extract::Request;
use laravel::prelude::*;
use laravel::container::Inject;
use laravel::http::Response;
use laravel::http::middleware::Timeout;
use laravel_nuxt::Nuxt;

/// The Nuxt login page, where `Authenticate` sends guests.
#[laravel::auth::page(login)]
async fn login(nuxt: Inject<Nuxt>, request: Request) -> laravel::Result<Response> {
    laravel_nuxt::pages(nuxt, request).await
}

pub fn routes(route: &mut Router, debug: bool) {
    // nuxt dev may take long to compile a page the first time.
    let timeout = if debug { Timeout::none() } else { Timeout::after(30.seconds()) };

    route.middleware(timeout).group(|route| {
        route.get("/", laravel_nuxt::pages);
        route.get("/login", login);

        route.middleware(Authenticate).group(|route| {
            route.get("/dashboard", laravel_nuxt::pages);
            route.get("/dashboard/{*path}", laravel_nuxt::pages);
        });
    });
}
```

```rust
// src/app.rs: hand the debug setting to the web routes
.with_routing(|routing, config| {
    let debug = config.app.debug;
    routing.web(move |route| routes::web::routes(route, debug));
    // ...
})
```

Laravel Rust sends guests to the handler marked `#[laravel::auth::page(login)]`, and answers `401` when there is none.

</details>

- **Timeouts are yours on routes you mount.** Laravel Go and Laravel Rust stop a route after 30 seconds, and `nuxt dev` can take longer to compile a page the first time. The package lifts the limit only on its own fallback, so lift it on your page routes in development, as above.
- A page you don't route gets a `404`, in development too. Assets are still served by the package's middleware.
- With a prefix, route the full paths, such as `/app/dashboard`.
- This guards opening the URL. Navigating inside the Nuxt app doesn't reach Laravel, so keep a Nuxt route middleware too (see [Authentication](authentication.md)) and protect the routes that return data.
