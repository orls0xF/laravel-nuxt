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

You write a normal Nuxt app, with file-based routing, layouts, auto-imports, prerendering, and any module that doesn't need a Nuxt server, such as Nuxt UI. Laravel serves it on the same origin as your routes. In production it serves the output of `nuxt generate`, and in development it proxies `nuxt dev`, so HMR keeps working. Your pages call Laravel's routes with `useFetch`, from the browser.

## How pages are rendered

When you run `nuxt generate`, Nuxt renders your pages on the server and saves the HTML. That is SSR, but it happens once, when you build, instead of on every request. Laravel then serves those files.

| Page | How it's rendered | Example |
|---|---|---|
| Needs no data from Laravel | Full HTML, rendered at build time | landing, pricing |
| Shows data from Laravel | In the browser, with `ssr: false` | dashboard |
| No generated page for the path | In the browser, from the SPA shell | `/users/42` |

In production there is no Node or Nitro server. Laravel is the only server, and your Laravel routes do the job that Nuxt server routes would otherwise do. That's also why the module stops `nuxt build` on purpose: its output is a Node server, which you don't need here.

Pages that show data from Laravel should be rendered in the browser. At build time there is no Laravel to ask, so a page that fetches while it's being prerendered keeps that empty result. You can fix this with one rule in `nuxt.config.ts`, which covers a path and every page under it. A plain `useFetch` on those pages then runs in the browser:

```ts
routeRules: { '/dashboard/**': { ssr: false } }
```

Keep in mind that `nuxt dev` renders every page on request, so a page can work in development and still be empty in a build. Check a `nuxt generate` build before you deploy. If you stop `nuxt dev`, Laravel in debug mode serves the build from disk, so you can try it locally.

## Quick start

You need Nuxt 4 or later, plus either Go 1.27 with `go.laravel.com` v0.2 or Rust 1.99 with `laravel-rust` 0.2.

**1. Put your Nuxt app in `resources/nuxt` and add the module.** It can be a new Nuxt app or one you already have. If you want it in another folder, you can change the path with `NUXT_PATH`.

```sh
cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
```

Then add the module to `nuxt.config.ts`, next to your other settings:

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
})
```

Remember that pages showing data from Laravel fetch it in the browser, as explained in [How pages are rendered](#how-pages-are-rendered).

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

More details are in the [Laravel Go package's README](go#readme).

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

More details are in the [Laravel Rust package's README](rust#readme).

</details>

**Then make sure no route of your app answers Nuxt's pages first.** Your routes are checked before Nuxt's pages, and a fallback of your own replaces the package's. So if your app has a `/` route (a starter's welcome page, for example) or a fallback, you have three options:

- remove them, along with anything only they used;
- serve Nuxt under a prefix with `NUXT_PREFIX`, so your routes only answer outside it (see [Serving Nuxt under a prefix](docs/routing.md#serving-nuxt-under-a-prefix));
- keep your fallback and let it hand the pages to the package, as shown in [Keeping a fallback of your own](docs/routing.md#keeping-a-fallback-of-your-own).

If Laravel's `public/` and Nuxt's `public/` both have the same file, such as `favicon.ico`, keep only Nuxt's copy. The [FAQ](docs/faq.md) explains how the two `public/` folders interact.

**3. Fetch data from a page that is rendered in the browser.** The page calls a route of your Laravel app, here a `GET /api/hello` that returns `{ "message": "..." }`. First add the rule to `nuxt.config.ts`:

```ts
routeRules: { '/dashboard/**': { ssr: false } },
```

Then call the route from the page:

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
const { data } = await useFetch<{ message: string }>('/api/hello')
</script>

<template>
  <p>{{ data?.message }}</p>
</template>
```

**4. Run it.** Development needs `APP_DEBUG=true` in `.env`, which a new app already has. Start both sides:

```sh
cd resources/nuxt && pnpm exec nuxt dev   # terminal 1
go run .                                  # terminal 2: or cargo run
```

If you start the app with `laravel dev`, change the script it runs for the frontend to `cd resources/nuxt && pnpm exec nuxt dev`.

Now open `http://127.0.0.1:8000/dashboard`. That's Laravel's address (port 8000 by default), not the `:3000` one that `nuxt dev` prints. When you edit a Nuxt page, it updates in place.

For production you build with `nuxt generate`. The [deploying guide](docs/deploying.md) has the details.

## Configuration

| Env | Default | What it does |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | Where the Nuxt project is, as an absolute path or relative to the app's base path. |
| `NUXT_PREFIX` | `/` | The path Nuxt is served under, such as `/app`. It has to match `app.baseURL` in `nuxt.config.ts` (see [Serving Nuxt under a prefix](docs/routing.md#serving-nuxt-under-a-prefix)). |
| `NUXT_FALLBACK` | `true` | Whether the package registers the route that serves the pages. Turn it off if you want to [route pages yourself](docs/routing.md#routing-pages-yourself), for example behind `auth`. |

You can also set them in code, as the [configuration guide](docs/configuration.md) shows.

## Compared with Inertia

| | laravel-nuxt | Inertia | Nuxt app on a separate origin |
|---|---|---|---|
| Frontend | Nuxt, as a static build | Vue, React or Svelte pages | Nuxt |
| Who routes pages | Nuxt, after your Laravel routes | Laravel | Nuxt |
| How pages get data | `useFetch` to Laravel routes | Props from handlers | `useFetch` to Laravel, cross-origin with credentials |
| Origins | One | One | Two |
| SSR | At build time | Optional, per request, with a Node SSR process | Per request, with a Nitro server |
| In production | Laravel serves static files | Laravel, plus Node for SSR | Laravel plus the Nuxt app, deployed separately |

Inertia is the better choice if you'd rather have your handlers pass props straight to pages than write JSON routes, or if you need SSR on every request.

## Guides

- [Authentication](docs/authentication.md), with Laravel's session and a Nuxt route middleware
- [Routing](docs/routing.md), for serving Nuxt under a prefix, keeping a fallback of your own, or routing pages yourself
- [Configuration](docs/configuration.md)
- [Deploying](docs/deploying.md)
- [How it works](docs/how-it-works.md), plus [SPEC.md](SPEC.md), the contract that both backends implement
- [FAQ](docs/faq.md)

## Packages

| Side | Package |
|---|---|
| Nuxt | [`@orls0xf/laravel-nuxt`](nuxt#readme) |
| Laravel Go | [`github.com/orls0xF/laravel-nuxt/go`](go#readme) |
| Laravel Rust | [`laravel-nuxt`](rust#readme) |

In [`examples/`](examples) you'll find one Nuxt app, served by both a [Laravel Go](examples/go) app and a [Laravel Rust](examples/rust) app.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) explains how to work on the repository. Please report security issues privately, through [GitHub's vulnerability reporting](https://github.com/orls0xF/laravel-nuxt/security/advisories/new).

## License

laravel-nuxt is released under the [MIT license](LICENSE). It's built on [Laravel Go](https://laravel.com/go), [Laravel Rust](https://laravel.com/rust), [Nuxt](https://nuxt.com) and [Nitro](https://nitro.build).
