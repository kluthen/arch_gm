package cli

// @spec-link [[api_author_commands]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/httpapi"
)

var authorLedgerCommand = command{
	group:   "author",
	name:    "ledger",
	usage:   "<game.json> [--since <tick>] [--json]",
	summary: "print the cash entries booked at or after a tick",
	run:     runAuthorLedger,
}

func runAuthorLedger(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	since := fs.Int64("since", 0, "the first tick")
	asJSON := fs.Bool("json", false, "print the entries as JSON instead of short text")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		d := httpapi.Ledger(a.s, a.timeline(), *since)
		if *asJSON {
			return printJSON(c, e, d)
		}
		for _, en := range d.Ledger {
			fmt.Fprintf(e.stdout, "tick %d, %s: %s %s: %s, balance %s (%s)\n",
				en.Tick, a.times.at(en.Time), en.Kind, en.Subject, en.Amount, en.BalanceAfter, en.Description)
		}
		return exitOK
	})
}
