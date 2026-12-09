package session

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// Each business observable, the customers in total and per segment, the
// MRR, the cash and the unbilled hosting, has its history: one sample per
// minute, the value at the minute's end in its unit, kept over the last
// 14 days.
//
// @test-link [[rule_business_observables_history]]
// @test-link [[api_session]]
func TestHistoryServesEveryBusinessObservable(t *testing.T) {
	if HistoryMinutes != 14*24*60 {
		t.Fatalf("a series keeps %d minutes, want 14 days", HistoryMinutes)
	}
	s := newSession(t, fewDays, noEvents)
	units := map[string]sim.Unit{
		"customers": sim.UnitCount, "bakeries.customers": sim.UnitCount,
		"mrr": sim.UnitMoney, "cash": sim.UnitMoney, "unbilled": sim.UnitMoney,
	}
	want := map[string][]sim.Value{}
	for range 3 {
		step(t, s, 60)
		for name := range units { // reading each: the order is irrelevant
			i, held := s.g.Lookup(name)
			if !held {
				t.Fatalf("the game has no observable %s", name)
			}
			want[name] = append(want[name], s.g.Value(i))
		}
	}
	start := s.sc.Start
	for name, unit := range units { // checking each: the order is irrelevant
		got, err := s.History(view.Player, name, start, start.Add(time.Hour))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.Unit != unit || len(got.Samples) != 3 {
			t.Fatalf("%s: unit %v, %d samples: %+v", name, got.Unit, len(got.Samples), got)
		}
		for k, smp := range got.Samples {
			if !smp.Time.Equal(start.Add(time.Duration(k)*time.Minute)) || smp.Value != want[name][k] || !smp.Value.Data {
				t.Errorf("%s: sample %d is %v %+v, want %v %+v", name, k, smp.Time, smp.Value,
					start.Add(time.Duration(k)*time.Minute), want[name][k])
			}
		}
	}
}
