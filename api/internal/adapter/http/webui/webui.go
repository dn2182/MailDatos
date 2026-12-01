// Package webui serves the compiled admin panel (www/ build output).
// The dist/ directory is filled by `make build-ui`; in dev, Vite serves the UI
// directly and this package only answers with a hint.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

var (
	uiFS       fs.FS
	fileServer http.Handler
)

func init() {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return
	}
	if _, err := fs.Stat(sub, "index.html"); err == nil {
		uiFS = sub
		fileServer = http.FileServer(http.FS(sub))
	}
}

// Serve serves the built SPA. Real asset paths are served directly; any other
// path falls back to index.html so client-side routes (/login, /domains, …)
// resolve on a fresh load or refresh.
func Serve(w http.ResponseWriter, r *http.Request) {
	if fileServer == nil {
		http.Error(w, "UI not built — run `make build` (dev: use vite on :5173)",
			http.StatusNotFound)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	if path != "" {
		if _, err := fs.Stat(uiFS, path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}
	}

	index, err := fs.ReadFile(uiFS, "index.html")
	if err != nil {
		http.Error(w, "index.html missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(index)
}
