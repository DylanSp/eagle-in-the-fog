// Package diagnostics writes allowlisted routine operator events.
package diagnostics

import (
	"io"
	"log/slog"

	"github.com/DylanSp/eagle-in-the-fog/internal/config"
	"github.com/DylanSp/eagle-in-the-fog/internal/version"
)

type Logger struct {
	log *slog.Logger
}

// New builds a JSON logger. Only predefined events can be emitted.
func New(w io.Writer, role config.Role) Logger {
	switch role {
	case config.Launcher, config.Adjudicator, config.Commander, config.GHQ, config.Calc:
	default:
		role = "unknown"
	}
	build := version.Current(string(role))
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			switch attr.Key {
			case slog.MessageKey:
				attr.Key = "event"
			case slog.LevelKey:
				attr.Key = "severity"
			}
			return attr
		},
	})
	return Logger{slog.New(handler).With("application", build.Application, "version", build.Version)}
}

func (l Logger) ConfigurationRejected() {
	l.log.Error("configuration_rejected")
}

func (l Logger) ConfigurationValidated() {
	l.log.Info("configuration_validated")
}

func (l Logger) VersionOutputFailed() {
	l.log.Error("version_output_failed")
}

func (l Logger) HTTPRequestFailed() {
	l.log.Error("http_request_failed")
}
