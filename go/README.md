<p>
  <a href="https://github.com/orls0xF/laravel-nuxt">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo-dark.svg">
      <img src="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo.svg" alt="laravel-nuxt" width="265" height="48">
    </picture>
  </a>
</p>

# laravel-nuxt for Laravel Go

[![Go Reference][reference-src]][reference-href]
[![License][license-src]][license-href]

Laravel and Nuxt as one app: your [Laravel Go](https://laravel.com/go/docs) application serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app. Laravel's session cookie works as is: no CORS, no second origin.

The package serves the static output of `nuxt generate` in production (prerendered pages and the SPA shell, so no per-request SSR and no Nitro server routes) and proxies `nuxt dev` in development. The Nuxt module stops `nuxt build`, whose output is a Node server that Laravel doesn't run. Data from Laravel is fetched in the browser (`useFetch` with `server: false`, or `ssr: false` in `routeRules` for whole pages), as the main README explains. The [main README](https://github.com/orls0xF/laravel-nuxt#readme) explains the idea, and [SPEC.md](https://github.com/orls0xF/laravel-nuxt/blob/main/SPEC.md) is the contract that the Go and Rust packages and the Nuxt module share.

## Install

Requires Go 1.27 and `go.laravel.com` v0.2.0, plus the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) Nuxt module.

```shell
go get github.com/orls0xF/laravel-nuxt/go
```

```go
// bootstrap/app.go
import (
	laravel "go.laravel.com"

	nuxt "github.com/orls0xF/laravel-nuxt/go" // package nuxt; the path ends in /go
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{nuxt.New()},
		// ...
	}
}
```

Then make sure no route of your app answers Nuxt's pages first. The application's routes are registered before the package's, so a `/` route (such as a starter's welcome page) would answer Nuxt's home page, and a `route.Fallback(...)` every other page. Remove them, serve Nuxt under a prefix (below) so they answer only outside it, or turn the package's fallback off and call `nuxt.Pages` from yours, as the [fallback guide](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/fallback.md) shows.

## Quick start

1. Put your Nuxt app, new or existing, in `resources/nuxt` (`NUXT_PATH` changes the folder).
2. Add the Nuxt module:

   ```shell
   cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
   ```

3. Register it:

   ```ts
   // resources/nuxt/nuxt.config.ts
   export default defineNuxtConfig({
     modules: ['@orls0xf/laravel-nuxt'],
   })
   ```

4. Set `APP_DEBUG=true` in `.env`.
5. Run `nuxt dev` in `resources/nuxt` (`pnpm exec nuxt dev`), and `go run .` in the application.
6. Open Laravel's address, not `nuxt dev`'s `:3000`.

To check production locally, run `nuxt generate` in `resources/nuxt` (`pnpm exec nuxt generate`), set `APP_DEBUG=false` and restart the application.

**Development or production?** The package proxies `nuxt dev` when `APP_DEBUG=true` and the hot file `resources/nuxt/.nuxt/laravel-hot` exists. The Nuxt module writes that file while `nuxt dev` runs and deletes it when `nuxt dev` stops. Otherwise the package serves `.output/public`, so run `nuxt generate` first.

`nuxt dev` lets pages from `localhost` and `127.0.0.1` (any port) load its modules. If you open the application at another address on this machine, such as a `.test` domain, add it to `laravel.origins` in `nuxt.config.ts` (see the [Nuxt module README](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme)). Other devices on your network can't use the dev server: pages load modules from `nuxt dev`'s `localhost` address.

## What it does

```text
production    browser ──> Laravel ──> your routes (/api, /login, ...)
                             └──────> resources/nuxt/.output/public
                                      prerendered <path> or <path>/index.html,
                                      else 200.html (the SPA shell) for a browser opening a page

development   browser ──> Laravel ──> your routes
                             └──────> nuxt dev   (pages, proxied)
              browser ──────────────> nuxt dev   (modules and HMR socket, direct)
```

- **Production** (`APP_DEBUG=false`, or no `.nuxt/laravel-hot` file): prerendered pages, the SPA shell `200.html` for other pages, and hashed assets with Nitro's `Cache-Control` (`/_nuxt/` is immutable for a year). The `Content-Type` comes from the file extension.
- **Pages and fetches** in production: prerendered pages are files, served to any `GET` or `HEAD` that doesn't expect JSON. The SPA shell goes only to a browser opening a page (`Sec-Fetch-Mode: navigate`, or, without that header, an `Accept` that starts with `text/html`), so a script fetching a path that doesn't exist, such as `$fetch('/api/typo')`, gets a `404`. A request that expects JSON, another method, or a missing `/_nuxt/` file also gets a `404`, never the shell.
- **Development:** Laravel proxies `nuxt dev`, for any method, with streamed bodies (server-sent events work). In HTML responses, asset URLs are rewritten so modules and the HMR socket load straight from `nuxt dev`. On the example dashboard, the page loaded in 370 ms, and HMR updates without a reload; the [Nuxt module README](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) has the measurement. If `nuxt dev` stopped without deleting `.nuxt/laravel-hot` (with `APP_DEBUG=true`), pages answer `502` until you start it again or delete the file.
- **Nuxt server routes in development:** when Laravel answers `404` to a request that isn't a page navigation, the package retries it at `nuxt dev`, so a module's endpoint under `/api` still works.
- **No session on the default fallback:** it runs without the `web` group's middleware (no session, no auth). To protect pages, see [Routing pages yourself](#routing-pages-yourself).

## Configuration

| Setting | Env | Default | Description |
|---|---|---|---|
| `Path` | `NUXT_PATH` | `resources/nuxt` | The Nuxt project's directory, absolute or relative to the application's base path. |
| `Prefix` | `NUXT_PREFIX` | `/` | The path the Nuxt app is served under, such as `/app`. It must match `app.baseURL` in `nuxt.config.ts`. |
| `Fallback` | `NUXT_FALLBACK` | `true` | Whether the package adds the pages route, as a fallback under the prefix. |

The environment sets them, and `New` can change them in code:

```go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Path = "frontend"
	cfg.Prefix = "/app"
})
```

With a prefix, Nuxt's `useFetch` and `$fetch` put `app.baseURL` in front of paths that start with `/`, so `useFetch('/api/posts')` calls `/app/api/posts`. Call your Laravel routes with `{ baseURL: '/' }`.

## Routing pages yourself

With `Fallback` off (`NUXT_FALLBACK=false`), route pages to `nuxt.Pages` on the paths and behind the middleware you choose. For example, only logged-in users get the dashboard, and guests are sent to the route named `login`, which is a Nuxt page too:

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

- `Pages` works in any group, `web` included. It serves the output in production and proxies `nuxt dev` in development.
- Routes run with a 30-second timeout by default. The package lifts it on its own fallback in development; on routes you mount, `.Timeout(0)` is yours to add, as above.
- A page you don't route is a `404`, in development too. Assets are still served by the package's middleware.
- With a prefix, route the full paths, such as `/app/dashboard`.

## Deploying

1. Build the Nuxt app: `nuxt generate` in `resources/nuxt`, not `nuxt build`, which the module stops. Nothing from Node runs in production.
2. Build the binary as usual (`go build -o app .`).
3. Ship `resources/nuxt/.output/public` (`<NUXT_PATH>/.output/public` if you changed it) at that same path in the application's directory, the one that holds `public/` and `storage/`. The package reads the output from disk; it isn't embedded in the binary.
4. Set `APP_DEBUG=false`. The output's files are listed once at startup, so restart the application after each `nuxt generate`.

**Files in both places.** Unless `nuxt dev` is running, the package serves Nuxt's output files (`favicon.ico`, `robots.txt`, ...) before Laravel's `public/`. While `nuxt dev` runs, `public/` comes first. Keep such files in one place only.

**CSRF:** Laravel Go's CSRF middleware accepts same-origin browser requests by their `Sec-Fetch-Site` header. Browsers send that header over HTTPS and on `localhost` and `127.0.0.1`, so there a `$fetch` POST from a Nuxt page needs no token. Over plain HTTP on another host, or from an older browser, any request to a `web` route other than `GET`, `HEAD` or `OPTIONS` gets `419` without the CSRF token. Nuxt's pages don't set the `XSRF-TOKEN` cookie (they are served outside the `web` group), so the page first calls a `web` route, such as a `GET` to `/api/user`, then sends the cookie's URL-decoded value in the `X-XSRF-TOKEN` header. `$fetch` doesn't do that on its own. See the [CSRF guide](https://laravel.com/go/docs/csrf).

## Requirements

- Go 1.27 and `go.laravel.com` v0.2.0, which the tests run against.
- The [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) Nuxt module, which writes the file that tells Laravel where `nuxt dev` runs.
- Not verified yet: Windows.

## Example

[`examples/go`](https://github.com/orls0xF/laravel-nuxt/tree/main/examples/go) is a Laravel Go app in one `main.go` that serves [`examples/nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/examples/nuxt): a prerendered home page and a dashboard, rendered in the browser, that fetches `/api/hello` from the web routes.

## Testing

```shell
go test -race ./...
```

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/go/LICENSE)

[license-src]: https://img.shields.io/badge/license-MIT-28CF8D?style=flat&colorA=18181B
[license-href]: https://github.com/orls0xF/laravel-nuxt/blob/main/go/LICENSE
[reference-src]: https://pkg.go.dev/badge/github.com/orls0xF/laravel-nuxt/go.svg
[reference-href]: https://pkg.go.dev/github.com/orls0xF/laravel-nuxt/go
