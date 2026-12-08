# Laravel Go example

The smallest Laravel Go app serving [the example Nuxt app](../nuxt) with [laravel-nuxt](../../go), which `go.mod` takes from this repository. `.env.example` sets `NUXT_PATH=../nuxt`.

```sh
pnpm install                                     # at the repository root, for ../nuxt
cp .env.example .env && go run . key:generate
go run .
```

The app is at the address it prints (http://127.0.0.1:8000 by default).

The default `.env` has `APP_DEBUG=true`, so the app proxies `pnpm dev` (`nuxt dev`) running in `../nuxt`. With `APP_DEBUG=false` it serves the build that `pnpm generate` (`nuxt generate`) writes in `../nuxt`.

`main.go` registers the package with `nuxt.New()` and holds the one route that the Nuxt app's `/dashboard` fetches, `GET /api/hello`. It is a web route, so it has the session.
