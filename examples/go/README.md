# Laravel Go example

The smallest Laravel Go app serving [the example Nuxt app](../nuxt) with [laravel-nuxt](../../go), which `go.mod` takes from this repository.

```sh
pnpm install                                     # at the repository root, for ../nuxt
cp .env.example .env && go run . key:generate
go run .
```

The app is at the address it prints (http://127.0.0.1:8000 by default).

`main.go` points the package at `../nuxt` and holds `GET /api/hello`, which `/dashboard` fetches.
