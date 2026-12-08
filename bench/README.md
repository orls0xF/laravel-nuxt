# Benchmark

One Nuxt 5 app in [`nuxt/`](nuxt), served six ways:

| Setup | Server | Nuxt build |
|---|---|---|
| Laravel Go + laravel-nuxt | [`go/`](go), a Laravel Go app with the package | `nuxt generate`, `ssr: false` |
| Laravel Rust + laravel-nuxt | [`rust/`](rust), a Laravel Rust app with the crate, release build | `nuxt generate`, `ssr: false` |
| Nuxt SPA on Nitro | one Node process, `node-server` preset | `nuxt build`, `ssr: false` |
| Nuxt SSR on Nitro | one Node process, `node-server` preset | `nuxt build`, `ssr: true` |
| Nuxt SPA on Nitro, 2 workers | `node-cluster` preset, a primary and one worker per core | `nuxt build`, `ssr: false` |
| Nuxt SSR on Nitro, 2 workers | `node-cluster` preset, a primary and one worker per core | `nuxt build`, `ssr: true` |

Every setup answers the same three requests:

- `/`, the page. It shows a message and 20 items from `GET /api/hello`. The SPA setups send the app shell and the browser fetches the data; the SSR setups render the page on each request and call their server route while they render.
- `GET /api/hello`, the same 551-byte JSON. Laravel serves it from an `api` route, Nitro from `server/api/hello.ts`.
- The app's entry script under `/_nuxt/`.

Each server runs alone in a Docker container ([`docker/app.Dockerfile`](docker/app.Dockerfile), on `node:26-slim`) pinned to 2 cores with 4 GB of memory. The load comes from [oha](https://github.com/hatoo/oha) in a second container pinned to 4 other cores, which shares the server's network and process namespace. [`docker/measure.py`](docker/measure.py) runs there: 5 seconds of warm-up and 20 seconds of measurement per request at 64 connections, with the server's CPU time and resident memory read from `/proc`, summed over all its processes and threads. CPU is the server's CPU time divided by the wall time, in cores, so 2.0 is the limit.

The setup needs Docker, Go, Rust (or Docker alone for the Rust build), Node, pnpm and Python:

```sh
pnpm install                                   # at the repository root
(cd bench/nuxt && for b in laravel nitro-spa nitro-ssr nitro-spa-cluster nitro-ssr-cluster; do pnpm run build:$b; done)
(cd bench/go && cp .env.example .env && go run . key:generate && CGO_ENABLED=0 GOOS=linux go build -o bench-linux .)
(cd bench/rust && cp .env.example .env && cargo run --release -- key:generate)
docker run --rm -v "$PWD":/src -w /src/bench/rust -e CARGO_TARGET_DIR=/src/bench/rust/target-linux \
  rust:1-slim-bookworm cargo build --release && cp bench/rust/target-linux/release/laravel-nuxt-bench bench/rust/bench-linux
python3 bench/run.py
```

`run.py` prints a Markdown table and writes `results.json`.
