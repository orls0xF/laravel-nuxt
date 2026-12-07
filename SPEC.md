# How laravel-nuxt works

The Go package (for Laravel Go) and the Rust crate (for Laravel Rust) implement the same behavior, so an app works the same way whichever framework serves it. This page is the contract between them and the Nuxt module.

Laravel serves the Nuxt app from Laravel's own origin, the same origin as the app's routes, so Laravel's session cookie works as is and the app's requests to Laravel need no CORS. Nuxt is a static build (`nuxt generate`, with its SPA shell): no per-request SSR, and no Nitro server routes in production. Its data comes from Laravel's routes, fetched by the browser. In development the browser also loads Nuxt's modules and HMR socket straight from `nuxt dev` (see Development).

## Settings

- **Path** of the Nuxt project, absolute or relative to the app's base path. Default `resources/nuxt`; env `NUXT_PATH`.
- **Prefix**: Nuxt's `app.baseURL`, such as `/app`. Default `/`; env `NUXT_PREFIX`. Laravel serves the Nuxt app only under it. The output keeps its files at its root whatever the `baseURL`, so the prefix is removed from a request's path before looking up a file: `/app/_nuxt/a.js` is `_nuxt/a.js`. Outside the prefix, Laravel serves no Nuxt assets or pages. In development, a request there that Laravel answers with `404` still goes to `nuxt dev`, unless a browser opens it as a page (see Development).
- **Fallback**: whether the package registers the pages route, as a fallback under the prefix. Default on; env `NUXT_FALLBACK`. When it is off, the app routes its pages itself, to the package's pages handler (`nuxt.Pages` in Go, `laravel_nuxt::pages` in Rust), on the paths and behind the middleware it chooses, for example authentication on `/dashboard`.

With the fallback on, the app's routes always come first, and the app must not define a fallback of its own under the prefix. Whatever the fallback, keep a file such as `favicon.ico` or `robots.txt` either in Laravel's `public/` or in Nuxt's, not both: when `nuxt dev` isn't running, Nuxt's file is served first, and while it runs, Laravel's `public/` comes first. Each package's README says what that means in its framework.

## Production

When the app is not in debug mode, or no hot file exists, Laravel serves `<path>/.output/public`.

**Assets**, as a global middleware that runs before the session:

- A `GET` or `HEAD` request under the prefix for a file of the output that isn't HTML gets that file. Files under `/_nuxt/` get the `Cache-Control` that Nuxt's own server sends, and every other file gets `no-cache` (paths below are without the prefix):

  | Path | `Cache-Control` |
  |---|---|
  | `/_nuxt/builds/meta/…` | `public, max-age=31536000, immutable` |
  | `/_nuxt/builds/…` | `public, max-age=1, immutable` |
  | `/_nuxt/…` | `public, max-age=31536000, immutable` |
  | anything else | `no-cache` |

- The `Content-Type` comes from the extension, never from the content: `.js` `text/javascript`, `.css` `text/css`, `.json` and `.map` `application/json`, `.ico` `image/x-icon`, `.webmanifest` `application/manifest+json`, otherwise the platform's table, else `application/octet-stream`. A `charset` parameter may follow a text type (Go adds `; charset=utf-8`).
- Anything else goes on to the app.

**Pages**, from the pages handler. As the fallback route the package registers under the prefix, it runs outside the `web` group, so without the session, the CSRF check or any of the app's web middleware. The app's own routes to the handler get whatever middleware the app gives them:

- Only `GET` and `HEAD` under the prefix: another method, a request that expects JSON (its `Accept` prefers JSON, or it is an AJAX request that accepts any type), or a path outside the prefix gets `404`.
- The output's file at the request path, or that directory's `index.html`, to any such request. Else the SPA shell `200.html`, but only to a browser opening a page; anything else gets `404`, so a script fetching a path that doesn't exist (`$fetch('/api/typo')`, which sends `Accept: */*`) never gets the shell. All with `Cache-Control: no-cache`.
- A missing file under `/_nuxt/` gets `404`, never the shell.

A browser opening a page is a request with `Sec-Fetch-Mode: navigate` (a page or a frame), or, when the browser doesn't send that header (over plain HTTP to a host other than `localhost` or `127.0.0.1`, or an older browser), one whose `Accept` starts with `text/html`, as every browser's navigation does.

**Paths** are percent-decoded, split on `/` and `\`, and their `.`, `..` and empty segments are removed (not resolved), so a path never leaves the output.

Outside debug mode the output's files are listed once; restart the app after a build. In debug mode without a hot file, each request looks at the disk.

## Development

While `nuxt dev` runs, the Nuxt module writes `laravel-hot` to Nuxt's `buildDir` and deletes it when `nuxt dev` stops. Laravel reads it only in debug mode, from `<path>/.nuxt/laravel-hot`, so keep `buildDir` at its default `.nuxt`:

```json
{ "url": "http://localhost:3000", "assets": "/_nuxt/" }
```

`url` is the origin only; `assets` includes Nuxt's `baseURL` (`/app/_nuxt/` with a prefix).

**Pages:** the pages handler answers `404` to a request that expects JSON or is outside the prefix, as in production (the next section still offers that `404` to `nuxt dev`), and proxies any other request, any method, to `<url><request URI>`:

- end-to-end headers are forwarded; `Host` becomes `nuxt dev`'s own (Vite refuses unknown hosts), and `X-Forwarded-For`, `-Host` and `-Proto` carry the browser's;
- bodies are streamed, so server-sent events work; HTML responses are buffered for the next step;
- in an HTML response, `src="<assets>…"` and `href="<assets>…"` (double or single quotes) become `<url><assets>…`. The browser then loads every module and the HMR socket straight from `nuxt dev`. The module's CORS headers let Laravel's origin load those modules: by default `localhost` and `127.0.0.1` on any port, plus any origin listed in the module's `laravel.origins` option, such as a `.test` host. Laravel never proxies WebSockets;
- when `nuxt dev` doesn't answer (the hot file was left behind), the response is `502`, saying to start `nuxt dev` or delete the hot file;
- there is no time limit: `nuxt dev` may take long to compile a page the first time, and streams stay open as long as it keeps them. Where the framework limits a route's time, the package lifts it on its own fallback; routes the app mounts are the app's to configure.

**Laravel's 404s:** a global middleware runs the app; when it answers `404`, under the prefix or not, the same request (method, headers, buffered body) goes to `nuxt dev`. If `nuxt dev` answers anything but `404`, that is the response; otherwise, or when `nuxt dev` doesn't answer, Laravel's `404` stays. This lets Nuxt's server routes, such as a module's endpoint, work in development under paths that the app's routes also use, like `/api`. The static output has no server routes.

A browser opening a page (as defined under Production) keeps Laravel's `404`, as it would in production, where there is no `nuxt dev`. So with the fallback off, a page the app doesn't route is a `404` in development too.

The assets middleware does nothing in development.
