package sim

import (
	"errors"
	"testing"
)

// The omniscient scope accepts every observable of the game, an observable
// in the number unit with a decimal limit; the player scope is
// CheckCondition's, so an alert rule still never watches an
// omniscient-only observable (MS §14.8, spec D134, D135).
//
// @test-link [[specification_alert_conditions]]
// @test-link [[specification_author_stop_conditions]]
func TestCheckConditionInScopes(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	for _, text := range []string{
		"journey.apdex<0.85", "journey.apdex>=1", "bakeries.satisfaction<0.7", "app.backlog>3",
		"app.response<=-0.5", "journey.apdex=nodata", "bakeries.won>=2", "app.mem_mb>512.25",
		// The player observables are in both scopes.
		"app.cpu>80", "customers<9", "cash<100.00", "app.cpu=nodata",
	} {
		if _, err := g.CheckConditionIn(text, true); err != nil {
			t.Errorf("CheckConditionIn(%q, omniscient) = %v, want accepted", text, err)
		}
	}
	for text, code := range map[string]string{
		"journey.apdex<00.85": CodeInvalidCondition, "journey.apdex<01": CodeInvalidCondition,
		"journey.apdex<1e3": CodeInvalidCondition, "journey.apdex<.5": CodeInvalidCondition,
		"cash=nodata": CodeInvalidCondition, "customers=nodata": CodeInvalidCondition,
		"bakeries.won>1.5": CodeInvalidCondition, "journey.nothing<1": CodeUnknownObservable,
		"web.backlog>3": CodeUnknownObservable,
	} {
		_, err := g.CheckConditionIn(text, true)
		var ce *ConditionError
		if !errors.As(err, &ce) || ce.Code != code {
			t.Errorf("CheckConditionIn(%q, omniscient) = %v, want %s", text, err, code)
		}
	}
	for _, text := range []string{"journey.apdex<0.85", "app.backlog>3", "bakeries.won>=2"} {
		_, err := g.CheckConditionIn(text, false)
		var ce *ConditionError
		if !errors.As(err, &ce) || ce.Code != CodeUnknownObservable {
			t.Errorf("CheckConditionIn(%q, player) = %v, want %s", text, err, CodeUnknownObservable)
		}
		if _, err2 := g.CheckCondition(text); err2 == nil || err2.Error() != err.Error() {
			t.Errorf("CheckCondition(%q) = %v, want CheckConditionIn's %v", text, err2, err)
		}
	}
}

// A number compares as its binary64 against the binary64 nearest the
// decimal limit; a threshold against no data is false.
//
// @test-link [[specification_alert_conditions]]
func TestNumberConditionJudgment(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	num := func(f float64) Value { return Value{Data: true, Float: f} }
	for _, tc := range []struct {
		cond string
		v    Value
		want bool
	}{
		{"journey.apdex<0.85", num(0.8499999), true}, {"journey.apdex<0.85", num(0.85), false},
		{"journey.apdex<=0.85", num(0.85), true}, {"journey.apdex>0.85", num(0.85), false},
		{"journey.apdex>=0.85", num(0.85), true}, {"journey.apdex>0.1", num(0.1 + 1e-17), false},
		{"app.response<=-0.5", num(-0.5), true}, {"app.response<-0.5", num(-0.5), false},
		{"journey.apdex<0.85", Value{}, false}, {"journey.apdex=nodata", Value{}, true},
		{"journey.apdex=nodata", num(0), false},
		// A count of the omniscient scope compares as an integer.
		{"bakeries.won>=2", Value{Data: true, Int: 2}, true},
	} {
		c, err := g.CheckConditionIn(tc.cond, true)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Holds(tc.v); got != tc.want {
			t.Errorf("%s on %+v = %v, want %v", tc.cond, tc.v, got, tc.want)
		}
	}
}
