package cli

// @spec-link [[api_author_commands]]

import (
	"fmt"
	"io"
	"slices"

	"github.com/kluthen/arch_gm/internal/view"
)

var authorStateCommand = command{
	group:   "author",
	name:    "state",
	usage:   "<game.json> [--json] [--view player|omniscient]",
	summary: "print the game's state in a view",
	run:     runAuthorState,
}

func runAuthorState(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	asJSON := fs.Bool("json", false, "print the state document instead of short text")
	viewName := fs.String("view", "player", "the view: player or omniscient")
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
		d := a.s.State(v)
		if *asJSON {
			return printJSON(c, e, d)
		}
		writeState(e.stdout, a.times, d)
		return exitOK
	})
}

// writeState prints the state document in short text, its times in UTC
// and in the segments' local times.
func writeState(w io.Writer, z localTimes, d view.Document) {
	fmt.Fprintf(w, "tick %d, %s: %s (ends %s)\n", d.Tick, z.at(d.Time), d.Status, z.at(d.End))
	fmt.Fprintf(w, "customers %d, MRR %s, cash %s, unbilled %s\n", d.Customers, d.MRR, d.Cash, d.Unbilled)
	for _, s := range d.Segments {
		fmt.Fprintf(w, "segment %s (UTC%s): %d customers at %s a month\n", s.ID, s.UTCOffset, s.Customers, s.PricePerMonth)
	}
	for _, b := range d.Boxes {
		fmt.Fprintf(w, "box %s (%s, %s):", b.ID, b.Kind, b.Size.ID)
		for _, name := range sortedKeys(b.Metrics) {
			if m := b.Metrics[name]; m != nil {
				fmt.Fprintf(w, " %s %d", name, *m)
			} else {
				fmt.Fprintf(w, " %s nodata", name)
			}
		}
		if b.Action != nil {
			fmt.Fprintf(w, "; %s, up at %s", b.Action.Kind, z.at(b.Action.UpAt))
		}
		fmt.Fprintln(w)
	}
	for _, o := range d.Objectives {
		fmt.Fprintf(w, "objective %d, %s: %s\n", o.Index, o.Kind, o.Status)
	}
	writeAlerts(w, d.Alerts)
	if d.Omniscient != nil {
		for _, b := range d.Omniscient.Boxes {
			fmt.Fprintf(w, "box %s: %s\n", b.ID, b.State)
		}
		for _, ev := range d.Omniscient.Events {
			fmt.Fprintf(w, "event %s: %s on %s at %s: %s\n", ev.ID, ev.Kind, ev.Target, z.at(ev.Time), ev.Outcome)
		}
		for _, name := range sortedKeys(d.Omniscient.Observables) {
			if f := d.Omniscient.Observables[name]; f != nil {
				fmt.Fprintf(w, "%s %g\n", name, *f)
			} else {
				fmt.Fprintf(w, "%s nodata\n", name)
			}
		}
	}
	if d.Result != nil {
		fmt.Fprintf(w, "result: %s (%s) at %s\n", d.Result.Outcome, d.Result.Reason, z.at(d.Result.End))
	}
}

// writeAlerts prints the alert rules, each with its alert's state.
func writeAlerts(w io.Writer, alerts []view.Alert) {
	for _, r := range alerts {
		fmt.Fprintf(w, "alert %s: %s, %s\n", r.Rule, r.Condition, r.State)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
