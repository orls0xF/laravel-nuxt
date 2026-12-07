package nuxt

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"os"
	"strings"

	"go.laravel.com/web"
)

// hotFile is what the Nuxt module writes while nuxt dev runs.
type hotFile struct {
	// URL is the address of nuxt dev, such as http://localhost:3000.
	URL string `json:"url"`
	// Assets is the path of Nuxt's build assets, such as /_nuxt/.
	Assets string `json:"assets"`
}

// hot returns the hot file, when the application is in debug mode and nuxt
// dev runs.
func (a *App) hot() (hotFile, bool) {
	var hot hotFile
	if a.hotFile == "" {
		return hot, false
	}
	data, err := os.ReadFile(a.hotFile)
	if err != nil || json.Unmarshal(data, &hot) != nil || hot.URL == "" {
		return hot, false
	}

	return hot, true
}

// devKey is the context key of a request's [*devRequest].
type devKey struct{}

// devRequest is what the fallback route needs from the middleware in
// development.
type devRequest struct {
	hot  hotFile
	body *replay
	// proxied is set when the fallback route proxied the request, so its
	// response is nuxt dev's own, even a 404.
	proxied bool
}

// develop runs the application, and sends the request to nuxt dev when the
// application answers 404, for Nuxt's server routes. nuxt dev's answer
// replaces the 404, unless it is a 404 too. A browser opening a page keeps
// the 404, as in production, where there is no nuxt dev.
func (a *App) develop(r *web.Request, next web.Next, hot hotFile) *web.Response {
	dev := &devRequest{hot: hot, body: record(r.Request)}
	res := next(r.WithContext(context.WithValue(r.Context(), devKey{}, dev)))
	if res.Status != http.StatusNotFound || dev.proxied || isNavigation(r) {
		return res
	}

	upstream, err := a.send(r, hot, dev.body.again())
	if err != nil {
		return res
	}
	if upstream.StatusCode == http.StatusNotFound {
		upstream.Body.Close()
		return res
	}

	return respond(upstream, hot)
}

// replay records what is read of a request's body, so that the body can be
// sent again.
type replay struct {
	body io.ReadCloser
	read bytes.Buffer
}

// record makes hr's body one that can be sent again, or returns nil when
// hr has no body.
func record(hr *http.Request) *replay {
	if hr.Body == nil || hr.Body == http.NoBody {
		return nil
	}
	body := &replay{body: hr.Body}
	hr.Body = body

	return body
}

// Read reads from the body, recording what it read.
func (b *replay) Read(p []byte) (int, error) {
	n, err := b.body.Read(p)
	b.read.Write(p[:n])

	return n, err
}

// Close closes the body.
func (b *replay) Close() error {
	return b.body.Close()
}

// again returns the whole body: what was read of it, then the rest.
func (b *replay) again() io.Reader {
	if b == nil {
		return nil
	}

	return io.MultiReader(bytes.NewReader(b.read.Bytes()), b.body)
}

// isNavigation reports whether r is a browser opening a page, rather than a
// script fetching something.
func isNavigation(r *web.Request) bool {
	if mode := r.Header.Get("Sec-Fetch-Mode"); mode != "" {
		return mode == "navigate"
	}

	return strings.HasPrefix(r.Header.Get("Accept"), "text/html")
}
