//go:build webassets

// Package web provides GHQ's embedded browser interface when built with webassets.
package web

import (
	"bytes"
	"embed"
	"net/http"
	"path"
	"regexp"
	"time"
)

//go:embed dist/index.html dist/assets/*
var distribution embed.FS

var hashedAsset = regexp.MustCompile(`^/assets/[a-zA-Z0-9_-]+-[a-zA-Z0-9_-]{8}\.(?:css|js)$`)

// Handler serves the entry page and Vite's generated JS and CSS from the binary.
func Handler() http.Handler {
	return http.HandlerFunc(serveAsset)
}

func serveAsset(w http.ResponseWriter, r *http.Request) {
	requestPath := r.URL.Path
	var name, contentType string
	switch {
	case r.URL.RawPath != "":
		http.NotFound(w, r)
		return
	case requestPath == "/":
		name = "dist/index.html"
		contentType = "text/html; charset=utf-8"
	case hashedAsset.MatchString(requestPath):
		name = "dist" + requestPath
		contentType = "text/javascript; charset=utf-8"
		if path.Ext(name) == ".css" {
			contentType = "text/css; charset=utf-8"
		}
	default:
		http.NotFound(w, r)
		return
	}

	body, err := distribution.ReadFile(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", contentType)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}
