//! Laravel and [Nuxt](https://nuxt.com) as one app: Laravel Rust serves your Nuxt frontend from
//! Laravel's own origin, like Inertia, but your pages are a Nuxt app.
//!
//! In production, Laravel serves the static output of `nuxt generate`: prerendered pages, plus an
//! SPA shell for the pages that weren't generated. In development, while `nuxt dev` runs with the
//! `@orls0xf/laravel-nuxt` module, Laravel proxies the app's pages to it. Register
//! [`NuxtServiceProvider`] in `src/app.rs`:
//!
//! ```no_run
//! use laravel::Application;
//!
//! Application::configure().with_providers(|providers| {
//!     providers.add(laravel_nuxt::NuxtServiceProvider);
//! });
//! ```
//!
//! The provider adds [`serve_assets`] and, in debug mode, [`forward_not_found`] to the global
//! middleware, and [`pages`] as the fallback route under the prefix, outside the `web` group.
//! The application's own fallback for the same prefix takes the place of [`pages`], so remove it
//! from `src/routes/web.rs`, or turn off [`NuxtConfig::fallback`] and route pages to [`pages`] yourself.

mod assets;
mod config;
mod dev;
mod nuxt;
mod output;
mod pages;
mod provider;

pub use assets::serve_assets;
pub use config::NuxtConfig;
pub use dev::forward_not_found;
pub use nuxt::Nuxt;
pub use pages::pages;
pub use provider::NuxtServiceProvider;
