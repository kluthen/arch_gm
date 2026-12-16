package sim

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/sim/books"
)

// tickOf is the tick of an instant of g's game.
func tickOf(t *testing.T, g *Game, instant string) int64 {
	t.Helper()
	at, err := time.Parse(time.RFC3339, instant)
	if err != nil {
		t.Fatal(err)
	}
	return g.clock.TicksTo(at)
}

// entriesAt is the journal's entries booked at tick.
func entriesAt(g *Game, tick int64) []ledger.Entry {
	var out []ledger.Entry
	for _, e := range g.books.Ledger().Journal().Entries(0) {
		if e.Tick == tick {
			out = append(out, e)
		}
	}
	return out
}

// billingNotices is the billing notices taken from g's outbox.
func billingNotices(g *Game) []Notice {
	var out []Notice
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeBilling {
			out = append(out, n)
		}
	}
	return out
}

// runTo steps g until the tick it is at is tick.
func runTo(t *testing.T, g *Game, tick int64) {
	t.Helper()
	if n := tick - g.Tick(); n > 0 {
		step(t, g, n)
	}
}

// A scenario without day-level cash has no daily batch: its billing stays
// the 1st's own queue entry, and its encoding has no daily batch section.
//
// @test-link [[specification_daily_batch_queue_entry]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestNoDailyBatchWithoutDayLevelCash(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	if g.books.DayCash() || g.books.NextBatch() != -1 || len(g.optional) != 0 {
		t.Fatalf("a v0.1-shaped game: day-level cash %v, next batch %d, %d optional sections", g.books.DayCash(), g.books.NextBatch(), len(g.optional))
	}
	s := defaults()
	s.payroll = "100.00"
	g = newGame(t, s, Options{})
	if !g.books.DayCash() || g.books.NextBatch() != 86400 || !slices.Equal(g.optional, []*optionalSection{dailyBatchSection}) {
		t.Fatalf("a game with payroll: day-level cash %v, next batch %d, sections %v", g.books.DayCash(), g.books.NextBatch(), g.optional)
	}
}

// Payroll is paid at the batch of the month's last working day: the Friday
// before a month ending on a Sunday. The 1st's billing books every
// first_of_month line and no payroll. Each batch that booked anything gives
// one billing notice with every v0.3 part.
//
// @test-link [[rule_payroll_last_working_day]]
// @test-link [[rule_daily_batch]]
// @test-link [[specification_daily_batch_queue_entry]]
func TestPayrollOnTheFridayBefore(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-27T00:00:00Z", "2027-02-02T00:00:00Z"
	s.cash, s.payroll = "800.00", "300.00"
	g := newGame(t, s, Options{})
	g.TakeNotices()

	friday := tickOf(t, g, "2027-01-29T00:00:00Z") // January 2027 ends on a Sunday
	runTo(t, g, friday+1)
	entries := g.books.Ledger().Journal().Entries(0)
	if len(entries) != 1 || entries[0].Tick != friday || entries[0].Kind != ledger.KindRecurringExpense ||
		entries[0].Subject != "salaries" || entries[0].Description != "Salaries" || entries[0].Amount != -300*money.MicrosPerUnit {
		t.Fatalf("by the Friday's batch the journal holds %+v, want the payroll alone", entries)
	}
	notices := billingNotices(g)
	if len(notices) != 1 || notices[0].Tick != friday {
		t.Fatalf("billing notices %+v, want one, at the Friday's batch", notices)
	}
	want := []Field{{Name: "revenue", Value: "0.00"}, {Name: "invoice_payments", Value: "0.00"}, {Name: "charges", Value: "0.00"}, {Name: "expenses", Value: "300.00"}, {Name: "balance", Value: "500.00"}}
	if !slices.Equal(notices[0].Fields, want) {
		t.Errorf("the payroll's billing notice has %+v, want %+v", notices[0].Fields, want)
	}

	first := tickOf(t, g, "2027-02-01T00:00:00Z")
	runTo(t, g, first+1)
	var got []string
	for _, e := range g.books.Ledger().Journal().Entries(1) {
		if e.Tick != first {
			t.Errorf("entry %+v booked off the 1st: the weekend's batches book nothing", e)
		}
		got = append(got, string(e.Kind)+":"+e.Subject)
	}
	if want := []string{"subscription_revenue:bakeries", "hosting_charge:app", "hosting_charge:db", "recurring_expense:tools"}; !slices.Equal(got, want) {
		t.Errorf("the 1st's billing booked %v, want %v", got, want)
	}
	notices = billingNotices(g)
	if len(notices) != 1 || notices[0].Tick != first || notices[0].Fields[1] != (Field{Name: "invoice_payments", Value: "0.00"}) {
		t.Errorf("billing notices after the Friday: %+v, want the 1st's alone, invoice payments included", notices)
	}
	if g.books.NextBilling() != tickOf(t, g, "2027-03-01T00:00:00Z") || g.books.NextBatch() != first+86400 {
		t.Errorf("after the 1st: next billing %d, next batch %d", g.books.NextBilling(), g.books.NextBatch())
	}
}

// The start instant belongs to before the game: a game starting at 00:00
// on its month's last working day pays no payroll then, and one starting on
// a 1st books no billing at tick 0.
//
// @test-link [[rule_daily_batch]]
// @test-link [[rule_payroll_last_working_day]]
func TestNothingBookedAtTheStartInstant(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-29T00:00:00Z", "2027-02-01T00:01:00Z"
	s.payroll = "300.00"
	g := newGame(t, s, Options{})
	if g.books.NextBatch() != 86400 {
		t.Fatalf("the first batch is at tick %d, want 86400", g.books.NextBatch())
	}
	runTo(t, g, tickOf(t, g, "2027-02-01T00:00:00Z"))
	if n := g.books.Ledger().Journal().Len(); n != 0 {
		t.Fatalf("%d entries before the 1st: the payroll due at the start was settled before the game", n)
	}

	s.start, s.end = "2027-02-01T00:00:00Z", "2027-02-02T00:01:00Z"
	g = newGame(t, s, Options{})
	runTo(t, g, 86400)
	if n := g.books.Ledger().Journal().Len(); n != 0 {
		t.Fatalf("%d entries on the start's day: the 1st at the start was settled before the game", n)
	}
	if g.books.NextBilling() != tickOf(t, g, "2027-03-01T00:00:00Z") {
		t.Errorf("the first billing is at %d, want the next 1st", g.books.NextBilling())
	}
}

// Cash moves on any day, so a game can go bankrupt between two 1sts, at the
// batch that took the balance below the overdraft.
//
// @test-link [[rule_cash_checks_on_any_day]]
// @test-link [[rule_bankruptcy_below_overdraft]]
// @test-link [[req_cash_at_realistic_times]]
func TestBankruptcyBetweenTwoFirsts(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-20T00:00:00Z", "2027-02-15T00:00:00Z"
	s.cash, s.overdraft, s.payroll = "200.00", "50.00", "260.00"
	g := newGame(t, s, Options{})
	stop := step(t, g, g.EndTick())
	friday := tickOf(t, g, "2027-01-29T00:00:00Z")
	if stop.Reason != StopEnded || g.Tick() != friday+1 {
		t.Fatalf("the game stopped (%v) at tick %d, want ended after the payroll's tick %d", stop.Reason, g.Tick(), friday)
	}
	r, _ := g.Result()
	if r.Outcome != OutcomeLost || r.Reason != "bankrupt" || r.Cash != -60*money.MicrosPerUnit {
		t.Errorf("result %s (%s), cash %d", r.Outcome, r.Reason, r.Cash)
	}
}

// An entry booked outside a batch runs the cash checks at once, and a
// failure they find ends the game at that tick; the checks' failures keep
// the ledger's order when a tick runs them more than once.
//
// @test-link [[rule_cash_checks_on_any_day]]
// @test-link [[specification_daily_batch_queue_entry]]
// @test-link [[rule_failures_on_one_tick_ordered]]
func TestOutsideEntryCheckedAtOnce(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-04T00:00:00Z", "2027-01-10T00:00:00Z"
	s.cash, s.payroll = "100.00", "1.00"
	s.objectives = "  - {kind: survive}\n  - {kind: keep_cash_above, params: {amount: \"50.00\"}}\n"
	var g *Game
	const refundAt = 3*86400 + 4321
	g = newGame(t, s, Options{LayerHook: func(l Layer, begin bool) {
		if l == LayerFlow && begin && g.tick == refundAt {
			g.bookOutside(ledger.KindRefund, "bakeries", "1 refund", -60*money.MicrosPerUnit)
			g.bookOutside(ledger.KindRefund, "bakeries", "1 refund", -60*money.MicrosPerUnit)
		}
	}})
	stop := step(t, g, g.EndTick())
	if stop.Reason != StopEnded || g.Tick() != refundAt+1 {
		t.Fatalf("the game stopped (%v) at tick %d, want ended at the refunds' tick %d", stop.Reason, g.Tick(), refundAt)
	}
	r, _ := g.Result()
	// survive fails with the bankruptcy, keep_cash_above with the checks.
	if want := []Failure{{Bankrupt: true}, {Objective: 0}, {Objective: 1}}; !slices.Equal(r.Failures, want) {
		t.Errorf("failures %+v, want %+v", r.Failures, want)
	}

	var c books.TickCash
	c.Add([]ledger.Failure{{Objective: 3}})
	c.Add([]ledger.Failure{{Bankrupt: true}, {Objective: 1}, {Objective: 3}})
	if want := []ledger.Failure{{Bankrupt: true}, {Objective: 1}, {Objective: 3}}; !c.Checked || !slices.Equal(c.Failures, want) {
		t.Errorf("two runs of the checks gave %+v, want %+v once each", c, want)
	}
}

// The daily batch's next tick is state, written in its own section, which
// a restored game reads back.
//
// @test-link [[specification_daily_batch_queue_entry]]
// @test-link [[specification_state_optional_sections]]
func TestDailyBatchSectionRoundTrip(t *testing.T) {
	s := defaults()
	s.payroll = "10.00"
	g := newGame(t, s, Options{})
	step(t, g, 2*86400+5)
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if r.books.NextBatch() != 3*86400 || r.Hash() != g.Hash() {
		t.Errorf("restored next batch %d, hash %s; want %d, %s", r.books.NextBatch(), r.Hash(), 3*86400, g.Hash())
	}
	state := g.Encode()
	bad := append(bytes.Clone(state[:len(state)-8]), 1, 0, 0, 0, 0, 0, 0, 0)
	if _, err := Restore(g.sc, g.set, bad, g.EncodeOutputs()); err == nil {
		t.Error("a next batch off midnight restored")
	}
}
