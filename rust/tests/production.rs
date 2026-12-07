mod common;

use laravel::http::Method;
use laravel::testing::prelude::*;

const YEAR: &str = "public, max-age=31536000, immutable";

fn production() -> (tempfile::TempDir, Application) {
    let project = common::nuxt_project();
    let app = common::configure(project.path(), false).create();

    (project, app)
}

#[laravel::test]
async fn assets_get_nitro_cache_headers() {
    let (_project, app) = production();

    app.get("/_nuxt/app.js")
        .await
        .assert_ok()
        .assert_see("console.log('app')")
        .assert_header("cache-control", YEAR)
        .assert_header("content-type", "text/javascript");
    app.get("/_nuxt/builds/latest.json")
        .await
        .assert_ok()
        .assert_header("cache-control", "public, max-age=1, immutable")
        .assert_header("content-type", "application/json");
    app.get("/_nuxt/builds/meta/abc.json")
        .await
        .assert_ok()
        .assert_header("cache-control", YEAR);
    app.get("/favicon.ico")
        .await
        .assert_ok()
        .assert_header("cache-control", "no-cache")
        .assert_header("content-type", "image/x-icon");
}

#[laravel::test]
async fn requests_for_data_get_not_found_rather_than_the_shell() {
    let (_project, app) = production();

    app.get("/unknown")
        .header("accept", "application/json")
        .await
        .assert_not_found()
        .assert_dont_see("Shell");
    app.get("/unknown")
        .header("accept", "text/html")
        .await
        .assert_ok()
        .assert_see("Shell");
}

#[laravel::test]
async fn only_a_browser_opening_a_page_gets_the_shell() {
    let (_project, app) = production();

    // $fetch('/typo'): a GET without a body sends neither JSON in Accept nor X-Requested-With
    app.get("/typo")
        .header("sec-fetch-mode", "cors")
        .header("accept", "*/*")
        .await
        .assert_not_found()
        .assert_dont_see("Shell");
    app.get("/typo").header("accept", "*/*").await.assert_not_found();
    // A generated page is a file: any request gets it
    app.get("/dashboard")
        .header("sec-fetch-mode", "cors")
        .await
        .assert_ok()
        .assert_see("Dashboard");

    app.get("/typo")
        .header("sec-fetch-mode", "navigate")
        .header("accept", "*/*")
        .await
        .assert_ok()
        .assert_see("Shell");
    app.get("/settings")
        .header("sec-fetch-mode", "navigate")
        .header("sec-fetch-dest", "iframe")
        .await
        .assert_ok()
        .assert_see("Shell");
}

#[laravel::test]
async fn source_maps_are_json() {
    let project = common::nuxt_project();
    common::write(project.path(), ".output/public/_nuxt/app.js.map", "{}");
    let app = common::configure(project.path(), false).create();

    app.get("/_nuxt/app.js.map")
        .await
        .assert_ok()
        .assert_header("content-type", "application/json");
}

#[laravel::test]
async fn head_requests_get_assets_without_a_body() {
    let (_project, app) = production();

    let response = app.request(Method::HEAD, "/_nuxt/app.js").await;

    response.assert_ok().assert_header("cache-control", YEAR);
    assert_eq!(response.text(), "");
}

#[laravel::test]
async fn pages_are_generated_files_or_the_spa_shell() {
    let (_project, app) = production();

    app.get("/")
        .await
        .assert_ok()
        .assert_see("Home")
        .assert_header("cache-control", "no-cache")
        .assert_header_contains("content-type", "text/html")
        .assert_header_missing("set-cookie");
    app.get("/index.html").await.assert_ok().assert_see("Home");
    app.get("/dashboard").await.assert_ok().assert_see("Dashboard");
    app.get("/dashboard/").await.assert_ok().assert_see("Dashboard");
    app.get("/users/1/edit")
        .header("sec-fetch-mode", "navigate")
        .await
        .assert_ok()
        .assert_see("Shell")
        .assert_header("cache-control", "no-cache");
}

#[laravel::test]
async fn missing_build_assets_are_not_found() {
    let (_project, app) = production();

    app.get("/_nuxt/missing.js")
        .await
        .assert_not_found()
        .assert_dont_see("Shell");
    app.get("/_nuxt").await.assert_not_found();
}

#[laravel::test]
async fn other_methods_are_not_found() {
    let (_project, app) = production();

    app.post("/").await.assert_not_found();
    app.put("/dashboard").await.assert_not_found();
    app.delete("/_nuxt/app.js").await.assert_not_found();
}

#[laravel::test]
async fn paths_never_leave_the_output() {
    let (_project, app) = production();

    for path in [
        "/../secret.txt",
        "/%2e%2e/secret.txt",
        "/%2E%2E%2Fsecret.txt",
        "/..%5csecret.txt",
    ] {
        let response = app.get(path).await;
        assert!(!response.text().contains("secret"), "{path} leaked the file");
    }
    app.get("/_nuxt/%2e%2e/%2e%2e/secret.txt").await.assert_not_found();
    app.get("/_nuxt/./app.js")
        .await
        .assert_ok()
        .assert_header("cache-control", YEAR);
}

#[laravel::test]
async fn the_application_routes_still_answer() {
    let (_project, app) = production();

    app.get("/api/hello").await.assert_ok().assert_see("Hello from Laravel");
}

#[laravel::test]
async fn files_are_listed_once_outside_debug_mode() {
    let (project, app) = production();
    app.get("/").await.assert_ok();

    common::write(project.path(), ".output/public/_nuxt/new.js", "new");

    app.get("/_nuxt/new.js").await.assert_not_found();
}

#[laravel::test]
async fn debug_mode_looks_for_files_on_disk() {
    let project = common::nuxt_project();
    let app = common::configure(project.path(), true).create();
    app.get("/").await.assert_ok();

    common::write(project.path(), ".output/public/_nuxt/new.js", "new");

    app.get("/_nuxt/new.js").await.assert_ok().assert_see("new");
}

#[laravel::test]
async fn debug_mode_off_ignores_the_hot_file() {
    let project = common::nuxt_project();
    common::nuxt_dev(project.path()).await;
    let app = common::configure(project.path(), false).create();

    app.get("/").await.assert_ok().assert_see("Home");
    app.get("/_nuxt/app.js")
        .await
        .assert_ok()
        .assert_header("cache-control", YEAR);
    app.get("/api/nuxt").await.assert_not_found();
}

#[laravel::test]
async fn the_application_fallback_takes_the_place_of_the_pages() {
    let project = common::nuxt_project();
    let app = common::configure(project.path(), false)
        .with_routing(|routing, _| {
            routing.web(|route| {
                route.fallback(async || "The application's fallback");
            });
        })
        .create();

    app.get("/users")
        .await
        .assert_ok()
        .assert_see("The application's fallback");
    app.get("/_nuxt/app.js")
        .await
        .assert_ok()
        .assert_header("cache-control", YEAR);
}
