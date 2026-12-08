// Command archgm is arch_gm's single binary: the command line, the
// validator, the replayer, the benchmark and the server.
package main

// @spec-link [[module_cli_commands]]
// @spec-link [[rule_one_engine_one_binary]]

import (
	"os"

	"github.com/kluthen/arch_gm/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
