<p align="center">
  <a href="https://github.com/orls0xF/laravel-nuxt">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.png">
      <img alt="laravel-nuxt: Nuxt frontend for Laravel." src=".github/assets/banner-light.png" width="100%">
    </picture>
  </a>
</p>

<p align="center">
  <strong>Laravel and Nuxt as one app: Laravel Go or Laravel Rust serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app.</strong><br>
  Laravel's session cookie works as is: no CORS, no second origin.
</p>

<p align="center">
  <a href="https://github.com/orls0xF/laravel-nuxt/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/orls0xF/laravel-nuxt/ci.yml?branch=main&style=flat&colorA=18181B&label=ci"></a>
  <a href="https://www.npmjs.com/package/@orls0xf/laravel-nuxt"><img alt="npm" src="https://img.shields.io/npm/v/@orls0xf/laravel-nuxt?style=flat&colorA=18181B&colorB=00DC82&label=npm"></a>
  <a href="https://crates.io/crates/laravel-nuxt"><img alt="crates.io" src="https://img.shields.io/crates/v/laravel-nuxt?style=flat&colorA=18181B&colorB=FF2D20&label=crates.io"></a>
  <a href="https://pkg.go.dev/github.com/orls0xF/laravel-nuxt/go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-FF2D20?style=flat&colorA=18181B"></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00DC82?style=flat&colorA=18181B"></a>
</p>

You write a Nuxt app: file-based routing, layouts, auto-imports, prerendering, and modules that don't need a Nuxt server, such as Nuxt UI. Laravel serves it on the same origin as your routes: the output of `nuxt generate` in production, and a proxy to `nuxt dev`, with working HMR, in development. Pages fetch Laravel's routes with plain `useFetch`.

> [!IMPORTANT]
> **Your Nuxt app is a static build.** In production, Laravel serves the output of `nuxt generate`: prerendered pages plus an SPA shell. No Nuxt or Nitro server runs, so there is no per-request SSR and there are no server routes. The module stops `nuxt build` on purpose, since its output is a Node server that Laravel doesn't run.
>
> **So data from Laravel is fetched in the browser.** At build time there is no Laravel to ask, and a page that fetched while `nuxt generate` prerendered it keeps that empty result: Nuxt doesn't fetch it again in the browser. Either fetch in the browser only, with a loading state meanwhile:
>
> ```ts
> const { data, status } = await useFetch('/api/user', { server: false })
> ```
>
> or have the whole page rendered in the browser, which pages behind an auth middleware need. One rule covers a path and every page under it:
>
> ```ts
> routeRules: { '/dashboard/**': { ssr: false } }
> ```
>
> In development, `nuxt dev` renders pages on its server, so check a `nuxt generate` build before you deploy.

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
})
```

| Backend | Install | Register |
|---|---|---|
| Laravel Go | `go get github.com/orls0xF/laravel-nuxt/go` | `Packages: []laravel.Package{nuxt.New()}` |
| Laravel Rust | `cargo add laravel-nuxt` | `providers.add(laravel_nuxt::NuxtServiceProvider)` |

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
const { data } = await useFetch('/api/hello', { server: false }) // a Laravel route, from the browser
</script>
```

Add the module and the backend package, then make sure no route of your app answers Nuxt's pages first. The [Quick start](#quick-start) has every step.

## Quick start

**Requirements:** Nuxt 4 or later, plus Go 1.27 with `go.laravel.com` v0.2, or Rust 1.99 with `laravel-rust` 0.2.

**1. Put your Nuxt app in `resources/nuxt` and add the module.** A new Nuxt app or an existing one works. `NUXT_PATH` changes the folder.

```sh
cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
```

Add the module to `nuxt.config.ts`, with your other settings:

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
})
```

Pages that show data from Laravel fetch it in the browser, as the note above explains.

**2. Add laravel-nuxt to your backend.**

<details open>
<summary><strong>Laravel Go</strong></summary>

```sh
go get github.com/orls0xF/laravel-nuxt/go
```

```go
// bootstrap/app.go
import nuxt "github.com/orls0xF/laravel-nuxt/go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{nuxt.New()},
		// ...
	}
}
```

[Go README](go#readme)

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```sh
cargo add laravel-nuxt
```

```rust
// src/app.rs (src/main.rs in examples/rust)
Application::configure()
    .with_providers(|providers| {
        providers.add(laravel_nuxt::NuxtServiceProvider);
    })
```

[Rust README](rust#readme)

</details>

**Then make sure no route of your app answers Nuxt's pages first.** Your routes come before Nuxt's pages, and a fallback of your own takes the place of the package's. If your app has a `/` route (such as a starter's welcome page) or a fallback, do one of these:

- remove them, with anything only they used;
- serve Nuxt under a prefix (`NUXT_PREFIX`, see [Serving Nuxt under a prefix](#serving-nuxt-under-a-prefix)), so they answer only outside it;
- keep your fallback and hand the pages to the package from it: see [Using a fallback of your own](#using-a-fallback-of-your-own).

If Laravel's `public/` and Nuxt's `public/` have the same file, such as `favicon.ico`, keep only Nuxt's (see the [FAQ](#faq) on the two `public/` folders).

**3. Add a Laravel route for the page to fetch.** Put it in the `web` routes, which have the session, so the same route can later read the signed-in user. `api` routes are stateless.

<details open>
<summary><strong>Go</strong></summary>

```go
// routes/web.go, inside Web
route.Get("/api/hello", func(*web.Request) *web.Response {
	return web.JSON(map[string]string{"message": "Hello from Laravel"})
})
```

</details>

<details>
<summary><strong>Rust</strong></summary>

```rust
// src/routes/web.rs
use laravel::http::Json;
use serde_json::json;

route.get("/api/hello", async || Json(json!({ "message": "Hello from Laravel" })));
```

</details>

**4. Fetch it from a page**, in the browser (`server: false`), with a loading state meanwhile:

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
const { data, status } = await useFetch<{ message: string }>('/api/hello', { server: false })
</script>

<template>
  <p v-if="status !== 'success'">Loading…</p>
  <p v-else>{{ data?.message }}</p>
</template>
```

**5. Run it.** A new app has `APP_DEBUG=true` in `.env`, which development needs. Start both sides:

```sh
cd resources/nuxt && pnpm exec nuxt dev   # terminal 1
go run .                                  # terminal 2: or cargo run
```

If you start the app with `laravel dev`, point the script it runs for the frontend at `cd resources/nuxt && pnpm exec nuxt dev`.

Open `http://127.0.0.1:8000/dashboard`: Laravel's address (port 8000 by default), not the `:3000` that `nuxt dev` prints. Edits to Nuxt pages update in place.

For production, build with `nuxt generate`: see [Deploying](#deploying).

## Configuration

| Env | Default | What it does |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | The Nuxt project, absolute or relative to the app's base path. |
| `NUXT_PREFIX` | `/` | The path Nuxt is served under, such as `/app`. Must match `app.baseURL` in `nuxt.config.ts`. |
| `NUXT_FALLBACK` | `true` | Whether the package registers the pages route, as a fallback under the prefix. Turn it off to [route pages yourself](#routing-pages-yourself), for example behind `auth`. |

Laravel proxies `nuxt dev` while `APP_DEBUG=true` and `<NUXT_PATH>/.nuxt/laravel-hot` exists; otherwise it serves `<NUXT_PATH>/.output/public`. The Nuxt module writes that file while `nuxt dev` runs and deletes it when `nuxt dev` stops. If the file is left behind, pages answer `502`.

<details>
<summary>Setting them in code</summary>

**Go:**

```go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Path = "frontend"
	cfg.Prefix = "/app"
})
```

**Rust:**

```rust
// src/app.rs
Application::configure()
    .with_config(|config, _| {
        let nuxt = config.section_mut::<laravel_nuxt::NuxtConfig>();
        nuxt.path = "frontend".into();
        nuxt.prefix = "/app".into();
    })
```

</details>

**Nuxt module.** In development, the pages Laravel serves load their JavaScript modules straight from `nuxt dev`, so `nuxt dev` must allow Laravel's origin through CORS. Any port of `localhost` and `127.0.0.1` is allowed by default. If Laravel runs at another address on the same machine, such as a `.test` domain, add it to `laravel.origins`:

```ts
export default defineNuxtConfig({
  laravel: {
    origins: ['http://my-app.test'],
  },
})
```

### Routing pages yourself

With `NUXT_FALLBACK=false`, the package serves no pages on its own. You route them to its pages handler, on the paths and with the middleware you choose. Route the public pages too, since nothing else serves them now. For example, everyone gets `/` and `/login`, and only signed-in users get the dashboard:

<details open>
<summary><strong>Go</strong></summary>

```go
// routes/web.go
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
<summary><strong>Rust</strong></summary>

```rust
// src/routes/web.rs
use laravel::auth::Authenticate;
use laravel::axum::extract::Request;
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

- **Timeouts are yours on routes you mount.** Go and Rust stop a route after 30 seconds, and `nuxt dev` can take longer to compile a page the first time. The package lifts the limit only on its own fallback, so lift it on your page routes in development, as above.
- A page you don't route gets a `404`, in development too. Assets are still served by the package's middleware.
- With a prefix, route the full paths, such as `/app/dashboard`.

## How it works

**Production.** Laravel serves the files of `.output/public`, the output of `nuxt generate`, and no Node process runs. Your routes come before Nuxt's pages, but Nuxt's other files (anything in the output that isn't HTML, such as `/_nuxt/` assets or a `robots.txt`) are served before your routes.

```mermaid
flowchart LR
  B([Browser]) --> L[Laravel]
  L -- "/_nuxt/... and other files, cached by Nitro's rules" --> O[(".output/public")]
  L -- "your routes, /api/..." --> C[Handlers, session, auth]
  L -- "pages: generated HTML, else 200.html for a browser" --> O
```

- A global middleware serves the output's files other than HTML, before the session. They get Nitro's `Cache-Control` (`/_nuxt/` is immutable for a year) and a `Content-Type` from their extension.
- A path with a generated page is a file: any `GET` or `HEAD` gets it, unless it asks for JSON.
- Any other path gets the SPA shell, `200.html`, only when a browser opens it as a page (`Sec-Fetch-Mode: navigate`, or, without that header, an `Accept` that starts with `text/html`). Nuxt's router then takes over. A script fetching a path that doesn't exist, such as `$fetch('/api/typo')`, gets a `404`.
- Laravel Go and Laravel Rust accept same-origin browser requests without a CSRF token, through the `Sec-Fetch-Site` header. Browsers send it over HTTPS, and on `localhost` and `127.0.0.1`. Over plain HTTP on another host (such as `http://my-app.test`), and in older browsers, any request to a `web` route other than `GET`, `HEAD` or `OPTIONS` gets `419` unless it carries the CSRF token. Responses from `web` routes put the token in an `XSRF-TOKEN` cookie, but Nuxt's pages don't, since they are served outside the `web` group. So a page first calls a `web` route (any `GET`, such as `/api/user`), then sends the cookie's URL-decoded value in an `X-XSRF-TOKEN` header. `$fetch` doesn't do this on its own. See the CSRF guides of [Laravel Go](https://laravel.com/go/docs/csrf) and [Laravel Rust](https://laravel.com/rust/docs/csrf).

**Development.** Laravel proxies `nuxt dev` (any method, streamed, server-sent events included) and gets out of the way of everything else.

```mermaid
flowchart LR
  B([Browser]) -- "page" --> L[Laravel]
  L -- "your routes" --> C[Handlers]
  L -- "proxied, asset URLs rewritten" --> N["nuxt dev"]
  B -. "modules and HMR WebSocket, direct" .-> N
```

- The Nuxt module writes `.nuxt/laravel-hot` while `nuxt dev` runs. Laravel in debug mode reads it and proxies pages to `nuxt dev`.
- In the HTML, asset URLs point straight at `nuxt dev`, so modules and the HMR socket skip Laravel. HMR updates without a reload on both backends.
- When Laravel answers `404` to a request that isn't a browser opening a page, the request is retried at `nuxt dev`, so Nuxt server routes work in development even under paths like `/api`.

Why modules go straight to `nuxt dev`: a page loads many of them, and Laravel never proxies WebSockets, which the HMR socket needs. Measured locally on the example app's dashboard with Laravel Go, about 195 module requests went to `nuxt dev` directly, 4 went through Laravel, and the page loaded in 370 ms.

[SPEC.md](SPEC.md) is the full contract both backends implement.

## Why laravel-nuxt

Laravel apps with a Vue frontend usually end up in one of two places.

**Inertia** keeps one app and one origin. Laravel routes the pages, and handlers pass props to Vue, React or Svelte components. It has no Nuxt adapter, so Nuxt's router, layouts, modules and `useHead` are not part of the picture.

**A Nuxt app on a separate origin** gives you Nuxt with its SSR and server routes. Cookie auth then needs CORS with credentials, session cookie settings that let the browser send it from the other origin, and a CSRF token on every `POST`, since a request from another origin fails the `Sec-Fetch-Site` check. You deploy two apps.

laravel-nuxt takes the Nuxt app from the second option and the single origin from the first.

| | laravel-nuxt | Inertia | Nuxt app on a separate origin |
|---|---|---|---|
| Frontend | Nuxt, as a static build | Vue, React or Svelte pages | Nuxt |
| Who routes pages | Nuxt, after your Laravel routes | Laravel | Nuxt |
| How pages get data | `useFetch` to Laravel routes | Props from handlers | `useFetch` to Laravel, cross-origin with credentials |
| Origins | One | One | Two |
| Auth | Laravel's session cookie | Laravel's session | Session cookie sent cross-origin, or API tokens |
| Per-request SSR | No: generated pages plus an SPA shell | Optional, with a Node SSR process | Possible, with a Nitro server |
| In production | Laravel serves static files | Laravel, plus Node for SSR | Laravel plus the Nuxt app, deployed separately |

> [!TIP]
> **Choose Inertia instead** if you like handlers handing props straight to pages and don't want to write JSON routes, or if you need per-request SSR. With laravel-nuxt, data that depends on the request is fetched in the browser.

## Recipes

### Authentication

Auth is Laravel's session plus a Nuxt route middleware that your app writes. Put the routes in the `web` group, which has the session. Because the pages and the routes share one origin, Laravel's session cookie works as is: no CORS, no second origin. Over HTTPS, `localhost` or `127.0.0.1`, a `POST` needs no CSRF token; elsewhere, see [How it works](#how-it-works).

The login route is `/api/login`, a path with no Nuxt page, so that opening `/login` in the browser still gets Nuxt's login page. With the package's fallback, a `POST`-only `/login` route would answer `405` to it.

On the Laravel side, a login route that answers `204` and a route that returns the signed-in user:

<details open>
<summary><strong>Go</strong></summary>

```go
// handlers/sessions/sessions.go
package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Store logs the user in. Wrong credentials are a 422.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// User returns the signed-in user.
func User(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}
```

```go
// routes/web.go, inside Web
route.Post("/api/login", sessions.Store)
route.Middleware(auth.Authenticate{}).Get("/api/user", sessions.User)
```

</details>

<details>
<summary><strong>Rust</strong></summary>

```rust
// src/http/handlers/sessions.rs (add `pub mod sessions;` to src/http/handlers/mod.rs)
use laravel::auth::{Auth, Authenticated};
use laravel::hash::Password;
use laravel::http::{Json, StatusCode};
use laravel::prelude::*;

use crate::models::User;

#[laravel::input]
#[validate(anyone)]
pub struct Login {
    #[transform(lowercase)]
    #[validate(required, email)]
    email: String,
    #[validate(required)]
    password: Password,
}

/// Logs the user in. Wrong credentials are a `422`.
pub async fn store(auth: Auth<User>, form: Valid<Login>) -> laravel::Result<StatusCode> {
    auth.attempt(&form.email, &form.password).await?;

    Ok(StatusCode::NO_CONTENT)
}

/// The signed-in user.
pub async fn user(Authenticated(user): Authenticated<User>) -> Json<User> {
    Json(user)
}
```

```rust
// src/routes/web.rs
use laravel::auth::Authenticate;

use crate::http::handlers::sessions;

route.post("/api/login", sessions::store);
route.middleware(Authenticate).group(|route| {
    route.get("/api/user", sessions::user);
});
```

</details>

On the Nuxt side, a route middleware asks for the user. Guests get a `401` from `/api/user`, since the request asks for JSON:

```ts
// resources/nuxt/app/middleware/auth.ts
export default defineNuxtRouteMiddleware(async () => {
  const user = await $fetch('/api/user', { headers: { accept: 'application/json' } }).catch(() => null)
  if (!user) return navigateTo('/login')
})
```

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
definePageMeta({ middleware: 'auth' })
</script>
```

Pages using this middleware must be rendered in the browser, with `ssr: false` in `routeRules` (one rule such as `'/dashboard/**': { ssr: false }` covers a path and the pages under it); otherwise `nuxt generate` runs the middleware at build time, as a guest, and bakes in the redirect.

The login page posts with `$fetch('/api/login', { method: 'POST', body: { email, password } })`. Wrong credentials are a `422` with the error on `email`. Over plain HTTP on a host such as `my-app.test`, the page also sends the `X-XSRF-TOKEN` header, after calling a `web` route such as `/api/user` to get the cookie (see [How it works](#how-it-works)). To have Laravel refuse the page itself to guests, combine this with [routing pages yourself](#routing-pages-yourself).

### Serving Nuxt under a prefix

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  app: { baseURL: '/app' },
})
```

```ini
# .env
NUXT_PREFIX=/app
```

Nuxt's `useFetch` and `$fetch` put `app.baseURL` before relative URLs, so `useFetch('/api/hello')` would call `/app/api/hello`. Call Laravel's routes with `{ baseURL: '/' }`:

```ts
const { data } = await useFetch('/api/hello', { baseURL: '/', server: false })
```

### Using a fallback of your own

With the package's fallback on, a fallback of your own under the prefix takes its place: your fallback answers the pages, and only Nuxt's assets still come from the package. To keep a fallback, either serve Nuxt under a prefix (above), so yours answers only outside it, or turn the package's fallback off and hand the pages to the package from yours:

```ini
# .env
NUXT_FALLBACK=false
```

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go, inside Web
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

The pages handler still decides as the package's fallback would: generated pages to any request, the SPA shell only to a browser opening a page, and `404` to a script fetching a path that doesn't exist. Your fallback runs in the `web` group, with its middleware.

### Deploying

```sh
cd resources/nuxt && pnpm install && pnpm exec nuxt generate
```

Build with `nuxt generate`, not `nuxt build`: the module stops `nuxt build`, whose output is a Node server that Laravel doesn't run. Ship `resources/nuxt/.output/public` with the app, next to `public/` and `storage/`, and set `APP_DEBUG=false`. The package reads the output from disk, relative to the app's base path, so start the binary from the app's directory or set `APP_BASE_PATH`. Outside debug mode the output's files are listed once (by Laravel Go at startup, by Laravel Rust on the first request), so restart the app after each build. Node is needed to build, not to serve.

## FAQ

<details>
<summary><strong>Does it do SSR?</strong></summary>

No. Pages are prerendered at build time by `nuxt generate`, and every other path gets the SPA shell, which renders in the browser. Data from Laravel is fetched in the browser: with `useFetch(url, { server: false })`, or by rendering the whole page in the browser with `ssr: false` in `routeRules`. A page that fetches while it is prerendered keeps the empty build-time result. If you need per-request SSR, run Nuxt's own server on a separate origin, or use Inertia's SSR.

</details>

<details>
<summary><strong><code>nuxt build</code> fails with "Build with <code>nuxt generate</code>".</strong></summary>

That is on purpose. `nuxt build` makes a Node server, and its `.output/public` has the assets but no pages, so Laravel would answer `404` to every page. Build with `nuxt generate`, which writes the pages and the SPA shell that Laravel serves. `nuxt dev` is not affected.

</details>

<details>
<summary><strong>I set a prefix and <code>useFetch</code> calls the wrong URL.</strong></summary>

With `app.baseURL: '/app'`, Nuxt prefixes relative URLs, so `/api/hello` becomes `/app/api/hello`. Pass `{ baseURL: '/' }` to reach Laravel's routes. See [Serving Nuxt under a prefix](#serving-nuxt-under-a-prefix).

</details>

<details>
<summary><strong>What about the two <code>public/</code> folders?</strong></summary>

Nuxt's `public/` ends up in `.output/public`, and Laravel serves it. Laravel serves its own `public/` too, before its fallback routes. In production, Nuxt's files (other than pages) come first; while `nuxt dev` runs, Laravel's `public/` does. Keep each file in one place: remove `favicon.ico` and `robots.txt` from Laravel's `public/` and keep Nuxt's. With a prefix, the browser's `/favicon.ico` is Laravel's, and Nuxt's is at `/app/favicon.ico`.

</details>

<details>
<summary><strong>Can I use <code>/api</code> for Laravel and still have Nuxt server routes?</strong></summary>

In development, yes: when Laravel answers `404` to a request that isn't a browser opening a page, laravel-nuxt retries it at `nuxt dev`, so a module's endpoint under `/api` works. In production there is no Nitro server, so a static build has no server routes; configure such modules to work without one. Laravel's routes always win.

</details>

<details>
<summary><strong>Why open Laravel's address in development and not <code>nuxt dev</code>'s?</strong></summary>

So that development matches production: same origin, same cookies, same routes. Laravel serves the pages; the heavy traffic (modules and HMR) goes straight to `nuxt dev`.

</details>

<details>
<summary><strong>An unknown path shows my app instead of a 404.</strong></summary>

A browser opening a page gets the SPA shell for an unknown path, so Nuxt's router can show its own error page. A script's request for a path that doesn't exist, such as `$fetch('/api/typo')`, gets a real `404` in production. In development, such a request goes to `nuxt dev`, which answers it.

</details>

## Limitations

- **No per-request SSR.** Build with `nuxt generate`: prerendered pages plus an SPA shell. The module stops `nuxt build`.
- **No Nuxt server routes in production.** A static build has none.
- **Auth is your app's job.** laravel-nuxt serves Nuxt and nothing more.
- **Not yet verified:** Windows. Reports are welcome.

## Packages

| Side | Package | Install |
|---|---|---|
| Nuxt | [`@orls0xf/laravel-nuxt`](nuxt#readme) | `pnpm add -D @orls0xf/laravel-nuxt` |
| Laravel Go | [`github.com/orls0xF/laravel-nuxt/go`](go#readme) | `go get github.com/orls0xF/laravel-nuxt/go` |
| Laravel Rust | [`laravel-nuxt`](rust#readme) | `cargo add laravel-nuxt` |

Go and Rust behave the same: both backends implement [SPEC.md](SPEC.md) and have their own test suites, and the Nuxt module has end-to-end tests against a real `nuxt dev`.

## Examples

[`examples/nuxt`](examples/nuxt) is one Nuxt app with a prerendered home page and a browser-rendered dashboard that fetches `/api/hello`. Two Laravel apps serve it:

| Backend | Example |
|---|---|
| Laravel Go | [`examples/go`](examples/go) |
| Laravel Rust | [`examples/rust`](examples/rust) |

## Contributing

The repository is a pnpm workspace for the Nuxt side, next to the Go module and the Rust crate. [CONTRIBUTING.md](CONTRIBUTING.md) lists the commands CI runs.

A change in behavior starts in [SPEC.md](SPEC.md) and lands in both backends. Commit messages follow Conventional Commits, because the changelog is generated from them: see [CONTRIBUTING.md](CONTRIBUTING.md), which also explains how releases work. Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## Security

Please don't report security issues in public issues. Use GitHub's [private vulnerability reporting](https://github.com/orls0xF/laravel-nuxt/security/advisories/new) instead. If that page isn't available, open an issue asking for a private contact, without any details of the problem.

## Credits

laravel-nuxt builds on [Laravel Go](https://laravel.com/go), [Laravel Rust](https://laravel.com/rust), [Nuxt](https://nuxt.com) and [Nitro](https://nitro.build).

## License

[MIT](LICENSE)
