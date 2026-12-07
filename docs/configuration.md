# Configuration

The variables are listed in the [README](../README.md#configuration).

Laravel proxies `nuxt dev` while `APP_DEBUG=true` and `<NUXT_PATH>/.nuxt/laravel-hot` exists; otherwise it serves `<NUXT_PATH>/.output/public`. The Nuxt module writes that file while `nuxt dev` runs and deletes it when `nuxt dev` stops. If the file is left behind, pages answer `502`.

<details>
<summary>Setting them in code</summary>

**Go:**

```go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Path = "frontend"
	cfg.Prefix = "/app"
})
```

**Rust:**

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

**Nuxt module.** In development, the pages Laravel serves load their JavaScript modules straight from `nuxt dev`, so `nuxt dev` must allow Laravel's origin through CORS. Any port of `localhost` and `127.0.0.1` is allowed by default. If Laravel runs at another address on the same machine, such as a `.test` domain, add it to `laravel.origins`:

```ts
export default defineNuxtConfig({
  laravel: {
    origins: ['http://my-app.test'],
  },
})
```
