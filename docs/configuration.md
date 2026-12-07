# Configuration

laravel-nuxt reads three environment variables:

| Env | Default | What it does |
|---|---|---|
| `NUXT_PATH` | `resources/nuxt` | Where the Nuxt project is, as an absolute path or relative to the app's base path. |
| `NUXT_PREFIX` | `/` | The path Nuxt is served under, such as `/app`. It has to match `app.baseURL` in `nuxt.config.ts`. |
| `NUXT_FALLBACK` | `true` | Whether the package registers the fallback that serves the pages. |

[Routing](routing.md) shows when you'd change the prefix or turn the fallback off.

## Setting them in code

You can also set the values in code instead.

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

## Development or production

Laravel proxies `nuxt dev` while `APP_DEBUG=true` and the file `<NUXT_PATH>/.nuxt/laravel-hot` exists. Otherwise it serves the build in `<NUXT_PATH>/.output/public`. The Nuxt module writes `laravel-hot` when `nuxt dev` starts and deletes it when `nuxt dev` stops. If `nuxt dev` crashes and leaves the file behind, pages answer `502` in debug mode until you start `nuxt dev` again or delete the file.

## Opening Laravel at another host

In development, the pages Laravel serves load their JavaScript straight from `nuxt dev`, so `nuxt dev` has to allow Laravel's origin through CORS. It allows any port of `localhost` and `127.0.0.1` by default. If you open Laravel at another address, such as a `.test` domain on the same machine, add it to `laravel.origins` in `nuxt.config.ts`:

```ts
export default defineNuxtConfig({
  laravel: {
    origins: ['http://my-app.test'],
  },
})
```
