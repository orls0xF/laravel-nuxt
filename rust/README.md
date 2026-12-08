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

Your Nuxt app, served by [Laravel Rust](https://laravel.com/rust). Setup and recipes are in the [main README](https://github.com/orls0xF/laravel-nuxt#readme).

## Install

The crate needs the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) module in your Nuxt app.

```sh
cargo add laravel-nuxt
```

`src/app.rs` registers the provider:

```rust
use laravel_nuxt::NuxtServiceProvider;

Application::configure()
    .with_providers(|providers| {
        providers.add(NuxtServiceProvider);
    })
    // ...the rest of your configuration
```

## Configuration

`NUXT_PATH` (default `resources/nuxt`), `NUXT_PREFIX` (default `/`) and `NUXT_FALLBACK` (default `true`), or [`NuxtConfig` in code](https://github.com/orls0xF/laravel-nuxt#configuration-in-code). With the fallback off, page routes point at `laravel_nuxt::pages`, as in [Routing pages yourself](https://github.com/orls0xF/laravel-nuxt#routing-pages-yourself).

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)
