use std::path::PathBuf;

use laravel::config::Section;

/// Where the Nuxt project lives, and where the application serves it.
#[derive(Debug, Clone, Section)]
pub struct NuxtConfig {
    /// The Nuxt project's directory, absolute or relative to the application's base path.
    #[env("NUXT_PATH", default = "resources/nuxt")]
    pub path: PathBuf,

    /// The path the Nuxt app lives under, Nuxt's `app.baseURL`, such as `/app`. Requests outside
    /// it aren't the Nuxt app's.
    #[env("NUXT_PREFIX", default = "/")]
    pub prefix: String,

    /// Whether the provider registers [`pages`](crate::pages) as the fallback route under the
    /// prefix. Turn it off to route pages to it yourself, with your own middleware.
    #[env("NUXT_FALLBACK", default = true)]
    pub fallback: bool,
}
