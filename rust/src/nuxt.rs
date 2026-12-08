use std::path::PathBuf;

use laravel::config::Config;
use laravel::http::client::reqwest;

use crate::NuxtConfig;
use crate::dev::Dev;
use crate::output::{Output, clean};

/// The Nuxt app that the application serves: the output of `nuxt generate`, and `nuxt dev` while
/// it runs in debug mode.
#[derive(Debug)]
pub struct Nuxt {
    pub(crate) output: Output,
    /// Nuxt's `app.baseURL` as a path in the output, such as `app`, or empty for `/`.
    prefix: String,
    /// The file the Nuxt module writes while `nuxt dev` runs, read only in debug mode.
    hot_file: Option<PathBuf>,
    pub(crate) client: reqwest::Client,
}

impl Nuxt {
    pub(crate) fn new(config: &Config) -> laravel::Result<Self> {
        let section = config.section::<NuxtConfig>();
        let path = config.app.base_path.join(&section.path);
        let debug = config.app.debug;

        Ok(Self {
            output: Output::new(path.join(".output/public"), !debug),
            prefix: clean(&section.prefix),
            hot_file: debug.then(|| path.join(".nuxt/laravel-hot")),
            // The client only talks to `nuxt dev`. Without system roots it also builds on images
            // that have no CA certificates, such as `debian:*-slim`.
            client: reqwest::Client::builder()
                .tls_certs_only([])
                .redirect(reqwest::redirect::Policy::none())
                .no_proxy()
                .build()?,
        })
    }

    /// The path in the output for a request path under the prefix, such as `_nuxt/a.js` for
    /// `/app/_nuxt/a.js`, or `None` for a request outside the prefix.
    pub(crate) fn path(&self, path: &str) -> Option<String> {
        let path = clean(path);
        if self.prefix.is_empty() {
            return Some(path);
        }
        if path == self.prefix {
            return Some(String::new());
        }

        path.strip_prefix(&self.prefix)?.strip_prefix('/').map(str::to_owned)
    }

    /// Where `nuxt dev` runs, when the application is in debug mode and the hot file exists.
    pub(crate) async fn dev(&self) -> Option<Dev> {
        let contents = tokio::fs::read(self.hot_file.as_ref()?).await.ok()?;

        serde_json::from_slice(&contents).ok()
    }
}
