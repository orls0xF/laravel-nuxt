# Example Nuxt app

The Nuxt app that the Laravel Go app in [`../go`](../go) and the Laravel Rust app in [`../rust`](../rust) serve with [laravel-nuxt](../../README.md). It uses the module from this repository (`workspace:*`).

- `/` is prerendered by `nuxt generate` and served by Laravel as a file.
- `/dashboard` is prerendered without data and fetches `GET /api/hello` from Laravel in the browser (`useFetch` with `server: false`), with a loading state meanwhile.

```sh
pnpm install     # at the repository root
cd examples/nuxt
pnpm dev         # development: Laravel proxies nuxt dev
pnpm generate    # production: nuxt generate; Laravel serves .output/public
```

`pnpm build` (`nuxt build`) fails on purpose: Laravel serves the static output of `nuxt generate`, not a Node server.

Start the Laravel app in `../go` or `../rust` as well, and open its origin, not `nuxt dev`'s.
