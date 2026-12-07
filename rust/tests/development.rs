mod common;

use std::time::Duration;

use laravel::http::client::reqwest;
use laravel::testing::prelude::*;
use serde_json::Value;

/// An application in debug mode while `nuxt dev` runs.
async fn development() -> (tempfile::TempDir, common::NuxtDev, Application) {
    let project = common::nuxt_project();
    let nuxt = common::nuxt_dev(project.path()).await;
    let app = common::configure(project.path(), true).create();

    (project, nuxt, app)
}

#[laravel::test]
async fn pages_come_from_nuxt_dev_with_asset_urls_pointing_at_it() {
    let (_project, nuxt, app) = development().await;

    let html = app.get("/").await.assert_ok().text();

    assert_eq!(
        html,
        format!(
            r#"<script type="module" src="{0}/_nuxt/entry.js"></script><link rel="stylesheet" href='{0}/_nuxt/app.css'><a href="/about">About</a>"#,
            nuxt.url
        )
    );
}

#[laravel::test]
async fn any_method_is_proxied_with_its_body_and_headers() {
    let (_project, nuxt, app) = development().await;

    let echo: Value = app
        .put("/echo?page=2")
        .header("x-custom", "kept")
        .header("connection", "x-private")
        .header("x-private", "dropped")
        .body("the body")
        .await
        .assert_ok()
        .json();

    assert_eq!(echo["method"], "PUT");
    assert_eq!(echo["uri"], "/echo?page=2");
    assert_eq!(echo["body"], "the body");
    assert_eq!(echo["host"], nuxt.url.trim_start_matches("http://"));
    assert_eq!(echo["x-custom"], "kept");
    assert_eq!(echo["x-private"], Value::Null);
    assert_eq!(echo["x-forwarded-for"], "127.0.0.1");
    assert_eq!(echo["x-forwarded-host"], "localhost");
    assert_eq!(echo["x-forwarded-proto"], "http");
}

#[laravel::test]
async fn assets_are_proxied_too() {
    let (_project, _nuxt, app) = development().await;

    // The output's assets aren't served while `nuxt dev` runs...
    app.get("/_nuxt/app.js")
        .await
        .assert_not_found()
        .assert_see("Nuxt's 404");
}

#[laravel::test]
async fn server_sent_events_stream_through() {
    let (_project, nuxt, app) = development().await;
    app.boot().await.unwrap();
    let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
    let address = listener.local_addr().unwrap();
    tokio::spawn(async move { laravel::axum::serve(listener, app.into_router()).await.unwrap() });

    let mut events = reqwest::Client::new()
        .get(format!("http://{address}/events"))
        .send()
        .await
        .unwrap();
    assert_eq!(events.headers()["content-type"], "text/event-stream");

    let first = tokio::time::timeout(Duration::from_secs(5), events.chunk()).await;
    assert_eq!(
        first.expect("the first event arrived late").unwrap().unwrap(),
        "data: first\n\n"
    );

    nuxt.release.notify_one();
    assert_eq!(events.text().await.unwrap(), "data: last\n\n");
}

#[laravel::test]
async fn laravel_404s_go_to_nuxt_dev() {
    let (_project, _nuxt, app) = development().await;

    app.get("/api/nuxt").await.assert_ok().assert_see("From nuxt dev");

    let echo: Value = app.post("/api/echo").body("buffered").await.assert_ok().json();
    assert_eq!(echo["method"], "POST");
    assert_eq!(echo["body"], "buffered");
}

#[laravel::test]
async fn laravel_404s_stay_when_nuxt_dev_has_none_either() {
    let (_project, _nuxt, app) = development().await;

    app.get("/api/missing")
        .await
        .assert_not_found()
        .assert_dont_see("Nuxt's 404");
}

#[laravel::test]
async fn requests_for_data_outside_laravel_routes_are_like_in_production() {
    let (_project, _nuxt, app) = development().await;

    app.get("/missing")
        .header("accept", "application/json")
        .await
        .assert_not_found()
        .assert_dont_see("Nuxt's 404");
    app.get("/echo").header("accept", "application/json").await.assert_ok();
}

#[laravel::test]
async fn other_responses_are_untouched() {
    let (_project, _nuxt, app) = development().await;

    app.get("/api/hello").await.assert_ok().assert_see("Hello from Laravel");
    app.get("/api/forbidden").await.assert_forbidden();
}

#[laravel::test]
async fn a_stopped_nuxt_dev_is_a_bad_gateway() {
    let project = common::nuxt_project();
    let hot = r#"{"url":"http://127.0.0.1:9","assets":"/_nuxt/"}"#;
    common::write(project.path(), ".nuxt/laravel-hot", hot);
    let app = common::configure(project.path(), true).create();

    app.get("/").await.assert_status(502);
}
