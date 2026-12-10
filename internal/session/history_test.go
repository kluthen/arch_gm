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

// twoSegments is a game of two self_serve segments, the bakeries and the
// cafes.
const twoSegments = "../../testdata/scenarios/valid/two-segments/scenario.yaml"

// withCafesOffer declares the cafes active: false, opened by an offer at
// 01:00 that both answers are available for.
var withCafesOffer = []string{
	`label: "Cafes"`, "label: \"Cafes\"\n      active: false",
	"actions: [restart, resize]", "actions: [restart, resize, accept_offer, decline_offer]",
	"events:\n", `events:
  - id: cafe-chain
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params: {category: business, title: "A cafe chain", offer: "Open the cafes.", answer_within: "1h", effects: [{kind: activate_segment, segment: cafes}]}
    expect: offered
`,
}

// A session started before a segment's activation keeps its business
// observables in its history list from the start: a history read on one is
// refused while the segment is inactive, and once it is active reads no
// data before the activation and the segment's figures after. The list
// survives a snapshot.
//
// @test-link [[specification_segment_activation]]
// @test-link [[rule_business_observables_history]]
func TestHistoryOverAnActivation(t *testing.T) {
	s := newSession(t, twoSegments, withCafesOffer...)
	if !slicesHas(s.hist.obs, "cafes.mrr") {
		t.Fatal("the cafes' MRR is not in the history list")
	}
	step(t, s, 3601)
	start := s.sc.Start
	if _, err := s.History(view.Player, "cafes.mrr", start, start.Add(2*time.Hour)); err == nil {
		t.Fatal("a history read on an inactive segment's observable served")
	}
	if _, err := s.Act("accept_offer", "cafe-chain", nil); err != nil {
		t.Fatal(err)
	}
	step(t, s, 3600-1)
	got, err := s.History(view.Player, "cafes.mrr", start, start.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Samples) != 120 {
		t.Fatalf("%d samples", len(got.Samples))
	}
	for k, smp := range got.Samples {
		// The minute starting at 01:00 ends after the acceptance at tick 3601.
		if want := k >= 60; smp.Value.Data != want {
			t.Fatalf("sample %d at %v: data %v", k, smp.Time, smp.Value.Data)
		}
	}
	if v := got.Samples[119].Value; v.Int != 6*29_000_000 {
		t.Fatalf("the cafes' MRR after the activation: %+v", v)
	}
	// A snapshot's session part decodes into the histories a restored game
	// prepares: the same list after the activation as before it.
	g, err := sim.Restore(s.sc, s.set, s.g.Encode(), s.g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	r := &Session{set: s.set, sc: s.sc, g: g, hist: newHistories(g, start)}
	if err := r.decodeOwn(s.encodeOwn()); err != nil {
		t.Fatalf("the session part over a restored game: %v", err)
	}
	again, err := r.History(view.Player, "cafes.mrr", start, start.Add(2*time.Hour))
	if err != nil || len(again.Samples) != 120 || again.Samples[0].Value.Data || !again.Samples[119].Value.Data {
		t.Fatalf("after a restore: %v, %+v", err, again)
	}
}

func slicesHas(obs []sim.ObservableInfo, name string) bool {
	for _, o := range obs {
		if o.Name == name {
			return true
		}
	}
	return false
}
