package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/view"
)

var authorStateCommand = command{
	group:   "author",
	name:    "state",
	usage:   "<game.json> [--json] [--view player|omniscient]",
	summary: "print the game's state in a view",
	run:     runAuthorState,
}

// @spec-link [[api_author_commands]]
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
// and in the segments' local times. It prints only what the document
// carries: the business signals (tickets, social) are read with history.
// @spec-link [[specification_v03_view_documents]]
func writeState(w io.Writer, z localTimes, d view.Document) {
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
		fmt.Fprintln(w)
		if s.Accounts != nil {
			writeAccounts(w, z, s.ID, *s.Accounts)
		}
	}
	writeBoxes(w, z, d.Boxes)
	writeLanes(w, d)
	writeHardware(w, z, d)
	writeDurability(w, z, d)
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
		writeHardwareTruth(w, z, d.Omniscient.Hardware)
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
// @spec-link [[specification_v03_view_documents]]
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
// @spec-link [[specification_v03_view_documents]]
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

// writeHardware prints, with a hardware block, the sites, where the
// player is, each site's inventory, the shop, the service fees, the
// suppliers and the repair tickets, as the state document gives them;
// nothing without one.
// @spec-link [[specification_v04_view_documents]]
func writeHardware(w io.Writer, z localTimes, d view.Document) {
	if d.Player == nil {
		return
	}
	for _, s := range d.Sites {
		known := "not known"
		if s.Known {
			known = "known"
		}
		fmt.Fprintf(w, "site %s (%s, %s, UTC%s): %s, travel %s for %s", s.ID, s.Label, s.Kind, s.UTCOffset, known,
			time.Duration(s.Travel.Time)*time.Second, s.Travel.Cost)
		if s.RemoteHands != nil {
			fmt.Fprintf(w, ", remote hands %s", s.RemoteHands.Cost)
		}
		if s.Contractor != nil {
			fmt.Fprintf(w, ", contractor %s", s.Contractor.Cost)
		}
		fmt.Fprintln(w)
	}
	p := d.Player
	switch {
	case p.Site != nil:
		fmt.Fprintf(w, "player: on %s", *p.Site)
	case p.Travelling != nil:
		fmt.Fprintf(w, "player: travelling to %s, arriving %s", *p.Travelling, z.at(*p.Arriving))
	default:
		fmt.Fprint(w, "player: elsewhere")
	}
	for _, a := range p.Then {
		fmt.Fprintf(w, "; then %s on %s", a.Action, a.Target)
	}
	fmt.Fprintln(w)
	for _, inv := range d.Inventory {
		writeInventory(w, z, inv)
	}
	for _, m := range d.Shop.Models {
		fmt.Fprintf(w, "shop %s (%s, %s): %s, %s", m.ID, m.Label, m.Kind, m.Price, m.Mark)
		if m.Reason != "" {
			fmt.Fprintf(w, " (%s)", m.Reason)
		}
		fmt.Fprintln(w)
	}
	if d.Costs.ServiceFees != nil {
		for _, f := range *d.Costs.ServiceFees {
			fmt.Fprintf(w, "service fee %s: %s, %s a month\n", f.Subject, f.Label, f.Amount)
		}
	}
	writeSuppliers(w, z, d)
}

// writeSuppliers prints the suppliers, each with its clock and what it
// covers, and every repair ticket with its instants.
// @spec-link [[specification_v04_view_documents]]
func writeSuppliers(w io.Writer, z localTimes, d view.Document) {
	if d.Suppliers != nil {
		for _, s := range *d.Suppliers {
			fmt.Fprintf(w, "supplier %s (%s, %s): %s, covers %s\n", s.ID, s.Label, s.Kind, s.Clock, strings.Join(s.Covers.Parts, ", "))
		}
	}
	if d.Tickets == nil {
		return
	}
	for _, t := range *d.Tickets {
		fmt.Fprintf(w, "ticket %s (%s) with %s: %s, opened %s", t.ID, t.PartLabel, t.Supplier, t.Status, z.at(t.Opened))
		if t.About != nil {
			fmt.Fprintf(w, ", about %s", *t.About)
		}
		fmt.Fprintf(w, ", expected by %s", z.at(t.ExpectedBy))
		if t.KnownIncidentAt != nil {
			fmt.Fprintf(w, ", known incident at %s", z.at(*t.KnownIncidentAt))
		}
		if t.Closed != nil {
			fmt.Fprintf(w, ", closed %s", z.at(*t.Closed))
		}
		fmt.Fprintln(w)
	}
}

// writeInventory prints a site's power, parts, arrays, spares and orders.
// @spec-link [[specification_v04_view_documents]]
func writeInventory(w io.Writer, z localTimes, inv view.Inventory) {
	switch {
	case inv.Power == nil:
		fmt.Fprintf(w, "power %s: not known\n", inv.Site)
	case inv.BatteryEnds != nil:
		fmt.Fprintf(w, "power %s: %s until %s\n", inv.Site, *inv.Power, z.at(*inv.BatteryEnds))
	default:
		fmt.Fprintf(w, "power %s: %s\n", inv.Site, *inv.Power)
	}
	for _, p := range inv.Parts {
		status := "not known"
		if p.Status != nil {
			status = *p.Status
		}
		fmt.Fprintf(w, "part %s (%s, %s): %s", p.ID, p.Label, p.ModelLabel, status)
		if p.Pending != nil {
			fmt.Fprintf(w, "; %s at %s", p.Pending.Action, z.at(p.Pending.At))
		}
		fmt.Fprintln(w)
	}
	for _, a := range inv.Arrays {
		state := "not known"
		if a.State != nil {
			state = *a.State
		}
		fmt.Fprintf(w, "array %s (%s): %s", a.Box, a.Level, state)
		if a.Rebuild != nil {
			fmt.Fprintf(w, ", %d%%, ends %s", a.Rebuild.Progress, z.at(a.Rebuild.Ends))
		}
		fmt.Fprintln(w)
	}
	for _, s := range inv.Spares {
		fmt.Fprintf(w, "spares %s: %d %s\n", inv.Site, s.Count, s.Model)
	}
	for _, o := range inv.Orders {
		fmt.Fprintf(w, "order %s: %d %s, arriving %s\n", inv.Site, o.Count, o.Model, z.at(o.Arriving))
	}
}

// writeHardwareTruth prints what the omniscient view adds of the hardware:
// each part's status and next failure, each rebuild's draw, each box's
// cause.
func writeHardwareTruth(w io.Writer, z localTimes, h *view.OmniscientHardware) {
	if h == nil {
		return
	}
	for _, p := range h.Parts {
		fmt.Fprintf(w, "part %s: %s", p.ID, p.Status)
		if p.NextFailure != nil {
			fmt.Fprintf(w, ", fails at %s", z.at(*p.NextFailure))
		}
		fmt.Fprintln(w)
	}
	for _, r := range h.Rebuilds {
		fmt.Fprintf(w, "rebuild %s: read error drawn %v\n", r.Box, r.UREHit)
	}
	for _, b := range h.Boxes {
		if b.Cause != nil {
			fmt.Fprintf(w, "box %s: cause %s\n", b.ID, *b.Cause)
		}
	}
}

// writeLanes prints the third parties, then each lane: its source, its
// name and its route, each call as the line it crosses, and no number,
// its dots not monitored.
//
// @spec-link [[specification_v05_view_documents]]
// @spec-link [[rule_lanes_exist_without_monitoring]]
func writeLanes(w io.Writer, d view.Document) {
	for _, tp := range d.ThirdParties {
		fmt.Fprintf(w, "third party %s: %s\n", tp.ID, tp.Label)
	}
	for _, l := range d.Lanes {
		fmt.Fprintf(w, "lane %s %s", l.Source.Kind, l.Source.ID)
		if name := l.Journey + l.Workload; name != "" && name != l.Source.ID {
			fmt.Fprintf(w, " %s", name)
		}
		if l.Label != "" {
			fmt.Fprintf(w, " (%s)", l.Label)
		}
		calls := make([]string, 0, len(l.Route))
		for _, c := range l.Route {
			if c.From == "" {
				calls = append(calls, c.Box)
			} else {
				calls = append(calls, c.From+">"+c.Box)
			}
		}
		fmt.Fprintf(w, ": %s", strings.Join(calls, ", "))
		if !l.Monitored {
			fmt.Fprint(w, "; not monitored")
		}
		fmt.Fprintln(w)
	}
}

// writeBoxes prints each box: its kind and size, its metrics (a disk gauge
// with its capacity), the data it holds by name, and its action in
// progress.
func writeBoxes(w io.Writer, z localTimes, boxes []view.Box) {
	for _, b := range boxes {
		fmt.Fprintf(w, "box %s (%s, %s):", b.ID, b.Kind, b.Size.ID)
		for _, name := range sortedKeys(b.Metrics) {
			if m := b.Metrics[name]; m != nil {
				fmt.Fprintf(w, " %s %d", name, *m)
			} else {
				fmt.Fprintf(w, " %s nodata", name)
			}
		}
		if b.CapacityGB != nil {
			fmt.Fprintf(w, " of %d GB", *b.CapacityGB)
		}
		for _, dt := range b.Data {
			fmt.Fprintf(w, "; holds %s", dt.Name)
		}
		if b.Encrypted {
			fmt.Fprint(w, "; encrypted")
		}
		if b.Action != nil {
			fmt.Fprintf(w, "; %s, up at %s", b.Action.Kind, z.at(b.Action.UpAt))
		}
		fmt.Fprintln(w)
	}
}
