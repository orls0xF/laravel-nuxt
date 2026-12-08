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

Laravel serves the output of `nuxt generate`, and proxies `nuxt dev` with HMR in development. Pages call Laravel's routes with `useFetch`. Like Inertia, but the frontend is a whole Nuxt app.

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
import nuxt "github.com/orls0xF/laravel-nuxt/go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{nuxt.New()},
		// ...
	}
}
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```sh
cargo add laravel-nuxt
```

```rust
// src/app.rs
Application::configure()
    .with_providers(|providers| {
        providers.add(laravel_nuxt::NuxtServiceProvider);
    })
```

</details>

Pages are prerendered at build time, when Laravel isn't running, so pages with data from Laravel have `ssr: false`. A path without a generated page gets the SPA shell. Laravel's own routes win over Nuxt's pages. `nuxt build` is disabled: the build is `nuxt generate`.

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
const { data } = await useFetch<{ message: string }>('/api/hello')
</script>

<template>
  <p>{{ data?.message }}</p>
</template>
```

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

The app is at Laravel's address, such as `http://127.0.0.1:8000`, not `:3000`. Laravel proxies `nuxt dev` while `APP_DEBUG` is `true`.

## Deploying

```sh
(cd resources/nuxt && pnpm install)
npm run build
```

The app ships with `resources/nuxt/.output/public` and `APP_DEBUG=false`. A new build is served after a restart.

## Configuration

| Env | Default | |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | The Nuxt project. |
| `NUXT_PREFIX` | `/` | The path Nuxt is served under, the same as `app.baseURL`. |
| `NUXT_FALLBACK` | `true` | `false` turns off the route that serves the pages. |

### Configuration in code

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// bootstrap/app.go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Path = "frontend"
	cfg.Prefix = "/app"
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/app.rs
Application::configure()
    .with_config(|config, _| {
        let nuxt = config.section_mut::<laravel_nuxt::NuxtConfig>();
        nuxt.path = "frontend".into();
        nuxt.prefix = "/app".into();
    })
```

</details>

## Recipes

### Authentication

With Laravel's `POST /api/login`, `POST /api/logout` and `GET /api/user`:

```ts
// app/composables/useAuth.ts
type User = { id: number, name: string, email: string }

export function useAuth() {
  const user = useState<User | null>('auth:user', () => null)
  const resolved = useState('auth:resolved', () => false)

  async function refresh() {
    user.value = await $fetch<User | null>('/api/user')
    resolved.value = true
  }

  async function signIn(body: { email: string, password: string }) {
    await $fetch('/api/login', { method: 'POST', body })
    await refresh()
  }

  async function signOut() {
    await $fetch('/api/logout', { method: 'POST' })
    user.value = null
    await navigateTo('/login')
  }

  return { user, loggedIn: computed(() => user.value !== null), resolved, refresh, signIn, signOut }
}
```

```ts
// app/middleware/auth.ts
export default defineNuxtRouteMiddleware(async () => {
  if (import.meta.server) return

  const { loggedIn, resolved, refresh } = useAuth()
  if (!resolved.value) await refresh()
  if (!loggedIn.value) return navigateTo('/login')
})
```

`app/middleware/guest.ts` is the same, with `if (loggedIn.value) return navigateTo('/dashboard')`.

```ts
// nuxt.config.ts
routeRules: {
  '/dashboard/**': { ssr: false, appMiddleware: 'auth' },
  '/login': { ssr: false, appMiddleware: 'guest' },
},
```

### Serving Nuxt under a prefix

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  app: { baseURL: '/app' },
})
```

```ini
# .env
NUXT_PREFIX=/app
```

Calls to Laravel's routes skip the prefix:

```ts
const { data } = await useFetch('/api/hello', { baseURL: '/' })
```

### Keeping a fallback of your own

With `NUXT_FALLBACK=false`, your fallback hands Nuxt's paths to the package:

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go
import nuxt "github.com/orls0xF/laravel-nuxt/go"

// inside Web
route.Fallback(func(r *web.Request) *web.Response {
	if r.URL.Path == "/old-page" {
		return web.Redirect("/dashboard") // your own logic
	}

	return nuxt.Pages(r) // everything else is Nuxt's
})
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/routes/web.rs
use laravel::axum::extract;
use laravel::container::Inject;
use laravel::http::{IntoResponse, Redirect, Response};
use laravel_nuxt::Nuxt;

async fn fallback(nuxt: Inject<Nuxt>, request: extract::Request) -> laravel::Result<Response> {
    if request.uri().path() == "/old-page" {
        return Ok(Redirect::to("/dashboard").into_response()); // your own logic
    }

    laravel_nuxt::pages(nuxt, request).await // everything else is Nuxt's
}

// in routes(): route.fallback(fallback);
```

</details>

### Routing pages yourself

With `NUXT_FALLBACK=false`, pages can have their own routes, such as behind Laravel's `auth`:

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// routes/web.go, inside Web
route.Get("/", nuxt.Pages)
route.Get("/login", nuxt.Pages).Name("login")

dashboard := route.Middleware(auth.Authenticate{})
dashboard.Get("/dashboard", nuxt.Pages)
dashboard.Get("/dashboard/{path...}", nuxt.Pages)
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/routes/web.rs
route.get("/", laravel_nuxt::pages);

route.middleware(Authenticate).group(|route| {
    route.get("/dashboard", laravel_nuxt::pages);
    route.get("/dashboard/{*path}", laravel_nuxt::pages);
});
```

</details>

### Another host in development

`nuxt dev` allows `localhost` and `127.0.0.1`. Other hosts:

```ts
export default defineNuxtConfig({
  laravel: { origins: ['http://my-app.test'] },
})
```

## Compared with Inertia

| | laravel-nuxt | Inertia | Nuxt on its own origin |
|---|---|---|---|
| Pages get data | `useFetch` | Props | `useFetch`, cross-origin |
| Origins | One | One | Two |
| SSR | At build time | Per request, with Node | Per request, with Nitro |
| Production | Laravel | Laravel, plus Node for SSR | Laravel plus Nitro |

## Benchmark

The same Nuxt app, each server alone in Docker on an Apple M2 Pro, 64 connections for 20 seconds. [`bench/`](bench) runs it again.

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

## Packages

| Side | Package |
|---|---|
| Nuxt | [`@orls0xf/laravel-nuxt`](nuxt#readme) |
| Laravel Go | [`github.com/orls0xF/laravel-nuxt/go`](go#readme) |
| Laravel Rust | [`laravel-nuxt`](rust#readme) |

[`examples/`](examples) has one Nuxt app served by Laravel Go and Laravel Rust. [SPEC.md](SPEC.md) is the contract both backends implement.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Security issues go to [GitHub's vulnerability reporting](https://github.com/orls0xF/laravel-nuxt/security/advisories/new).

## License

[MIT](LICENSE).
