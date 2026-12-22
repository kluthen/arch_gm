package cli

import (
	"fmt"
	"os"
)

// class is what a command is, and so what it may do under player-only
// mode. Each command's class is declared in the command table.
// @spec-link [[specification_command_classes]]
type class uint8

// The classes. The zero class is no class: the guard refuses it, so a
// command registered without one never runs under player-only mode.
// @spec-link [[specification_command_classes]]
const (
	classPlayer   class = iota + 1 // the game commands
	classAuthor                    // the author commands
	classHeadless                  // the top-level tools
	classVersion                   // archgm version alone
)

// PlayerOnlyEnv is the environment variable that confines the command line
// to the player's interface when it is "1" (MS §14.5).
const PlayerOnlyEnv = "ARCHGM_PLAYER_ONLY"

// codeForbiddenForPlayer is the code of what player-only mode refuses.
const codeForbiddenForPlayer = "forbidden_for_player"

// playerOnly reports whether the command line runs in player-only mode.
// @spec-link [[rule_player_only_mode]]
func playerOnly() bool { return os.Getenv(PlayerOnlyEnv) == "1" }

// refusePlayerOnly refuses command c, before it runs, when the command
// line is in player-only mode and c is not a player command or version:
// it reads c's class alone, so a command registered later is covered by
// its class.
// @spec-link [[specification_command_classes]]
// @spec-link [[rule_player_only_mode]]
func refusePlayerOnly(c command, e *env) bool {
	if !playerOnly() || c.class == classPlayer || c.class == classVersion {
		return false
	}
	fmt.Fprintf(e.stderr, "archgm %s: %s: a player may not run this command (%s=1)\n",
		c.fullName(), codeForbiddenForPlayer, PlayerOnlyEnv)
	return true
}
