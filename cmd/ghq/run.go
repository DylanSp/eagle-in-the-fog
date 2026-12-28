package main

import (
	"io"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/DylanSp/eagle-in-the-fog/internal/config"
	"github.com/DylanSp/eagle-in-the-fog/internal/diagnostics"
	"github.com/DylanSp/eagle-in-the-fog/internal/httpx"
)

func run(args []string, stdout, stderr io.Writer, assets http.Handler) error {
	// The foundation prepares the handler in-process. A later increment
	// will wire it to the authenticated player listener.
	_, err := preparePlayerHandler(args, stdout, stderr, os.LookupEnv, assets)
	return err
}

func preparePlayerHandler(args []string, stdout, stderr io.Writer, lookup config.Lookup, assets http.Handler) (http.Handler, error) {
	if err := diagnostics.RunStartup(config.GHQ, args, stdout, stderr, lookup); err != nil {
		return nil, err
	}
	return playerHandler(assets), nil
}

const playerCSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"

// playerHandler composes the player surface for future listener wiring.
// Match the API namespace before calling assets and without ServeMux redirects.
func playerHandler(assets http.Handler) http.Handler {
	if assets == nil {
		assets = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", playerCSP)
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if isAPIPath(r.URL.Path) || isAPIPath(path.Clean(r.URL.Path)) {
			httpx.WriteError(w, httpx.NotFound)
			return
		}
		assets.ServeHTTP(w, r)
	})
}

func isAPIPath(requestPath string) bool {
	return requestPath == "/api" || strings.HasPrefix(requestPath, "/api/")
}
