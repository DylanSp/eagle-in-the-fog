//go:build webassets

package web

import (
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func request(handler http.Handler, method, url string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(method, url, nil))
	return response
}

func TestEmbeddedDistribution(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	handler := Handler()
	index := request(handler, http.MethodGet, "/")
	requireType(t, index, "text/html")
	if !strings.Contains(index.Body.String(), "<title>Eagle in the Fog</title>") {
		t.Fatal("expected the packaged entry page")
	}
	checkHead(t, handler, "/", index)

	references := regexp.MustCompile(`(?:href|src)="(/assets/[^"]+)"`)
	required := map[string]string{".js": "text/javascript", ".css": "text/css"}
	for _, match := range references.FindAllStringSubmatch(index.Body.String(), -1) {
		assetURL := match[1]
		extension := path.Ext(assetURL)
		mediaType, ok := required[extension]
		if !ok {
			t.Fatalf("unexpected asset reference %q", assetURL)
		}
		asset := request(handler, http.MethodGet, assetURL)
		requireType(t, asset, mediaType)
		if asset.Body.Len() == 0 || strings.Contains(asset.Body.String(), "sourceMappingURL=") {
			t.Fatalf("unexpected body for %s", assetURL)
		}
		checkHead(t, handler, assetURL, asset)
		delete(required, extension)
	}
	if len(required) != 0 {
		t.Fatalf("missing asset types %v", required)
	}
	if _, err := os.Stat("dist"); !os.IsNotExist(err) {
		t.Fatalf("expected no on-disk dist, got %v", err)
	}
}

func TestAssetRouteBoundaries(t *testing.T) {
	handler := Handler()
	for _, url := range []string{
		"/assets/missing-12345678.js", "/assets", "/assets/",
		"/assets/../index.html", "/assets/%2e%2e/index.html",
		"/assets%2f..%2findex.html", "/index.html", "/src/main.tsx",
		"/api", "/api/", "/api/v1/missing", "/other-view", "/.",
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			got := request(handler, method, url)
			if got.Code != http.StatusNotFound || strings.Contains(got.Body.String(), "<html") {
				t.Errorf("%s %s: expected plain 404, got %d", method, url, got.Code)
			}
		}
	}
	rejected := request(handler, http.MethodPost, "/")
	if rejected.Code != http.StatusMethodNotAllowed || rejected.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("POST /: got %d with headers %v", rejected.Code, rejected.Header())
	}
}

func requireType(t *testing.T, response *httptest.ResponseRecorder, expected string) {
	t.Helper()
	mediaType, _, err := mime.ParseMediaType(response.Header().Get("Content-Type"))
	if response.Code != http.StatusOK || err != nil || mediaType != expected {
		t.Fatalf("got %d and type %q (%v), want 200 and %q", response.Code, mediaType, err, expected)
	}
}

func checkHead(t *testing.T, handler http.Handler, url string, get *httptest.ResponseRecorder) {
	t.Helper()
	head := request(handler, http.MethodHead, url)
	if head.Code != get.Code || head.Body.Len() != 0 ||
		head.Header().Get("Content-Type") != get.Header().Get("Content-Type") ||
		head.Header().Get("Content-Length") != strconv.Itoa(get.Body.Len()) {
		t.Errorf("HEAD %s: got %d, %d bytes, headers %v", url, head.Code, head.Body.Len(), head.Header())
	}
}
