//! Serves bench/nuxt with laravel-nuxt, and the same JSON route that the Nitro setups serve from
//! server/api/hello.ts.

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
            routing.api(|route| {
                route.get("/hello", async || {
                    let items: Vec<_> = (1..=20)
                        .map(|i| json!({ "id": i, "name": format!("Item {i}") }))
                        .collect();
                    Json(json!({ "message": "Hello", "items": items }))
                });
            });
        })
        .run()
}
