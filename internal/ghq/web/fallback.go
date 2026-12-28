//go:build !webassets

// Package web provides GHQ's embedded browser interface when built with webassets.
package web

import "net/http"

// Handler returns a 404 handler for the Go-only build.
func Handler() http.Handler {
	return http.NotFoundHandler()
}
