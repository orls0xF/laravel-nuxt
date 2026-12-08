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

Your Nuxt app, served by [Laravel Go](https://laravel.com/go/docs). Setup and recipes are in the [main README](https://github.com/orls0xF/laravel-nuxt#readme).

## Install

The package needs the [`@orls0xf/laravel-nuxt`](https://github.com/orls0xF/laravel-nuxt/tree/main/nuxt#readme) module in your Nuxt app.

```shell
go get github.com/orls0xF/laravel-nuxt/go
```

`bootstrap/app.go` registers the package:

```go
import nuxt "github.com/orls0xF/laravel-nuxt/go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{nuxt.New()},
		// ...
	}
}
```

## Configuration

The settings come from the environment, or from code through `nuxt.New`:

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

With `Fallback` off, page routes point at `nuxt.Pages`, as in [Routing pages yourself](https://github.com/orls0xF/laravel-nuxt#routing-pages-yourself).

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/go/LICENSE)

[license-src]: https://img.shields.io/badge/license-MIT-28CF8D?style=flat&colorA=18181B
[license-href]: https://github.com/orls0xF/laravel-nuxt/blob/main/go/LICENSE
[reference-src]: https://pkg.go.dev/badge/github.com/orls0xF/laravel-nuxt/go.svg
[reference-href]: https://pkg.go.dev/github.com/orls0xF/laravel-nuxt/go
