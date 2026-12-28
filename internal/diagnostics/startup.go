package diagnostics

import (
	"errors"
	"io"

	"github.com/DylanSp/eagle-in-the-fog/internal/config"
	"github.com/DylanSp/eagle-in-the-fog/internal/version"
)

// RunStartup handles the common offline startup path used by the command
// entry points. It validates configuration without opening any resources.
func RunStartup(role config.Role, args []string, stdout, stderr io.Writer, lookup config.Lookup) error {
	if len(args) == 0 {
		return nil
	}
	logger := New(stderr, role)
	if len(args) == 1 && args[0] == "--version" {
		if err := version.Current(string(role)).Write(stdout); err != nil {
			logger.VersionOutputFailed()
			return errors.New("version output failed")
		}
		return nil
	}
	if _, err := config.Parse(role, args, lookup); err != nil {
		logger.ConfigurationRejected()
		return err
	}
	logger.ConfigurationValidated()
	return nil
}
