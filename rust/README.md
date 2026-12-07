<p>
  <a href="https://github.com/orls0xF/laravel-nuxt">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo-dark.png">
      <img src="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo.png" alt="laravel-nuxt" width="265" height="48">
    </picture>
  </a>
</p>

# laravel-nuxt for Laravel Rust

[![crates.io](https://img.shields.io/crates/v/laravel-nuxt?style=flat&colorA=18181B&colorB=28CF8D)](https://crates.io/crates/laravel-nuxt)
[![docs.rs](https://img.shields.io/docsrs/laravel-nuxt?style=flat&colorA=18181B&colorB=28CF8D)](https://docs.rs/laravel-nuxt)
[![License](https://img.shields.io/crates/l/laravel-nuxt?style=flat&colorA=18181B&colorB=28CF8D)](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)

Laravel and Nuxt as one app: [Laravel Rust](https://laravel.com/rust) serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app.

Laravel keeps routing, auth, validation and sessions. Nuxt keeps pages, layouts and modules. Pages and your routes share one origin, so Laravel's session cookie works as is: no CORS, no second origin. In production no Node process runs: Laravel serves the static output of `nuxt generate`, prerendered pages plus an SPA shell. In development it proxies `nuxt dev`, with HMR.

This is the Rust package of laravel-nuxt. The [main README](https://github.com/orls0xF/laravel-nuxt#readme) has the full guide and the Go package, and [SPEC.md](https://github.com/orls0xF/laravel-nuxt/blob/main/SPEC.md) is the contract both follow.

**Requirements:** `laravel-rust` 0.2, Rust 1.99 or later (edition 2024), and the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) Nuxt module. There is no per-request SSR and no Nitro server in production: pages are prerendered by `nuxt generate` or rendered in the browser (data from Laravel is fetched in the browser: `useFetch` with `server: false`, or `ssr: false` in `routeRules` for whole pages). The Nuxt module stops `nuxt build`, whose output is a Node server that Laravel doesn't run. Not verified yet: Windows.

## Install

1. **Add the crate:**

   ```sh
   cargo add laravel-nuxt
   ```

2. **Register the provider** wherever you call `Application::configure()` (`src/app.rs` in a new app, `src/main.rs` in the [example](https://github.com/orls0xF/laravel-nuxt/blob/main/examples/rust/src/main.rs)):

   ```rust
   use laravel_nuxt::NuxtServiceProvider;

   Application::configure()
       .with_providers(|providers| {
           providers.add(NuxtServiceProvider);
       })
       // ...the rest of your configuration
   ```

3. **Make sure no route of your app answers Nuxt's pages first.** A `/` route in `src/routes/web.rs` (such as a starter's welcome page) would answer Nuxt's home page, and a fallback of your own would replace the provider's, which is the one that serves your Nuxt pages. Remove them, with anything only they used; or set `NUXT_PREFIX` (below), so they answer only the paths outside the prefix; or turn the provider's fallback off and call `laravel_nuxt::pages` from yours, as the [fallback guide](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/fallback.md) shows. Your own routes go in `src/routes/web.rs`, such as the one in [Calling Laravel from Nuxt](#calling-laravel-from-nuxt).

4. **Put your Nuxt app in `resources/nuxt`**, a new one or an existing one. `NUXT_PATH` changes the folder.

5. **Add the Nuxt module**, inside `resources/nuxt`:

   ```sh
   cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
   ```

   ```ts
   // resources/nuxt/nuxt.config.ts
   export default defineNuxtConfig({
     modules: ['@orls0xf/laravel-nuxt'],
   })
   ```

## Run it

Set `APP_DEBUG=true` in `.env`, then start both sides, each in its own terminal:

```sh
cd resources/nuxt && pnpm exec nuxt dev   # terminal 1
cargo run                                 # terminal 2: your application
```

Open your application's address (`http://127.0.0.1:8000` by default, set by `SERVER_HOST` and `SERVER_PORT`), not the port `nuxt dev` prints. Edits to Nuxt pages update in place through HMR.

`nuxt dev` lets pages from `localhost` and `127.0.0.1` (any port) load its modules. If you open the application at another host, such as a `.test` domain on the same machine, add it to `laravel.origins` in `nuxt.config.ts` (see the [Nuxt module README](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme)).

**404 on every page?** Either your application's own fallback is still in `src/routes/web.rs` (step 3), so it answers in place of the provider's, or Laravel has nothing to serve: `nuxt dev` isn't running (or `APP_DEBUG` is `false`), and there is no `nuxt generate` build yet.

To see it all working first, run the [example](https://github.com/orls0xF/laravel-nuxt/tree/main/examples/rust), the smallest Laravel Rust app that serves the shared example Nuxt app:

```sh
git clone https://github.com/orls0xF/laravel-nuxt && cd laravel-nuxt
pnpm install                  # the Nuxt workspace, including examples/nuxt
cd examples/rust
cargo run -- key:generate     # creates .env from .env.example, with an APP_KEY
```

Then start both sides, each in its own terminal: `pnpm dev` in `examples/nuxt`, and `cargo run` in `examples/rust`. The example's `.env.example` has `APP_DEBUG=true`, for development. To serve the production build instead, run `pnpm generate` (`nuxt generate`) in `examples/nuxt` and set `APP_DEBUG=false` in `examples/rust/.env`.

## Calling Laravel from Nuxt

Pages fetch your routes with plain `useFetch` or `$fetch`. For example, a route and the page that reads it:

```rust
// src/routes/web.rs
use laravel::http::Json;
use serde_json::json;

route.get("/api/hello", async || Json(json!({ "message": "Hello from Laravel Rust" })));
```

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
const { data } = await useFetch<{ message: string }>('/api/hello')
</script>
```

Define these routes in `src/routes/web.rs`, which has the session, so a route can read the signed-in user. Routes in `src/routes/api.rs` are stateless.

Laravel Rust's CSRF protection lets a request through without a token when the browser's `Sec-Fetch-Site` header says it comes from the same origin. Browsers send that header over HTTPS and on `localhost`/`127.0.0.1`, so there a `$fetch` POST from a Nuxt page needs no token. Older browsers don't send it, and browsers don't send it over plain HTTP on other hosts. In those cases any request to a `web` route other than `GET`, `HEAD` or `OPTIONS` (a `POST`, for example) needs the CSRF token, or it gets `419`. `$fetch` doesn't send it on its own: read the `XSRF-TOKEN` cookie, URL-decode its value (`decodeURIComponent`), and send that in an `X-XSRF-TOKEN` header. Only responses from `web` routes set that cookie, and Nuxt's pages are served outside the `web` group, so a page has the cookie only after it has called a `web` route, such as `GET /api/hello`. The [CSRF docs](https://laravel.com/rust/docs/csrf) describe the token.

Authentication belongs to your app: Laravel's session, plus a Nuxt route middleware that checks the user. The [authentication guide](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/authentication.md) shows the Nuxt side, and [Routing pages yourself](#routing-pages-yourself) shows how to refuse pages to guests in Laravel.

## What it does

- **Production.** Serves `resources/nuxt/.output/public` from `nuxt generate`. You get prerendered pages, the SPA shell `200.html` for other pages, and assets with Nitro's `Cache-Control`: hashed `/_nuxt/` assets are immutable for one year, while `/_nuxt/builds/latest.json` gets `max-age=1`, as in Nitro. `Content-Type` comes from the file extension.
- **Pages and fetches.** Generated pages are files, served to any `GET` or `HEAD` that doesn't ask for JSON. The SPA shell goes only to a browser opening a page: a request with `Sec-Fetch-Mode: navigate`, or, without that header, one whose `Accept` starts with `text/html`. A script fetching a path that doesn't exist, such as `$fetch('/api/typo')`, gets `404`, and so does a missing `/_nuxt/` file.
- **Development.** With `APP_DEBUG=true` and `nuxt dev` running, page requests of any method are proxied to `nuxt dev` and streamed, so SSE works. The page's asset URLs are rewritten, so the browser loads modules and the HMR WebSocket straight from `nuxt dev`. HMR updates without a reload.
- **Nuxt server routes in development.** Laravel's `404`s (except a browser opening a page) are retried at `nuxt dev`, so Nuxt server routes also work under `/api`. In production there is no Nitro server, so they don't run.

Your routes always come first. Nuxt pages are served outside the `web` group, so they don't get the session, CSRF checks or your `web` middleware. [How it works](#how-it-works) has the details.

## Configuration

| Env | Default | Description |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | The Nuxt project's directory, absolute or relative to the application's base path. |
| `NUXT_PREFIX` | `/` | The path the Nuxt app is served under, such as `/app`. It must match `app.baseURL` in `nuxt.config.ts`. |
| `NUXT_FALLBACK` | `true` | Whether the provider registers `laravel_nuxt::pages` as the fallback. |

**With a prefix**, `useFetch` and `$fetch` put `app.baseURL` in front of paths that start with `/`, so `useFetch('/api/posts')` calls `/app/api/posts`. Call Laravel's routes with `{ baseURL: '/' }`.

## Routing pages yourself

Set `NUXT_FALLBACK=false` and route paths to `laravel_nuxt::pages` with the middleware you choose. For example, only signed-in users get the dashboard, and guests are sent to the login page, which is a Nuxt page too:

```rust
// src/routes/web.rs
use laravel::auth::Authenticate;
use laravel::axum::extract::Request;
use laravel::container::Inject;
use laravel::http::Response;
use laravel::prelude::*;
use laravel_nuxt::Nuxt;

pub fn routes(route: &mut Router) {
    // ...your routes
}

/// The Nuxt pages, which `src/app.rs` registers.
pub fn pages(route: &mut Router) {
    route.get("/", laravel_nuxt::pages);
    route.get("/login", login);
    route.middleware(Authenticate).group(|route| {
        route.get("/dashboard", laravel_nuxt::pages);
        route.get("/dashboard/{*path}", laravel_nuxt::pages);
    });
}

/// The Nuxt login page, where `Authenticate` sends guests.
#[laravel::auth::page(login)]
async fn login(nuxt: Inject<Nuxt>, request: Request) -> laravel::Result<Response> {
    laravel_nuxt::pages(nuxt, request).await
}
```

```rust
// src/app.rs
use laravel::http::middleware::Timeout;

Application::configure()
    .with_routing(|routing, config| {
        let debug = config.app.debug;
        routing
            .web(routes::web::routes)
            .web(move |route| {
                if debug {
                    // nuxt dev may take longer than 30 seconds to compile a page the first time
                    route.middleware(Timeout::none()).group(routes::web::pages);
                } else {
                    route.group(routes::web::pages);
                }
            })
            .api(routes::api::routes)
            // ...the rest of your routing
            .health("/up");
    })
```

`Authenticate` redirects a guest to the handler marked `#[laravel::auth::page(login)]`. `laravel_nuxt::pages` has no such mark, so `login` wraps it. Without a marked login page, guests get `401`, and a request that expects JSON always does. A page you don't route gets `404`, in development too. With `NUXT_PREFIX`, these paths must start with the prefix.

Laravel Rust stops a request after 30 seconds, and `nuxt dev` can take longer than that to compile a page the first time. The provider lifts the limit on its own fallback only in debug mode. `src/app.rs` above does the same for your page routes, so production keeps the limit.

## Deploying

1. Build both sides:

   ```sh
   cargo build --release
   cd resources/nuxt && pnpm exec nuxt generate
   ```

   Use `nuxt generate`, not `nuxt build`, which the module stops.

2. Ship `<NUXT_PATH>/.output/public` (`resources/nuxt/.output/public` by default) under the application's base path, next to `public/`, `resources/views/` and `storage/`, which Laravel Rust's [deployment guide](https://laravel.com/rust/docs/deployment) lists.
3. Start the binary from the application's directory, or set `APP_BASE_PATH` to it. The Nuxt output is found relative to that path, not to the binary.
4. Restart after every `nuxt generate`. Outside debug mode, the output's files are listed once, on the first request, and the list is kept until the application stops.

**Files in both places.** Outside development, Nuxt's output files (`favicon.ico`, `robots.txt`, ...) are served before Laravel's `public/`. While `nuxt dev` runs, `public/` comes first. Keep such files in one place only, as [SPEC.md](https://github.com/orls0xF/laravel-nuxt/blob/main/SPEC.md) says.

## How it works

Here is the order a request goes through, as the provider registers it:

```text
request ─▶ serve_assets        global, before the session: Nuxt output files other than pages
        ─▶ forward_not_found   global, debug mode only: retries Laravel's 404s at nuxt dev
        ─▶ your routes         web and api groups: they always come first
        ─▶ laravel_nuxt::pages    fallback under NUXT_PREFIX, outside the web group
```

To change a global middleware, use `replace` or `remove` in `with_middleware`, for example `middleware.remove::<laravel_nuxt::forward_not_found>()`.

## Testing

```sh
cargo test    # runs against a stand-in for nuxt dev
```

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)
