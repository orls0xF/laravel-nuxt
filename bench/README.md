# Benchmark

The benchmark in the [README](../README.md#benchmark), with everything that runs it again. One Nuxt 5 app in [`nuxt/`](nuxt), served six ways:

| Setup | Server | Nuxt build |
|---|---|---|
| Laravel Go + laravel-nuxt | [`go/`](go), a Laravel Go app with the package | `nuxt generate`, `ssr: false` |
| Laravel Rust + laravel-nuxt | [`rust/`](rust), a Laravel Rust app with the crate, release build | `nuxt generate`, `ssr: false` |
| Nuxt (Nitro) SPA | one Node process, `node-server` preset | `nuxt build`, `ssr: false` |
| Nuxt (Nitro) SSR | one Node process, `node-server` preset | `nuxt build`, `ssr: true` |
| Nuxt (Nitro) SPA, 2 workers | `node-cluster` preset, a primary and one worker per core | `nuxt build`, `ssr: false` |
| Nuxt (Nitro) SSR, 2 workers | `node-cluster` preset, a primary and one worker per core | `nuxt build`, `ssr: true` |

The page at `/` shows a message and 20 items from `GET /api/hello`, the same 551-byte JSON everywhere: a Laravel `api` route in the Laravel setups, `server/api/hello.ts` in the Nuxt (Nitro) ones. The SPA setups send the app shell and the browser fetches the data. The SSR setups render the page on each request and call their server route while they render.

The benchmark loads two requests: the page, and the app's entry script under `/_nuxt/`. The [`Dockerfile`](Dockerfile) builds every setup from this repository's code. Each server runs alone in a container, once pinned to 1 core with 1 GB of memory, without the two-worker setups, and once pinned to 2 cores with 4 GB. [oha](https://github.com/hatoo/oha) runs in a second container pinned to 4 other cores, which shares the server's network and process namespace. There, [`measure.py`](measure.py) gives each request 5 seconds of warm-up and 20 seconds of measurement at 64 connections, and reads from `/proc` the server's CPU time and resident memory, summed over all its processes and threads. CPU is the server's CPU time divided by the wall time, in cores.

[`results/`](results) holds the numbers in the README, with the machine they come from.

## Running it again

Docker and Python 3, from the repository root:

```sh
python3 bench/run.py
```

`run.py` builds the images, runs both sizes, writes `results/1-core.json` and `results/2-cores.json`, and prints the tables of the README.
