package sim

import (
	"fmt"
	"slices"
	"testing"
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
		o := g.objectives[i]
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
