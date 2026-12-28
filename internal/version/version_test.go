package version

import (
	"strings"
	"testing"
)

func TestProtocolAudiences(t *testing.T) {
	for _, test := range []struct {
		application, gameplay, player string
	}{
		{"launcher", "", ""},
		{"calc", "", ""},
		{"adjudicator", "v1", ""},
		{"commander", "v1", ""},
		{"ghq", "v1", "v1"},
	} {
		got := Current(test.application)
		if got.Application != test.application || got.Gameplay != test.gameplay || got.Player != test.player || got.Version == "" {
			t.Errorf("unexpected build info: %+v", got)
		}
	}
}

func TestGameplayExactMatch(t *testing.T) {
	if CheckGameplay(GameplayProtocol) != nil {
		t.Fatal("local version is incompatible")
	}
	for _, unsupported := range []string{"", "V1", " v1", "v2", "SENTINEL_PEER"} {
		err := CheckGameplay(unsupported)
		if err == nil || strings.Contains(err.Error(), "SENTINEL_PEER") {
			t.Fatal("unsupported version accepted or reflected")
		}
	}
}
