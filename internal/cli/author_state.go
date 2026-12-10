package cli

// @spec-link [[api_author_commands]]
// @spec-link [[specification_v03_view_documents]]

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/httpapi"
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
		sig, err := readSignals(d, func(name string, from, to time.Time) (httpapi.History, error) {
			series, err := a.s.History(view.Player, name, from, to)
			return httpapi.HistoryOf(series), err
		})
		if err != nil {
			return a.refusal(c, e, false, err)
		}
		writeState(e.stdout, a.times, d, sig)
		return exitOK
	})
}

// signals are the business signals the short text prints with the
// segments, by observable name: each active segment's
// <segment>.tickets, and social. The state document does not carry
// them; they are read from the history, its last minute sample, nil
// before the first minute has ended.
type signals map[string]any

// readSignals reads state d's signals through history, which gives an
// observable's samples whose minute starts in [from, to).
func readSignals(d view.Document, history func(name string, from, to time.Time) (httpapi.History, error)) (signals, error) {
	now, err := time.Parse(time.RFC3339, d.Time)
	if err != nil {
		return nil, fmt.Errorf("the state's time: %w", err)
	}
	names := []string{}
	for _, s := range d.Segments {
		if s.Active {
			names = append(names, s.ID+".tickets")
		}
	}
	sig := signals{}
	for _, name := range append(names, "social") {
		h, err := history(name, now.Add(-2*time.Minute), now)
		if err != nil {
			return nil, err
		}
		sig[name] = nil
		if n := len(h.Samples); n > 0 {
			sig[name] = h.Samples[n-1].Value
		}
	}
	return sig, nil
}

// figure is a signal's value in short text: nodata for none.
func (sig signals) figure(name string) string {
	if v := sig[name]; v != nil {
		return fmt.Sprint(v)
	}
	return "nodata"
}

// writeState prints the state document in short text, its times in UTC
// and in the segments' local times, with the signals sig.
func writeState(w io.Writer, z localTimes, d view.Document, sig signals) {
	fmt.Fprintf(w, "tick %d, %s: %s (ends %s)\n", d.Tick, z.at(d.Time), d.Status, z.at(d.End))
	fmt.Fprintf(w, "customers %d, MRR %s, cash %s, unbilled %s\n", d.Customers, d.MRR, d.Cash, d.Unbilled)
	for _, s := range d.Segments {
		if s.Accounts != nil {
			// a contract segment: its customers are its active accounts,
			// priced by each account's contract value, on its line below
			fmt.Fprintf(w, "segment %s (UTC%s): accounts under contract, %d active, MRR %s", s.ID, s.UTCOffset, s.Customers, s.MRR)
		} else {
			fmt.Fprintf(w, "segment %s (UTC%s): %d customers at %s a month, MRR %s", s.ID, s.UTCOffset, s.Customers, s.PricePerMonth, s.MRR)
		}
		if _, ok := sig[s.ID+".tickets"]; ok {
			fmt.Fprintf(w, ", tickets %s", sig.figure(s.ID+".tickets"))
		}
		fmt.Fprintln(w)
		if s.Accounts != nil {
			writeAccounts(w, z, s.ID, *s.Accounts)
		}
	}
	if _, ok := sig["social"]; ok {
		fmt.Fprintf(w, "social %s\n", sig.figure("social"))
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
	writeOffers(w, z, d.Offers)
	writeCash(w, z, d.Receivables, d.Upcoming)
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

// writeAccounts prints a contract segment's accounts: an active one with
// its renewal and its outlook once given, a lost one with when and why.
func writeAccounts(w io.Writer, z localTimes, segment string, accounts []view.Account) {
	for _, a := range accounts {
		fmt.Fprintf(w, "account %s/%s (%s): %d users, %s a year, invoiced %s at net %d, ",
			segment, a.ID, a.Label, a.Users, a.ContractValue, a.Invoicing, a.PaymentTermsDays)
		switch {
		case a.Status == "lost":
			fmt.Fprintf(w, "lost at %s (%s)\n", z.at(a.LostAt), a.Cause)
		case a.Outlook != "":
			fmt.Fprintf(w, "renews %s, %s\n", z.at(a.Renewal), a.Outlook)
		default:
			fmt.Fprintf(w, "renews %s\n", z.at(a.Renewal))
		}
	}
}

// writeOffers prints every offer that has opened: its status, its
// deadline or its answer, and each effect in the server's words.
func writeOffers(w io.Writer, z localTimes, offers []view.Offer) {
	for _, o := range offers {
		fmt.Fprintf(w, "offer %s (%s): %s, %s", o.ID, o.Category, o.Title, o.Status)
		if o.Answered == "" {
			fmt.Fprintf(w, ", answer by %s\n", z.at(o.Deadline))
		} else {
			fmt.Fprintf(w, " at %s\n", z.at(o.Answered))
		}
		fmt.Fprintf(w, "  %s\n", indent(o.Offer))
		if o.Requirements != "" {
			fmt.Fprintf(w, "  requires: %s\n", indent(o.Requirements))
		}
		for _, e := range o.Effects {
			fmt.Fprintf(w, "  if accepted: %s\n", indent(e.Text))
		}
	}
}

// indent is an offer's text on several lines with each line after the
// first indented as the first is, its trailing line breaks dropped.
func indent(text string) string {
	return strings.ReplaceAll(strings.TrimRight(text, "\n"), "\n", "\n  ")
}

// writeCash prints the open invoices and the cash movements of the next
// 30 days.
func writeCash(w io.Writer, z localTimes, r view.Receivables, upcoming []view.Upcoming) {
	if len(r.Invoices) > 0 {
		fmt.Fprintf(w, "receivables %s:\n", r.Total)
		for _, inv := range r.Invoices {
			fmt.Fprintf(w, "  invoice %s/%s: %s, issued %s, due %s\n", inv.Segment, inv.Account, inv.Amount, z.at(inv.Issued), z.at(inv.Due))
		}
	}
	if len(upcoming) > 0 {
		fmt.Fprintln(w, "upcoming:")
		for _, u := range upcoming {
			estimate := ""
			if u.Estimate {
				estimate = " (estimate)"
			}
			fmt.Fprintf(w, "  %s: %s %s, %s%s\n", z.at(u.Date), u.Kind, u.Label, u.Amount, estimate)
		}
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
