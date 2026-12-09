package cli

// @spec-link [[module_cli_commands]]

import (
	"errors"
	"flag"
	"fmt"

	"github.com/kluthen/arch_gm/internal/version"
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
	fmt.Fprintf(e.stdout, "engine %s\napi %s\n", version.EngineVersion, version.APIVersion)
	return exitOK
}
