# FAQ

<details>
<summary><strong>Does it do SSR?</strong></summary>

It does at build time, but not at request time. `nuxt generate` renders your pages on the server and saves the HTML, and Laravel serves that HTML. No Nitro server runs in production. When a browser opens a path that has no generated page, it gets the SPA shell, which renders in the browser. Pages that show data from Laravel should be rendered in the browser too, with `ssr: false` in `routeRules`. If a page fetches while it is being prerendered, it keeps the empty result from build time.

Per-request SSR could be done the way Inertia does it, with a Node server running next to Laravel, but that brings back the extra process that laravel-nuxt removes. If you need per-request SSR, use Inertia's SSR or run Nuxt's own server on a separate origin.

</details>

<details>
<summary><strong><code>nuxt build</code> fails with "Build with <code>nuxt generate</code>".</strong></summary>

The module stops `nuxt build` on purpose. `nuxt build` makes a Node server, and its `.output/public` has the assets but no pages, so Laravel would answer `404` to every page. Use `nuxt generate` instead, which writes the pages and the SPA shell that Laravel serves. This doesn't affect `nuxt dev`.

</details>

<details>
<summary><strong>I set a prefix and <code>useFetch</code> calls the wrong URL.</strong></summary>

When you set `app.baseURL: '/app'`, Nuxt puts the prefix before relative URLs, so `/api/hello` becomes `/app/api/hello`. To reach Laravel's routes, pass `{ baseURL: '/' }` to the call. See [Serving Nuxt under a prefix](routing.md#serving-nuxt-under-a-prefix).

</details>

<details>
<summary><strong>What about the two <code>public/</code> folders?</strong></summary>

Nuxt's `public/` ends up in `.output/public`, and Laravel serves it from there. Laravel also serves its own `public/`, before its fallback routes. In production, Nuxt's files (other than pages) come first, but while `nuxt dev` runs, Laravel's `public/` comes first. If you don't use a prefix, keep each file in only one place, which means removing `favicon.ico` and `robots.txt` from Laravel's `public/` and keeping Nuxt's. If you do use a prefix, the browser's `/favicon.ico` is Laravel's file, and Nuxt's is at `/app/favicon.ico`.

</details>

<details>
<summary><strong>Can I use <code>/api</code> for Laravel and still have Nuxt server routes?</strong></summary>

You can in development. When Laravel answers `404` to a request that isn't a browser opening a page, laravel-nuxt retries the request at `nuxt dev`, so a module's endpoint under `/api` works. Production has no Nitro server, so a static build has no server routes, and you have to configure such modules to work without one. Laravel's routes always win.

</details>

<details>
<summary><strong>Why open Laravel's address in development and not <code>nuxt dev</code>'s?</strong></summary>

Opening Laravel's address makes development match production, with the same origin, the same cookies and the same routes. Laravel serves the pages, while the heavy traffic (modules and HMR) goes straight to `nuxt dev`.

</details>

<details>
<summary><strong>An unknown path shows my app instead of a 404.</strong></summary>

When a browser opens an unknown path as a page, it gets the SPA shell, so that Nuxt's router can show its own error page. A request from a script for a path that doesn't exist, such as `$fetch('/api/typo')`, gets a real `404` in production. In development, that request goes to `nuxt dev`, which answers it.

</details>

<details>
<summary><strong>Every page answers 404.</strong></summary>

Either a fallback of your own is still registered, so it answers in place of the package's, or Laravel has nothing to serve yet. Laravel serves Nuxt's pages from `nuxt dev` only while `nuxt dev` is running and `APP_DEBUG` is `true`. Otherwise it serves the output of `nuxt generate`, so run `nuxt generate` first.

</details>
