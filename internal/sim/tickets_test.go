package sim

import (
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// withSupport puts hardwareFixture's app server under the next-business-day
// support contract.
var withSupport = []string{
	"    - {use: isp-pro}\n", "    - {use: isp-pro}\n    - {use: support-nbd}\n    - {use: isp-consumer}\n",
	"        psus: [{id: p1, model: psu-550w}]\n", "        psus: [{id: p1, model: psu-550w}]\n        support: support-nbd\n",
}

// twoBranches adds two offices after hardwareFixture's, each with a line
// of the office's model.
var twoBranches = []string{
	"      parts:\n        - {id: line1, model: isp-pro}\n",
	"      parts:\n        - {id: line1, model: isp-pro}\n" +
		"    - {id: north, kind: office, label: \"North branch\", utc_offset: \"+01:00\", travel: {time: 1h, cost: \"10.00\"}, " +
		"parts: [{id: line2, model: isp-pro}]}\n" +
		"    - {id: south, kind: office, label: \"South branch\", utc_offset: \"+01:00\", travel: {time: 1h, cost: \"10.00\"}, " +
		"parts: [{id: line3, model: isp-pro}]}\n",
}

// The game's start, Monday 2027-01-04 00:00 UTC, is 01:00 at the office
// (+01:00, hours 09:00 to 18:00): Friday 2027-01-08 17:00 local is 16:00
// UTC, Monday 2027-01-11 17:00 local 16:00 UTC.
const (
	fridayFive = 4*86400 + 16*3600
	mondayFive = 7*86400 + 16*3600
)

func openTicketOn(part, about string) Action {
	p := registry.Block{}
	if about != "" {
		p["about"] = registry.Value{Type: registry.Enum, Text: about}
	}
	return Action{Kind: "open_ticket", Target: part, Params: p}
}

// ticketGame is hardwareFixture with no drawn failure, its edits applied.
func ticketGame(t *testing.T, edits ...string) *Game {
	t.Helper()
	return newHardwareGame(t, noDraws, edits...)
}

// One shared site and two offices on one line model, a support contract on
// a box: a landlord, an isp and a vendor, in that order, each with its
// label, clock and what it covers; a line model first installed in play
// adds its isp last, and a restored game derives the same list.
//
// @test-link [[rule_supplier_kinds]]
// @test-link [[specification_suppliers_and_tickets_state]]
// @test-link [[rule_shared_premises_network_is_the_landlords]]
func TestSuppliersDerived(t *testing.T) {
	g := ticketGame(t, edits(shared, twoBranches, withSupport)...)
	want := []Supplier{
		{SupplierRef: SupplierRef{ID: "landlord:office", Kind: SupplierLandlord, Label: "The office's landlord"},
			Sites: []string{"office"}, Parts: []string{"line1"}},
		{SupplierRef: SupplierRef{ID: "isp:isp-pro", Kind: SupplierISP, Label: "Pro internet line"},
			Sites: []string{"north", "south"}, Parts: []string{"line2", "line3"}},
		{SupplierRef: SupplierRef{ID: "vendor:support-nbd", Kind: SupplierVendor, Label: "Next-business-day hardware support"},
			Sites: []string{"office"}, Parts: []string{"d1", "d2", "p1"}},
	}
	check := func(got, want []Supplier) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("suppliers %+v, want %d", got, len(want))
		}
		for k := range want {
			w, s := want[k], got[k]
			if s.SupplierRef != w.SupplierRef || !slices.Equal(s.Sites, w.Sites) || !slices.Equal(s.Parts, w.Parts) ||
				s.Clock.Clock != "business" || s.Clock.Hours != 9 {
				t.Errorf("supplier %d: %+v, want %+v on a {business, 9} clock", k, s, w)
			}
		}
	}
	check(g.Suppliers(), want)
	if !g.Supplied(part(t, g, "line1")) || !g.Supplied(part(t, g, "d1")) {
		t.Error("line1 or d1 without a supplier")
	}
	step(t, g, 60)
	eventGame(g).InstallPart("line4", registry.PlaceSite, 1, "isp-consumer")
	consumer := SupplierRef{ID: "isp:isp-consumer", Kind: SupplierISP, Label: "Consumer internet line"}
	for _, g := range []*Game{g, restoreSame(t, g)} {
		got := g.Suppliers()
		check(got[:3], want)
		if len(got) != 4 || got[3].SupplierRef != consumer || !slices.Equal(got[3].Sites, []string{"north"}) ||
			!slices.Equal(got[3].Parts, []string{"line4"}) {
			t.Fatalf("after installing line4: %+v", got)
		}
	}

	// Without a support contract, a box's parts have no supplier, nor has
	// an office's UPS.
	g = ticketGame(t, withUPS...)
	if g.Supplied(part(t, g, "d1")) || g.Supplied(part(t, g, "ups1")) || !g.Supplied(part(t, g, "line1")) {
		t.Error("supplied: d1 and ups1 none, line1 its isp")
	}
	if got := g.Suppliers(); len(got) != 1 || got[0].ID != "isp:isp-pro" {
		t.Errorf("suppliers %+v, want the isp alone", got)
	}
}

// A ticket opened Friday 17:00 local on a failed line, next business day
// with hours 09:00 to 18:00: ticket_opened expects it Monday 17:00 local;
// it stays open until then, when the line is restored in place and the
// ticket closes resolved. about is recorded and changes nothing.
//
// @test-link [[rule_open_ticket_action]]
// @test-link [[rule_repair_clocks]]
// @test-link [[rule_repair_ticket_statuses]]
// @test-link [[rule_hardware_notice_kinds]]
// @test-link [[req_supplier_interface]]
// @test-link [[specification_suppliers_and_tickets_state]]
func TestTicketResolvedOnItsClock(t *testing.T) {
	for _, about := range []string{"", "slow"} {
		t.Run("about "+about, func(t *testing.T) {
			g := ticketGame(t)
			stepTo(t, g, fridayFive-60)
			fail(t, g, "line1")
			stepTo(t, g, fridayFive)
			n := only(t, act(t, g, openTicketOn("line1", about)))
			want := map[string]string{"ticket": "ticket-1", "supplier": "isp:isp-pro", "supplier_kind": "isp",
				"supplier_label": "Pro internet line", "part": "line1", "part_label": "Internet line line1 at The office",
				"status": "open", "expected_by": "2027-01-11T16:00:00Z"}
			if n.Kind != NoticeTicketOpened || n.Tick != fridayFive || !sameFields(fieldsOf(n), want) {
				t.Fatalf("opened: %+v, want ticket_opened %v", n, want)
			}
			if n.Text != "Repair ticket ticket-1 opened with Pro internet line for Internet line line1 at The office; "+
				"expected by 2027-01-11T16:00:00Z." {
				t.Errorf("text %q", n.Text)
			}
			tk := Ticket{ID: "ticket-1", Supplier: "isp:isp-pro", Part: "line1", About: about, Opened: fridayFive,
				ExpectedBy: mondayFive, Status: "open", KnownIncidentAt: -1, Closed: -1}
			if got := g.Tickets(); len(got) != 1 || got[0] != tk || !g.TicketOpen(part(t, g, "line1")) {
				t.Fatalf("tickets %+v, want %+v", got, tk)
			}
			stepTo(t, g, mondayFive)
			if g.hardware.hw.parts[partLine1].failed == false || len(ticketNotices(g)) != 0 {
				t.Fatal("the line restored before the clock's end")
			}
			stepTo(t, g, mondayFive+1)
			n = only(t, ticketNotices(g))
			want["status"] = "resolved"
			delete(want, "expected_by")
			if n.Kind != NoticeTicketResolved || !sameFields(fieldsOf(n), want) ||
				n.Text != "Repair ticket ticket-1 for Internet line line1 at The office closed: fixed by Pro internet line." {
				t.Fatalf("resolved: %+v", n)
			}
			p := g.Parts()[partLine1]
			if p.Failed || p.Generation != 1 || p.Installed != 0 {
				t.Errorf("the line after its repair: %+v, want working, generation 1, its install kept", p)
			}
			tk.Status, tk.Closed = "resolved", mondayFive
			if got := g.Tickets(); len(got) != 1 || got[0] != tk || g.TicketOpen(partLine1) {
				t.Errorf("tickets %+v, want %+v", got, tk)
			}
		})
	}
}

// ticketNotices are the ticket notices emitted since the last take, the
// customers' left out.
func ticketNotices(g *Game) []Notice {
	var out []Notice
	for _, n := range g.TakeNotices() {
		if slices.Contains([]NoticeKind{NoticeTicketOpened, NoticeTicketUpdated, NoticeTicketResolved}, n.Kind) {
			out = append(out, n)
		}
	}
	return out
}

// sameFields tells whether got holds exactly want.
func sameFields(got, want map[string]string) bool {
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}

// The vendor replaces a failed disk under the support contract: a new
// part in its slot, installed at the clock's end, the array degraded until
// a rebuild.
//
// @test-link [[rule_open_ticket_action]]
// @test-link [[rule_repair_ticket_statuses]]
// @test-link [[specification_suppliers_and_tickets_state]]
func TestVendorReplacesTheDisk(t *testing.T) {
	g := ticketGame(t, withSupport...)
	step(t, g, 9*3600)
	fail(t, g, "d1")
	n := only(t, act(t, g, openTicketOn("d1", "down")))
	// Monday 09:00 UTC is 10:00 local: nine business hours end Tuesday
	// 10:00 local, 09:00 UTC.
	end := int64(86400 + 9*3600)
	if field(n, "supplier") != "vendor:support-nbd" || field(n, "part_label") != "Disk d1 of App server" ||
		field(n, "expected_by") != "2027-01-05T09:00:00Z" {
		t.Fatalf("opened: %+v", n)
	}
	stepTo(t, g, end+1)
	n = only(t, ticketNotices(g))
	if n.Kind != NoticeTicketResolved || field(n, "status") != "resolved" || field(n, "supplier_kind") != SupplierVendor {
		t.Fatalf("resolved: %+v", n)
	}
	p := g.Parts()[partD1]
	if p.Failed || p.Generation != 1 || p.Installed != end || p.Model != "hdd-4tb-nas" {
		t.Errorf("d1 after the vendor: %+v, want a new disk installed at %d", p, end)
	}
	if g.ArrayState(boxApp) != ArrayDegraded {
		t.Errorf("the array %s, want degraded until a rebuild", g.ArrayState(boxApp))
	}
}

// A ticket on a working part with no outage closes no_fault_found at its
// clock's end, the part untouched.
//
// @test-link [[rule_repair_ticket_statuses]]
func TestTicketNoFaultFound(t *testing.T) {
	g := ticketGame(t)
	step(t, g, 9*3600)
	only(t, act(t, g, openTicketOn("line1", "")))
	end := int64(86400 + 9*3600)
	stepTo(t, g, end+1)
	n := only(t, ticketNotices(g))
	if n.Kind != NoticeTicketResolved || field(n, "status") != "no_fault_found" ||
		n.Text != "Repair ticket ticket-1 for Internet line line1 at The office closed: no fault found. Pro internet line found it working." {
		t.Fatalf("closed: %+v", n)
	}
	if p := g.Parts()[partLine1]; p.Generation != 0 || p.Failed {
		t.Errorf("the line %+v, untouched", p)
	}
	if got := g.Tickets()[0]; got.Status != "no_fault_found" || got.Closed != end {
		t.Errorf("ticket %+v", got)
	}
}

// On shared premises the landlord's line, working through a network
// outage that outlasts the landlord's clock: known_incident at the clock's
// end (ticket_updated), closing when the outage ends (ticket_resolved,
// status kept); a game restored meanwhile does the same at the same ticks.
//
// @test-link [[rule_repair_ticket_statuses]]
// @test-link [[rule_shared_premises_network_is_the_landlords]]
// @test-link [[rule_hardware_notice_kinds]]
// @test-link [[specification_suppliers_and_tickets_state]]
func TestKnownIncidentClosesWithTheOutage(t *testing.T) {
	g := ticketGame(t, shared...)
	step(t, g, 9*3600)
	if !outage(g, 0, 30*time.Hour) {
		t.Fatal("no outage")
	}
	outageEnd := g.Tick() + 30*3600
	n := only(t, act(t, g, openTicketOn("line1", "")))
	if field(n, "supplier") != "landlord:office" || field(n, "supplier_label") != "The office's landlord" {
		t.Fatalf("opened: %+v", n)
	}
	end := int64(86400 + 9*3600)
	r := restoreSame(t, g)
	for _, g := range []*Game{g, r} {
		stepTo(t, g, end+1)
		n = only(t, ticketNotices(g))
		if n.Kind != NoticeTicketUpdated || field(n, "status") != "known_incident" ||
			n.Text != "Repair ticket ticket-1 for Internet line line1 at The office: known incident, "+
				"a network outage at The office. It closes when the outage ends." {
			t.Fatalf("at the clock's end: %+v", n)
		}
		if tk := g.Tickets()[0]; tk.Status != "known_incident" || tk.KnownIncidentAt != end || tk.Closed != -1 ||
			!g.TicketOpen(partLine1) {
			t.Fatalf("ticket %+v", tk)
		}
		restoreSame(t, g)
		stepTo(t, g, outageEnd)
		if len(ticketNotices(g)) != 0 {
			t.Fatal("closed before the outage ends")
		}
		stepTo(t, g, outageEnd+1)
		n = only(t, ticketNotices(g))
		if n.Kind != NoticeTicketResolved || field(n, "status") != "known_incident" || field(n, "ticket") != "ticket-1" {
			t.Fatalf("at the outage's end: %+v", n)
		}
		if tk := g.Tickets()[0]; tk.Status != "known_incident" || tk.KnownIncidentAt != end || tk.Closed != outageEnd {
			t.Errorf("ticket %+v", tk)
		}
		if p := g.Parts()[partLine1]; p.Generation != 0 {
			t.Errorf("the line %+v, untouched", p)
		}
	}
}

// During a network outage at an office, the ISP's ticket on its working
// line becomes a known incident at its clock's end, while the vendor's
// ticket on a working disk of a box there closes no_fault_found: a vendor
// knows nothing of the network (spec D375).
//
// @test-link [[rule_repair_ticket_statuses]]
func TestOnlyNetworkSuppliersKnowAnIncident(t *testing.T) {
	g := ticketGame(t, withSupport...)
	step(t, g, 9*3600)
	if !outage(g, 0, 30*time.Hour) {
		t.Fatal("no outage")
	}
	only(t, act(t, g, openTicketOn("line1", "")))
	only(t, act(t, g, openTicketOn("d1", "")))
	end := int64(86400 + 9*3600)
	stepTo(t, g, end+2)
	got := map[string]string{}
	for _, n := range ticketNotices(g) {
		got[field(n, "part")] = string(n.Kind) + " " + field(n, "status")
	}
	want := map[string]string{"line1": string(NoticeTicketUpdated) + " known_incident", "d1": string(NoticeTicketResolved) + " no_fault_found"}
	if !sameFields(got, want) {
		t.Fatalf("at the clocks' end: %v, want %v", got, want)
	}
	tk := g.Tickets()
	if tk[0].Status != "known_incident" || tk[0].Closed != -1 || tk[1].Status != "no_fault_found" || tk[1].Closed != end+1 {
		t.Errorf("tickets %+v", tk)
	}
}

// A game restored with an open ticket resolves it at the same tick; a
// decoded ticket out of range is refused.
//
// @test-link [[specification_suppliers_and_tickets_state]]
// @test-link [[specification_hardware_state_section]]
func TestTicketRestores(t *testing.T) {
	g := ticketGame(t)
	step(t, g, 9*3600)
	fail(t, g, "line1")
	only(t, act(t, g, openTicketOn("line1", "other")))
	step(t, g, 3600)
	r := restoreSame(t, g)
	if got, want := r.Tickets(), g.Tickets(); !slices.Equal(got, want) {
		t.Fatalf("restored tickets %+v, want %+v", got, want)
	}
	end := int64(86400 + 9*3600)
	for _, g := range []*Game{g, r} {
		stepTo(t, g, end+1)
		if n := only(t, ticketNotices(g)); n.Tick != end || field(n, "status") != "resolved" {
			t.Errorf("resolved %+v, want at %d", n, end)
		}
	}
	// An open ticket expected before the tick now, or naming a supplier
	// beyond the list, is refused.
	g = ticketGame(t)
	step(t, g, 9*3600)
	only(t, act(t, g, openTicketOn("line1", "")))
	g.hardware.hw.tickets[0].expected = g.Tick() - 1
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("an open ticket expected in the past restored")
	}
	g.hardware.hw.tickets[0].expected = end
	g.hardware.hw.tickets[0].supplier = 5
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("a ticket with supplier 5 restored")
	}
}
