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

In production the crate serves the output of `nuxt generate`, and in development it proxies `nuxt dev`. The [main README](https://github.com/orls0xF/laravel-nuxt#readme) explains how pages are rendered and walks through a full setup.

## Install

You need Rust 1.99 or later and `laravel-rust` 0.2, plus the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) module in your Nuxt app.

```sh
cargo add laravel-nuxt
```

Then register the provider wherever you call `Application::configure()`, which is `src/app.rs` in a new app:

```rust
use laravel_nuxt::NuxtServiceProvider;

Application::configure()
    .with_providers(|providers| {
        providers.add(NuxtServiceProvider);
    })
    // ...the rest of your configuration
```

Your routes are checked before Nuxt's pages, so remove a starter's `/` route or your own fallback, or serve Nuxt under a prefix. The [Quick start](https://github.com/orls0xF/laravel-nuxt#quick-start) covers each option.

## Configuration

The crate reads `NUXT_PATH` (default `resources/nuxt`), `NUXT_PREFIX` (default `/`) and `NUXT_FALLBACK` (default `true`) from the environment. You can also set them in code through `NuxtConfig`, as the [configuration guide](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/configuration.md) shows. If you turn the fallback off, `laravel_nuxt::pages` is the handler you route your pages to, as shown in [Routing pages yourself](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/routing.md#routing-pages-yourself).

The smallest working app is in [`examples/rust`](https://github.com/orls0xF/laravel-nuxt/tree/main/examples/rust).

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)
