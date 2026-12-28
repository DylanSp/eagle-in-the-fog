package config

import (
	"strings"
	"testing"
)

func TestRoleDefaults(t *testing.T) {
	tests := []struct {
		role                             Role
		listen, data, prompts, scenarios string
	}{
		{Launcher, "", "", "", "./scenarios"},
		{Adjudicator, "127.0.0.1:8081", "./data/adjudicator", "", "./scenarios"},
		{Commander, "127.0.0.1:8082", "./data/commander", "./prompts", ""},
		{GHQ, "127.0.0.1:8080", "./data/ghq", "./prompts", ""},
		{Calc, "", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			lookup := func(key string) (string, bool) {
				if tt.role == Calc {
					t.Fatalf("calc accessed environment variable %s", key)
				}
				return "", false
			}
			settings, err := Parse(tt.role, nil, lookup)
			if err != nil {
				t.Fatal(err)
			}
			want := Settings{Listen: tt.listen, DataDir: tt.data, PromptsDir: tt.prompts, ScenariosDir: tt.scenarios}
			if tt.role != Calc {
				want.Mode = Development
				want.ConfigDir = "./config"
			}
			if settings != want {
				t.Errorf("defaults got %+v, want %+v", settings, want)
			}
		})
	}
}

func TestConfigurationPrecedenceAndRoleIsolation(t *testing.T) {
	lookup := func(key string) (string, bool) {
		if strings.Contains(key, "OPERATOR") || strings.Contains(key, "DATABASE") {
			t.Fatalf("GHQ looked up unrelated credentials: %s", key)
		}
		value, found := map[string]string{
			"EAGLE_MODE":                   "invalid-overridden-mode",
			"EAGLE_PARTICIPANT_TOKEN_FILE": "/runtime/token",
			"EAGLE_LISTEN":                 "[::1]:8181",
		}[key]
		return value, found
	}
	got, err := Parse(GHQ, []string{"--mode=production", "--config-dir", "my config"}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != Production || got.ConfigDir != "my config" || got.ParticipantTokenFile != "/runtime/token" || got.Listen != "[::1]:8181" {
		t.Errorf("wrong precedence: %+v", got)
	}
}

func TestRejectInvalidConfigurationWithoutEcho(t *testing.T) {
	const secret = "SENTINEL_CONFIG"
	tests := []struct {
		role Role
		args []string
		env  map[string]string
	}{
		{GHQ, []string{"--" + secret}, nil},
		{GHQ, []string{secret}, nil},
		{GHQ, []string{"--mode=" + secret}, nil},
		{GHQ, []string{"--listen=" + secret}, nil},
		{GHQ, []string{"--mode"}, nil},
		{GHQ, []string{"--mode", "--listen=localhost:1234"}, nil},
		{GHQ, []string{"--mode=production", "--mode=" + secret}, nil},
		{GHQ, []string{"--scenario-dir=" + secret}, nil},
		{GHQ, []string{"--listen=0.0.0.0:65536"}, nil},
		{GHQ, []string{"--listen=:8080"}, nil},
		{Commander, []string{"--operator-credential-file=" + secret}, nil},
		{Adjudicator, []string{"--participant-token-file=" + secret}, nil},
		{Launcher, []string{"--listen=localhost:9999"}, nil},
		{Calc, []string{"--mode=development"}, nil},
		{GHQ, nil, map[string]string{"EAGLE_MODE": secret}},
		{GHQ, nil, map[string]string{"EAGLE_DATA_DIR": secret + "\x00"}},
		{GHQ, nil, map[string]string{"EAGLE_PARTICIPANT_TOKEN_FILE": ""}},
	}
	for i, tt := range tests {
		got, err := Parse(tt.role, tt.args, func(key string) (string, bool) {
			value, ok := tt.env[key]
			return value, ok
		})
		if err == nil || strings.Contains(err.Error(), secret) || got != (Settings{}) {
			t.Errorf("case %d did not return a safe error and empty configuration", i)
		}
	}
}
