#![allow(dead_code)] // Each test crate uses its own part of these helpers...

use std::fs;
use std::path::Path;
use std::sync::Arc;
use std::sync::atomic::{AtomicUsize, Ordering};

use laravel::Application;
use laravel::axum::body::{Body, Bytes};
use laravel::axum::extract::Request;
use laravel::axum::http::{HeaderMap, StatusCode, header};
use laravel::axum::response::IntoResponse;
use laravel::axum::routing::{any, get};
use laravel::config::{Config, Env};
use laravel::foundation::ApplicationBuilder;
use laravel_nuxt::{NuxtConfig, NuxtServiceProvider};
use serde_json::json;
use tempfile::TempDir;
use tokio::sync::Notify;

/// A Nuxt project with the output of `nuxt generate`, and a file outside the output.
pub fn nuxt_project() -> TempDir {
    let project = tempfile::tempdir().unwrap();
    let files = [
        ("secret.txt", "secret"),
        (".output/public/index.html", "<h1>Home</h1>"),
        (".output/public/200.html", "<h1>Shell</h1>"),
        (".output/public/dashboard/index.html", "<h1>Dashboard</h1>"),
        (".output/public/favicon.ico", "icon"),
        (".output/public/_nuxt/app.js", "console.log('app')"),
        (".output/public/_nuxt/builds/latest.json", "{}"),
        (".output/public/_nuxt/builds/meta/abc.json", "{}"),
    ];
    for (path, contents) in files {
        write(project.path(), path, contents);
    }

    project
}

pub fn write(root: &Path, path: &str, contents: &str) {
    let path = root.join(path);
    fs::create_dir_all(path.parent().unwrap()).unwrap();
    fs::write(path, contents).unwrap();
}

/// An application that serves the Nuxt project, with an API route and an API fallback of its own.
pub fn configure(project: &Path, debug: bool) -> ApplicationBuilder {
    Application::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_envs([("APP_DEBUG", if debug { "true" } else { "false" })])
        .with_config(nuxt({
            let project = project.to_path_buf();
            move |nuxt| nuxt.path = project
        }))
        .with_providers(|providers| {
            providers.add(NuxtServiceProvider);
        })
        .with_routing(|routing, _| {
            routing.api(|route| {
                route.get("/hello", async || "Hello from Laravel");
                route.get("/forbidden", async || laravel::abort(403));
                route.fallback(async || laravel::abort(404));
            });
        })
}

/// Changes the package's settings, for `with_config`.
pub fn nuxt(change: impl FnOnce(&mut NuxtConfig) + 'static) -> impl FnOnce(&mut Config, &Env) + 'static {
    move |config, _| change(config.section_mut::<NuxtConfig>())
}

/// A stand-in for `nuxt dev`, with the hot file that the Nuxt module writes.
pub struct NuxtDev {
    pub url: String,
    /// Lets `/events` send its last event and finish.
    pub release: Arc<Notify>,
    /// How many requests got Nuxt's 404.
    pub not_found: Arc<AtomicUsize>,
}

pub async fn nuxt_dev(project: &Path) -> NuxtDev {
    let release = Arc::new(Notify::new());
    let events = Arc::clone(&release);
    let not_found = Arc::new(AtomicUsize::new(0));
    let count = Arc::clone(&not_found);
    let router = laravel::axum::Router::new()
        .route("/", get(page))
        .route("/echo", any(echo))
        .route("/api/echo", any(echo))
        .route("/api/nuxt", get(async || "From nuxt dev"))
        .route("/api/forbidden", get(async || "From nuxt dev"))
        .route("/events", get(async move || event_stream(events)))
        .fallback(async move || {
            count.fetch_add(1, Ordering::SeqCst);
            (StatusCode::NOT_FOUND, "Nuxt's 404")
        });

    let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
    let url = format!("http://{}", listener.local_addr().unwrap());
    tokio::spawn(async move { laravel::axum::serve(listener, router).await.unwrap() });

    let hot = json!({ "url": url, "assets": "/_nuxt/" });
    write(project, ".nuxt/laravel-hot", &hot.to_string());

    NuxtDev {
        url,
        release,
        not_found,
    }
}

async fn page() -> impl IntoResponse {
    let html = r#"<script type="module" src="/_nuxt/entry.js"></script><link rel="stylesheet" href='/_nuxt/app.css'><a href="/about">About</a>"#;

    ([(header::CONTENT_TYPE, "text/html; charset=utf-8")], html)
}

/// The request as `nuxt dev` received it.
async fn echo(request: Request) -> impl IntoResponse {
    let (parts, body) = request.into_parts();
    let body = laravel::axum::body::to_bytes(body, usize::MAX).await.unwrap();
    let header = |headers: &HeaderMap, name: &str| headers.get(name).map(|value| value.to_str().unwrap().to_owned());

    let echo = json!({
        "method": parts.method.as_str(),
        "uri": parts.uri.to_string(),
        "body": String::from_utf8_lossy(&body),
        "host": header(&parts.headers, "host"),
        "x-forwarded-for": header(&parts.headers, "x-forwarded-for"),
        "x-forwarded-host": header(&parts.headers, "x-forwarded-host"),
        "x-forwarded-proto": header(&parts.headers, "x-forwarded-proto"),
        "x-custom": header(&parts.headers, "x-custom"),
        "x-private": header(&parts.headers, "x-private"),
    });

    ([(header::CONTENT_TYPE, "application/json")], echo.to_string())
}

/// Server-sent events: one at once, and the last only once the test releases it.
fn event_stream(release: Arc<Notify>) -> impl IntoResponse {
    let events = futures_util::stream::unfold(0, move |sent| {
        let release = Arc::clone(&release);
        async move {
            match sent {
                0 => Some((Ok::<_, std::io::Error>(Bytes::from("data: first\n\n")), 1)),
                1 => {
                    release.notified().await;
                    Some((Ok(Bytes::from("data: last\n\n")), 2))
                }
                _ => None,
            }
        }
    });

    ([(header::CONTENT_TYPE, "text/event-stream")], Body::from_stream(events))
}
