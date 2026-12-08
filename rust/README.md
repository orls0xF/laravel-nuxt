<p>
  <a href="https://github.com/orls0xF/laravel-nuxt">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo-dark.png">
      <img src="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo.png" alt="laravel-nuxt" width="265" height="48">
    </picture>
  </a>
</p>

# laravel-nuxt for Laravel Rust

[![crates.io](https://img.shields.io/crates/v/laravel-nuxt?style=flat&colorA=18181B&colorB=28CF8D)](https://crates.io/crates/laravel-nuxt)
[![docs.rs](https://img.shields.io/docsrs/laravel-nuxt?style=flat&colorA=18181B&colorB=28CF8D)](https://docs.rs/laravel-nuxt)
[![License](https://img.shields.io/crates/l/laravel-nuxt?style=flat&colorA=18181B&colorB=28CF8D)](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)

Laravel and Nuxt as one app: [Laravel Rust](https://laravel.com/rust) serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app. Laravel's session cookie works as is, so there's no CORS and no second origin.

In production the crate serves the output of `nuxt generate`, and in development it proxies `nuxt dev`. The [main README](https://github.com/orls0xF/laravel-nuxt#readme) describes how pages are rendered and what a full setup looks like.

## Install

The crate needs Rust 1.99 or later and `laravel-rust` 0.2, plus the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) module in your Nuxt app.

```sh
cargo add laravel-nuxt
```

The provider is registered where the app calls `Application::configure()`, which is `src/app.rs` in a new app:

```rust
use laravel_nuxt::NuxtServiceProvider;

Application::configure()
    .with_providers(|providers| {
        providers.add(NuxtServiceProvider);
    })
    // ...the rest of your configuration
```

Your own routes take precedence over Nuxt's pages, so a starter's `/` route hides Nuxt's home page, and a fallback of your own replaces the package's. The [main README](https://github.com/orls0xF/laravel-nuxt#your-routes-and-nuxts-pages) describes the setups where they coexist.

## Configuration

The crate reads `NUXT_PATH` (default `resources/nuxt`), `NUXT_PREFIX` (default `/`) and `NUXT_FALLBACK` (default `true`) from the environment. The same settings exist in code through `NuxtConfig`, as in [Configuration in code](https://github.com/orls0xF/laravel-nuxt#configuration-in-code). With the fallback off, `laravel_nuxt::pages` is the handler your page routes point at, as in [Routing pages yourself](https://github.com/orls0xF/laravel-nuxt#routing-pages-yourself).

The smallest working app is in [`examples/rust`](https://github.com/orls0xF/laravel-nuxt/tree/main/examples/rust).

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)
