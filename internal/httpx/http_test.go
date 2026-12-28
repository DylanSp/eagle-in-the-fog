package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/DylanSp/eagle-in-the-fog/internal/config"
	"github.com/DylanSp/eagle-in-the-fog/internal/diagnostics"
)

type request struct {
	Note string `json:"note"`
}

func TestJSONValidation(t *testing.T) {
	tests := []struct {
		name, method, media, body string
		chunked                   bool
		status                    int
		code                      string
	}{
		{"valid", "POST", "application/json", "{\"note\":\"a\"}", false, 200, ""},
		{"edge exactly", "POST", "application/json; charset=UTF-8", "{\"note\":\"abcd\"} ", true, 200, ""},
		{"edge exceeds", "POST", "application/json", "{\"note\":\"abcde\"} ", true, 413, "request_too_large"},
		{"oversize advertised", "POST", "application/json", "SENTINEL_BODY_SENTINEL", false, 413, "request_too_large"},
		{"wrong method", "GET", "application/json", "{}", false, 405, "method_not_allowed"},
		{"wrong media", "POST", "text/plain; context=SENTINEL_HEADER", "{}", false, 415, "unsupported_media_type"},
		{"missing media", "POST", "", "{}", false, 415, "unsupported_media_type"},
		{"wrong charset", "POST", "application/json; charset=latin1", "{}", false, 415, "unsupported_media_type"},
		{"malformed", "POST", "application/json", "SENTINEL_BODY", false, 400, "invalid_request"},
		{"unknown field", "POST", "application/json", "{\"SENTINEL\":1}", false, 400, "invalid_request"},
		{"trailing JSON", "POST", "application/json", "{} {}", false, 400, "invalid_request"},
		{"trailing junk", "POST", "application/json", "{} SENTINEL", false, 400, "invalid_request"},
		{"null", "POST", "application/json", "null", false, 400, "invalid_request"},
		{"array", "POST", "application/json", "[]", false, 400, "invalid_request"},
		{"invalid UTF-8", "POST", "application/json", "{\"note\":\"\xff\"}", false, 400, "invalid_request"},
		{"empty", "POST", "application/json", "", false, 400, "invalid_request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			handler := JSON("POST", 16, func(_ *http.Request, input request) (request, error) {
				called = true
				return input, nil
			}, nil)
			req := httptest.NewRequest(tt.method, "/api/v1/SENTINEL_PATH?SENTINEL_QUERY=1", strings.NewReader(tt.body))
			if tt.media != "" {
				req.Header.Set("Content-Type", tt.media)
			}
			if tt.chunked {
				req.ContentLength = -1
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != tt.status || called != (tt.status == 200) {
				t.Fatalf("status %d, called %t, body %s", response.Code, called, response.Body)
			}
			if response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("unexpected headers: %v", response.Header())
			}
			if tt.status == 405 && response.Header().Get("Allow") != "POST" {
				t.Error("method failure has no Allow header")
			}
			if tt.code != "" {
				var payload struct{ Error publicError }
				if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil || payload.Error.Code != tt.code || payload.Error.Message == "" {
					t.Errorf("invalid public error: %q", response.Body)
				}
			}
			if strings.Contains(response.Body.String(), "SENTINEL") {
				t.Error("reflected request data")
			}
		})
	}
}

func TestInternalFailureKeepsOperatorDataOutOfPlayerResponse(t *testing.T) {
	run := func(hidden string) *httptest.ResponseRecorder {
		var stderr bytes.Buffer
		logger := diagnostics.New(&stderr, config.GHQ)
		handler := JSON("POST", 0, func(_ *http.Request, _ request) (any, error) {
			return nil, errors.New(hidden)
		}, logger.HTTPRequestFailed)
		req := httptest.NewRequest("POST", "/api/v1/example?key=SENTINEL_QUERY", strings.NewReader("{\"note\":\"SENTINEL_BODY\"}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "SENTINEL_CREDENTIAL")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 500 || res.Body.String() != "{\"error\":{\"code\":\"internal_error\",\"message\":\"Internal server error.\"}}\n" {
			t.Fatalf("unexpected response: %d %s", res.Code, res.Body.String())
		}
		var event map[string]string
		if err := json.Unmarshal(stderr.Bytes(), &event); err != nil || event["event"] != "http_request_failed" {
			t.Fatalf("missing operator event: %v", err)
		}
		header, _ := json.Marshal(res.Header())
		for _, got := range []string{stderr.String(), string(header), res.Body.String()} {
			if strings.Contains(got, "SENTINEL") {
				t.Fatal("sensitive data reached an output")
			}
		}
		return res
	}
	left := run("SENTINEL_HIDDEN_A")
	right := run("SENTINEL_HIDDEN_B")
	if left.Code != right.Code || !reflect.DeepEqual(left.Header(), right.Header()) || !bytes.Equal(left.Body.Bytes(), right.Body.Bytes()) {
		t.Fatal("player response depends on hidden operator details")
	}
}

func TestGameplayGuard(t *testing.T) {
	for _, peer := range [][]string{nil, {""}, {"v2"}, {"v1, v1"}, {"v1", "v1"}, {"v1"}} {
		called := false
		handler := RequireGameplayVersion(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called = true
			w.WriteHeader(http.StatusNoContent)
		}))
		req := httptest.NewRequest("POST", "/private/gameplay", nil)
		for _, value := range peer {
			req.Header.Add(GameplayVersionHeader, value)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		allowed := reflect.DeepEqual(peer, []string{"v1"})
		if called != allowed || (allowed && res.Code != 204) || (!allowed && res.Code != 400) {
			t.Errorf("peer %q: called %t, HTTP %d", peer, called, res.Code)
		}
	}
}
