# How it works

[SPEC.md](../SPEC.md) is the full contract that both backends implement. This page is the short version.

## In production

Laravel serves the files in `.output/public`, which is the output of `nuxt generate`, and no Node process runs. Your routes come before Nuxt's pages, but Nuxt's other files are served before your routes. Those other files are anything in the output that isn't HTML, such as `/_nuxt/` assets or a `robots.txt`.

```mermaid
flowchart LR
  B([Browser]) --> L[Laravel]
  L -- "/_nuxt/... and other files" --> O[(".output/public")]
  L -- "your routes, /api/..." --> C[Handlers, session, auth]
  L -- "pages: generated HTML, else 200.html for a browser" --> O
```

- A global middleware serves the output's files other than HTML, and it runs before the session. Files under `/_nuxt/` get Nitro's `Cache-Control` (immutable for a year, except the build manifest), and other files get `no-cache`. Every file gets a `Content-Type` based on its extension.
- A path that has a generated page is treated as a file, so any `GET` or `HEAD` gets it unless the request asks for JSON.
- Any other path gets the SPA shell, `200.html`, but only when a browser opens it as a page. Laravel recognizes that by `Sec-Fetch-Mode: navigate` or, when that header is missing, by an `Accept` that starts with `text/html`. Nuxt's router then takes over. A script that fetches a path that doesn't exist, such as `$fetch('/api/typo')`, gets a `404`.
- Pages served by the package's fallback run outside the `web` group, so they don't get the session or Laravel's `XSRF-TOKEN` cookie. Over plain HTTP on a host other than `localhost`, a page that sends a `POST` has to get the cookie from a `web` route first, as [Authentication](authentication.md#csrf) explains.

## In development

Laravel proxies `nuxt dev` and stays out of the way of everything else. The proxy handles any method and streams the response, server-sent events included.

- The Nuxt module writes `.nuxt/laravel-hot` while `nuxt dev` runs. When Laravel is in debug mode, it reads that file and proxies pages to `nuxt dev`.
- The asset URLs in the HTML point straight at `nuxt dev`, so modules and the HMR socket skip Laravel. HMR updates without a reload on both backends.
- When Laravel answers `404` to a request that isn't a browser opening a page, the request is retried at `nuxt dev`. This is why Nuxt server routes work in development even under paths like `/api`.

Modules and the HMR socket go straight to `nuxt dev` because a page loads many modules, and because the HMR socket needs WebSockets, which Laravel never proxies.
