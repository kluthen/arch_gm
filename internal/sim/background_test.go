package sim

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// backgroundCrash is an events item crashing box at random, a mean
// interval apart, recovering after 25 minutes.
func backgroundCrash(id, box, mean string) string {
	return fmt.Sprintf("  - {id: %s, kind: crash, target: %s, timing: {background: {mean_interval: %q}}, params: {recovery: auto, recover_after: \"25m\"}, expect: felt}\n", id, box, mean)
}

// drawn are the occurrences the background timing draws for the game's
// event i.
func drawn(t *testing.T, g *Game, i int) []int64 {
	t.Helper()
	e, err := g.set.EventTimings.Lookup(scenario.TimingBackground)
	if err != nil {
		t.Fatal(err)
	}
	return e.Impl.Ticks(scenario.TimingInputOf(g.sc, g.sc.Events[i]))
}

// A background event's occurrences are drawn at load, each fires the
// event's kind on its target in the event class and is a firing of its
// own, with the id <event-id>:<n>; adding a second background event leaves
// the first's occurrences unchanged.
//
// @test-link [[rule_background_timing]]
// @test-link [[specification_background_occurrences]]
// @test-link [[rule_event_target_and_expect_by_kind]]
func TestBackgroundOccurrencesFire(t *testing.T) {
	s := defaults()
	s.events = backgroundCrash("flaky", "app", "5d")
	g := newGame(t, s, Options{})
	ticks := drawn(t, g, 0)
	if len(ticks) < 3 {
		t.Fatalf("the fixture draws %d occurrences; it needs three", len(ticks))
	}
	ev := g.Events()[0]
	if ev.Tick != ticks[0] || ev.Outcome != EventNotFired || len(ev.Occurrences) != len(ticks) || ev.Occurrences[2].ID != "flaky:3" {
		t.Fatalf("at the start: %+v", ev)
	}

	stepTo(t, g, ticks[0])
	wantBox(t, g, 0, registry.BoxUp, "vm-1")
	stepTo(t, g, ticks[0]+1)
	wantBox(t, g, 0, registry.BoxDown, "vm-1")
	ev = g.Events()[0]
	if ev.Occurrences[0].Outcome != EventFiredWithEffect || ev.Occurrences[1].Outcome != EventNotFired || ev.Outcome != EventFiredWithEffect {
		t.Fatalf("after the first occurrence: %+v", ev)
	}
	stepTo(t, g, g.EndTick())
	for _, o := range g.Events()[0].Occurrences {
		if o.Outcome != EventFiredWithEffect && o.Outcome != EventFiredWithoutEffect {
			t.Errorf("occurrence %s at %d: %s at the end", o.ID, o.Tick, o.Outcome)
		}
	}
	if g.schedule.events[0].outcome != EventNotFired {
		t.Errorf("the background event's own outcome is %s", g.schedule.events[0].outcome)
	}

	s.events += backgroundCrash("flaky-db", "db", "3d")
	two := newGame(t, s, Options{})
	if !slices.Equal(drawn(t, two, 0), ticks) {
		t.Errorf("a second background event moves the first's occurrences: %v, then %v", ticks, drawn(t, two, 0))
	}
	if slices.Equal(drawn(t, two, 1), ticks) {
		t.Error("two background events draw the same occurrences")
	}

	left := newGame(t, s, Options{Without: []int{0}})
	stepTo(t, left, ticks[0]+1)
	wantBox(t, left, 0, registry.BoxUp, "vm-1")
	for _, o := range left.Events()[0].Occurrences {
		if o.Outcome != EventLeftOut {
			t.Fatalf("a left-out background event's occurrence %s is %s", o.ID, o.Outcome)
		}
	}
}

// A game without a background event encodes without the section; one with
// it restores from its encoding to the same bytes, and the decoder refuses
// a fired outcome in section 7 for a background event, or an occurrence
// left out of an event that is not.
//
// @test-link [[specification_background_occurrences]]
// @test-link [[specification_state_encoding]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestBackgroundOccurrencesEncoding(t *testing.T) {
	s := defaults()
	s.events = crashAt("c", "app", "2027-01-04T00:10:00Z", "25m")
	plain := newGame(t, s, Options{})
	if len(plain.optional) != 0 {
		t.Fatalf("a game without a background event has %d optional sections", len(plain.optional))
	}

	s.events += backgroundCrash("flaky", "app", "5d")
	g := newGame(t, s, Options{})
	ticks := drawn(t, g, 1)
	stepTo(t, g, ticks[1]+60)
	if len(g.optional) != 1 || g.optional[0] != backgroundSection {
		t.Fatalf("optional sections %v", g.optional)
	}
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	stepTo(t, g, ticks[2]+1)
	stepTo(t, r, ticks[2]+1)
	sameGame(t, r, g)
	if !bytes.Equal(g.Encode()[len(g.Encode())-len(ticks):], occurrenceBytes(g.schedule.events[1].occOutcome)) {
		t.Error("the state does not end with one byte per occurrence")
	}

	for name, corrupt := range map[string]func(*Game){
		"a fired background event":        func(c *Game) { c.schedule.events[1].outcome = EventFiredWithEffect },
		"an occurrence left out alone":    func(c *Game) { c.schedule.events[1].occOutcome[0] = EventLeftOut },
		"an event left out, not its occ.": func(c *Game) { c.schedule.events[1].outcome = EventLeftOut },
	} {
		c := newGame(t, s, Options{})
		stepTo(t, c, 1) // a state at tick 0 restores only as the start
		corrupt(c)
		if _, err := Restore(c.sc, c.set, c.Encode(), c.EncodeOutputs()); err == nil {
			t.Errorf("%s: restored", name)
		}
	}
}

func occurrenceBytes(o []EventOutcome) []byte {
	b := make([]byte, len(o))
	for i := range o {
		b[i] = byte(o[i])
	}
	return b
}
