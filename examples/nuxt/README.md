# Example Nuxt app

The Nuxt app that the Laravel Go app in [`../go`](../go) and the Laravel Rust app in [`../rust`](../rust) serve with [laravel-nuxt](../../README.md). It uses the module from this repository (`workspace:*`).

- `/` is prerendered by `nuxt generate` and served by Laravel as a file.
- `/dashboard` is rendered in the browser (`ssr: false` in `routeRules`) and fetches `GET /api/hello` from Laravel with `useFetch`.

```sh
pnpm install     # at the repository root
cd examples/nuxt
pnpm dev         # development: Laravel proxies nuxt dev
pnpm generate    # production: nuxt generate; Laravel serves .output/public
```

`nuxt build` fails on purpose, because Laravel serves the static output of `nuxt generate` and doesn't run a Node server.

The app is opened at the origin of the Laravel app in `../go` or `../rust`, which runs alongside `nuxt dev`.
