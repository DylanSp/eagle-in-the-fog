package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr, playerAssets()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
