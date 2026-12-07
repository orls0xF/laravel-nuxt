package nuxt

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// proxy answers r with nuxt dev's answer to it, sending body as its body.
func (a *App) proxy(r *web.Request, hot hotFile, body io.Reader) *web.Response {
	upstream, err := a.send(r, hot, body)
	if err != nil {
		err = fmt.Errorf("nuxt: nuxt dev doesn't answer at %s; start it, or delete %s: %w", hot.URL, a.hotFile, err)
		return web.Fail(&web.Error{Status: http.StatusBadGateway, Err: err})
	}

	return respond(upstream, hot)
}

// send sends r to nuxt dev with body as its body, and returns nuxt dev's
// response.
func (a *App) send(r *web.Request, hot hotFile, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(r, r.Method, hot.URL+r.URL.RequestURI(), body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = r.ContentLength
	}

	req.Header = r.Header.Clone()
	dropHopByHop(req.Header)
	// The client then asks for gzip and decompresses it, so that HTML
	// arrives as text to rewrite.
	req.Header.Del("Accept-Encoding")
	req.Header.Set("X-Forwarded-For", r.IP())
	req.Header.Set("X-Forwarded-Host", r.Host)
	proto := "http"
	if r.IsSecure() {
		proto = "https"
	}
	req.Header.Set("X-Forwarded-Proto", proto)

	return a.client.Do(req)
}

// respond turns nuxt dev's response into Laravel's, streaming its body. In
// HTML, the URLs of nuxt dev's assets become absolute, so the browser loads
// them, and the HMR socket, straight from nuxt dev.
func respond(upstream *http.Response, hot hotFile) *web.Response {
	header := upstream.Header.Clone()
	dropHopByHop(header)

	if kind, _, _ := mime.ParseMediaType(header.Get("Content-Type")); kind == "text/html" {
		defer upstream.Body.Close()
		html, err := io.ReadAll(upstream.Body)
		if err != nil {
			return web.Fail(&web.Error{Status: http.StatusBadGateway, Err: err})
		}
		header.Del("Content-Length")

		return &web.Response{Status: upstream.StatusCode, Header: header, Body: []byte(rewrite(string(html), hot))}
	}

	res := web.Stream(func(w io.Writer) error {
		defer upstream.Body.Close()
		_, err := io.Copy(w, upstream.Body)

		return err
	})
	res.Status = upstream.StatusCode
	res.Header.Del("Content-Type")
	for name, values := range header {
		res.Header[name] = values
	}

	return res
}

// rewrite returns html with each src and href attribute that starts with
// nuxt dev's assets path pointing at nuxt dev itself.
func rewrite(html string, hot hotFile) string {
	var pairs []string
	for _, attribute := range []string{`src="`, `src='`, `href="`, `href='`} {
		pairs = append(pairs, attribute+hot.Assets, attribute+hot.URL+hot.Assets)
	}

	return strings.NewReplacer(pairs...).Replace(html)
}

// dropHopByHop removes the headers that concern only one connection, such
// as Connection and the headers it names.
func dropHopByHop(header http.Header) {
	for _, names := range header.Values("Connection") {
		for name := range strings.SplitSeq(names, ",") {
			header.Del(strings.TrimSpace(name))
		}
	}
	for _, name := range []string{"Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Proxy-Connection", "Te", "Trailer", "Transfer-Encoding", "Upgrade"} {
		header.Del(name)
	}
}
