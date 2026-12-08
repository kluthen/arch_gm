package cli

// @spec-link [[module_cli_commands]]

import (
	"errors"
	"flag"
	"fmt"
)

// The versions archgm version prints.
const (
	EngineVersion = "0.1.0"
	APIVersion    = "1"
)

var versionCommand = command{
	name:    "version",
	summary: "print the engine and API versions",
	run:     runVersion,
}

func runVersion(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return exitUsage
	}
	fmt.Fprintf(e.stdout, "engine %s\napi %s\n", EngineVersion, APIVersion)
	return exitOK
}
