<p>
  <a href="https://github.com/orls0xF/laravel-nuxt">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo-dark.svg">
      <img src="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo.svg" alt="laravel-nuxt" width="265" height="48">
    </picture>
  </a>
</p>

# laravel-nuxt for Laravel Go

[![Go Reference][reference-src]][reference-href]
[![License][license-src]][license-href]

Laravel and Nuxt as one app: your [Laravel Go](https://laravel.com/go/docs) application serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app. Laravel's session cookie works as is, so there's no CORS and no second origin.

In production the package serves the output of `nuxt generate`, and in development it proxies `nuxt dev`. The [main README](https://github.com/orls0xF/laravel-nuxt#readme) explains how pages are rendered and walks through a full setup.

## Install

You need Go 1.27 and `go.laravel.com` v0.2.0, plus the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) module in your Nuxt app.

```shell
go get github.com/orls0xF/laravel-nuxt/go
```

Then register the package in `bootstrap/app.go`:

```go
import nuxt "github.com/orls0xF/laravel-nuxt/go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{nuxt.New()},
		// ...
	}
}
```

Your routes are checked before Nuxt's pages, so remove a starter's `/` route or your own fallback, or serve Nuxt under a prefix. The [Quick start](https://github.com/orls0xF/laravel-nuxt#quick-start) covers each option.

## Configuration

The package reads its settings from the environment, and you can change them in code with `nuxt.New`:

| Field | Env | Default |
|---|---|---|
| `Path` | `NUXT_PATH` | `resources/nuxt` |
| `Prefix` | `NUXT_PREFIX` | `/` |
| `Fallback` | `NUXT_FALLBACK` | `true` |

```go
nuxt.New(func(cfg *nuxt.Config) {
	cfg.Path = "frontend"
	cfg.Prefix = "/app"
})
```

The [configuration guide](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/configuration.md) explains what each one does. If you turn the fallback off, `nuxt.Pages` is the handler you route your pages to, as shown in [Routing pages yourself](https://github.com/orls0xF/laravel-nuxt/blob/main/docs/routing.md#routing-pages-yourself).

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/go/LICENSE)

[license-src]: https://img.shields.io/badge/license-MIT-28CF8D?style=flat&colorA=18181B
[license-href]: https://github.com/orls0xF/laravel-nuxt/blob/main/go/LICENSE
[reference-src]: https://pkg.go.dev/badge/github.com/orls0xF/laravel-nuxt/go.svg
[reference-href]: https://pkg.go.dev/github.com/orls0xF/laravel-nuxt/go
