# Deploying

```sh
cd resources/nuxt && pnpm install && pnpm exec nuxt generate
```

Build with `nuxt generate`, not `nuxt build`: the module stops `nuxt build`, whose output is a Node server that Laravel doesn't run. Ship `resources/nuxt/.output/public` at that same path inside the app's directory, the one that holds `public/` and `storage/`, and set `APP_DEBUG=false`. The package reads the output from disk, relative to the app's base path, so start the binary from the app's directory or set `APP_BASE_PATH`. Outside debug mode the output's files are listed once (by Laravel Go at startup, by Laravel Rust on the first request), so restart the app after each build. Node is needed to build, not to serve.
