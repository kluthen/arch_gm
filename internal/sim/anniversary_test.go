package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// kinds lists entries as kind:subject:amount.
func kinds(entries []ledger.Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, string(e.Kind)+":"+e.Subject+":"+registry.MoneyText(e.Amount))
	}
	return out
}

// An anniversary segment's customers pay on their own days: the start's
// ten spread from the 1st to the 26th, nothing for them in the 1st's
// billing but their own group's revenue after it; a sign-up pays its first
// month at the next batch, with the group due that day.
//
// @test-link [[rule_anniversary_billing]]
// @test-link [[rule_daily_batch]]
// @test-link [[specification_daily_batch_queue_entry]]
func TestAnniversaryMonthly(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-04T00:00:00Z", "2027-02-02T00:00:00Z"
	s.billing, s.perMonth, s.churn = "{model: anniversary}", "0", "{model: linear_hazard, base_per_month: 0}"
	g := newGame(t, s, Options{})
	if !g.books.DayCash() || market.SeamOf(&g.market).Seg(0).Groups() == nil || !slices.Equal(g.optional, []*optionalSection{dailyBatchSection, anniversarySection}) {
		t.Fatalf("an anniversary game: day-level cash %v, groups %v, sections %v", g.books.DayCash(), market.SeamOf(&g.market).Seg(0).Groups(), g.optional)
	}

	// Day 6's group, one customer, pays on the 6th; nothing on the 5th.
	sixth := tickOf(t, g, "2027-01-06T00:00:00Z")
	runTo(t, g, sixth+1)
	if got := kinds(g.books.Ledger().Journal().Entries(0)); !slices.Equal(got, []string{"subscription_revenue:bakeries:49.00"}) {
		t.Fatalf("by the 6th's batch: %v, want day 6's customer alone", got)
	}
	if e := g.books.Ledger().Journal().Entries(0)[0]; e.Tick != sixth || e.Description != "1 customer × 49.00" {
		t.Errorf("the 6th's entry: %+v", e)
	}

	// Two sign-ups on the 6th pay on the 7th, beside nobody: day 7 has no group.
	seg := market.SeamOf(&g.market).Seg(0)
	seg.ForceCustomers(seg.State().Customers + 2)
	seg.Groups().Join(2)
	seventh := tickOf(t, g, "2027-01-07T00:00:00Z")
	runTo(t, g, seventh+1)
	if got := kinds(entriesAt(g, seventh)); !slices.Equal(got, []string{"subscription_revenue:bakeries:98.00"}) {
		t.Fatalf("the 7th's batch: %v, want the two sign-ups' first month", got)
	}
	if seg.Groups().Days[6] != 2 || seg.Groups().Pending != 0 {
		t.Errorf("the sign-ups' billing day: groups %v, pending %d", seg.Groups().Days, seg.Groups().Pending)
	}

	// The 1st: the month's billing first, without the anniversary segment,
	// then day 1's group.
	first := tickOf(t, g, "2027-02-01T00:00:00Z")
	runTo(t, g, first+1)
	entries := entriesAt(g, first)
	if len(entries) != 4 || entries[0].Kind != ledger.KindHostingCharge || entries[1].Kind != ledger.KindHostingCharge ||
		kinds(entries[2:])[0] != "recurring_expense:tools:-40.00" || kinds(entries[3:])[0] != "subscription_revenue:bakeries:49.00" {
		t.Errorf("the 1st's batch: %v, want hosting, tools, then day 1's customer", kinds(entries))
	}
	if seg.MonthlyValue() != 49*money.MicrosPerUnit {
		t.Errorf("a monthly plan's MRR per customer: %d", seg.MonthlyValue())
	}
}

// A yearly plan's customers renew on their date each year, paying
// annual_price, the start's spread over the year after it (spec D234);
// the MRR counts a twelfth of it, rounded down.
//
// @test-link [[rule_anniversary_billing]]
func TestAnniversaryYearly(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-04T00:00:00Z", "2027-02-02T00:00:00Z"
	s.customers = 12
	s.billing, s.perMonth, s.churn = `{model: anniversary, period: year, annual_price: "490.00"}`, "0", "{model: linear_hazard, base_per_month: 0}"
	g := newGame(t, s, Options{})
	seg := market.SeamOf(&g.market).Seg(0)
	if !seg.Plan().Yearly || seg.Plan().Price != 490*money.MicrosPerUnit || seg.MonthlyValue() != 40_833_333 {
		t.Fatalf("the yearly plan: %+v", seg.Plan())
	}
	// Customer 0 renews on 5 January (the start's date plus one day),
	// customer 1 on 4 February (plus 31): none of the others in the game.
	renewal, first := tickOf(t, g, "2027-01-05T00:00:00Z"), tickOf(t, g, "2027-02-01T00:00:00Z")
	step(t, g, g.EndTick())
	if got := kinds(entriesAt(g, renewal)); len(got) != 1 || got[0] != "subscription_revenue:bakeries:490.00" {
		t.Errorf("5 January's batch: %v, want customer 0's renewal alone", got)
	} else if e := entriesAt(g, renewal)[0]; e.Description != "1 customer × 490.00 a year" {
		t.Errorf("the renewal reads %q", e.Description)
	}
	for _, e := range entriesAt(g, first) {
		if e.Kind == ledger.KindSubscriptionRevenue {
			t.Errorf("the 1st's batch books %+v: a yearly segment is not billed on the 1st", e)
		}
	}
	if n := len(g.books.Ledger().Journal().Entries(0)); n != 4 {
		t.Errorf("%v in the game, want customer 0's renewal and the 1st's billing: the others renew later", kinds(g.books.Ledger().Journal().Entries(0)))
	}
	r, _ := g.Result()
	want := money.Amount(12 * 40_833_333)
	if r.Segments[0].MRRStart != want || r.Segments[0].MRREnd != want {
		t.Errorf("MRR %d to %d, want %d", r.Segments[0].MRRStart, r.Segments[0].MRREnd, want)
	}
	if v := g.value(g.monitoring.obsByName["mrr"], g.Tick()); v.Int != int64(want) {
		t.Errorf("the mrr observable: %+v, want %d", v, want)
	}

	s.billing = "{model: anniversary, period: year}"
	if p := market.SeamOf(&newGame(t, s, Options{}).market).Seg(0).Plan(); p.Price != 12*49*money.MicrosPerUnit || p.MonthlyValue != 49*money.MicrosPerUnit {
		t.Errorf("a yearly plan without annual_price: %+v, want 12 × the monthly price", p)
	}
}

// The groups follow the customers who leave and join, and the anniversary
// section carries them through a restore.
//
// @test-link [[rule_anniversary_billing]]
// @test-link [[specification_state_optional_sections]]
func TestAnniversaryGroupsFollowTheCustomers(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-04T00:00:00Z", "2027-01-20T00:00:00Z"
	s.customers, s.perMonth = 40, "60"
	s.churn = "{model: linear_hazard, base_per_month: 0.5}"
	s.billing = "{model: anniversary}"
	g := newGame(t, s, Options{})
	step(t, g, 10*86400+77)
	seg := market.SeamOf(&g.market).Seg(0)
	if seg.State().LostOther == 0 || seg.State().Won == 0 {
		t.Fatalf("the test needs customers lost and won: lost %d, won %d", seg.State().LostOther, seg.State().Won)
	}
	if seg.Groups().Customers() != seg.State().Customers {
		t.Fatalf("the groups hold %d customers, the segment %d", seg.Groups().Customers(), seg.State().Customers)
	}
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(market.SeamOf(&r.market).Seg(0).Groups().Days, seg.Groups().Days) || market.SeamOf(&r.market).Seg(0).Groups().Pending != seg.Groups().Pending {
		t.Errorf("restored groups %v pending %d, want %v pending %d", market.SeamOf(&r.market).Seg(0).Groups().Days, market.SeamOf(&r.market).Seg(0).Groups().Pending, seg.Groups().Days, seg.Groups().Pending)
	}
	seg.Groups().Pending++
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("groups holding more customers than the segment restored")
	}
}
