package nuxt_test

import (
	"fmt"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

// newPrefixedApp returns a client of an application that serves the Nuxt
// project at root under prefix.
func newPrefixedApp(t *testing.T, root string, debug bool, prefix string, options laravel.Options) *laraveltest.Client {
	t.Helper()

	options.Packages = append(options.Packages, serve(root, func(cfg *nuxt.Config) { cfg.Prefix = prefix }))

	return start(t, debug, options)
}

func TestThePrefixMayHaveSlashesOrNot(t *testing.T) {
	for _, prefix := range []string{"app", "/app", "/app/", "app/"} {
		t.Run(prefix, func(t *testing.T) {
			client := newPrefixedApp(t, newProject(t), false, prefix, laravel.Options{})

			client.Get("/app/").AssertOK().AssertSee("home")
			client.Get("/app/_nuxt/entry.js").AssertOK().AssertSee("entry")
			client.Get("/_nuxt/entry.js").AssertNotFound()
		})
	}
}

func TestAssetsUnderThePrefixHaveNitrosCacheHeaders(t *testing.T) {
	client := newPrefixedApp(t, newProject(t), false, "/app", laravel.Options{})

	for path, cache := range map[string]string{
		"/app/_nuxt/builds/meta/1.json": "public, max-age=31536000, immutable",
		"/app/_nuxt/builds/latest.json": "public, max-age=1, immutable",
		"/app/_nuxt/entry.js":           "public, max-age=31536000, immutable",
		"/app/_payload.json":            "no-cache",
		"/app/robots.txt":               "no-cache",
	} {
		t.Run(path, func(t *testing.T) {
			client.Get(path).AssertOK().AssertHeader("Cache-Control", cache)
		})
	}
}

func TestPagesUnderThePrefix(t *testing.T) {
	client := newPrefixedApp(t, newProject(t), false, "/app", laravel.Options{}).WithHeader("Sec-Fetch-Mode", "navigate")

	for path, want := range map[string]string{
		"/app":               "home",
		"/app/":              "home",
		"/app/index.html":    "home",
		"/app/dashboard":     "dashboard",
		"/app/dashboard/":    "dashboard",
		"/app/about.html":    "about",
		"/app/unknown":       "shell",
		"/app/settings/x":    "shell",
		"/app/_nuxt/missing": "",
		"/app/_nuxt/x/y.js":  "",
	} {
		t.Run(path, func(t *testing.T) {
			if want == "" {
				client.Get(path).AssertNotFound().AssertDontSee("shell")
				return
			}
			client.Get(path).
				AssertOK().
				AssertSee(want).
				AssertHeader("Cache-Control", "no-cache").
				AssertCookieMissing("laravel_session")
		})
	}
}

func TestNothingOutsideThePrefixIsNuxts(t *testing.T) {
	client := newPrefixedApp(t, newProject(t), false, "/app", laravel.Options{})

	for _, path := range []string{"/", "/_nuxt/entry.js", "/robots.txt", "/dashboard", "/other", "/application", "/application/_nuxt/entry.js"} {
		t.Run(path, func(t *testing.T) {
			client.Get(path).
				AssertNotFound().
				AssertDontSee("home").
				AssertDontSee("entry").
				AssertDontSee("dashboard").
				AssertDontSee("shell")
		})
	}
}

func TestAPrefixOfManySegments(t *testing.T) {
	client := newPrefixedApp(t, newProject(t), false, "/apps/admin/", laravel.Options{})

	client.Get("/apps/admin").AssertOK().AssertSee("home")
	client.Get("/apps/admin/dashboard").AssertOK().AssertSee("dashboard")
	client.Get("/apps/admin/_nuxt/entry.js").AssertOK().AssertSee("entry")
	client.Get("/apps/dashboard").AssertNotFound()
}

// Under a prefix, the package's fallback leaves the rest of the paths to
// the application's own.
func TestTheAppsWebFallbackAnswersOutsideThePrefix(t *testing.T) {
	client := newPrefixedApp(t, newProject(t), false, "/app", laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Fallback(func(r *web.Request) *web.Response {
					return web.Text(fmt.Sprintf("the app's fallback for %s", r.URL.Path))
				})
			},
		},
	})

	client.Get("/dashboard").AssertOK().AssertSee("the app's fallback for /dashboard")
	client.Get("/app/dashboard").AssertOK().AssertSee("<p>dashboard</p>").AssertDontSee("the app's fallback")
	client.WithHeader("Sec-Fetch-Mode", "navigate").Get("/app/unknown").AssertOK().AssertSee("shell")
}

func TestNuxtDevGetsThePathWithItsPrefix(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := newPrefixedApp(t, root, true, "/app", laravel.Options{})

	client.Get("/app/dashboard?x=1").AssertOK().AssertSee("GET /app/dashboard?x=1")
	client.Get("/app").AssertOK().AssertSee("GET /app\n")
}

func TestInDevelopmentLaravels404sOutsideThePrefixGoToNuxtDev(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := newPrefixedApp(t, root, true, "/app", laravel.Options{})

	client.Get("/api/missing").AssertOK().AssertSee("GET /api/missing")
	client.WithHeader("Sec-Fetch-Mode", "navigate").Get("/dashboard").AssertNotFound().AssertDontSee("GET /dashboard")
}

func TestAPrefixedRequestForDataIsNotFound(t *testing.T) {
	client := newPrefixedApp(t, newProject(t), false, "/app", laravel.Options{})

	client.GetJSON("/app/missing").AssertStatus(http.StatusNotFound).AssertDontSee("shell")
}
