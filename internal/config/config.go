// Package config parses startup settings without performing I/O.
package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode"
)

type Role string

const (
	Launcher    Role = "launcher"
	Adjudicator Role = "adjudicator"
	Commander   Role = "commander"
	GHQ         Role = "ghq"
	Calc        Role = "calc"
)

type Mode string

const (
	Development Mode = "development"
	Production  Mode = "production"
)

type Settings struct {
	Mode                   Mode
	Listen                 string
	ConfigDir              string
	DataDir                string
	PromptsDir             string
	ScenariosDir           string
	OperatorCredentialFile string
	ParticipantTokenFile   string
	DatabaseCredentialFile string
}

type option struct {
	flag, env, fallback string
	dst                 *string
	valid               func(string) bool
}

type Lookup func(string) (string, bool)

// Parse applies flags over environment settings over defaults. It does not
// open paths or credential files. Only settings for the selected role are read.
func Parse(role Role, args []string, lookup Lookup) (Settings, error) {
	var settings Settings
	var mode string
	modeOption := option{"mode", "EAGLE_MODE", string(Development), &mode, validMode}
	configDir := option{"config-dir", "EAGLE_CONFIG_DIR", "./config", &settings.ConfigDir, validPath}
	dataDir := option{"data-dir", "EAGLE_DATA_DIR", "./data/" + string(role), &settings.DataDir, validPath}
	promptsDir := option{"prompts-dir", "EAGLE_PROMPTS_DIR", "./prompts", &settings.PromptsDir, validPath}
	scenariosDir := option{"scenarios-dir", "EAGLE_SCENARIOS_DIR", "./scenarios", &settings.ScenariosDir, validPath}
	participantToken := option{"participant-token-file", "EAGLE_PARTICIPANT_TOKEN_FILE", "", &settings.ParticipantTokenFile, validPath}
	listen := func(fallback string) option {
		return option{"listen", "EAGLE_LISTEN", fallback, &settings.Listen, validListen}
	}

	var options []option
	switch role {
	case Launcher:
		options = []option{modeOption, configDir, scenariosDir,
			{"operator-credential-file", "EAGLE_OPERATOR_CREDENTIAL_FILE", "", &settings.OperatorCredentialFile, validPath}}
	case Adjudicator:
		options = []option{modeOption, configDir, dataDir, scenariosDir, listen("127.0.0.1:8081"),
			{"database-credential-file", "EAGLE_DATABASE_CREDENTIAL_FILE", "", &settings.DatabaseCredentialFile, validPath}}
	case Commander:
		options = []option{modeOption, configDir, dataDir, promptsDir, listen("127.0.0.1:8082"), participantToken}
	case GHQ:
		options = []option{modeOption, configDir, dataDir, promptsDir, listen("127.0.0.1:8080"), participantToken}
	case Calc:
	default:
		return Settings{}, errors.New("unsupported application role")
	}

	flags, err := parseFlags(options, args)
	if err != nil {
		return Settings{}, err
	}
	for _, opt := range options {
		value, explicit := flags[opt.flag]
		if !explicit && lookup != nil {
			value, explicit = lookup(opt.env)
		}
		if !explicit {
			value = opt.fallback
		}
		if (explicit || value != "") && !opt.valid(value) {
			return Settings{}, fmt.Errorf("invalid setting --%s", opt.flag)
		}
		*opt.dst = value
	}
	settings.Mode = Mode(mode)
	return settings, nil
}

func parseFlags(options []option, args []string) (map[string]string, error) {
	flags := make(map[string]string)
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if !strings.HasPrefix(arg, "--") {
			return nil, errors.New("expected a configuration flag")
		}
		name, value, hasValue := strings.Cut(arg[2:], "=")
		known := false
		for _, opt := range options {
			if name == opt.flag {
				known = true
				break
			}
		}
		if !known {
			return nil, errors.New("unknown or unsupported configuration flag")
		}
		if _, duplicate := flags[name]; duplicate {
			return nil, errors.New("duplicate configuration flag")
		}
		if !hasValue {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return nil, errors.New("missing configuration flag value")
			}
			value, args = args[0], args[1:]
		}
		flags[name] = value
	}
	return flags, nil
}

func validMode(value string) bool {
	return value == string(Development) || value == string(Production)
}

func validPath(value string) bool {
	return strings.TrimSpace(value) != "" && strings.IndexFunc(value, unicode.IsControl) < 0
}

func validListen(value string) bool {
	host, port, err := net.SplitHostPort(value)
	if err != nil || host == "" || strings.IndexFunc(host, unicode.IsSpace) >= 0 {
		return false
	}
	portNumber, err := strconv.ParseUint(port, 10, 16)
	if err != nil || portNumber == 0 {
		return false
	}
	if net.ParseIP(host) != nil || strings.EqualFold(host, "localhost") {
		return true
	}
	host = strings.TrimSuffix(host, ".")
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}
