//go:build webassets

package main

import (
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlayerAssetsWithBundle(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")

	response := httptest.NewRecorder()
	playerAssets().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	mediaType, _, err := mime.ParseMediaType(response.Header().Get("Content-Type"))
	if response.Code != http.StatusOK || err != nil || mediaType != "text/html" || response.Body.Len() == 0 {
		t.Fatalf("packaged asset adapter returned status %d and media type %q (%v)", response.Code, mediaType, err)
	}
}
