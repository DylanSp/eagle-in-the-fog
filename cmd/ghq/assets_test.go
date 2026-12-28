//go:build !webassets

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlayerAssetsWithoutBundle(t *testing.T) {
	for _, path := range []string{"/", "/api/v1/unknown"} {
		response := httptest.NewRecorder()
		playerAssets().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s: got %d, want 404", path, response.Code)
		}
	}
}
