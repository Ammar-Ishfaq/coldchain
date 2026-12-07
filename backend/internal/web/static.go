package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist/*
var staticFiles embed.FS

// Handler returns an http.Handler that serves the embedded web dashboard
func Handler() http.Handler {
	// Strip the "dist" prefix from the embedded paths
	fsys, err := fs.Sub(staticFiles, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(fsys))
}
