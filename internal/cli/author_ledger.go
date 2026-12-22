package cli

import (
	"fmt"
	"io"

	"github.com/kluthen/arch_gm/internal/httpapi"
)

// @spec-link [[api_author_commands]]
var authorLedgerCommand = command{
	group:   "author",
	name:    "ledger",
	usage:   "<game.json> [--since <tick>] [--json]",
	summary: "print the cash entries booked at or after a tick",
	run:     runAuthorLedger,
}

// @spec-link [[api_author_commands]]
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
		writeLedger(e.stdout, a.times, d.Ledger)
		return exitOK
	})
}

// writeLedger prints cash entries in short text.
// @spec-link [[api_author_commands]]
func writeLedger(w io.Writer, z localTimes, entries []httpapi.LedgerEntry) {
	for _, en := range entries {
		fmt.Fprintf(w, "tick %d, %s: %s %s: %s, balance %s (%s)\n",
			en.Tick, z.at(en.Time), en.Kind, en.Subject, en.Amount, en.BalanceAfter, en.Description)
	}
}
