package nuxt_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

// echo answers with what it received.
func echo(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Set-Cookie", "nuxt=1")
	w.Header().Set("Connection", "X-Hop")
	w.Header().Set("X-Hop", "1")
	fmt.Fprintf(w, "%s %s\nbody=%s\nfor=%s host=%s proto=%s\ncustom=%s hop=%s keep-alive=%s\n",
		r.Method, r.URL.RequestURI(), body,
		r.Header.Get("X-Forwarded-For"), r.Header.Get("X-Forwarded-Host"), r.Header.Get("X-Forwarded-Proto"),
		r.Header.Get("X-Custom"), r.Header.Get("X-Hop"), r.Header.Get("Keep-Alive"))
}

func TestPagesProxyNuxtDevWithAnyMethodAndBody(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := newApp(t, root, true, laravel.Options{})

	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			request := httptest.NewRequest(method, "http://app.test/api/_nuxt_icon/x?y=1", strings.NewReader("payload"))
			request.Header.Set("Content-Type", "application/octet-stream")
			request.Header.Set("X-Custom", "kept")
			request.Header.Set("Connection", "X-Hop")
			request.Header.Set("X-Hop", "dropped")
			request.Header.Set("Keep-Alive", "timeout=5")

			client.Do(request).
				AssertOK().
				AssertSee(method+" /api/_nuxt_icon/x?y=1").
				AssertSee("body=payload").
				AssertSee("for=192.0.2.1 host=app.test proto=http").
				AssertSee("custom=kept hop= keep-alive=\n").
				AssertHeader("Set-Cookie", "nuxt=1").
				AssertHeaderMissing("X-Hop")
		})
	}
}

func TestProxiedJSONAndFormsKeepTheirBody(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := newApp(t, root, true, laravel.Options{})

	client.PostJSON("/api/_auth/session", map[string]string{"name": "Taylor"}).AssertOK().AssertSee(`body={"name":"Taylor"}`)
	client.Post("/login", map[string][]string{"name": {"Taylor"}}).AssertOK().AssertSee("body=name=Taylor")
}

func TestAnHTMLPageLoadsItsAssetsStraightFromNuxtDev(t *testing.T) {
	root := newProject(t)
	nuxtDev := startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		fmt.Fprint(w, `<script type="module" src="/_nuxt/@vite/client"></script>`+
			`<link rel='stylesheet' href='/_nuxt/app.css'>`+
			`<a href="/_nuxtish">x</a><a href="/about">about</a><img src="https://cdn.test/_nuxt/x.png">`+
			`<p>/_nuxt/plain text</p>`)
	})
	client := newApp(t, root, true, laravel.Options{})

	client.Get("/").
		AssertOK().
		AssertSee(`src="` + nuxtDev.URL + `/_nuxt/@vite/client"`).
		AssertSee(`href='` + nuxtDev.URL + `/_nuxt/app.css'`).
		AssertSee(`<a href="/_nuxtish">`).
		AssertSee(`<a href="/about">`).
		AssertSee(`src="https://cdn.test/_nuxt/x.png"`).
		AssertSee(`<p>/_nuxt/plain text</p>`)
}

func TestNuxtDevsOwn404IsTheAnswer(t *testing.T) {
	root := newProject(t)
	var calls atomic.Int32
	startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "nuxt's 404 page")
	})
	client := newApp(t, root, true, laravel.Options{})

	client.Get("/missing").AssertNotFound().AssertSee("nuxt's 404 page")
	if got := calls.Load(); got != 1 {
		t.Fatalf("nuxt dev got %d requests, want 1", got)
	}
}

func TestNuxtDevDownIsABadGateway(t *testing.T) {
	root := newProject(t)
	nuxtDev := startNuxtDev(t, root, echo)
	nuxtDev.Close()
	client := newApp(t, root, true, laravel.Options{})

	client.Get("/dashboard").AssertStatus(http.StatusBadGateway)
}

// app returns options whose routes answer 404 after reading the body, and
// /api/hello.
func app() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/hello", func(*web.Request) *web.Response {
					return web.JSON(map[string]string{"message": "hello"})
				})
				route.Post("/users", func(r *web.Request) *web.Response {
					user, err := r.Bind[struct {
						Name string `json:"name"`
					}]()
					if err != nil || user.Name != "Taylor" {
						return web.Abort(http.StatusUnprocessableEntity)
					}

					return web.Abort(http.StatusNotFound)
				})
			},
		},
	}
}

func TestLaravels404GoesToNuxtDev(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, echo)
	client := newApp(t, root, true, app())

	client.Get("/api/missing?x=1").AssertOK().AssertSee("GET /api/missing?x=1")
	client.PostJSON("/api/users", map[string]string{"name": "Taylor"}).
		AssertOK().
		AssertSee(`POST /api/users`).
		AssertSee(`body={"name":"Taylor"}`)
}

func TestLaravels404StaysWhenNuxtDevAnswers404(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "nuxt's 404")
	})
	client := newApp(t, root, true, app())

	client.GetJSON("/api/missing").AssertNotFound().AssertDontSee("nuxt's 404").AssertJSONPath("message", "Not Found")
}

func TestRequestsForDataOutsideLaravelsRoutesAreLikeInProduction(t *testing.T) {
	root := newProject(t)
	startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/nuxt-route" {
			fmt.Fprint(w, `{"from":"nuxt"}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "nuxt's 404 page")
	})
	client := newApp(t, root, true, laravel.Options{})

	client.GetJSON("/missing").AssertNotFound().AssertDontSee("nuxt's 404 page").AssertJSONPath("message", "Not Found")
	client.GetJSON("/nuxt-route").AssertOK().AssertSee(`{"from":"nuxt"}`)
}

func TestOtherAnswersOfLaravelAreUntouched(t *testing.T) {
	root := newProject(t)
	var calls atomic.Int32
	startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		echo(w, r)
	})
	client := newApp(t, root, true, app())

	client.Get("/api/hello").AssertOK().AssertJSON(map[string]string{"message": "hello"})
	client.PostJSON("/api/users", map[string]string{"name": "Abigail"}).AssertUnprocessable()
	if got := calls.Load(); got != 0 {
		t.Fatalf("nuxt dev got %d requests, want 0", got)
	}
}

func TestOutsideDebugModeTheHotFileIsIgnored(t *testing.T) {
	root := newProject(t)
	var calls atomic.Int32
	startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		echo(w, r)
	})
	client := newApp(t, root, false, app())

	client.Get("/dashboard").AssertOK().AssertSee("dashboard")
	client.Get("/_nuxt/entry.js").AssertOK().AssertSee("entry")
	client.Get("/api/missing").AssertNotFound()
	if got := calls.Load(); got != 0 {
		t.Fatalf("nuxt dev got %d requests, want 0", got)
	}
}

func TestServerSentEventsStream(t *testing.T) {
	root := newProject(t)
	release := make(chan struct{})
	startNuxtDev(t, root, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		fmt.Fprint(w, "data: last\n\n")
	})
	server := httptest.NewServer(newHandler(t, root))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if kind := res.Header.Get("Content-Type"); kind != "text/event-stream" {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("Content-Type is %q: %d %s", kind, res.StatusCode, body)
	}

	lines := bufio.NewReader(res.Body)
	if line, err := lines.ReadString('\n'); err != nil || line != "data: first\n" {
		t.Fatalf("the first event didn't arrive before nuxt dev finished: %q, %v", line, err)
	}
	close(release)
	rest, err := io.ReadAll(lines)
	if err != nil || string(rest) != "\ndata: last\n\n" {
		t.Fatalf("the rest of the stream is %q, %v", rest, err)
	}
}

// newHandler returns an application in debug mode that serves the Nuxt
// project at root, for a real server.
func newHandler(t *testing.T, root string) http.Handler {
	t.Helper()

	application, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_DEBUG":      "true",
			"APP_ENV":        "local",
			"APP_KEY":        "base64:" + strings.Repeat("A", 43) + "=",
			"CACHE_STORE":    "memory",
			"SESSION_DRIVER": "memory",
			"NUXT_PATH":      root,
		}),
		Packages: []laravel.Package{nuxt.New()},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })

	return application
}
