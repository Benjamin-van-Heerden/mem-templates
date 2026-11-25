// Package assets serves the browser files: built CSS, component and app JS, vendored libraries, fonts and images.
// They are embedded in the binary; in development they are read from disk so rebuilt CSS shows without a restart.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:css all:js all:vendor all:img
var files embed.FS

// versions maps each embedded file to a short hash of its content, computed once at start-up.
var versions = func() map[string]string {
	v := map[string]string{}
	fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error { //nolint:errcheck // embedded files cannot fail to walk
		if err == nil && !d.IsDir() {
			b, _ := files.ReadFile(path)
			sum := sha256.Sum256(b)
			v[path] = hex.EncodeToString(sum[:6])
		}
		return nil
	})
	return v
}()

// URL returns the address of an asset, with a content hash in the query so browsers may cache it for a year and
// still fetch a new version after a deploy. path is relative to assets/, for example "css/output.css".
func URL(path string) string {
	if v, ok := versions[path]; ok {
		return "/assets/" + path + "?v=" + v
	}
	return "/assets/" + path
}

// Handler serves /assets/. Versioned requests are cached immutably; in development everything comes from disk,
// uncached.
func Handler(development bool) http.Handler {
	fsys := http.FS(files)
	if development {
		fsys = http.Dir("assets")
	}
	server := http.StripPrefix("/assets/", http.FileServer(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/") || strings.HasSuffix(r.URL.Path, ".go") || strings.HasSuffix(r.URL.Path, "/SOURCES"):
			http.NotFound(w, r)
			return
		case development:
			w.Header().Set("Cache-Control", "no-store")
		case r.URL.Query().Get("v") != "":
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		default:
			w.Header().Set("Cache-Control", "no-cache")
		}
		server.ServeHTTP(w, r)
	})
}
