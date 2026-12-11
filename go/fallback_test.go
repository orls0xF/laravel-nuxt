package nuxt_test

import (
	"net/http"
	"strconv"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

type user struct {
	ID int64
}

func (u user) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u user) AuthPassword() string      { return "" }
func (u user) AuthRememberToken() string { return "" }

// newAppRoutingPages returns a client of an application without the
// package's fallback, whose web routes, with the session, serve
// /app/dashboard to logged-in users only, and /login.
func newAppRoutingPages(t *testing.T, root string, debug bool) *laraveltest.Client {
	t.Helper()

	frontend := serve(root, func(cfg *nuxt.Config) {
		cfg.Prefix = "/app"
		cfg.Fallback = false
	})

	return start(t, debug, laravel.Options{
		Packages: []laravel.Package{frontend},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[user]{})
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/login", func(*web.Request) *web.Response {
					return web.Text("the login page")
				}).Name("login")
				route.Middleware(auth.Authenticate{}).Get("/app/dashboard", nuxt.Pages)
			},
		},
	})
}

func TestTheAppRoutesPagesBehindItsMiddleware(t *testing.T) {
	client := newAppRoutingPages(t, newProject(t), false)

	client.Get("/app/dashboard").AssertRedirect("/login").AssertSee("the login page")
	client.ActingAs(&user{ID: 1}).Get("/app/dashboard").
		AssertOK().
		AssertCookiePresent("laravel_session").
		AssertSee("<p>dashboard</p>").
		AssertHeader("Cache-Control", "no-cache").
		AssertHeader("Content-Type", "text/html; charset=utf-8")
	client.Get("/app/_nuxt/entry.js").AssertOK().AssertSee("entry")
}

func TestWithoutTheFallbackUnknownPathsAreTheAppsNotFound(t *testing.T) {
	client := start(t, false, laravel.Options{
		Packages: []laravel.Package{serve(newProject(t), func(cfg *nuxt.Config) { cfg.Fallback = false })},
	})

	client.Get("/").AssertNotFound().AssertDontSee("home")
	client.Get("/dashboard").AssertNotFound().AssertDontSee("dashboard")
	client.Get("/unknown").AssertNotFound().AssertDontSee("shell")
	client.Get("/_nuxt/entry.js").AssertOK().AssertSee("entry")
}

func TestPagesOutsideThePrefixAreNotFoundOnTheAppsRoutes(t *testing.T) {
	frontend := serve(newProject(t), func(cfg *nuxt.Config) {
		cfg.Prefix = "/app"
		cfg.Fallback = false
	})
	client := start(t, false, laravel.Options{
		Packages: []laravel.Package{frontend},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/dashboard", nuxt.Pages)
			},
		},
	})

	client.Get("/dashboard").AssertNotFound().AssertDontSee("dashboard")
}

func TestInDevelopmentTheAppsRoutesProxyNuxtDev(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := newAppRoutingPages(t, root, true)

	client.Get("/app/dashboard").AssertRedirect("/login").AssertSee("the login page")
	client.ActingAs(&user{ID: 1}).Get("/app/dashboard?x=1").
		AssertOK().
		AssertSee("GET /app/dashboard?x=1").
		AssertHeader("Set-Cookie", "nuxt=1")
}

func TestInDevelopmentTheAppsRoutesProxyAnyMethod(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	frontend := serve(root, func(cfg *nuxt.Config) { cfg.Fallback = false })
	client := start(t, true, laravel.Options{
		Packages: []laravel.Package{frontend},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/nuxt", nuxt.Pages)
			},
		},
	})

	client.Post("/api/nuxt", map[string][]string{"name": {"Taylor"}}).
		AssertStatus(http.StatusOK).
		AssertSee("POST /api/nuxt").
		AssertSee("body=name=Taylor")
}

func TestInDevelopmentPagesTheAppDidntRouteAreNotFoundAsInProduction(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := start(t, true, laravel.Options{
		Packages: []laravel.Package{serve(root, func(cfg *nuxt.Config) { cfg.Fallback = false })},
	})

	// A browser opening a page keeps Laravel's 404
	client.WithHeader("Sec-Fetch-Mode", "navigate").Get("/settings").AssertNotFound().AssertDontSee("GET /settings")
	client.WithHeader("Accept", "text/html,application/xhtml+xml").Get("/settings").AssertNotFound()
	// A script's request still reaches nuxt dev, for Nuxt's server routes
	client.WithHeader("Sec-Fetch-Mode", "cors").Get("/settings").AssertOK().AssertSee("GET /settings")
}

// With the package's fallback off, an application's own fallback can answer
// some paths itself and hand the rest to [nuxt.Pages].
func TestAnOwnFallbackCanHandThePagesToNuxt(t *testing.T) {
	client := start(t, false, laravel.Options{
		Packages: []laravel.Package{serve(newProject(t), func(cfg *nuxt.Config) { cfg.Fallback = false })},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Fallback(func(r *web.Request) *web.Response {
					if r.URL.Path == "/old-page" {
						return web.Redirect("/dashboard")
					}

					return nuxt.Pages(r)
				})
			},
		},
	})

	client.Get("/old-page").AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertSee("dashboard")
	client.WithHeader("Sec-Fetch-Mode", "navigate").Get("/settings").AssertOK().AssertSee("shell")
	client.WithHeader("Sec-Fetch-Mode", "cors").Get("/typo").AssertNotFound()
	client.Get("/_nuxt/entry.js").AssertOK()
}
