// Command archgm is arch_gm's single binary: the command line, the
// validator, the replayer, the benchmark and the server.
package main

// @spec-link [[module_cli_commands]]
// @spec-link [[rule_one_engine_one_binary]]

import (
	"os"

	"github.com/kluthen/arch_gm/internal/cli"
	// The UI's built files, linked into the binary until the HTTP server
	// serves them (v0.2 chunk 2) and imports the package itself.
	_ "github.com/kluthen/arch_gm/internal/webui"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
