package main

import (
	"io"
	"os"

	"github.com/DylanSp/eagle-in-the-fog/internal/config"
	"github.com/DylanSp/eagle-in-the-fog/internal/diagnostics"
)

func run(args []string, stdout, stderr io.Writer) error {
	return diagnostics.RunStartup(config.Adjudicator, args, stdout, stderr, os.LookupEnv)
}
