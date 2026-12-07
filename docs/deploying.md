# Deploying

Build the Nuxt app with `nuxt generate`:

```sh
cd resources/nuxt && pnpm install && pnpm exec nuxt generate
```

Then deploy the app as you normally would, with three additions:

1. Ship `resources/nuxt/.output/public` at the same path inside the app's directory, the one that holds `public/` and `storage/`. The package reads it from disk, relative to the app's base path, so start the binary from the app's directory or set `APP_BASE_PATH`.
2. Set `APP_DEBUG=false`.
3. Restart the app after every new build. Outside debug mode the package lists the build's files only once: Laravel Go at startup, and Laravel Rust on the first request.

You need Node to build the frontend, but not to serve it. `nuxt build` won't work here: the module stops it on purpose, because its output is a Node server that Laravel doesn't run.
