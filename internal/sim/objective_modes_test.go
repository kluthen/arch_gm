package sim

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// objectiveNotices are the objective_met and objective_failed notices, as
// kind@tick:index.
func objectiveNotices(g *Game) []string {
	var out []string
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeObjectiveMet || n.Kind == NoticeObjectiveFailed {
			out = append(out, fmt.Sprintf("%s@%d:%s", n.Kind, n.Tick, n.Fields[0].Value))
		}
	}
	return out
}

// A customer_count held during a period fails at the first minute's end in
// it with fewer customers than at_least, and one that holds is met at the
// period's last tick; neither is judged before its period.
//
// @test-link [[rule_objective_on_or_during]]
// @test-link [[specification_objective_mode]]
func TestDuringFailsAtTheFirstMinuteBelow(t *testing.T) {
	s := defaults()
	s.end = "2027-01-04T04:00:00Z"
	s.objectives = "  - {kind: survive}\n" +
		"  - {kind: customer_count, params: {at_least: 1, during: {from: \"2027-01-04T00:30:00Z\", to: \"2027-01-04T01:00:00Z\"}}}\n" +
		"  - {kind: customer_count, params: {at_least: 11, during: {from: \"2027-01-04T01:00:00Z\", to: \"2027-01-04T03:00:00Z\"}}}\n"
	g := newGame(t, s, Options{})
	stop := step(t, g, 100000)
	if stop.Reason != StopEnded {
		t.Fatalf("Step = %+v", stop)
	}
	r, _ := g.Result()
	if r.Outcome != OutcomeLost || r.Reason != "objective_failed:2" || g.Tick() != 3660 {
		t.Fatalf("result %s %s at tick %d, want lost objective_failed:2 at 3660 (tick 3659, the first minute's end in the period)", r.Outcome, r.Reason, g.Tick())
	}
	if got, want := objectiveNotices(g), []string{"objective_met@3599:1", "objective_failed@3659:2"}; !slices.Equal(got, want) {
		t.Errorf("notices %v, want %v", got, want)
	}
	if got := []ObjectiveStatus{r.Objectives[0].Status, r.Objectives[1].Status}; got[0] != ObjectiveUnresolved || got[1] != ObjectiveMet {
		t.Errorf("statuses %v", got)
	}
}

// A keep_cash_above with on is judged only at that instant, on the balance
// then; held during a period, only the cash checks inside it count.
//
// @test-link [[rule_objective_on_or_during]]
// @test-link [[specification_objective_mode]]
func TestKeepCashAboveOnAndDuring(t *testing.T) {
	// The cash is 800.00 until the 1st's billing at 00:00 (tick 3600),
	// which runs the cash checks and leaves it above 900.00, below 1500.00.
	s := defaults()
	s.start, s.end = "2027-01-31T23:00:00Z", "2027-02-01T03:00:00Z"
	s.objectives = "  - {kind: survive}\n" +
		"  - {kind: keep_cash_above, params: {amount: \"900.00\", during: {from: \"2027-01-31T23:00:00Z\", to: \"2027-01-31T23:30:00Z\"}}}\n" +
		"  - {kind: keep_cash_above, params: {amount: \"900.00\", on: \"2027-01-31T23:45:00Z\"}}\n"
	g := newGame(t, s, Options{})
	step(t, g, 100000)
	r, _ := g.Result()
	if r.Reason != "objective_failed:2" || g.Tick() != 2700 {
		t.Fatalf("%s at tick %d, want objective_failed:2 at 2700", r.Reason, g.Tick())
	}
	if got, want := objectiveNotices(g), []string{"objective_met@1799:1", "objective_failed@2699:2"}; !slices.Equal(got, want) {
		t.Errorf("notices %v, want %v", got, want)
	}

	// Held during a period holding the billing: failed on its cash check,
	// not before, though the balance was below from the period's start.
	s.objectives = "  - {kind: survive}\n" +
		"  - {kind: keep_cash_above, params: {amount: \"1500.00\", during: {from: \"2027-01-31T23:30:00Z\", to: \"2027-02-01T02:00:00Z\"}}}\n"
	g = newGame(t, s, Options{})
	step(t, g, 100000)
	if r, _ := g.Result(); r.Reason != "objective_failed:1" || g.Tick() != 3601 {
		t.Fatalf("%s at tick %d, want objective_failed:1 at 3601", r.Reason, g.Tick())
	}
}

// An objective written without on or during judges as before: a
// customer_count on the end, a keep_cash_above during the whole game.
//
// @test-link [[rule_objective_on_or_during]]
func TestDefaultModes(t *testing.T) {
	s := defaults()
	s.end = "2027-01-04T02:00:00Z"
	s.objectives = "  - {kind: survive}\n  - {kind: customer_count, params: {at_least: 1}}\n" +
		"  - {kind: keep_cash_above, params: {amount: \"0.00\"}}\n"
	g := newGame(t, s, Options{})
	for i, want := range []struct {
		first, last, due int64
	}{{0, 0, 0}, {0, 0, 7199}, {0, 7199, 0}} {
		o := g.objectives.list[i]
		if o.first != want.first || o.last != want.last || o.due != want.due {
			t.Errorf("objective %d: period [%d, %d], due %d; want %+v", i, o.first, o.last, o.due, want)
		}
	}
	step(t, g, 100000)
	if r, _ := g.Result(); r.Outcome != OutcomeWon {
		t.Errorf("result %+v", r)
	}
	if got := objectiveNotices(g); len(got) != 0 {
		t.Errorf("notices %v, want none: every objective is judged on the last tick", got)
	}
}

// An account_renews is judged at its account's renewal: met if it renews,
// failed, the game lost, if it is lost.
//
// @test-link [[rule_objective_account_renews]]
// @test-link [[specification_objective_mode]]
func TestAccountRenewsAtTheRenewal(t *testing.T) {
	for _, c := range []struct {
		cpu  string
		want []string
	}{
		{"2", []string{"objective_met@86400:1"}},
		{"400", []string{"objective_failed@86400:1"}},
	} {
		s := renewing("elm", c.cpu, "")
		s.objectives = "  - {kind: account_renews, params: {segment: firms, account: elm}}\n"
		_, g := loadContract(t, s)
		runTo(t, g, 86400)
		if got := objectiveNotices(g); len(got) != 0 {
			t.Fatalf("cpu %s: judged before the renewal: %v", c.cpu, got)
		}
		step(t, g, 1)
		if got := objectiveNotices(g); !slices.Equal(got, c.want) {
			t.Errorf("cpu %s: notices %v, want %v", c.cpu, got, c.want)
		}
	}
}

// A customers_lost_at_most with on counts the losses from the start to on;
// held during a later period, the losses before it do not count: its
// count at the period's first tick, taken before the tick ran, is kept in
// the state and restored.
//
// @test-link [[rule_objective_customers_lost_at_most]]
// @test-link [[specification_objective_mode]]
func TestCustomersLostInsideThePeriod(t *testing.T) {
	s := defaults()
	s.end = "2027-01-04T03:00:00Z"
	s.customers, s.rate, s.perMonth = 10000, "0.001", "1"
	s.churn = "{model: linear_hazard, base_per_month: 0.5}"
	s.objectives = "  - {kind: survive}\n" +
		"  - {kind: customers_lost_at_most, params: {count: 100000, cause: any, on: \"2027-01-04T01:00:00Z\"}}\n" +
		"  - {kind: customers_lost_at_most, params: {count: 100000, cause: any, during: {from: \"2027-01-04T01:00:00Z\", to: \"2027-01-04T02:00:00Z\"}}}\n"
	g := newGame(t, s, Options{})
	if o := g.objectives.list[1]; o.mode != registry.ModeDuring || o.first != 0 || o.last != 3599 {
		t.Fatalf("with on: mode %v over [%d, %d], want during [0, 3599]", o.mode, o.first, o.last)
	}
	if !slices.Contains(g.optional, sinceSection) {
		t.Fatal("no objective counts section with a period starting after the start")
	}
	if i := slices.Index(optionalSections, sinceSection); i != slices.Index(optionalSections, pushesSection)+1 {
		t.Errorf("the objective counts' section at %d of %d, not after the sections before it", i, len(optionalSections))
	}
	stepTo(t, g, 3600)
	lost := market.SeamOf(&g.market).Seg(0).State().LostUnhappy + market.SeamOf(&g.market).Seg(0).State().LostOther
	if lost == 0 {
		t.Fatal("no customer lost in the first hour: the test needs some")
	}
	step(t, g, 1)
	if g.objectives.list[2].since != lost {
		t.Fatalf("count at the period's start %d, want %d", g.objectives.list[2].since, lost)
	}
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if r.objectives.list[2].since != lost {
		t.Errorf("restored count %d, want %d", r.objectives.list[2].since, lost)
	}

	// The bound: with on, every loss from the start counts; held during the
	// later period with count 0, it fails at its first loss, not at its start.
	s.objectives = "  - {kind: survive}\n" +
		"  - {kind: customers_lost_at_most, params: {count: 0, cause: any, during: {from: \"2027-01-04T01:00:00Z\", to: \"2027-01-04T02:00:00Z\"}}}\n"
	g = newGame(t, s, Options{})
	step(t, g, 100000)
	if r, _ := g.Result(); r.Reason != "objective_failed:1" || g.Tick() <= 3600 || g.Tick()%60 != 0 {
		t.Errorf("%s at tick %d, want objective_failed:1 at a minute's end after the period's start", r.Reason, g.Tick())
	}
	s.objectives = "  - {kind: survive}\n" +
		fmt.Sprintf("  - {kind: customers_lost_at_most, params: {count: %d, cause: any, on: \"2027-01-04T01:00:00Z\"}}\n", lost-1)
	g = newGame(t, s, Options{})
	step(t, g, 100000)
	if r, _ := g.Result(); r.Reason != "objective_failed:1" || g.Tick() > 3600 {
		t.Errorf("%s at tick %d, want objective_failed:1 by tick 3600: %d lost from the start", r.Reason, g.Tick(), lost)
	}
}
