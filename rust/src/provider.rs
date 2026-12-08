use laravel::config::{Config, Env};
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;
use laravel::http::middleware::Timeout;

use crate::output::clean;
use crate::{Nuxt, NuxtConfig, forward_not_found, pages, serve_assets};

/// Serves the Nuxt app: its assets and pages, or `nuxt dev` while it runs in debug mode.
///
/// With [`NuxtConfig::fallback`] on, the default, the provider registers the pages as the fallback
/// route under the prefix, so the application must not define a fallback of its own there.
#[derive(Debug, Clone, Copy, Default)]
pub struct NuxtServiceProvider;

impl ServiceProvider for NuxtServiceProvider {
    fn config(&self, config: &mut Config, env: &Env) {
        config.discover(env!("CARGO_CRATE_NAME"), env);
    }

    fn register(&self, app: &mut Registrar) {
        app.singleton(async |app| Nuxt::new(app.config()));

        let config = app.config();
        let debug = config.app.debug;
        let section = config.section::<NuxtConfig>();
        let fallback = section.fallback.then(|| format!("/{}", clean(&section.prefix)));

        app.middleware().append(serve_assets);
        if debug {
            app.middleware().append(forward_not_found);
        }

        // Outside the `web` group, so pages run without the session, CSRF, and the app's middleware...
        if let Some(prefix) = fallback {
            app.routing().routes(move |route| {
                route.prefix(&prefix).group(|route| {
                    let pages = route.fallback(pages);
                    if debug {
                        // `nuxt dev` may take long to compile a page the first time
                        pages.middleware(Timeout::none());
                    }
                });
            });
        }
    }
}
