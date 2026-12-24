package session

import (
	"fmt"
	"testing"

	"github.com/kluthen/arch_gm/internal/view"
)

// CheckCondition accepts exactly the observables of the view: the player
// view's are what an alert rule may watch, the omniscient view adds every
// other (MS §14.1, §14.8, spec D134).
//
// @test-link [[api_session]]
// @test-link [[specification_author_stop_conditions]]
func TestCheckConditionInAView(t *testing.T) {
	s := newSession(t, firstScenario)
	if _, err := s.CheckCondition(view.Player, "journey.apdex<0.85"); code(err) != CodeUnknownObservable {
		t.Errorf("player journey.apdex<0.85: %v, want %s", err, CodeUnknownObservable)
	}
	if _, err := s.CheckCondition(view.Omniscient, "journey.apdex<0.85"); err != nil {
		t.Errorf("omniscient journey.apdex<0.85: %v", err)
	}
	for _, v := range []view.View{view.Player, view.Omniscient} {
		if _, err := s.CheckCondition(v, "cash=nodata"); code(err) != CodeInvalidCondition {
			t.Errorf("%v cash=nodata: %v, want %s", v, err, CodeInvalidCondition)
		}
		if _, err := s.CheckCondition(v, "app.cpu >80"); code(err) != CodeInvalidCondition {
			t.Errorf("%v 'app.cpu >80': %v, want %s", v, err, CodeInvalidCondition)
		}
	}

	// Each view's observables, and only those, are accepted in it.
	inPlayer := map[string]bool{}
	for _, o := range s.Observables(view.Player) {
		inPlayer[o.Name] = true
	}
	all := s.Observables(view.Omniscient)
	if len(all) <= len(inPlayer) {
		t.Fatalf("the omniscient view has %d observables, the player view %d", len(all), len(inPlayer))
	}
	for _, o := range all {
		text := o.Name + ">=0"
		if _, err := s.CheckCondition(view.Omniscient, text); err != nil {
			t.Errorf("omniscient %s: %v", text, err)
		}
		_, err := s.CheckCondition(view.Player, text)
		switch {
		case inPlayer[o.Name] && err != nil:
			t.Errorf("player %s: %v", text, err)
		case !inPlayer[o.Name] && code(err) != CodeUnknownObservable:
			t.Errorf("player %s: %v, want %s", text, err, CodeUnknownObservable)
		}
	}
}

// Holds judges counts and money as exact integers, on the values now.
//
// @test-link [[api_session]]
func TestHoldsOnExactIntegers(t *testing.T) {
	s := newSession(t, firstScenario)
	step(t, s, 60)
	holds := func(v view.View, text string) bool {
		t.Helper()
		c, err := s.CheckCondition(v, text)
		if err != nil {
			t.Fatal(err)
		}
		return s.Holds(c)
	}
	var customers, cash int64
	var gotC, gotM bool
	for _, o := range s.Observables(view.Player) {
		f, ok := s.Read(o)
		switch o.Name {
		case "customers":
			customers, gotC = int64(f), ok
		case "cash":
			cash, gotM = int64(f), ok
		}
	}
	if !gotC || !gotM || cash%10_000 != 0 {
		t.Fatalf("customers %d (%v), cash %d (%v): want both, cash in cents", customers, gotC, cash, gotM)
	}
	if holds(view.Player, fmt.Sprintf("customers<%d", customers)) || !holds(view.Player, fmt.Sprintf("customers<%d", customers+1)) {
		t.Errorf("customers<n is not judged exactly on %d customers", customers)
	}
	cents := func(micro int64) string {
		sign := ""
		if micro < 0 {
			sign, micro = "-", -micro
		}
		return fmt.Sprintf("%s%d.%02d", sign, micro/1_000_000, micro%1_000_000/10_000)
	}
	if holds(view.Player, "cash<"+cents(cash)) || !holds(view.Player, "cash<"+cents(cash+10_000)) {
		t.Errorf("cash<x is not judged exactly on %s", cents(cash))
	}
	if !holds(view.Omniscient, "cash<="+cents(cash)) || holds(view.Omniscient, "app.cpu=nodata") {
		t.Error("the omniscient view judges a player observable differently")
	}
}

// Holds judges a figure out of the player's view on its omniscient value,
// one in it as the player reads it, in either view: no data for a box the
// player cannot reach, whatever its real reading.
//
// @test-link [[specification_sim_figure_access]]
// @test-link [[specification_author_stop_conditions]]
func TestHoldsReadsEachFigureItsWay(t *testing.T) {
	holds := func(s *Session, v view.View, text string, want bool) {
		t.Helper()
		c, err := s.CheckCondition(v, text)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Holds(c); got != want {
			t.Errorf("%v %s holds %v; want %v", v, text, got, want)
		}
	}
	s := newSession(t, firstScenario)
	step(t, s, 12*3600)
	holds(s, view.Omniscient, "journey.apdex>0", true)
	holds(s, view.Omniscient, "journey.apdex=nodata", false)

	cut := partsSession(t, "", partFailure("line1")...)
	step(t, cut, 3600)
	for _, o := range cut.Observables(view.Omniscient) {
		if o.Name != "app.cpu" {
			continue
		}
		if _, data := cut.Read(o); !data {
			t.Fatal("app.cpu has no reading: the player's lack of one shows nothing")
		}
	}
	for _, v := range []view.View{view.Player, view.Omniscient} {
		holds(cut, v, "app.cpu=nodata", true)
		holds(cut, v, "app.cpu>=0", false)
	}
}

// Run conditions take v0.3's business observables as alert rules do: the
// signals with an integer, a segment's MRR with an amount, judged on the
// values now.
//
// @test-link [[rule_alert_conditions_on_signals]]
// @test-link [[specification_author_stop_conditions]]
func TestRunConditionsOnSignals(t *testing.T) {
	s := newSession(t, firstScenario)
	step(t, s, 60)
	for text, want := range map[string]bool{
		"bakeries.tickets>0": false, "bakeries.tickets<=0": true, "social>=1": false,
		"bakeries.mrr<490.00": false, "bakeries.mrr<=490.00": true,
	} {
		for _, v := range []view.View{view.Player, view.Omniscient} {
			c, err := s.CheckCondition(v, text)
			if err != nil {
				t.Fatalf("%v %s: %v", v, text, err)
			}
			if got := s.Holds(c); got != want {
				t.Errorf("%v %s holds %v; want %v", v, text, got, want)
			}
		}
	}
	if _, err := s.CheckCondition(view.Player, "social>1.5"); code(err) != CodeInvalidCondition {
		t.Errorf("social>1.5: %v, want %s", err, CodeInvalidCondition)
	}
}
