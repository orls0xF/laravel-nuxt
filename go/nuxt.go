// Package nuxt serves a Nuxt app from a Laravel Go application, on the same
// origin as the application's routes: the static output of nuxt generate in
// production, and a proxy to nuxt dev in development.
//
// Install it with laravel.Options.Packages:
//
//	Packages: []laravel.Package{nuxt.New()},
//
// With [Config.Fallback] off, the application routes pages to [Pages]
// itself, behind the middleware it chooses.
package nuxt

import (
	"net/http"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Config is the package's settings.
type Config struct {
	// Path is the Nuxt project's directory, absolute or relative to the
	// application's base path. NUXT_PATH sets it, and it defaults to
	// resources/nuxt.
	Path string
	// Prefix is Nuxt's app.baseURL, such as /app: the package serves the
	// Nuxt app only under it. NUXT_PREFIX sets it, and it defaults to /.
	Prefix string
	// Fallback is whether the package registers the pages route, as a
	// fallback under the prefix. NUXT_FALLBACK sets it, and it defaults to
	// true. Without it, the application routes pages to [Pages] itself.
	Fallback bool
}

// App serves a Nuxt app. Install it with laravel.Options.Packages.
type App struct {
	configure []func(cfg *Config)

	// prefix is the prefix without its slashes, or "" for /.
	prefix string
	// output is the generated app that production serves.
	output *output
	// hotFile is where nuxt dev says it runs, or "" outside debug mode,
	// where nuxt dev is never used.
	hotFile string
	// client sends requests to nuxt dev.
	client *http.Client
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment.
func New(configure ...func(cfg *Config)) *App {
	return &App{configure: configure}
}

// Register installs the package in an application: a global middleware
// that serves the output's assets (or, in development, sends Laravel's 404s
// to nuxt dev), and, unless [Config.Fallback] is off, [Pages] as a
// fallback route under the prefix, outside the web group, so without the
// session, the CSRF check or any middleware the application appends there.
//
// A fallback of the application's own under the prefix, such as the one in
// routes/web.go when the prefix is /, is registered first, so it wins:
// remove it.
func (a *App) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Path:     env.String("NUXT_PATH", "resources/nuxt"),
		Prefix:   env.String("NUXT_PREFIX", "/"),
		Fallback: env.Bool("NUXT_FALLBACK", true),
	}
	for _, change := range a.configure {
		change(&cfg)
	}
	a.prefix = clean(cfg.Prefix)

	root := cfg.Path
	if !filepath.IsAbs(root) {
		root = filepath.Join(app.Config().App.BasePath, root)
	}
	debug := app.Config().App.Debug

	output, err := newOutput(filepath.Join(root, ".output", "public"), !debug)
	if err != nil {
		return err
	}
	a.output = output
	if debug {
		a.hotFile = filepath.Join(root, ".nuxt", "laravel-hot")
		a.client = &http.Client{
			// The browser follows nuxt dev's redirects itself.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
	}

	app.Services(a)
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Append(middleware{a})
	})
	if cfg.Fallback {
		app.Bare(func(route *routing.Router, _ *config.Config) {
			fallback := route.Prefix(a.prefix).Fallback(a.pages)
			if debug {
				// nuxt dev may take long to compile a page the first time.
				fallback.Timeout(0)
			}
		})
	}

	return nil
}

// middleware runs before the session. In development, it sends Laravel's
// 404s to nuxt dev; otherwise, it serves the output's assets.
type middleware struct {
	app *App
}

// Handle serves r.
func (m middleware) Handle(r *web.Request, next web.Next) *web.Response {
	if hot, ok := m.app.hot(); ok {
		return m.app.develop(r, next, hot)
	}

	return m.app.asset(r, next)
}
