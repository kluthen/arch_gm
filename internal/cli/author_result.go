package cli

// @spec-link [[specification_v03_view_documents]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/view"
)

// @spec-link [[api_author_commands]]
var authorResultCommand = command{
	group:   "author",
	name:    "result",
	usage:   "<game.json> [--view player|omniscient] [--json]",
	summary: "print the end-of-game result in a view; none while the game runs",
	run:     runAuthorResult,
}

// runAuthorResult prints the result once the game has ended; before, there
// is none: null with --json, a line saying so otherwise, and status 0.
// @spec-link [[api_author_commands]]
// @spec-link [[rule_end_of_game_result]]
func runAuthorResult(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	viewName := fs.String("view", "player", "the view: player or omniscient")
	asJSON := fs.Bool("json", false, "print the result document instead of short text")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	v, err := view.Parse(*viewName)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: --view: %v\n", c.fullName(), err)
		return exitUsage
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		r, ended := a.s.Result(v)
		if *asJSON {
			if !ended {
				return printJSON(c, e, nil)
			}
			return printJSON(c, e, r)
		}
		if !ended {
			fmt.Fprintf(e.stdout, "no result: the game runs, at tick %d\n", a.s.Tick())
			return exitOK
		}
		writeResultIn(e.stdout, a.times, r)
		return exitOK
	})
}
