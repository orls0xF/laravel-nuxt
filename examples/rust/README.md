# Laravel Rust example

The smallest Laravel Rust app serving [the example Nuxt app](../nuxt) with [laravel-nuxt](../../rust), which `Cargo.toml` takes from this repository.

```sh
pnpm install                # at the repository root, for ../nuxt
cargo run -- key:generate   # creates .env from .env.example, with an APP_KEY
cargo run
```

The app is at the address it prints (http://127.0.0.1:8000 by default).

`src/main.rs` points the crate at `../nuxt` and holds `GET /api/hello`, which `/dashboard` fetches.
