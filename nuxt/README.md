<p>
  <a href="https://github.com/orls0xF/laravel-nuxt#readme">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo-dark.png">
      <img alt="laravel-nuxt" src="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo.png" width="353" height="64">
    </picture>
  </a>
</p>

# @orls0xf/laravel-nuxt

[![npm version][npm-version-src]][npm-version-href]
[![npm downloads][npm-downloads-src]][npm-downloads-href]
[![License][license-src]][license-href]
[![Nuxt][nuxt-src]][nuxt-href]

Laravel and Nuxt as one app: Laravel Go or Laravel Rust serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app.

Your pages and Laravel's routes share that origin, so Laravel's session cookie works as is: no CORS, no second origin. You keep Nuxt's file routing, layouts, prerendering and the Nuxt modules that don't need a Nuxt server; Laravel keeps the backend.

**Your Nuxt app is a static build.** In production, Laravel serves the output of `nuxt generate`: prerendered pages plus an SPA shell. No Nuxt or Nitro server runs, so there is no per-request SSR and there are no server routes. The module stops `nuxt build` on purpose, since its output is a Node server that Laravel doesn't run. So data from Laravel is fetched in the browser: a page that fetches while `nuxt generate` prerenders it keeps that empty result. Use `useFetch(url, { server: false })` and show a loading state while it loads, or render the whole page in the browser with `routeRules: { '/dashboard/**': { ssr: false } }` (one rule covers the path and the pages under it), which pages behind an auth middleware need.

This package is the Nuxt module. The backend packages do the serving: [Laravel Go](https://github.com/orls0xF/laravel-nuxt/tree/main/go#readme) and [Laravel Rust](https://github.com/orls0xF/laravel-nuxt/tree/main/rust#readme). [SPEC.md](https://github.com/orls0xF/laravel-nuxt/blob/main/SPEC.md) is the contract between them, and the [main README](https://github.com/orls0xF/laravel-nuxt#readme) has the full guide.

## Quick start

1. **Put your Nuxt app in `resources/nuxt`**, a new one or an existing one. `NUXT_PATH` changes the folder.

2. **Add the module**, inside `resources/nuxt` (not at the Laravel root, which has its own `package.json`):

   ```sh
   cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
   ```

   ```ts
   // resources/nuxt/nuxt.config.ts
   export default defineNuxtConfig({
     modules: ['@orls0xf/laravel-nuxt'],
   })
   ```

3. **Install the backend package** for [Laravel Go](https://github.com/orls0xF/laravel-nuxt/tree/main/go#readme) or [Laravel Rust](https://github.com/orls0xF/laravel-nuxt/tree/main/rust#readme), and make sure no route of your app answers Nuxt's pages first: remove a starter's `/` route and its fallback, serve Nuxt under a prefix, or see [Using a fallback of your own](https://github.com/orls0xF/laravel-nuxt#using-a-fallback-of-your-own).

4. **Run both** with `APP_DEBUG=true`, each in its own terminal:

   ```sh
   cd resources/nuxt && pnpm exec nuxt dev
   go run .                                  # or: cargo run
   ```

   Open Laravel's origin (`http://127.0.0.1:8000` by default), not `nuxt dev`'s (`:3000`).

5. **Production:** build with `nuxt generate` (the module stops `nuxt build`), ship `resources/nuxt/.output/public` with the app, and run it with `APP_DEBUG=false`. No Node process is needed to serve.

In development Laravel proxies pages to `nuxt dev`, and the browser loads modules and HMR straight from it. In a production build the module only checks that the build is `nuxt generate`. [How it works](#how-it-works) has the details.

## Writing the app

- **Data** is plain Nuxt: `useFetch('/api/posts', { server: false })` or `$fetch` to Laravel's routes, from the browser (see the static-build note above). Define the routes Nuxt calls in your web routes (`routes/web.go` or `src/routes/web.rs`), which have the session. API routes are stateless.
- **CSRF:** Laravel Go and Laravel Rust let a same-origin `POST` through without a token when the browser sends `Sec-Fetch-Site`, which it does over HTTPS and on `localhost` and `127.0.0.1`. Over plain HTTP on another host, or from an older browser, any request to a `web` route other than `GET`, `HEAD` or `OPTIONS` gets `419` without the CSRF token. Nuxt's pages don't set the `XSRF-TOKEN` cookie (they are served outside the `web` group), so the page first calls a `web` route, such as a `GET` to `/api/user`, then sends the cookie's URL-decoded value in the `X-XSRF-TOKEN` header. `$fetch` doesn't do that on its own. See the [Laravel Go](https://laravel.com/go/docs/csrf) or [Laravel Rust](https://laravel.com/rust/docs/csrf) CSRF docs.
- **Pages** that `nuxt generate` finds by crawling, or that you list in `nitro.prerender.routes`, are prerendered: they are files, served to any `GET` or `HEAD` that doesn't ask for JSON. Every other path gets the SPA shell (`200.html`) and renders in the browser, but only when a browser opens it as a page. In production, a script fetching a path that doesn't exist, such as `$fetch('/api/typo')`, gets `404`, never the shell; in development, `nuxt dev` answers it. Mark pages that depend on the user as browser-rendered, for example with `routeRules: { '/dashboard/**': { ssr: false } }`, so they are never prerendered without a user.
- **Authentication** is Laravel's session plus a route middleware your app writes, for example:

  ```ts
  // app/middleware/auth.ts, used with definePageMeta({ middleware: 'auth' }) on browser-rendered pages
  export default defineNuxtRouteMiddleware(async () => {
    const user = await $fetch('/api/user', { headers: { accept: 'application/json' } }).catch(() => null)
    if (!user) return navigateTo('/login')
  })
  ```

- **With a prefix**, set `app.baseURL` (such as `/app/`) and the same value in Laravel's `NUXT_PREFIX`. `useFetch` and `$fetch` put `app.baseURL` in front of paths that start with `/`, so `useFetch('/api/posts')` calls `/app/api/posts`. Call Laravel's routes with `{ baseURL: '/' }`.

## Options

```ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  laravel: {
    // Where Laravel serves the app in development: strings match exactly, RegExps are tested
    origins: ['http://my-app.test', /^http:\/\/[a-z-]+\.my-app\.test$/],
  },
})
```

`origins` lists the origins allowed to load `nuxt dev`'s modules. The default is any port of `localhost` and `127.0.0.1`, written `/^https?:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/`. Set it when Laravel runs on another host. Nuxt merges your list with the default, so `localhost` stays allowed.

Only `localhost` origins are tested. Custom domains (such as a `.test` domain on the same machine) and HTTPS are not verified: an HTTPS page loading modules from `http://localhost:3000` may run into mixed-content rules.

## Requirements and limits

- Nuxt 4 or later, as the module declares. The tests run on Nuxt 4.7.1, and the example app on a Nuxt 5 nightly.
- The laravel-nuxt backend package for your app: Go 1.27 with `go.laravel.com` v0.2.0, or Rust 1.99 with `laravel-rust` 0.2. Not verified yet: Windows.
- Requires Nuxt's default Vite builder (the CORS headers are a Vite plugin); the webpack and rspack builders are not supported.
- A static build, made with `nuxt generate`: no per-request SSR, so pages are prerendered or rendered in the browser. `nuxt build` fails on purpose.
- No Nuxt server routes in production, since a static build has none, so modules that need a Nuxt server work only in development. There, Laravel retries its own 404s (other than page navigations) at `nuxt dev`, so a module's endpoint under `/api` still works.
- Laravel looks for the hot file at `<NUXT_PATH>/.nuxt/laravel-hot`, so keep Nuxt's default `buildDir`.

## How it works

```text
browser ── /api/*, your routes ───────────▶ Laravel :8000   (answers them)
browser ── pages ─────────────────────────▶ Laravel :8000 ── proxy ──▶ nuxt dev :3000
browser ── /_nuxt/ modules + HMR WebSocket ──────────────────────────▶ nuxt dev :3000
```

Laravel answers its own routes. Pages are proxied to `nuxt dev`, and Laravel's 404s, other than page navigations, are retried there. While `nuxt dev` runs, the module does two things:

- **Tells Laravel where `nuxt dev` is.** It writes `.nuxt/laravel-hot` with the dev server's origin and assets path, such as `{ "url": "http://localhost:3000", "assets": "/_nuxt/" }`, and deletes it when `nuxt dev` stops. While the file exists and the app is in debug mode, Laravel proxies its pages to `nuxt dev`.
- **Lets pages from Laravel's origin load modules straight from `nuxt dev`.** Laravel rewrites the asset URLs in the HTML it proxies, and this module adds CORS headers to `nuxt dev` for Laravel's origin. The modules and the HMR WebSocket skip Laravel.

Modules skip Laravel so that a page's many module requests don't each go through the proxy. On the example dashboard with Laravel Go, about 195 module requests went straight to `nuxt dev`, 4 went through Laravel, and the page loaded in 370 ms. HMR updates without a reload on both backends.

In a production build the module only stops `nuxt build` and adds nothing to the output. `nuxt generate` builds a normal static app, and Laravel serves `.output/public`: prerendered pages, the `200.html` SPA shell for other pages a browser opens, and assets with Nitro's `Cache-Control` (hashed `/_nuxt/` assets are immutable for one year; the full table is in [SPEC.md](https://github.com/orls0xF/laravel-nuxt/blob/main/SPEC.md)).

Backend authors: `HotFile` and `ModuleOptions` are exported types. The built module (`dist/module.mjs`) is about 1.9 kB.

## Contributing

From a clone of the repo:

```sh
pnpm install                                # at the repo root
pnpm --filter @orls0xf/laravel-nuxt test       # e2e tests against a real nuxt dev, and the build check
pnpm --filter @orls0xf/laravel-nuxt lint
```

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)

<!-- Badges -->
[npm-version-src]: https://img.shields.io/npm/v/@orls0xf/laravel-nuxt/latest.svg?style=flat&colorA=18181B&colorB=28CF8D
[npm-version-href]: https://npmjs.com/package/@orls0xf/laravel-nuxt
[npm-downloads-src]: https://img.shields.io/npm/dm/@orls0xf/laravel-nuxt.svg?style=flat&colorA=18181B&colorB=28CF8D
[npm-downloads-href]: https://npm.chart.dev/@orls0xf/laravel-nuxt
[license-src]: https://img.shields.io/npm/l/@orls0xf/laravel-nuxt.svg?style=flat&colorA=18181B&colorB=28CF8D
[license-href]: https://npmjs.com/package/@orls0xf/laravel-nuxt
[nuxt-src]: https://img.shields.io/badge/Nuxt-18181B?logo=nuxt.js
[nuxt-href]: https://nuxt.com
