package cli

// @spec-link [[rule_step_is_the_only_way_time_moves]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// @spec-link [[api_author_commands]]
var authorAdvanceCommand = command{
	group:   "author",
	name:    "advance",
	usage:   "<game.json> <duration> [--json]",
	summary: "run the game for a duration at full speed, past any alert",
	run:     runAuthorAdvance,
}

// runAuthorAdvance runs the duration, written as a scenario's (MS §10.3),
// in whole seconds, whatever fires; it stops early only when the game
// ends. A zero duration is refused by the session's step (invalid_params).
// @spec-link [[api_author_commands]]
// @spec-link [[rule_stepping_runs_past_alerts]]
func runAuthorAdvance(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	asJSON := fs.Bool("json", false, "print the documents instead of short text")
	pos, status, ok := authorArgs(fs, args, 2, 2)
	if !ok {
		return status
	}
	d, err := registry.ParseDuration(pos[1])
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return exitUsage
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		from := a.s.Tick()
		before := len(a.s.Notices(from))
		stop, err := a.step(int64(d/time.Second), false)
		if err != nil {
			return a.refusal(c, e, *asJSON, err)
		}
		r := a.report(stop.Reason.String(), stop.Ticks, a.noticesSince(from, before))
		if *asJSON {
			return printJSON(c, e, r)
		}
		a.writeReport(e.stdout, r)
		return exitOK
	})
}
