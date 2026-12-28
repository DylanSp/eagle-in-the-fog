// Package version reports build metadata and gameplay protocol compatibility.
package version

import (
	"encoding/json"
	"errors"
	"io"
	"runtime/debug"
)

const (
	GameplayProtocol = "v1"
	PlayerAPI        = "v1"
)

// Set buildVersion at link time with -X. Local builds default to development.
var buildVersion = "development"

type Info struct {
	Application string `json:"application"`
	Version     string `json:"version"`
	Revision    string `json:"revision,omitempty"`
	Gameplay    string `json:"gameplay_protocol,omitempty"`
	Player      string `json:"player_api,omitempty"`
}

func Current(application string) Info {
	info := Info{Application: application, Version: buildVersion}
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range build.Settings {
			if setting.Key == "vcs.revision" {
				info.Revision = setting.Value
				break
			}
		}
	}
	switch application {
	case "adjudicator", "commander", "ghq":
		info.Gameplay = GameplayProtocol
	}
	if application == "ghq" {
		info.Player = PlayerAPI
	}
	return info
}

func (info Info) Write(w io.Writer) error {
	return json.NewEncoder(w).Encode(info)
}

// CheckGameplay rejects any version other than the exact supported version.
func CheckGameplay(peer string) error {
	if peer != GameplayProtocol {
		return errors.New("incompatible gameplay protocol")
	}
	return nil
}
