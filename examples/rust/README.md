# Laravel Rust example

The smallest Laravel Rust app serving [the example Nuxt app](../nuxt) with [laravel-nuxt](../../rust), which `Cargo.toml` takes from this repository. `.env.example` sets `NUXT_PATH=../nuxt`.

```sh
pnpm install                # at the repository root, for ../nuxt
cargo run -- key:generate   # creates .env from .env.example, with an APP_KEY
cargo run
```

The app is at the address it prints (http://127.0.0.1:8000 by default).

The default `.env` has `APP_DEBUG=true`, so the app proxies `pnpm dev` (`nuxt dev`) running in `../nuxt`. With `APP_DEBUG=false` it serves the build that `pnpm generate` (`nuxt generate`) writes in `../nuxt`.

`src/main.rs` registers `NuxtServiceProvider` and holds the one route that the Nuxt app's `/dashboard` fetches, `GET /api/hello`. It is a `web` route, so it has the session, which is why the app needs an `APP_KEY`.
