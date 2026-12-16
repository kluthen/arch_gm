package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The fixture's start moved to 00:00 on the 1st, so the start's 1st is
// the game's first 1st and 1 February its second.
var startOnTheFirst = []string{`start: "2027-01-04T00:00:00Z"`, `start: "2027-01-01T00:00:00Z"`}

// serviceFeeRows is the upcoming rows of kind service_fee.
func serviceFeeRows(g *Game) []ledger.Upcoming {
	var out []ledger.Upcoming
	for _, r := range g.Upcoming() {
		if r.Kind == ledger.KindServiceFee {
			out = append(out, r)
		}
	}
	return out
}

// The office's line is not charged for the start's month: nothing is
// booked on the start's 1st; on the second 1st it is booked after the
// recurring expenses, failed as it is, and the billing notice counts it in
// its expenses. The app server, on the office, is never metered and books
// no hosting_charge; the database, in the cloud, is billed as before.
//
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[rule_site_box_not_billed_hosting]]
// @test-link [[rule_billing_on_the_first]]
// @test-link [[rule_cash_timing_in_view]]
func TestLineFeeOnTheSecondFirst(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, startOnTheFirst...)
	(&entryGame{g: g}).FailPart(partLine1)
	if e := entriesAt(g, 0); len(e) != 0 {
		t.Fatalf("entries at the start's 1st: %+v", e)
	}
	feb := tickOf(t, g, "2027-02-01T00:00:00Z")
	runTo(t, g, feb-20*86400)
	if u := g.books.Ledger().Meters().Usage(0); len(u) != 0 {
		t.Errorf("the app server is metered: %v", u)
	}
	want := []ledger.Upcoming{{Tick: feb, Kind: ledger.KindServiceFee, Subject: "line1", Label: "Pro internet line, The office", Amount: -money.Amount(70 * money.MicrosPerUnit)}}
	if rows := serviceFeeRows(g); !slices.Equal(rows, want) {
		t.Errorf("upcoming service fees %+v, want %+v", rows, want)
	}
	for _, r := range g.Upcoming() {
		if r.Kind == ledger.KindHostingCharge && r.Subject == "app" {
			t.Errorf("an upcoming hosting row for the app server: %+v", r)
		}
	}
	g.TakeNotices()
	runTo(t, g, feb+1)

	var kinds []string
	for _, e := range entriesAt(g, feb) {
		kinds = append(kinds, string(e.Kind)+" "+e.Subject)
		if e.Kind == ledger.KindServiceFee && e.Amount != -70*money.MicrosPerUnit {
			t.Errorf("line1's fee %s, want -70.00", e.Amount.Display())
		}
	}
	wantKinds := []string{"subscription_revenue bakeries", "hosting_charge db", "recurring_expense tools", "service_fee line1"}
	if !slices.Equal(kinds, wantKinds) {
		t.Errorf("entries on 1 February %v, want %v", kinds, wantKinds)
	}
	notices := billingNotices(g)
	if len(notices) != 1 || field(notices[0], "expenses") != "110.00" {
		t.Errorf("billing notices %+v, want one with expenses 110.00 (40.00 + the line's 70.00)", notices)
	}
}

// On a shared site the line is the landlord's, which the rent covers: no
// service fee, no upcoming row, and the billing notice's expenses are the
// recurring expenses alone.
//
// @test-link [[rule_hardware_ledger_entry_kinds]]
func TestSharedSiteLineNotBilled(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, append(slices.Clone(startOnTheFirst), "kind: office", "kind: shared")...)
	if f := g.serviceFees(); f != nil {
		t.Fatalf("service fees %+v, want none", f)
	}
	feb := tickOf(t, g, "2027-02-01T00:00:00Z")
	runTo(t, g, feb-20*86400)
	if rows := serviceFeeRows(g); rows != nil {
		t.Errorf("upcoming service fees %+v, want none", rows)
	}
	g.TakeNotices()
	runTo(t, g, feb+1)
	for _, e := range entriesAt(g, feb) {
		if e.Kind == ledger.KindServiceFee {
			t.Errorf("a service fee booked: %+v", e)
		}
	}
	notices := billingNotices(g)
	if len(notices) != 1 || field(notices[0], "expenses") != "40.00" {
		t.Errorf("billing notices %+v, want one with expenses 40.00", notices)
	}
}

// A line installed during play is in the upcoming rows from the next 1st,
// after the lines before it, at the fee kept with it; a support contract
// pays after every line, its subject the box it covers.
//
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[rule_cash_timing_in_view]]
func TestLineSubscribedInPlay(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true},
		"- {use: isp-pro}", "- {use: isp-pro}\n    - {use: support-nbd}",
		"psus: [{id: p1, model: psu-550w}]", "psus: [{id: p1, model: psu-550w}]\n        support: support-nbd")
	step(t, g, 3600)
	feb := tickOf(t, g, "2027-02-01T00:00:00Z")
	contract := ledger.Upcoming{Tick: feb, Kind: ledger.KindServiceFee, Subject: "app", Label: "Next-business-day hardware support, App server", Amount: -25 * money.MicrosPerUnit}
	line1 := ledger.Upcoming{Tick: feb, Kind: ledger.KindServiceFee, Subject: "line1", Label: "Pro internet line, The office", Amount: -70 * money.MicrosPerUnit}
	if rows := serviceFeeRows(g); !slices.Equal(rows, []ledger.Upcoming{line1, contract}) {
		t.Errorf("before: %+v", rows)
	}
	i := (&entryGame{g: g}).InstallPart("line2", registry.PlaceSite, 0, "isp-pro")
	g.hardware.hw.parts[i].fee = 70 * money.MicrosPerUnit
	line2 := line1
	line2.Subject = "line2"
	if rows := serviceFeeRows(g); !slices.Equal(rows, []ledger.Upcoming{line1, line2, contract}) {
		t.Errorf("after line2's install: %+v", rows)
	}
}

// With a hardware block the result carries the four money totals.
//
// @test-link [[rule_end_of_game_result]]
// @test-link [[rule_hardware_ledger_entry_kinds]]
func TestResultHardwareTotals(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, `end:   "2027-02-15T00:00:00Z"`, `end:   "2027-01-21T00:00:00Z"`)
	step(t, g, 60)
	if _, f := g.books.Ledger().Travel(g.tick, "office", "The office", 6*money.MicrosPerUnit); f != nil {
		t.Fatalf("failures %+v", f)
	}
	runTo(t, g, tickOf(t, g, "2027-01-21T00:00:00Z"))
	r, ok := g.Result()
	if !ok {
		t.Fatal("no result")
	}
	want := ledger.HardwareTotals{Travel: 6 * money.MicrosPerUnit}
	if r.Hardware == nil || *r.Hardware != want {
		t.Errorf("hardware totals %+v, want %+v", r.Hardware, want)
	}
}
