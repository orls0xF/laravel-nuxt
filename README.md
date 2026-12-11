<p align="center">
  <a href="https://github.com/orls0xF/laravel-nuxt">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.png">
      <img alt="laravel-nuxt: Nuxt frontend for Laravel." src=".github/assets/banner-light.png" width="100%">
    </picture>
  </a>
</p>

<p align="center">
  <strong>Your Nuxt app, served by Laravel Go or Laravel Rust.</strong><br>
  One origin, Laravel's session cookie, no Node in production.
</p>

<p align="center">
  <a href="https://github.com/orls0xF/laravel-nuxt/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/orls0xF/laravel-nuxt/ci.yml?branch=main&style=flat&colorA=18181B&label=ci"></a>
  <a href="https://www.npmjs.com/package/@orls0xf/laravel-nuxt"><img alt="npm" src="https://img.shields.io/npm/v/@orls0xf/laravel-nuxt?style=flat&colorA=18181B&colorB=00DC82&label=npm"></a>
  <a href="https://crates.io/crates/laravel-nuxt"><img alt="crates.io" src="https://img.shields.io/crates/v/laravel-nuxt?style=flat&colorA=18181B&colorB=FF2D20&label=crates.io"></a>
  <a href="https://pkg.go.dev/github.com/orls0xF/laravel-nuxt/go"><img alt="Go reference" src="https://img.shields.io/badge/go-reference-FF2D20?style=flat&colorA=18181B"></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00DC82?style=flat&colorA=18181B"></a>
</p>

<p align="center">
  <a href="#install">Install</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#rendering">Rendering</a> ·
  <a href="#development">Development</a> ·
  <a href="#deploying">Deploying</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#recipes">Recipes</a> ·
  <a href="#compared-with-inertia">Compared with Inertia</a> ·
  <a href="#benchmark">Benchmark</a> ·
  <a href="#roadmap">Roadmap</a>
</p>

## Install

```sh
cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
```

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  routeRules: { '/dashboard/**': { ssr: false } },
})
```

<details open>
<summary><strong>Laravel Go</strong></summary>

```sh
go get github.com/orls0xF/laravel-nuxt/go
```

```go
// bootstrap/app.go
Packages: []laravel.Package{nuxt.New()},
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```sh
cargo add laravel-nuxt
```

```rust
// src/app.rs
.with_providers(|providers| {
    providers.add(laravel_nuxt::NuxtServiceProvider);
})
```

</details>

Laravel's routes win over Nuxt's pages. Nuxt keeps its Vite builder and default `buildDir`.

## How it works

Laravel serves the Nuxt app from its own origin, so Nuxt's requests to Laravel's routes carry the session cookie and need no CORS.

**In production**, Nuxt is a static build in `resources/nuxt/.output/public`. Each request goes through:

1. The build's files, such as `/_nuxt/entry.js`, served before the session, with the `Cache-Control` of Nuxt's own server.
2. Laravel's routes.
3. The fallback: the page's HTML, or the SPA shell `200.html` to a browser opening a page. A `$fetch` to a missing path gets `404`, never the shell.

**In development**, `nuxt dev` writes its address to `.nuxt/laravel-hot`. With `APP_DEBUG=true` Laravel reads it and:

- proxies pages to `nuxt dev`, and points the `/_nuxt/` URLs in their HTML at `nuxt dev`, so the browser loads modules and the HMR socket from it directly;
- passes its own `404`s to `nuxt dev`, so Nuxt's server routes, such as a module's endpoint, work during development. A browser opening a page keeps Laravel's `404`, as in production.

The full contract is in [SPEC.md](SPEC.md).

## Rendering

`nuxt generate` is Nuxt's SSR, run once at build time instead of on every request. Laravel serves the HTML, without Node.

| Page | Rendered | Example |
|---|---|---|
| Without data from Laravel | Full HTML, at build time | landing, pricing |
| With data from Laravel | In the browser, with `ssr: false` and `useFetch` | dashboard |

Inertia has no build-time rendering: its SSR runs on every request, in a Node process next to Laravel.

## Development

`laravel dev` runs Nuxt in place of Vite, from the root `package.json`:

```json
{
  "scripts": {
    "dev": "concurrently --kill-others --names server,queue,nuxt --prefix-colors blue,green,magenta \"npm run dev:server\" \"npm run dev:queue\" \"npm run dev:nuxt\"",
    "dev:nuxt": "npm --prefix resources/nuxt run dev",
    "build": "npm --prefix resources/nuxt run generate"
  }
}
```

With `APP_DEBUG=true` Laravel proxies `nuxt dev`, with HMR, at Laravel's address, not `:3000`. A host other than `localhost` goes in `laravel: { origins: ['http://my-app.test'] }` in `nuxt.config.ts`.

## Deploying

```sh
(cd resources/nuxt && pnpm install)
npm run build
```

The app ships with `resources/nuxt/.output/public` and `APP_DEBUG=false`, and restarts after a build.

## Configuration

| Go | Rust | Default | |
|---|---|---|---|
| `Path` | `path` | `resources/nuxt` | The Nuxt project. |
| `Prefix` | `prefix` | `/` | Nuxt's `app.baseURL`. |
| `Fallback` | `fallback` | `true` | The route that serves the pages. |

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// bootstrap/app.go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Prefix = "/app"
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/app.rs
.with_config(|config, _| {
    config.section_mut::<laravel_nuxt::NuxtConfig>().prefix = "/app".into();
})
```

</details>

Under a prefix, calls to Laravel's routes pass `{ baseURL: '/' }` to `useFetch`.

## Recipes

Example patterns, to adapt or skip.

### Authentication

```ts
// app/composables/useAuth.ts
type User = { name: string, email: string }

export function useAuth() {
  const user = useState<User | null>('user', () => null)

  async function refresh() {
    user.value = await $fetch<User | null>('/api/user').catch(() => null)
  }

  async function signIn(body: { email: string, password: string }) {
    await $fetch('/api/login', { method: 'POST', body })
    await refresh()
  }

  async function signOut() {
    await $fetch('/api/logout', { method: 'POST' })
    user.value = null
  }

  return { user, refresh, signIn, signOut }
}
```

```ts
// app/middleware/auth.ts
export default defineNuxtRouteMiddleware(async () => {
  if (import.meta.server) return
  const { user, refresh } = useAuth()
  if (!user.value) await refresh()
  if (!user.value) return navigateTo('/login')
})
```

```ts
// app/middleware/guest.ts
export default defineNuxtRouteMiddleware(async () => {
  if (import.meta.server) return
  const { user, refresh } = useAuth()
  if (!user.value) await refresh()
  if (user.value) return navigateTo('/dashboard')
})
```

```ts
// nuxt.config.ts
routeRules: {
  '/dashboard/**': { ssr: false, appMiddleware: 'auth' },
  '/login': { ssr: false, appMiddleware: 'guest' },
},
```

### Routing pages yourself

With `Fallback` off, the app's routes and its own fallback hand pages to the package:

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go
dashboard := route.Middleware(auth.Authenticate{})
dashboard.Get("/dashboard", nuxt.Pages)
dashboard.Get("/dashboard/{path...}", nuxt.Pages)

route.Fallback(func(r *web.Request) *web.Response {
	if r.URL.Path == "/old-page" {
		return web.Redirect("/dashboard")
	}

	return nuxt.Pages(r)
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/routes/web.rs
route.middleware(Authenticate).group(|route| {
    route.get("/dashboard", laravel_nuxt::pages);
    route.get("/dashboard/{*path}", laravel_nuxt::pages);
});

route.fallback(async |nuxt: Inject<Nuxt>, request: Request| {
    if request.uri().path() == "/old-page" {
        return Ok(Redirect::to("/dashboard").into_response());
    }

    laravel_nuxt::pages(nuxt, request).await
});
```

</details>

## Compared with Inertia

| | laravel-nuxt | Inertia | Nuxt on its own origin |
|---|---|---|---|
| Pages get data | `useFetch` | Props | `useFetch`, cross-origin |
| Origins | One | One | Two |
| Production | Laravel | Laravel, plus Node for SSR | Laravel plus Nitro |

## Benchmark

Each server alone in Docker on an Apple M2 Pro. Method and script in [`bench/`](bench).

### 1 core, 1 GB

| Setup | Page `/`, req/s | Script in `/_nuxt/`, req/s | RAM idle | RAM peak |
|---|---:|---:|---:|---:|
| Laravel Go + laravel-nuxt | 27,468 | 20,511 | 21 MB | 27 MB |
| Laravel Rust + laravel-nuxt | 23,636 | 15,706 | 15 MB | 38 MB |
| Nuxt (Nitro) SPA | 17,068 | 8,005 | 64 MB | 165 MB |
| Nuxt (Nitro) SSR | 2,870 | 5,024 | 64 MB | 182 MB |

### 2 cores, 4 GB

| Setup | Page `/`, req/s | Script in `/_nuxt/`, req/s | RAM idle | RAM peak | CPU, page | CPU, script |
|---|---:|---:|---:|---:|---:|---:|
| Laravel Go + laravel-nuxt | 50,114 | 38,449 | 21 MB | 30 MB | 1.8 | 1.7 |
| Laravel Rust + laravel-nuxt | 25,302 | 15,597 | 15 MB | 38 MB | 1.6 | 1.7 |
| Nuxt (Nitro) SPA | 22,704 | 15,536 | 64 MB | 300 MB | 1.2 | 1.6 |
| Nuxt (Nitro) SSR | 4,658 | 14,673 | 64 MB | 786 MB | 1.2 | 1.7 |
| Nuxt (Nitro) SPA, 2 workers | 34,188 | 15,655 | 173 MB | 562 MB | 2.0 | 2.0 |
| Nuxt (Nitro) SSR, 2 workers | 5,539 | 14,513 | 173 MB | 1,341 MB | 2.0 | 2.0 |

CPU is in cores.

## Roadmap

- End-to-end types between Laravel and Nuxt. Today the types of Laravel's responses are written by hand in Nuxt.

## More

[`examples/`](examples) · [SPEC.md](SPEC.md) · [CONTRIBUTING.md](CONTRIBUTING.md) · [security reports](https://github.com/orls0xF/laravel-nuxt/security/advisories/new)
