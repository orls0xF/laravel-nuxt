// Command bench serves bench/nuxt with laravel-nuxt, and the same JSON route
// that the Nitro setups serve from server/api/hello.ts.
package main

import (
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

type item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{nuxt.New(func(cfg *nuxt.Config) { cfg.Path = "../nuxt" })},
		Routes:   laravel.Routes{API: api},
	})
}

func api(route *routing.Router, _ *config.Config) {
	route.Get("/hello", func(*web.Request) *web.Response {
		items := make([]item, 20)
		for i := range items {
			items[i] = item{ID: i + 1, Name: fmt.Sprintf("Item %d", i+1)}
		}

		return web.JSON(map[string]any{"message": "Hello", "items": items})
	})
}
