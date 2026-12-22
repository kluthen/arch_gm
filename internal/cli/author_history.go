package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/view"
)

// @spec-link [[api_author_commands]]
var authorHistoryCommand = command{
	group:   "author",
	name:    "history",
	usage:   "<game.json> <observable> [--from <instant>] [--to <instant>] [--json]",
	summary: "print a player observable's minute samples",
	run:     runAuthorHistory,
}

// runAuthorHistory prints the samples whose minute starts in [--from,
// --to): by default from the game's start to the instant it is at.
// @spec-link [[api_author_commands]]
func runAuthorHistory(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	fromText := fs.String("from", "", "the first instant, RFC 3339 UTC (default: the game's start)")
	toText := fs.String("to", "", "the instant after the last, RFC 3339 UTC (default: the game's time)")
	asJSON := fs.Bool("json", false, "print the series instead of short text")
	pos, status, ok := authorArgs(fs, args, 2, 2)
	if !ok {
		return status
	}
	var bounds [2]time.Time
	for i, text := range []string{*fromText, *toText} {
		if text == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, text)
		if err != nil {
			fmt.Fprintf(e.stderr, "archgm %s: %q is not an RFC 3339 instant\n", c.fullName(), text)
			return exitUsage
		}
		bounds[i] = t
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		from, to := bounds[0], bounds[1]
		if *fromText == "" {
			from = a.instant(0)
		}
		if *toText == "" {
			to = a.instant(a.s.Tick())
		}
		series, err := a.s.History(view.Player, pos[1], from, to)
		if err != nil {
			return a.refusal(c, e, *asJSON, err)
		}
		r := httpapi.HistoryOf(series)
		if *asJSON {
			return printJSON(c, e, r)
		}
		writeHistory(e.stdout, a.times, r)
		return exitOK
	})
}

// writeHistory prints an observable's minute samples, one a line: the
// minute's start, then the value at the minute's end (MS §14.5).
func writeHistory(w io.Writer, z localTimes, h httpapi.History) {
	for _, s := range h.Samples {
		if s.Value == nil {
			fmt.Fprintf(w, "%s nodata\n", z.at(s.Time))
		} else {
			fmt.Fprintf(w, "%s %v\n", z.at(s.Time), s.Value)
		}
	}
}
