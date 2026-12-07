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

You write a Nuxt app: file-based routing, layouts, auto-imports, prerendering, and modules that don't need a Nuxt server, such as Nuxt UI. Laravel serves it on the same origin as your routes: the output of `nuxt generate` in production, and a proxy to `nuxt dev`, with working HMR, in development. Pages fetch Laravel's routes with `useFetch`, in the browser.

## How pages are rendered

`nuxt generate` runs your pages on the server at build time and saves the HTML. That is SSR, done once when you build instead of on every request. Laravel then serves those files.

| Page | How it's rendered | Example |
|---|---|---|
| Needs no data from Laravel | Full HTML, rendered at build time | landing, pricing |
| Shows data from Laravel | HTML from the build, data fetched in the browser | dashboard |
| No generated page for the path | In the browser, from the SPA shell | `/users/42` |

No Node or Nitro server runs in production: Laravel is the only server, and your Laravel routes do the job Nuxt server routes would. Pages are rendered when you build, not on each request. The module stops `nuxt build` on purpose, since its output is a Node server.

**Fetch data from Laravel in the browser.** At build time there is no Laravel to ask, and a page that fetched while it was prerendered keeps that empty result. Either fetch in the browser only, with a loading state meanwhile:

```ts
const { data, status } = await useFetch('/api/user', { server: false })
```

or render the whole page in the browser, which pages behind an auth middleware need. One rule covers a path and every page under it:

```ts
routeRules: { '/account/**': { ssr: false } }
```

`nuxt dev` renders every page on request, so check a `nuxt generate` build before you deploy: stop `nuxt dev`, and Laravel in debug mode serves the build from disk.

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

Pages that show data from Laravel fetch it in the browser: see [How pages are rendered](#how-pages-are-rendered).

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
- serve Nuxt under a prefix (`NUXT_PREFIX`, see [Serving Nuxt under a prefix](docs/prefix.md)), so they answer only outside it;
- keep your fallback and hand the pages to the package from it: see [Using a fallback of your own](docs/fallback.md).

If Laravel's `public/` and Nuxt's `public/` have the same file, such as `favicon.ico`, keep only Nuxt's (see the [FAQ](docs/faq.md) on the two `public/` folders).

**3. Add a Laravel route for the page to fetch.** Put it in the `web` routes, which have the session, so the same route can later read the signed-in user. `api` routes are stateless.

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go, inside Web
route.Get("/api/hello", func(*web.Request) *web.Response {
	return web.JSON(map[string]string{"message": "Hello from Laravel"})
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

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

For production, build with `nuxt generate`: see [Deploying](docs/deploying.md).

## Configuration

| Env | Default | What it does |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | The Nuxt project, absolute or relative to the app's base path. |
| `NUXT_PREFIX` | `/` | The path Nuxt is served under, such as `/app`. Must match `app.baseURL` in `nuxt.config.ts`. See [Serving Nuxt under a prefix](docs/prefix.md). |
| `NUXT_FALLBACK` | `true` | Whether the package registers the pages route. Turn it off to [route pages yourself](docs/routing-pages-yourself.md), for example behind `auth`. |

Setting them in code, and allowing another dev origin in the Nuxt module: [docs/configuration.md](docs/configuration.md).

## Compared with Inertia

| | laravel-nuxt | Inertia | Nuxt app on a separate origin |
|---|---|---|---|
| Frontend | Nuxt, as a static build | Vue, React or Svelte pages | Nuxt |
| Who routes pages | Nuxt, after your Laravel routes | Laravel | Nuxt |
| How pages get data | `useFetch` to Laravel routes | Props from handlers | `useFetch` to Laravel, cross-origin with credentials |
| Origins | One | One | Two |
| SSR | At build time | Optional, per request, with a Node SSR process | Per request, with a Nitro server |
| In production | Laravel serves static files | Laravel, plus Node for SSR | Laravel plus the Nuxt app, deployed separately |

Choose Inertia if you'd rather have handlers pass props straight to pages than write JSON routes, or if you need SSR per request.

## Guides

- [Authentication](docs/authentication.md): Laravel's session and a Nuxt route middleware
- [Routing pages yourself](docs/routing-pages-yourself.md): pages behind `auth`, your own paths
- [Using a fallback of your own](docs/fallback.md)
- [Serving Nuxt under a prefix](docs/prefix.md)
- [Deploying](docs/deploying.md)
- [How it works](docs/how-it-works.md), and [SPEC.md](SPEC.md), the contract both backends implement
- [FAQ](docs/faq.md)

## Packages

| Side | Package |
|---|---|
| Nuxt | [`@orls0xf/laravel-nuxt`](nuxt#readme) |
| Laravel Go | [`github.com/orls0xF/laravel-nuxt/go`](go#readme) |
| Laravel Rust | [`laravel-nuxt`](rust#readme) |

[`examples/`](examples) has one Nuxt app served by a [Laravel Go](examples/go) and a [Laravel Rust](examples/rust) app.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security issues privately, through [GitHub](https://github.com/orls0xF/laravel-nuxt/security/advisories/new).

## License

[MIT](LICENSE). Built on [Laravel Go](https://laravel.com/go), [Laravel Rust](https://laravel.com/rust), [Nuxt](https://nuxt.com) and [Nitro](https://nitro.build).
