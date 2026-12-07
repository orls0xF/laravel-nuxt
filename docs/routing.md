# Routing

laravel-nuxt adds one route to your app: a fallback that serves Nuxt's pages. Laravel only uses a fallback when no other route matches, so your own routes always win. Nuxt's other files, like the `/_nuxt/` assets, are served by a middleware before any route.

That means a route of your own on a page's path, such as a starter's `/` welcome route, hides the Nuxt page there. A fallback of your own replaces the package's, and then your fallback answers every page. This guide shows the ways to arrange things when you need more than the defaults.

## Serving Nuxt under a prefix

If Nuxt should only answer under a path such as `/app`, set the same prefix in Nuxt and in Laravel. Your routes outside the prefix, including a fallback of your own, keep working as before.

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

Nuxt's `useFetch` and `$fetch` put `app.baseURL` before relative URLs, so `useFetch('/api/hello')` would call `/app/api/hello`. When you call Laravel's routes, pass `{ baseURL: '/' }`:

```ts
const { data } = await useFetch('/api/hello', { baseURL: '/' })
```

## Keeping a fallback of your own

You can keep your own fallback and pass the pages on to the package from it. First turn the package's fallback off:

```ini
# .env
NUXT_FALLBACK=false
```

Then call the pages handler from your fallback for the paths that belong to Nuxt:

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

The handler behaves like the package's fallback. A generated page goes to any `GET` or `HEAD` that doesn't ask for JSON, the SPA shell goes only to a browser opening a page, and a script fetching a path that doesn't exist gets a `404`.

## Routing pages yourself

With `NUXT_FALLBACK=false` you can also route the pages yourself, for example to put some of them behind Laravel's `auth` middleware. Point those routes at the package's pages handler, `nuxt.Pages` in Laravel Go or `laravel_nuxt::pages` in Laravel Rust. Nothing else serves pages in that case, so route the public ones too:

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go, inside Web
route.Get("/", nuxt.Pages)
route.Get("/login", nuxt.Pages).Name("login")

dashboard := route.Middleware(auth.Authenticate{})
dashboard.Get("/dashboard", nuxt.Pages)
dashboard.Get("/dashboard/{path...}", nuxt.Pages)
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/routes/web.rs
route.get("/", laravel_nuxt::pages);

route.middleware(Authenticate).group(|route| {
    route.get("/dashboard", laravel_nuxt::pages);
    route.get("/dashboard/{*path}", laravel_nuxt::pages);
});
```

</details>

A few things to keep in mind:

- Laravel stops a route after 30 seconds, and `nuxt dev` can take longer than that to compile a page the first time. The package lifts the limit on its own fallback, so in development lift it on your page routes too, and on a fallback of your own.
- A page you don't route gets a `404`, in development too. The package still serves the assets.
- With a prefix, route the full paths, such as `/app/dashboard`.
- These routes only protect opening the URL. Navigating inside the Nuxt app doesn't reach Laravel, so keep the Nuxt middleware from [Authentication](authentication.md).
