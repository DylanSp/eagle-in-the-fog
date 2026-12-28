package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlayerHandlerReservesAPIWithoutRedirects(t *testing.T) {
	for _, target := range []string{"/api", "/api/", "/api/v1/SENTINEL_PATH", "/api/v2/state?secret=SENTINEL_QUERY", "/api%2fv1/x", "/./api/v1/x", "/api/../file"} {
		t.Run(target, func(t *testing.T) {
			handler := playerHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Fatal("API request reached assets")
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("POST", target, nil))
			if response.Code != 404 || response.Header().Get("Content-Type") != "application/json" ||
				response.Body.String() != "{\"error\":{\"code\":\"not_found\",\"message\":\"Resource not found.\"}}\n" {
				t.Errorf("unexpected API response: %d %s", response.Code, response.Body.String())
			}
			assertSecurityHeaders(t, response.Header())
		})
	}
}

func TestPlayerHandlerAppliesHeadersToAssets(t *testing.T) {
	assets := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("asset"))
			return
		}
		http.NotFound(w, r)
	})
	handler, err := preparePlayerHandler(nil, nil, nil, nil, assets)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		target string
		status int
	}{
		{"/", 200},
		{"/wake", 404},
		{"/private/gameplay", 404},
		{"/admin", 404},
		{"/diagnostics", 404},
		{"/api/v1/status", 404},
		{"/api/v1/commander-progress", 404},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", test.target, nil))
		if response.Code != test.status {
			t.Errorf("%s: HTTP %d, want %d", test.target, response.Code, test.status)
		}
		assertSecurityHeaders(t, response.Header())
	}
}

func assertSecurityHeaders(t *testing.T, headers http.Header) {
	t.Helper()
	if headers.Get("X-Frame-Options") != "DENY" || headers.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing required browser protections: %v", headers)
	}
	policy := headers.Get("Content-Security-Policy")
	for _, directive := range []string{"default-src 'none'", "script-src 'self'", "style-src 'self'", "connect-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(policy, directive) {
			t.Errorf("missing CSP directive %q", directive)
		}
	}
	if strings.Contains(policy, "unsafe-inline") || strings.Contains(policy, "unsafe-eval") {
		t.Error("CSP allows unsafe execution")
	}
}

func TestRunWritesSafeStructuredRejection(t *testing.T) {
	t.Setenv("EAGLE_MODE", "SENTINEL_INVALID_ENVIRONMENT")
	var stdout, stderr bytes.Buffer
	err := run([]string{"--listen=127.0.0.1:8080"}, &stdout, &stderr, nil)
	if err == nil || strings.Contains(err.Error(), "SENTINEL") || stdout.Len() > 0 || strings.Contains(stderr.String(), "SENTINEL") {
		t.Fatal("startup rejection disclosed private configuration")
	}
	var event map[string]string
	if err := json.Unmarshal(stderr.Bytes(), &event); err != nil || event["event"] != "configuration_rejected" {
		t.Fatal("startup rejection omitted the operator event")
	}
}
