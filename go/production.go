package nuxt

import (
	laravel "go.laravel.com"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// asset answers a GET or HEAD request under the prefix for a file of the
// output that isn't a page with that file. Anything else goes on to the
// application.
func (a *App) asset(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return next(r)
	}

	name, ok := a.name(r.URL.Path)
	if !ok {
		return next(r)
	}
	file, ok := a.output.file(name)
	if !ok || isHTML(name) {
		return next(r)
	}

	return serve(file, name)
}

// Pages answers a request for a page of the Nuxt app: it proxies nuxt dev in
// development, and otherwise answers with the generated page at the
// request's path or, to a browser opening a page, the SPA shell. It is the
// fallback route that the package adds, and the handler of the application's
// own routes to its pages when [Config.Fallback] is off, behind any
// middleware:
//
//	route.Middleware(auth.Authenticate{}).Get("/dashboard", nuxt.Pages)
//
// A request that expects JSON, or for a path outside the prefix, gets a 404,
// which in development the package's middleware still offers to nuxt dev. In
// production, so does a method other than GET or HEAD, and a script
// fetching a path with no generated page, such as a mistyped API route.
func Pages(r *web.Request) *web.Response {
	return laravel.ServicesOf[*App](r).pages(r)
}

// pages is [Pages], for the application that installed a.
func (a *App) pages(r *web.Request) *web.Response {
	name, ok := a.name(r.URL.Path)
	if !ok || r.ExpectsJSON() {
		return web.Abort(http.StatusNotFound)
	}
	if dev, ok := r.Value(devKey{}).(*devRequest); ok {
		dev.proxied = true
		return a.proxy(r, dev.hot, dev.body.again())
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Abort(http.StatusNotFound)
	}

	for _, candidate := range []string{name, strings.TrimPrefix(name+"/index.html", "/")} {
		if file, ok := a.output.file(candidate); ok {
			return serve(file, candidate)
		}
	}
	// The shell is for a browser opening a page: a script fetching a path
	// that doesn't exist, such as a mistyped API route, gets a 404.
	if name == "_nuxt" || strings.HasPrefix(name, "_nuxt/") || !isNavigation(r) {
		return web.Abort(http.StatusNotFound)
	}
	if file, ok := a.output.file("200.html"); ok {
		return serve(file, "200.html")
	}

	return web.Abort(http.StatusNotFound)
}

// name returns the output's name for a request's percent-decoded path, which
// is the path cleaned, without the prefix, and whether the path is under the
// prefix. The output keeps its files at its root whatever the prefix.
func (a *App) name(urlPath string) (string, bool) {
	name := clean(urlPath)
	switch {
	case a.prefix == "":
		return name, true
	case name == a.prefix:
		return "", true
	}

	return strings.CutPrefix(name, a.prefix+"/")
}

// serve answers with the output's file name, found at file on disk.
func serve(file, name string) *web.Response {
	return web.File(file).
		WithHeader("Content-Type", contentType(name)).
		WithHeader("Cache-Control", cacheControl(name))
}
