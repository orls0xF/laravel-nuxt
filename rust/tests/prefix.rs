mod common;

use laravel::testing::prelude::*;

const YEAR: &str = "public, max-age=31536000, immutable";

/// An application that serves the Nuxt app under `/app`, built with `app.baseURL: '/app/'`.
fn under_app(prefix: &str) -> (tempfile::TempDir, Application) {
    let project = common::nuxt_project();
    let app = common::configure(project.path(), false)
        .with_config(common::nuxt({
            let prefix = prefix.to_owned();
            move |nuxt| nuxt.prefix = prefix
        }))
        .create();

    (project, app)
}

#[laravel::test]
async fn the_prefix_may_be_written_with_or_without_slashes() {
    for prefix in ["app", "/app", "/app/"] {
        let (_project, app) = under_app(prefix);

        app.get("/app").await.assert_ok().assert_see("Home");
        app.get("/app/_nuxt/app.js")
            .await
            .assert_ok()
            .assert_header("cache-control", YEAR);
    }
}

#[laravel::test]
async fn assets_under_the_prefix_get_nitro_cache_headers() {
    let (_project, app) = under_app("/app");

    app.get("/app/_nuxt/app.js")
        .await
        .assert_ok()
        .assert_see("console.log('app')")
        .assert_header("cache-control", YEAR)
        .assert_header("content-type", "text/javascript");
    app.get("/app/_nuxt/builds/latest.json")
        .await
        .assert_ok()
        .assert_header("cache-control", "public, max-age=1, immutable");
    app.get("/app/_nuxt/builds/meta/abc.json")
        .await
        .assert_ok()
        .assert_header("cache-control", YEAR);
    app.get("/app/favicon.ico")
        .await
        .assert_ok()
        .assert_header("cache-control", "no-cache");
    app.get("/app/_nuxt/missing.js")
        .await
        .assert_not_found()
        .assert_dont_see("Shell");
}

#[laravel::test]
async fn pages_under_the_prefix_are_generated_files_or_the_spa_shell() {
    let (_project, app) = under_app("/app");

    app.get("/app")
        .await
        .assert_ok()
        .assert_see("Home")
        .assert_header("cache-control", "no-cache");
    app.get("/app/").await.assert_ok().assert_see("Home");
    app.get("/app/dashboard").await.assert_ok().assert_see("Dashboard");
    app.get("/app/unknown")
        .header("sec-fetch-mode", "navigate")
        .await
        .assert_ok()
        .assert_see("Shell");
}

#[laravel::test]
async fn requests_outside_the_prefix_are_not_nuxts() {
    let (_project, app) = under_app("/app");

    app.get("/_nuxt/app.js")
        .await
        .assert_not_found()
        .assert_dont_see("console");
    app.get("/favicon.ico").await.assert_not_found();
    app.get("/").await.assert_not_found().assert_dont_see("Home");
    app.get("/other").await.assert_not_found().assert_dont_see("Shell");
    app.get("/application")
        .await
        .assert_not_found()
        .assert_dont_see("Shell");
    app.get("/api/hello").await.assert_ok().assert_see("Hello from Laravel");
}
