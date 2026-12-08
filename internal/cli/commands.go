package cli

// @spec-link [[module_cli_commands]]

// commands is the command table, the one list of archgm's commands: the
// player commands under game, the author commands under author, the
// headless tools at the top level. A command is one file in this package
// and one line here.
var commands = []command{
	versionCommand,
	schemaCommand,
	benchCommand,
	validateCommand,
	replayCommand,
}
