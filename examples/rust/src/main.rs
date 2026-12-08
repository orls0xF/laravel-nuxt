use std::process::ExitCode;

use laravel::Application;
use laravel::http::Json;
use laravel_nuxt::{NuxtConfig, NuxtServiceProvider};
use serde_json::json;

fn main() -> ExitCode {
    Application::configure()
        .with_providers(|providers| {
            providers.add(NuxtServiceProvider);
        })
        .with_config(|config, _| {
            config.section_mut::<NuxtConfig>().path = "../nuxt".into();
        })
        .with_routing(|routing, _| {
            // The routes the Nuxt app fetches, in the `web` group, so they get the session
            routing.web(|route| {
                route.get("/api/hello", async || {
                    Json(json!({ "message": "Hello from Laravel Rust" }))
                });
            });
        })
        .run()
}
