package cli

// @spec-link [[api_author_commands]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

var authorHistoryCommand = command{
	group:   "author",
	name:    "history",
	usage:   "<game.json> <observable> [--from <instant>] [--to <instant>] [--json]",
	summary: "print a player observable's minute samples",
	run:     runAuthorHistory,
}

// historyReport is a series as the author commands print it: each sample
// dated at its minute's start, its value in the observable's unit (money
// as an amount's text), null for no data.
type historyReport struct {
	API        int            `json:"api"`
	Observable string         `json:"observable"`
	Unit       string         `json:"unit"`
	Samples    []sampleReport `json:"samples"`
}

type sampleReport struct {
	Time  string `json:"time"`
	Value any    `json:"value"`
}

func sampleValue(u sim.Unit, v sim.Value) any {
	switch {
	case !v.Data:
		return nil
	case u == sim.UnitMoney:
		return money.Amount(v.Int).Display()
	case u == sim.UnitNumber:
		return v.Float
	}
	return v.Int
}

// runAuthorHistory prints the samples whose minute starts in [--from,
// --to): by default from the game's start to the instant it is at.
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
		r := historyReport{API: session.API, Observable: series.Observable, Unit: series.Unit.String(), Samples: []sampleReport{}}
		for _, s := range series.Samples {
			r.Samples = append(r.Samples, sampleReport{Time: s.Time.UTC().Format(time.RFC3339), Value: sampleValue(series.Unit, s.Value)})
		}
		if *asJSON {
			return printJSON(c, e, r)
		}
		for _, s := range r.Samples {
			if s.Value == nil {
				fmt.Fprintf(e.stdout, "%s nodata\n", a.times.at(s.Time))
			} else {
				fmt.Fprintf(e.stdout, "%s %v\n", a.times.at(s.Time), s.Value)
			}
		}
		return exitOK
	})
}
