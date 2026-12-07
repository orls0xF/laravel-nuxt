# FAQ

<details>
<summary><strong>Does it do SSR?</strong></summary>

At build time, yes: `nuxt generate` renders your pages on the server and saves the HTML, which Laravel serves. At request time, no: no Nitro server runs in production. A browser opening a path without a generated page gets the SPA shell, which renders in the browser, and data from Laravel is fetched in the browser, with `useFetch(url, { server: false })` or with `ssr: false` in `routeRules`. A page that fetches while it is prerendered keeps the empty build-time result.

Per-request SSR could be done the way Inertia does it, with a Node server running next to Laravel, but that brings back the extra process laravel-nuxt removes. If you need it, use Inertia's SSR, or run Nuxt's own server on a separate origin.

</details>

<details>
<summary><strong><code>nuxt build</code> fails with "Build with <code>nuxt generate</code>".</strong></summary>

That is on purpose. `nuxt build` makes a Node server, and its `.output/public` has the assets but no pages, so Laravel would answer `404` to every page. Build with `nuxt generate`, which writes the pages and the SPA shell that Laravel serves. `nuxt dev` is not affected.

</details>

<details>
<summary><strong>I set a prefix and <code>useFetch</code> calls the wrong URL.</strong></summary>

With `app.baseURL: '/app'`, Nuxt prefixes relative URLs, so `/api/hello` becomes `/app/api/hello`. Pass `{ baseURL: '/' }` to reach Laravel's routes. See [Serving Nuxt under a prefix](prefix.md).

</details>

<details>
<summary><strong>What about the two <code>public/</code> folders?</strong></summary>

Nuxt's `public/` ends up in `.output/public`, and Laravel serves it. Laravel serves its own `public/` too, before its fallback routes. In production, Nuxt's files (other than pages) come first; while `nuxt dev` runs, Laravel's `public/` does. Without a prefix, keep each file in one place: remove `favicon.ico` and `robots.txt` from Laravel's `public/` and keep Nuxt's. With a prefix, the browser's `/favicon.ico` is Laravel's, and Nuxt's is at `/app/favicon.ico`.

</details>

<details>
<summary><strong>Can I use <code>/api</code> for Laravel and still have Nuxt server routes?</strong></summary>

In development, yes: when Laravel answers `404` to a request that isn't a browser opening a page, laravel-nuxt retries it at `nuxt dev`, so a module's endpoint under `/api` works. In production there is no Nitro server, so a static build has no server routes; configure such modules to work without one. Laravel's routes always win.

</details>

<details>
<summary><strong>Why open Laravel's address in development and not <code>nuxt dev</code>'s?</strong></summary>

So that development matches production: same origin, same cookies, same routes. Laravel serves the pages; the heavy traffic (modules and HMR) goes straight to `nuxt dev`.

</details>

<details>
<summary><strong>An unknown path shows my app instead of a 404.</strong></summary>

A browser opening a page gets the SPA shell for an unknown path, so Nuxt's router can show its own error page. A script's request for a path that doesn't exist, such as `$fetch('/api/typo')`, gets a real `404` in production. In development, such a request goes to `nuxt dev`, which answers it.

</details>
