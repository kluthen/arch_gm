package cli

// @spec-link [[api_author_commands]]

import (
	"fmt"
	"time"
)

var authorLedgerCommand = command{
	group:   "author",
	name:    "ledger",
	usage:   "<game.json> [--since <tick>] [--json]",
	summary: "print the cash entries booked at or after a tick",
	run:     runAuthorLedger,
}

// entryReport is a ledger entry as the author commands print it.
type entryReport struct {
	Tick         int64  `json:"tick"`
	Time         string `json:"time"`
	Kind         string `json:"kind"`
	Subject      string `json:"subject"`
	Description  string `json:"description"`
	Amount       string `json:"amount"`
	BalanceAfter string `json:"balance_after"`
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
		out := []entryReport{}
		for _, en := range a.s.Ledger(*since) {
			out = append(out, entryReport{Tick: en.Tick, Time: a.instant(en.Tick).Format(time.RFC3339), Kind: en.Kind,
				Subject: en.Subject, Description: en.Description, Amount: en.Amount.Display(), BalanceAfter: en.BalanceAfter.Display()})
		}
		if *asJSON {
			return printJSON(c, e, out)
		}
		for _, en := range out {
			fmt.Fprintf(e.stdout, "tick %d, %s: %s %s: %s, balance %s (%s)\n",
				en.Tick, a.times.at(en.Time), en.Kind, en.Subject, en.Amount, en.BalanceAfter, en.Description)
		}
		return exitOK
	})
}
