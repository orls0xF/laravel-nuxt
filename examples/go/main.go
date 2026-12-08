// Command example serves the Nuxt app in ../nuxt, with a route it fetches,
// from Laravel Go.
package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

func main() {
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{nuxt.New(func(cfg *nuxt.Config) { cfg.Path = "../nuxt" })},
		Routes:   laravel.Routes{Web: routes},
	})
}

// routes holds the routes that the Nuxt app fetches. They are web routes,
// so they have the session.
func routes(route *routing.Router, _ *config.Config) {
	route.Get("/api/hello", func(*web.Request) *web.Response {
		return web.JSON(map[string]string{"message": "Hello from Laravel Go"})
	})
}
