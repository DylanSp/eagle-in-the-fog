package diagnostics

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/DylanSp/eagle-in-the-fog/internal/config"
	"github.com/DylanSp/eagle-in-the-fog/internal/version"
)

func TestStartupVersionAndNoArgsSkipEnvironment(t *testing.T) {
	for _, role := range []config.Role{config.Launcher, config.Adjudicator, config.Commander, config.GHQ, config.Calc} {
		t.Run(string(role), func(t *testing.T) {
			var out, logs bytes.Buffer
			lookup := func(string) (string, bool) {
				t.Fatal("offline startup consulted the environment")
				return "", false
			}
			if err := RunStartup(role, nil, &out, &logs, lookup); err != nil || out.Len() != 0 || logs.Len() != 0 {
				t.Fatal("empty startup should be inert")
			}
			if err := RunStartup(role, []string{"--version"}, &out, &logs, lookup); err != nil {
				t.Fatal(err)
			}
			var got version.Info
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got != version.Current(string(role)) || got.Version == "" || logs.Len() != 0 {
				t.Errorf("unexpected version=%+v, stderr=%q", got, logs.String())
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("SENTINEL_OUTPUT_FAILURE")
}

func TestStartupWritesOnlySafeEvents(t *testing.T) {
	var out, logs bytes.Buffer
	if err := RunStartup(config.GHQ, []string{"--mode=SENTINEL_MODE"}, &out, &logs, nil); err == nil {
		t.Fatal("bad configuration accepted")
	}
	if err := RunStartup(config.GHQ, []string{"--participant-token-file=/SENTINEL_TOKEN"}, &out, &logs, nil); err != nil {
		t.Fatal(err)
	}
	if err := RunStartup(config.GHQ, []string{"--version"}, failingWriter{}, &logs, nil); err == nil || strings.Contains(err.Error(), "SENTINEL") {
		t.Fatal("expected a safe output failure")
	}
	if out.Len() != 0 || strings.Contains(logs.String(), "SENTINEL") {
		t.Fatal("configuration leaked to command output")
	}
	decoder := json.NewDecoder(&logs)
	for _, want := range []struct{ event, severity string }{
		{"configuration_rejected", "ERROR"},
		{"configuration_validated", "INFO"},
		{"version_output_failed", "ERROR"},
	} {
		var event map[string]string
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		if len(event) != 5 || event["time"] == "" || event["application"] != "ghq" ||
			event["version"] == "" || event["event"] != want.event || event["severity"] != want.severity {
			t.Errorf("unexpected log fields: %+v", event)
		}
	}
	if decoder.More() {
		t.Fatal("unexpected extra event")
	}
}
