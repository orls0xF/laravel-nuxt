# Laravel Go example

The smallest Laravel Go app serving [the example Nuxt app](../nuxt) with [laravel-nuxt](../../go), which `go.mod` takes from this repository. `.env.example` sets `NUXT_PATH=../nuxt`.

```sh
pnpm install                                     # at the repository root, for ../nuxt
cp .env.example .env && go run . key:generate
go run .
```

Then open the address it prints (http://127.0.0.1:8000 by default).

- **Development** (the default `.env`): run `pnpm dev` in `../nuxt`, with `APP_DEBUG=true` in `.env`.
- **Production:** build the Nuxt app with `pnpm generate` (`nuxt generate`) in `../nuxt` and set `APP_DEBUG=false` in `.env`.

`main.go` registers the package with `nuxt.New()` and holds the one route that the Nuxt app's `/dashboard` fetches, `GET /api/hello`. It is a web route, so it has the session.
