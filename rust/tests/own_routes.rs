mod common;

use std::path::Path;
use std::sync::atomic::Ordering;

use laravel::auth::{Authenticatable, Authenticate, RememberToken, UserProvider};
use laravel::foundation::ApplicationBuilder;
use laravel::hash::PasswordHash;
use laravel::testing::prelude::*;
use serde_json::Value;

#[derive(Clone, Debug, Authenticatable)]
struct User {
    id: u64,
    password: Option<PasswordHash>,
    remember_token: Option<RememberToken>,
}

fn user() -> User {
    User {
        id: 1,
        password: None,
        remember_token: None,
    }
}

struct Users;

impl UserProvider for Users {
    type User = User;

    async fn find(&self, _: &u64) -> laravel::Result<Option<User>> {
        Ok(Some(user()))
    }

    async fn find_for_login(&self, _: &str) -> laravel::Result<Option<User>> {
        Ok(None)
    }

    async fn update_password(&self, _: &User, _: &PasswordHash) -> laravel::Result<()> {
        Ok(())
    }

    async fn update_remember_token(&self, _: &User, _: &str) -> laravel::Result<()> {
        Ok(())
    }
}

#[laravel::auth::page(login)]
async fn login() -> &'static str {
    "Log in"
}

/// An application without the provider's fallback, which routes the dashboard's pages to the
/// pages handler, for signed-in users only, in the `web` group.
fn own_routes(project: &Path, debug: bool) -> ApplicationBuilder {
    common::configure(project, debug)
        .with_config(common::nuxt(|nuxt| nuxt.fallback = false))
        .with_services(|services| {
            services.instance(Users);
        })
        .with_auth(|auth, _| {
            auth.session::<Users>().discover(env!("CARGO_CRATE_NAME"));
        })
        .with_routing(|routing, _| {
            routing.web(|route| {
                route.get("/login", login);
                route.middleware(Authenticate).group(|route| {
                    route.get("/dashboard", laravel_nuxt::pages);
                    route.get("/dashboard/{*path}", laravel_nuxt::pages);
                    route.get("/echo", laravel_nuxt::pages);
                    route.get("/outside", laravel_nuxt::pages);
                });
            });
        })
}

#[laravel::test]
async fn without_the_fallback_no_route_serves_pages() {
    let project = common::nuxt_project();
    let app = common::configure(project.path(), false)
        .with_config(common::nuxt(|nuxt| nuxt.fallback = false))
        .create();

    app.get("/").await.assert_not_found().assert_dont_see("Home");
    app.get("/users/1").await.assert_not_found().assert_dont_see("Shell");
    // Assets don't depend on the fallback...
    app.get("/_nuxt/app.js").await.assert_ok();
}

#[laravel::test]
async fn guests_are_sent_to_log_in() {
    let project = common::nuxt_project();
    let app = own_routes(project.path(), false).create();

    app.get("/dashboard")
        .await
        .assert_redirect_to("/login")
        .assert_dont_see("Dashboard");
    app.get("/dashboard/settings")
        .header("accept", "application/json")
        .await
        .assert_unauthorized();
}

#[laravel::test]
async fn signed_in_users_get_the_pages() {
    let project = common::nuxt_project();
    let app = own_routes(project.path(), false).create();

    app.get("/dashboard")
        .acting_as(&user())
        .await
        .assert_ok()
        .assert_see("Dashboard")
        .assert_header("cache-control", "no-cache");
    app.get("/dashboard/settings")
        .header("sec-fetch-mode", "navigate")
        .acting_as(&user())
        .await
        .assert_ok()
        .assert_see("Shell");
}

#[laravel::test]
async fn routes_outside_the_prefix_are_not_found() {
    let project = common::nuxt_project();
    let app = own_routes(project.path(), false)
        .with_config(common::nuxt(|nuxt| nuxt.prefix = "/dashboard".into()))
        .create();

    app.get("/outside")
        .acting_as(&user())
        .await
        .assert_not_found()
        .assert_dont_see("Shell");
    app.get("/dashboard")
        .acting_as(&user())
        .await
        .assert_ok()
        .assert_see("Home");
}

#[laravel::test]
async fn development_proxies_the_applications_routes_to_nuxt_dev() {
    let project = common::nuxt_project();
    let nuxt = common::nuxt_dev(project.path()).await;
    let app = own_routes(project.path(), true).create();

    app.get("/echo").await.assert_redirect_to("/login");
    let echo: Value = app.get("/echo?page=2").acting_as(&user()).await.assert_ok().json();
    assert_eq!(echo["uri"], "/echo?page=2");

    // Nuxt's 404 for the application's route isn't asked for again...
    app.get("/dashboard")
        .acting_as(&user())
        .await
        .assert_not_found()
        .assert_see("Nuxt's 404");
    assert_eq!(nuxt.not_found.load(Ordering::SeqCst), 1);
}

#[laravel::test]
async fn in_development_a_page_the_application_doesnt_route_is_not_found_as_in_production() {
    let project = common::nuxt_project();
    let _nuxt = common::nuxt_dev(project.path()).await;
    let app = own_routes(project.path(), true).create();

    // A browser opening a page keeps the application's 404...
    app.get("/api/nuxt")
        .header("sec-fetch-mode", "navigate")
        .await
        .assert_not_found()
        .assert_dont_see("From nuxt dev");
    app.get("/api/nuxt")
        .header("accept", "text/html,application/xhtml+xml")
        .await
        .assert_not_found();
    // ...while a script's request still reaches Nuxt's server routes
    app.get("/api/nuxt")
        .header("sec-fetch-mode", "cors")
        .await
        .assert_ok()
        .assert_see("From nuxt dev");
}
