mod common;

use laravel::axum::extract;
use laravel::container::Inject;
use laravel::http::{IntoResponse, Redirect, Response};
use laravel::testing::prelude::*;
use laravel_nuxt::Nuxt;

/// An application's own fallback, which answers one path itself and hands the rest to the
/// package's pages handler.
async fn fallback(nuxt: Inject<Nuxt>, request: extract::Request) -> laravel::Result<Response> {
    if request.uri().path() == "/old-page" {
        return Ok(Redirect::to("/dashboard").into_response());
    }

    laravel_nuxt::pages(nuxt, request).await
}

#[laravel::test]
async fn an_own_fallback_can_hand_the_pages_to_nuxt() {
    let project = common::nuxt_project();
    let app = common::configure(project.path(), false)
        .with_config(common::nuxt(|nuxt| nuxt.fallback = false))
        .with_routing(|routing, _| {
            routing.web(|route| {
                route.fallback(fallback);
            });
        })
        .create();

    app.get("/old-page").await.assert_redirect_to("/dashboard");
    app.get("/dashboard").await.assert_ok().assert_see("Dashboard");
    app.get("/settings")
        .header("sec-fetch-mode", "navigate")
        .await
        .assert_ok()
        .assert_see("Shell");
    app.get("/typo")
        .header("sec-fetch-mode", "cors")
        .await
        .assert_not_found();
    app.get("/_nuxt/app.js").await.assert_ok();
}
