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

The frontend is a normal Nuxt app, with file-based routing, layouts, auto-imports, prerendering, and any module that doesn't need a Nuxt server, such as Nuxt UI. Laravel serves it on the same origin as your routes. In production it serves the output of `nuxt generate`, and in development it proxies `nuxt dev`, so HMR keeps working. The pages call Laravel's routes with `useFetch`, from the browser.

## How pages are rendered

`nuxt generate` renders the pages on the server and saves the HTML. That is SSR, but it happens once, at build time, instead of on every request. Laravel then serves those files.

| Page | How it's rendered | Example |
|---|---|---|
| Needs no data from Laravel | Full HTML, rendered at build time | landing, pricing |
| Shows data from Laravel | In the browser, with `ssr: false` | dashboard |
| No generated page for the path | In the browser, from the SPA shell | `/users/42` |

In production there is no Node or Nitro server. Laravel is the only server, and your Laravel routes do the job that Nuxt server routes would otherwise do. The module stops `nuxt build` on purpose, because its output is a Node server that Laravel doesn't run, and its `.output/public` has the assets but no pages. `nuxt dev` is not affected.

Pages that show data from Laravel are rendered in the browser. At build time there is no Laravel to ask, so a page that fetches while it is being prerendered keeps that empty result. One rule in `nuxt.config.ts` covers a path and every page under it, and a plain `useFetch` on those pages runs in the browser:

```ts
routeRules: { '/dashboard/**': { ssr: false } }
```

## Quick start

laravel-nuxt needs Nuxt 4 or later, plus either Go 1.27 with `go.laravel.com` v0.2 or Rust 1.99 with `laravel-rust` 0.2.

### The Nuxt app

The Nuxt app lives in `resources/nuxt`, or in the folder that `NUXT_PATH` names. It can be a new app or an existing one. The module comes from npm:

```sh
cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
```

`nuxt.config.ts` lists the module, and gives `ssr: false` to the pages that show data from Laravel:

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  routeRules: { '/dashboard/**': { ssr: false } },
})
```

### The backend package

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

</details>

### Your routes and Nuxt's pages

Your own routes take precedence over Nuxt's pages, so a `/` route of the app, such as a starter's welcome page, hides Nuxt's home page. A fallback of your own replaces the package's and answers every page in its place. An app that keeps either one [serves Nuxt under a prefix](#serving-nuxt-under-a-prefix), or [hands the pages to the package from its fallback](#keeping-a-fallback-of-your-own).

Nuxt's `public/` ends up in `.output/public`, and Laravel serves it from there as well as its own `public/`. In production Nuxt's files come first, and while `nuxt dev` runs Laravel's `public/` comes first. Without a prefix, a file such as `favicon.ico` or `robots.txt` lives only in Nuxt's `public/`. With a prefix, the browser's `/favicon.ico` is Laravel's file, and Nuxt's is at `/app/favicon.ico`.

### A page with data from Laravel

The page calls a route of your Laravel app, here a `GET /api/hello` that returns `{ "message": "..." }`. Its path is under `/dashboard`, which has `ssr: false`:

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
const { data } = await useFetch<{ message: string }>('/api/hello')
</script>

<template>
  <p>{{ data?.message }}</p>
</template>
```

### Development and production

In development `APP_DEBUG` is `true`, as in a new app's `.env`. `laravel dev` runs the `dev` script of the app's root `package.json`, where Nuxt's `dev` script takes the place of Vite, next to the server and the queue:

```json
{
  "scripts": {
    "dev": "concurrently --kill-others --names server,queue,nuxt --prefix-colors blue,green,magenta \"npm run dev:server\" \"npm run dev:queue\" \"npm run dev:nuxt\"",
    "dev:nuxt": "npm --prefix resources/nuxt run dev",
    "build": "npm --prefix resources/nuxt run generate"
  }
}
```

The app is at Laravel's address, `http://127.0.0.1:8000/dashboard` with the default port, and not at the `:3000` address that `nuxt dev` prints. Development then has the same origin, cookies and routes as production, and an edited Nuxt page updates in place.

In production Laravel serves the build that `nuxt generate` writes, as [Deploying](#deploying) describes.

## Configuration

| Env | Default | What it does |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | Where the Nuxt project is, as an absolute path or relative to the app's base path. |
| `NUXT_PREFIX` | `/` | The path Nuxt is served under, such as `/app`. It has to match `app.baseURL` in `nuxt.config.ts` (see [Serving Nuxt under a prefix](#serving-nuxt-under-a-prefix)). |
| `NUXT_FALLBACK` | `true` | Whether the package registers the fallback route that serves the pages. With `false`, the app [routes its pages itself](#routing-pages-yourself), for example behind `auth`. |

The same settings exist [in code](#configuration-in-code).

## How it works

laravel-nuxt adds one route to your app, a fallback that serves Nuxt's pages. Laravel uses a fallback only when no other route matches, which is why your routes come before Nuxt's pages. Nuxt's other files are served by a middleware before any route. [SPEC.md](SPEC.md) is the full contract that both backends implement.

### In production

Laravel serves the files in `.output/public`, and no Node process runs.

```mermaid
flowchart LR
  B([Browser]) --> L[Laravel]
  L -- "/_nuxt/... and other files" --> O[(".output/public")]
  L -- "your routes, /api/..." --> C[Handlers, session, auth]
  L -- "pages: generated HTML, else 200.html for a browser" --> O
```

- A global middleware serves the output's files other than HTML, such as `/_nuxt/` assets or a `robots.txt`, and it runs before the session. Files under `/_nuxt/` get Nitro's `Cache-Control` (immutable for a year, except the build manifest), and other files get `no-cache`. Every file gets a `Content-Type` based on its extension.
- A path that has a generated page is treated as a file, so any `GET` or `HEAD` gets it unless the request asks for JSON.
- Any other path gets the SPA shell, `200.html`, but only when a browser opens it as a page. Laravel recognizes that by `Sec-Fetch-Mode: navigate` or, when that header is missing, by an `Accept` that starts with `text/html`. Nuxt's router then takes over and can show its own error page. A script that fetches a path that doesn't exist, such as `$fetch('/api/typo')`, gets a `404`.
- Pages served by the package's fallback run outside the `web` group, so they don't get the session or Laravel's `XSRF-TOKEN` cookie. [Authentication](#authentication) says when a `POST` needs that cookie.

### In development

Laravel proxies `nuxt dev` while `APP_DEBUG` is `true` and the file `<NUXT_PATH>/.nuxt/laravel-hot` exists. Otherwise it serves the build in `<NUXT_PATH>/.output/public`. The proxy handles any method and streams the response, server-sent events included.

- The Nuxt module writes `laravel-hot` when `nuxt dev` starts and deletes it when `nuxt dev` stops. If `nuxt dev` crashes and leaves the file behind, pages answer `502` in debug mode until `nuxt dev` runs again or the file is deleted.
- The asset URLs in the HTML point straight at `nuxt dev`, so modules and the HMR socket skip Laravel. A page loads many modules, and the HMR socket needs WebSockets, which Laravel never proxies. HMR updates without a reload on both backends.
- When Laravel answers `404` to a request that isn't a browser opening a page, the request is retried at `nuxt dev`. Nuxt server routes, such as a module's endpoint, therefore work in development even under paths like `/api`, although Laravel's routes always win. Production has no Nitro server, so a module that relies on a server route needs a configuration that works without one.

## Recipes

These are ways to arrange an app around laravel-nuxt. None of them is required, and each one is a starting point to adapt.

### Authentication

Nuxt's pages and Laravel's routes share one origin, so Laravel's session cookie works as is, and signing in stays Laravel's job. The Nuxt side keeps track of the signed-in user and decides which pages to show.

This recipe assumes the app's usual session routes: `POST /api/login`, `POST /api/logout`, and a `GET /api/user` that returns the signed-in user, or `null` for a guest. They are under `/api`, which leaves `/login` free for the Nuxt page with the form.

`app/composables/useAuth.ts` keeps the user in shared state, so it's fetched once however many components use it. Its `User` type mirrors what `/api/user` returns:

```ts
type User = { id: number, name: string, email: string }

export function useAuth() {
  const user = useState<User | null>('auth:user', () => null)
  const resolved = useState('auth:resolved', () => false)

  async function refresh() {
    user.value = await $fetch<User | null>('/api/user')
    resolved.value = true
  }

  async function signIn(body: { email: string, password: string }) {
    await $fetch('/api/login', { method: 'POST', body })
    await refresh()
  }

  async function signOut() {
    await $fetch('/api/logout', { method: 'POST' })
    user.value = null
    await navigateTo('/login')
  }

  return { user, loggedIn: computed(() => user.value !== null), resolved, refresh, signIn, signOut }
}
```

Two route middleware use it. `auth` keeps guests out of the app, and `guest` keeps signed-in users away from the login page.

```ts
// app/middleware/auth.ts
export default defineNuxtRouteMiddleware(async () => {
  // Only in the browser: at build time there is no visitor to check
  if (import.meta.server) return

  const { loggedIn, resolved, refresh } = useAuth()
  if (!resolved.value) await refresh()
  if (!loggedIn.value) return navigateTo('/login')
})
```

`app/middleware/guest.ts` is the same, except that its last line is `if (loggedIn.value) return navigateTo('/dashboard')`.

`routeRules` names them next to `ssr: false`. The login page is rendered in the browser too, so a signed-in user never sees the form:

```ts
// nuxt.config.ts
routeRules: {
  '/dashboard/**': { ssr: false, appMiddleware: 'auth' },
  '/login': { ssr: false, appMiddleware: 'guest' },
},
```

The middleware only decides which pages to show. Private data is protected by Laravel's session check on every route that returns it. For Laravel to refuse the pages themselves to guests as well, see [Routing pages yourself](#routing-pages-yourself).

Over HTTPS, and on `localhost` or `127.0.0.1`, a `POST` from the pages needs no CSRF token. Over plain HTTP on another host, such as `http://my-app.test`, it needs one, and Nuxt's pages don't set the `XSRF-TOKEN` cookie. Any `web` route sets it (`/api/user` is enough), and the `POST` then carries the cookie's value, URL-decoded, in an `X-XSRF-TOKEN` header.

### Serving Nuxt under a prefix

With a prefix such as `/app`, Nuxt answers only under that path. Your routes outside it, including a fallback of your own, work as before. Nuxt and Laravel have the same prefix:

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

Nuxt's `useFetch` and `$fetch` put `app.baseURL` before relative URLs, so `useFetch('/api/hello')` would call `/app/api/hello`. Calls to Laravel's routes pass `{ baseURL: '/' }`:

```ts
const { data } = await useFetch('/api/hello', { baseURL: '/' })
```

### Keeping a fallback of your own

With `NUXT_FALLBACK=false` the package registers no fallback, and your own fallback calls the pages handler for the paths that belong to Nuxt:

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

The handler answers the way the package's fallback does, as [How it works](#how-it-works) describes.

### Routing pages yourself

With `NUXT_FALLBACK=false` the app can also route the pages itself, for example to put some of them behind Laravel's `auth` middleware. The routes point at the package's pages handler, `nuxt.Pages` in Laravel Go or `laravel_nuxt::pages` in Laravel Rust. Nothing else serves pages in that case, so the public pages have routes too:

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

A page without a route gets a `404`, in development too, while the package still serves the assets. With a prefix, the routes have the full paths, such as `/app/dashboard`.

Laravel stops a route after 30 seconds, and `nuxt dev` can take longer than that to compile a page the first time. The package lifts the limit on its own fallback only. On your page routes, and on a fallback of your own, the limit applies in development until the app lifts it there.

These routes only protect opening the URL. Navigation inside the Nuxt app doesn't reach Laravel, so the Nuxt middleware from [Authentication](#authentication) still guards it.

### Configuration in code

The three settings of [Configuration](#configuration) can come from code instead of the environment.

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// bootstrap/app.go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Path = "frontend"
	cfg.Prefix = "/app"
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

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

### Opening Laravel at another host

In development, the pages Laravel serves load their JavaScript straight from `nuxt dev`, so `nuxt dev` has to allow Laravel's origin through CORS. It allows any port of `localhost` and `127.0.0.1` by default. Another address, such as a `.test` domain on the same machine, is listed in `laravel.origins` in `nuxt.config.ts`:

```ts
export default defineNuxtConfig({
  laravel: {
    origins: ['http://my-app.test'],
  },
})
```

### Deploying

The build is the output of `nuxt generate`, which the root `build` script runs:

```sh
(cd resources/nuxt && pnpm install)
npm run build
```

The app deploys the way it normally does, with `APP_DEBUG` set to `false` and `resources/nuxt/.output/public` at the same path inside the app's directory, the one that holds `public/` and `storage/`. The package reads the build from disk, relative to the app's base path, which is the directory the binary starts in unless `APP_BASE_PATH` names another.

Outside debug mode the package lists the build's files only once, Laravel Go at startup and Laravel Rust on the first request, so a new build is served after the app restarts.

Node builds the frontend and has no part in serving it.

## FAQ

<details>
<summary>Every page answers 404.</summary>

Either a fallback of your own is still registered and answers in place of the package's, or Laravel has nothing to serve yet. Laravel serves Nuxt's pages from `nuxt dev` only while `nuxt dev` is running and `APP_DEBUG` is `true`. Otherwise it serves the output of `nuxt generate`, which has to exist.

</details>

<details>
<summary>An unknown path shows my app instead of a 404.</summary>

A browser that opens an unknown path as a page gets the SPA shell, and Nuxt's router shows its own error page. A script's request for a path that doesn't exist gets a real `404` in production. In development that request goes to `nuxt dev`, which answers it.

</details>

## Compared with Inertia

| | laravel-nuxt | Inertia | Nuxt app on a separate origin |
|---|---|---|---|
| Frontend | Nuxt, as a static build | Vue, React or Svelte pages | Nuxt |
| Who routes pages | Nuxt, after your Laravel routes | Laravel | Nuxt |
| How pages get data | `useFetch` to Laravel routes | Props from handlers | `useFetch` to Laravel, cross-origin with credentials |
| Origins | One | One | Two |
| SSR | At build time | Optional, per request, with a Node SSR process | Per request, with a Nitro server |
| In production | Laravel serves static files | Laravel, plus Node for SSR | Laravel plus the Nuxt app, deployed separately |

Inertia is the better choice if you'd rather have your handlers pass props straight to pages than write JSON routes. For SSR on every request, the choices are Inertia's SSR or Nuxt's own server on a separate origin, since a Node server next to Laravel is the extra process that laravel-nuxt removes.

## Benchmark

The same Nuxt app, with the same page, JSON route and script, served six ways with Node 26.14 and a Nuxt 5 nightly:

- Laravel Go + laravel-nuxt, and Laravel Rust + laravel-nuxt, with Nuxt in SPA mode (`ssr: false`) built by `nuxt generate`;
- Nuxt in SPA mode on its own Nitro server;
- Nuxt with SSR on its own Nitro server, which renders the page on every request;
- both Nitro setups again with Nitro's `node-cluster` preset: a primary process and one worker per core.

Each server runs alone in a Docker container limited to 2 cores and 4 GB of memory, on an Apple M2 Pro. The page shows 20 items from `GET /api/hello`. Laravel serves that JSON from a route, Nitro from a server route. [oha](https://github.com/hatoo/oha) loads each request for 20 seconds at 64 connections, after 5 seconds of warm-up, from a container pinned to 4 other cores, and every response was a `200`. CPU and memory cover all of the server's processes and threads. [`bench/`](bench) has the apps and the script to run it again.

Requests per second:

| Setup | Page `/` | `GET /api/hello` | Script in `/_nuxt/` |
|---|---:|---:|---:|
| Laravel Go + laravel-nuxt | 50,114 | 53,581 | 38,449 |
| Laravel Rust + laravel-nuxt | 25,302 | 71,797 | 15,597 |
| Nuxt SPA on Nitro | 22,704 | 62,490 | 15,536 |
| Nuxt SSR on Nitro | 4,658 | 68,677 | 14,673 |
| Nuxt SPA on Nitro, 2 workers | 34,188 | 136,954 | 15,655 |
| Nuxt SSR on Nitro, 2 workers | 5,539 | 111,708 | 14,513 |

CPU used by the server, in cores out of 2 (CPU time divided by wall time):

| Setup | Page `/` | `GET /api/hello` | Script in `/_nuxt/` |
|---|---:|---:|---:|
| Laravel Go + laravel-nuxt | 1.8 | 1.8 | 1.7 |
| Laravel Rust + laravel-nuxt | 1.6 | 1.8 | 1.7 |
| Nuxt SPA on Nitro | 1.2 | 1.0 | 1.6 |
| Nuxt SSR on Nitro | 1.2 | 1.0 | 1.7 |
| Nuxt SPA on Nitro, 2 workers | 2.0 | 1.9 | 2.0 |
| Nuxt SSR on Nitro, 2 workers | 2.0 | 1.7 | 2.0 |

Memory of the server (RSS):

| Setup | Idle | Peak under load |
|---|---:|---:|
| Laravel Go + laravel-nuxt | 21 MB | 30 MB |
| Laravel Rust + laravel-nuxt | 15 MB | 38 MB |
| Nuxt SPA on Nitro | 64 MB | 300 MB |
| Nuxt SSR on Nitro | 64 MB | 786 MB |
| Nuxt SPA on Nitro, 2 workers | 173 MB | 562 MB |
| Nuxt SSR on Nitro, 2 workers | 173 MB | 1,341 MB |

A single Node process runs the app's JavaScript on one thread, so it stays near one core, plus the threads that read files and collect garbage. The `node-cluster` setups use both cores, and each worker holds its own copy of the app in memory. On the JSON route, Nitro with two workers is the fastest. Laravel Rust's page and script numbers come from its `File` response, which the crate uses to send files: outside Docker, on the same Mac, the same 899-byte page reaches 74,467 requests per second when a route returns it from memory, and 19,212 through `File`.

## Packages

| Side | Package |
|---|---|
| Nuxt | [`@orls0xf/laravel-nuxt`](nuxt#readme) |
| Laravel Go | [`github.com/orls0xF/laravel-nuxt/go`](go#readme) |
| Laravel Rust | [`laravel-nuxt`](rust#readme) |

In [`examples/`](examples) there is one Nuxt app, served by both a [Laravel Go](examples/go) app and a [Laravel Rust](examples/rust) app.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) explains how to work on the repository. Security issues are reported privately, through [GitHub's vulnerability reporting](https://github.com/orls0xF/laravel-nuxt/security/advisories/new).

## License

laravel-nuxt is released under the [MIT license](LICENSE). It's built on [Laravel Go](https://laravel.com/go), [Laravel Rust](https://laravel.com/rust), [Nuxt](https://nuxt.com) and [Nitro](https://nitro.build).
