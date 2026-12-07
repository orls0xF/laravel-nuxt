package nuxt_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestAssetsHaveNitrosCacheHeaders(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	for path, want := range map[string]struct{ cache, kind string }{
		"/_nuxt/builds/meta/1.json": {"public, max-age=31536000, immutable", "application/json"},
		"/_nuxt/builds/latest.json": {"public, max-age=1, immutable", "application/json"},
		"/_nuxt/entry.js":           {"public, max-age=31536000, immutable", "text/javascript; charset=utf-8"},
		"/_nuxt/entry.css":          {"public, max-age=31536000, immutable", "text/css; charset=utf-8"},
		"/_payload.json":            {"no-cache", "application/json"},
		"/robots.txt":               {"no-cache", "text/plain; charset=utf-8"},
	} {
		t.Run(path, func(t *testing.T) {
			client.Get(path).
				AssertOK().
				AssertHeader("Cache-Control", want.cache).
				AssertHeader("Content-Type", want.kind)
		})
	}
}

func TestAssetsAnswerHead(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	client.Head("/_nuxt/entry.js").AssertOK().AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
}

func TestPages(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{}).WithHeader("Sec-Fetch-Mode", "navigate")

	for path, want := range map[string]string{
		"/":                     "home",
		"/index.html":           "home",
		"/about.html":           "about",
		"/dashboard":            "dashboard",
		"/dashboard/":           "dashboard",
		"/dashboard/index.html": "dashboard",
		"/settings/profile":     "shell",
	} {
		t.Run(path, func(t *testing.T) {
			client.Get(path).
				AssertOK().
				AssertSee(want).
				AssertHeader("Cache-Control", "no-cache").
				AssertHeader("Content-Type", "text/html; charset=utf-8").
				AssertCookieMissing("laravel_session")
		})
	}
}

func TestAMissingAssetIsNotFoundRatherThanTheShell(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	client.Get("/_nuxt/missing.js").AssertNotFound().AssertDontSee("shell")
	client.Get("/_nuxt/builds/meta/missing.json").AssertNotFound().AssertDontSee("shell")
}

func TestPagesAnswerOnlyGetAndHead(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	client.Head("/dashboard").AssertOK()
	client.Post("/dashboard", nil).AssertNotFound()
	client.Delete("/").AssertNotFound()
	client.PostJSON("/_nuxt/entry.js", map[string]string{}).AssertNotFound()
}

func TestRequestsForDataGetNotFoundRatherThanTheShell(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	client.WithHeader("Accept", "application/json").Get("/api/missing").AssertNotFound().AssertDontSee("shell")
	client.WithHeader("Accept", "text/html").Get("/api/missing").AssertOK().AssertSee("shell")
}

func TestOnlyABrowserOpeningAPageGetsTheShell(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	// $fetch('/typo'): a GET without a body sends neither JSON in Accept nor X-Requested-With
	fetch := client.WithHeader("Sec-Fetch-Mode", "cors").WithHeader("Accept", "*/*")
	fetch.Get("/typo").AssertNotFound().AssertDontSee("shell")
	client.WithHeader("Accept", "*/*").Get("/typo").AssertNotFound().AssertDontSee("shell")
	// A generated page is a file: any request gets it
	fetch.Get("/dashboard").AssertOK().AssertSee("dashboard")

	client.WithHeader("Sec-Fetch-Mode", "navigate").WithHeader("Accept", "*/*").Get("/typo").AssertOK().AssertSee("shell")
	client.WithHeader("Sec-Fetch-Mode", "navigate").WithHeader("Sec-Fetch-Dest", "iframe").Get("/settings").AssertOK().AssertSee("shell")
}

func TestPathsNeverLeaveTheOutput(t *testing.T) {
	// Outside debug mode, files are looked up in the list; in debug mode, on
	// the disk.
	t.Run("listed", func(t *testing.T) {
		testPathsNeverLeaveTheOutput(t, newApp(t, newProject(t), false, laravel.Options{}))
	})
	t.Run("on disk", func(t *testing.T) {
		testPathsNeverLeaveTheOutput(t, newApp(t, newProject(t), true, laravel.Options{}))
	})
}

func testPathsNeverLeaveTheOutput(t *testing.T, client *laraveltest.Client) {
	for _, path := range []string{
		"/../secret.txt",
		"/%2e%2e/secret.txt",
		"/_nuxt/%2e%2e/%2e%2e/secret.txt",
		"/%2e%2e%2fsecret.txt",
		"/_nuxt/..%2f..%2fsecret.txt",
		"/..%5csecret.txt",
		"/_nuxt/..%5C..%5Csecret.txt",
	} {
		t.Run(path, func(t *testing.T) {
			client.Do(httptest.NewRequest(http.MethodGet, path, nil)).AssertDontSee("the secret")
		})
	}
}

func TestPathsAreCleaned(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{})

	client.Get("/_nuxt/./entry.js").AssertOK().AssertSee("entry")
	client.Get("//_nuxt//entry.js").AssertOK().AssertSee("entry")
	client.Do(httptest.NewRequest(http.MethodGet, "/../_nuxt/entry.js", nil)).AssertOK().AssertSee("entry")
	// Dropped rather than resolved, so this is x/_nuxt/entry.js
	page := httptest.NewRequest(http.MethodGet, "/x/../_nuxt/entry.js", nil)
	page.Header.Set("Sec-Fetch-Mode", "navigate")
	client.Do(page).AssertOK().AssertSee("shell")
	client.Get("/%5fnuxt/entry.js").AssertOK().AssertSee("entry")
	// A backslash separates segments too, as in the Rust crate
	client.Get("/_nuxt%5Centry.js").AssertOK().AssertSee("entry")
	client.Get("/_nuxt%5c.%5c%5Centry.js").AssertOK().AssertSee("entry")
}

func TestTheOutputIsListedOnceOutsideDebugMode(t *testing.T) {
	root := newProject(t)
	client := newApp(t, root, false, laravel.Options{})

	write(t, root+"/.output/public/_nuxt/later.js", "later")

	client.Get("/_nuxt/later.js").AssertNotFound()
}

func TestDebugModeWithoutNuxtDevServesTheOutputAsItIsNow(t *testing.T) {
	root := newProject(t)
	client := newApp(t, root, true, laravel.Options{})

	write(t, root+"/.output/public/_nuxt/later.js", "later")

	client.Get("/_nuxt/later.js").AssertOK().AssertSee("later")
	client.Get("/dashboard").AssertOK().AssertSee("dashboard")
}

func TestAnAppWithoutAnOutputStillStarts(t *testing.T) {
	client := newApp(t, t.TempDir(), false, laravel.Options{})

	client.Get("/").AssertNotFound()
}

func TestTheAppsRoutesComeFirst(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/hello", func(*web.Request) *web.Response {
					return web.JSON(map[string]string{"message": "hello"})
				})
			},
		},
	})

	client.Get("/api/hello").AssertOK().AssertJSON(map[string]string{"message": "hello"})
	client.Get("/api/missing").AssertNotFound().AssertDontSee("shell")
}

// The application's own web fallback is registered before the package's,
// so it wins: an application must remove it.
func TestAWebFallbackOfTheAppsOwnWins(t *testing.T) {
	client := newApp(t, newProject(t), false, laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Fallback(func(*web.Request) *web.Response {
					return web.Text("the app's fallback")
				})
			},
		},
	})

	client.Get("/dashboard").AssertOK().AssertSee("the app's fallback")
	client.Get("/_nuxt/entry.js").AssertOK().AssertSee("entry")
}
