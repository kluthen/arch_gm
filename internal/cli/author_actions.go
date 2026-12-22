package cli

// @spec-link [[req_player_cli]]

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/kluthen/arch_gm/internal/avail"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/view"
)

// @spec-link [[api_author_commands]]
var authorActionsCommand = command{
	group:   "author",
	name:    "actions",
	usage:   "<game.json> [--json]",
	summary: "list the actions available now",
	run:     runAuthorActions,
}

// @spec-link [[api_author_commands]]
func runAuthorActions(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	asJSON := fs.Bool("json", false, "print the actions listing instead of short text")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		l := a.s.Actions(view.Player)
		if *asJSON {
			return printJSON(c, e, l)
		}
		writeActions(e.stdout, l)
		return exitOK
	})
}

// writeActions prints the action listing in short text: each entry's
// label, its parameters' choices with each option's figures, and a repair
// ticket's supplier, expected-by instant and cost.
// @spec-link [[api_author_commands]]
func writeActions(w io.Writer, l avail.Listing) {
	fmt.Fprintf(w, "actions at tick %d:\n", l.Tick)
	for _, act := range l.Actions {
		fmt.Fprintf(w, "%s %s: %s", act.Kind, act.Target, act.Label)
		for _, name := range sortedKeys(act.Params) {
			p := act.Params[name]
			if p.Optional {
				name += " (optional)"
			}
			options := []string{}
			for _, z := range p.Values {
				options = append(options, optionText(z))
			}
			if len(options) > 0 {
				fmt.Fprintf(w, "; %s: %s", name, strings.Join(options, ", "))
			} else {
				fmt.Fprintf(w, "; %s: %s%s", name, p.Type, boundsText(p))
			}
		}
		if s := act.Supplier; s != nil {
			fmt.Fprintf(w, "; supplier: %s (%s)", s.Label, s.Kind)
		}
		if act.ExpectedBy != "" {
			fmt.Fprintf(w, "; expected by %s", act.ExpectedBy)
		}
		if act.Cost != "" {
			fmt.Fprintf(w, "; cost: %s", act.Cost)
			if act.CostNote != "" {
				fmt.Fprintf(w, " (%s)", act.CostNote)
			}
		}
		if d := act.DiskInUse; d != nil {
			if d.UsedGB == nil {
				fmt.Fprintf(w, "; disk in use: no data, of %d GB", d.DiskGB)
			} else {
				fmt.Fprintf(w, "; disk in use: %g GB of %d GB (%d%%)", *d.UsedGB, d.DiskGB, *d.Percent)
			}
		}
		if act.Restore != nil {
			writeRestoreOffer(w, act.Restore)
		}
		if act.Policy != nil {
			writePolicyOffer(w, act.Policy)
		}
		fmt.Fprintln(w)
	}
	if l.MoreLocked {
		fmt.Fprintln(w, "more actions are locked")
	}
}

// optionText is an option's id and, in brackets, the figures it carries: a
// size's, a part model's label, price, lead time and most, a doer's delay
// and cost.
func optionText(o avail.Option) string {
	var figures []string
	add := func(set bool, format string, args ...any) {
		if set {
			figures = append(figures, fmt.Sprintf(format, args...))
		}
	}
	add(o.TooSmall, "too small for the disk in use")
	add(o.Label != "", "%s", o.Label)
	add(o.VCPU != 0, "%d vCPU", o.VCPU)
	add(o.RAMMB != 0, "%d MB RAM", o.RAMMB)
	add(o.DiskGB != 0, "%d GB disk", o.DiskGB)
	add(o.PricePerMonth != "", "%s a month", o.PricePerMonth)
	add(o.Price != "", "%s", o.Price)
	if o.LeadTime != nil {
		add(true, "lead time %s", spanText(*o.LeadTime))
	}
	if o.MaxCount != nil {
		add(true, "at most %d", *o.MaxCount)
	}
	if o.Delay != nil {
		if *o.Delay == 0 {
			add(true, "at once")
		} else {
			add(true, "in %s", spanText(*o.Delay))
		}
	}
	add(o.Cost != "", "%s", o.Cost)
	if len(figures) == 0 {
		return o.ID
	}
	return o.ID + " (" + strings.Join(figures, ", ") + ")"
}

// spanText writes whole seconds as a scenario writes a duration, largest
// unit first ("2d", "40m", "1h30m"); "0s" for none. It stays apart from
// registry.DurationText on purpose: its input is a count of seconds, a
// negative one is "0s", and no part is in milliseconds.
func spanText(s int64) string {
	if s <= 0 {
		return "0s"
	}
	var out string
	for _, u := range []struct {
		name string
		size int64
	}{{"d", calendar.SecondsPerDay}, {"h", calendar.SecondsPerHour}, {"m", calendar.SecondsPerMinute}, {"s", 1}} {
		if n := s / u.size; n > 0 {
			out += strconv.FormatInt(n, 10) + u.name
			s -= n * u.size
		}
	}
	return out
}
