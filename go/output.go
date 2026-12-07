package nuxt

import (
	"errors"
	"io/fs"
	"mime"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// output is the directory that nuxt generate writes, .output/public.
type output struct {
	dir string
	// files lists the output's files by their slash-separated name, or is
	// nil when each lookup checks the disk, as in debug mode.
	files map[string]bool
}

// newOutput returns the output in dir. With list, its files are listed
// once, now: a missing directory lists no files, so the application still
// starts before the first build.
func newOutput(dir string, list bool) (*output, error) {
	out := &output{dir: dir}
	if !list {
		return out, nil
	}

	out.files = map[string]bool{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() {
			out.files[name] = true
		}

		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}

	return out, err
}

// file returns the path on disk of the output's file name, if there is one.
func (o *output) file(name string) (string, bool) {
	if name == "" {
		return "", false
	}

	file := filepath.Join(o.dir, filepath.FromSlash(name))
	if o.files != nil {
		return file, o.files[name]
	}
	info, err := os.Stat(file)

	return file, err == nil && info.Mode().IsRegular()
}

// clean returns the output's name for a request's percent-decoded path,
// split on slashes and backslashes, without its ".", ".." and empty
// segments, so it never leaves the output.
func clean(urlPath string) string {
	var kept []string
	for segment := range strings.SplitSeq(strings.ReplaceAll(urlPath, "\\", "/"), "/") {
		if segment != "" && segment != "." && segment != ".." {
			kept = append(kept, segment)
		}
	}

	return strings.Join(kept, "/")
}

// isHTML reports whether name is a page rather than an asset.
func isHTML(name string) bool {
	return path.Ext(name) == ".html"
}

// cacheControl returns the Cache-Control header of the output's file name,
// as Nitro sets it.
func cacheControl(name string) string {
	switch {
	case strings.HasPrefix(name, "_nuxt/builds/meta/"):
		return "public, max-age=31536000, immutable"
	case strings.HasPrefix(name, "_nuxt/builds/"):
		return "public, max-age=1, immutable"
	case strings.HasPrefix(name, "_nuxt/"):
		return "public, max-age=31536000, immutable"
	}

	return "no-cache"
}

// contentType returns the Content-Type of the output's file name, from its
// extension. It knows the files of a web app that the mime package may not,
// depending on the system.
func contentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".ico":
		return "image/x-icon"
	case ".map":
		return "application/json"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".webmanifest":
		return "application/manifest+json"
	case ".otf", ".ttf", ".woff", ".woff2":
		return "font/" + ext[1:]
	}
	if known := mime.TypeByExtension(ext); known != "" {
		return known
	}

	return "application/octet-stream"
}
