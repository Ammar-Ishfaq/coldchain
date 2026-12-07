package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var staticFiles embed.FS

// indexHTML holds the SPA index.html content
var indexHTML []byte

func init() {
	data, err := staticFiles.ReadFile("dist/index.html")
	if err != nil {
		// Fallback if dist/index.html is missing
		indexHTML = []byte(`<!DOCTYPE html><html><body>Dashboard not built</body></html>`)
	} else {
		indexHTML = data
	}
}

// IndexHTML returns the raw index.html bytes for SPA fallback
func IndexHTML() []byte {
	return indexHTML
}

// Handler returns an http.Handler that serves the embedded web dashboard
func Handler() http.Handler {
	// Strip the "dist" prefix from the embedded paths
	fsys, err := fs.Sub(staticFiles, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(fsys))
}
