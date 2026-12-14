package cli

// @spec-link [[module_cli_commands]]
// @spec-link [[specification_command_classes]]

// commands is the command table, the one list of archgm's commands: the
// player commands under game, the author commands under author, the
// headless tools at the top level. A command is one file in this package
// and one line here, which declares its class: what it may do under
// player-only mode is read from that class alone.
var commands = []command{
	versionCommand.as(classVersion),
	schemaCommand.as(classHeadless),
	catalogCommand.as(classHeadless),
	benchCommand.as(classHeadless),
	validateCommand.as(classHeadless),
	replayCommand.as(classHeadless),
	serveCommand.as(classHeadless),
	hardwareCheckCommand.as(classHeadless),
	authorNewCommand.as(classAuthor),
	authorStateCommand.as(classAuthor),
	authorActionsCommand.as(classAuthor),
	authorActCommand.as(classAuthor),
	authorAlertCommand.as(classAuthor),
	authorAdvanceCommand.as(classAuthor),
	authorRunCommand.as(classAuthor),
	authorHistoryCommand.as(classAuthor),
	authorNoticesCommand.as(classAuthor),
	authorLedgerCommand.as(classAuthor),
	authorResultCommand.as(classAuthor),
	gameNewCommand.as(classPlayer),
	gameListCommand.as(classPlayer),
	gameJoinCommand.as(classPlayer),
	gameLeaveCommand.as(classPlayer),
	gameSpeedCommand.as(classPlayer),
	gameWaitCommand.as(classPlayer),
	gameStateCommand.as(classPlayer),
	gameActionsCommand.as(classPlayer),
	gameActCommand.as(classPlayer),
	gameEstimateCommand.as(classPlayer),
	gameAlertCommand.as(classPlayer),
	gameHistoryCommand.as(classPlayer),
	gameNoticesCommand.as(classPlayer),
	gameLedgerCommand.as(classPlayer),
	gameResultCommand.as(classPlayer),
}
