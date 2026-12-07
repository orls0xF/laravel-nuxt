package nuxt_test

import (
	"encoding/json/v2"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	nuxt "github.com/orls0xF/laravel-nuxt/go"
)

// newApp returns a client of an application that installs the package,
// serving the Nuxt project at root.
func newApp(t *testing.T, root string, debug bool, options laravel.Options) *laraveltest.Client {
	t.Helper()

	options.Packages = append(options.Packages, nuxt.New())

	return start(t, root, debug, options, nil)
}

// start returns a client of an application with options, whose environment
// points NUXT_PATH at root and has env's variables too.
func start(t *testing.T, root string, debug bool, options laravel.Options, env map[string]string) *laraveltest.Client {
	t.Helper()

	vars := map[string]string{"APP_DEBUG": "false", "NUXT_PATH": root}
	if debug {
		vars["APP_DEBUG"] = "true"
	}
	maps.Copy(vars, env)

	return laraveltest.New(t, options, laraveltest.Env(vars))
}

// newProject returns the directory of a generated Nuxt project, with a file
// beside its output that no request may reach.
func newProject(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	files := map[string]string{
		".output/secret.txt":                      "the secret",
		".output/public/index.html":               "<p>home</p>",
		".output/public/200.html":                 "<p>shell</p>",
		".output/public/dashboard/index.html":     "<p>dashboard</p>",
		".output/public/about.html":               "<p>about</p>",
		".output/public/robots.txt":               "User-agent: *",
		".output/public/_payload.json":            "{}",
		".output/public/_nuxt/entry.js":           "console.log('entry')",
		".output/public/_nuxt/entry.css":          "body{}",
		".output/public/_nuxt/builds/latest.json": `{"id":"1"}`,
		".output/public/_nuxt/builds/meta/1.json": `{"id":"1"}`,
	}
	for name, content := range files {
		write(t, filepath.Join(root, name), content)
	}

	return root
}

// startNuxtDev starts a fake nuxt dev with handler, and writes the hot file
// of the project at root that points at it.
func startNuxtDev(t *testing.T, root string, handler http.HandlerFunc) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	hot, err := json.Marshal(map[string]string{"url": server.URL, "assets": "/_nuxt/"})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, ".nuxt", "laravel-hot"), string(hot))

	return server
}

func write(t *testing.T, file, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
