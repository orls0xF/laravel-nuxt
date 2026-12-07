# How it works

**Production.** Laravel serves the files of `.output/public`, the output of `nuxt generate`, and no Node process runs. Your routes come before Nuxt's pages, but Nuxt's other files (anything in the output that isn't HTML, such as `/_nuxt/` assets or a `robots.txt`) are served before your routes.

```mermaid
flowchart LR
  B([Browser]) --> L[Laravel]
  L -- "/_nuxt/... and other files" --> O[(".output/public")]
  L -- "your routes, /api/..." --> C[Handlers, session, auth]
  L -- "pages: generated HTML, else 200.html for a browser" --> O
```

- A global middleware serves the output's files other than HTML, before the session. Files under `/_nuxt/` get Nitro's `Cache-Control` (immutable for a year, except the build manifest), other files get `no-cache`, and every file gets a `Content-Type` from its extension.
- A path with a generated page is a file: any `GET` or `HEAD` gets it, unless it asks for JSON.
- Any other path gets the SPA shell, `200.html`, only when a browser opens it as a page (`Sec-Fetch-Mode: navigate`, or, without that header, an `Accept` that starts with `text/html`). Nuxt's router then takes over. A script fetching a path that doesn't exist, such as `$fetch('/api/typo')`, gets a `404`.
- Laravel Go and Laravel Rust accept same-origin browser requests without a CSRF token, through the `Sec-Fetch-Site` header. Browsers send it over HTTPS, and on `localhost` and `127.0.0.1`. Over plain HTTP on another host (such as `http://my-app.test`), and in older browsers, any request to a `web` route other than `GET`, `HEAD` or `OPTIONS` gets `419` unless it carries the CSRF token. Responses from `web` routes put the token in an `XSRF-TOKEN` cookie, but with the package's fallback Nuxt's pages don't, since that fallback is outside the `web` group. So a page first calls a `web` route (any `GET`, such as `/api/user`), then sends the cookie's URL-decoded value in an `X-XSRF-TOKEN` header. `$fetch` doesn't do this on its own. See the CSRF guides of [Laravel Go](https://laravel.com/go/docs/csrf) and [Laravel Rust](https://laravel.com/rust/docs/csrf).

**Development.** Laravel proxies `nuxt dev` (any method, streamed, server-sent events included) and gets out of the way of everything else.

- The Nuxt module writes `.nuxt/laravel-hot` while `nuxt dev` runs. Laravel in debug mode reads it and proxies pages to `nuxt dev`.
- In the HTML, asset URLs point straight at `nuxt dev`, so modules and the HMR socket skip Laravel. HMR updates without a reload on both backends.
- When Laravel answers `404` to a request that isn't a browser opening a page, the request is retried at `nuxt dev`, so Nuxt server routes work in development even under paths like `/api`.

Why modules go straight to `nuxt dev`: a page loads many of them, and Laravel never proxies WebSockets, which the HMR socket needs.

[SPEC.md](../SPEC.md) is the full contract both backends implement.
