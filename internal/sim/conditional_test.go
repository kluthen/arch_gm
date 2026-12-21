package sim

import (
	"errors"
	"fmt"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// conditionalCrash is an events item crashing the app once a condition
// has held for forDur, delay later.
func conditionalCrash(id, observable, op, value, forDur, delay string) string {
	return fmt.Sprintf("  - {id: %s, kind: crash, target: app, timing: {when: {observable: %s, op: %q, value: %s, for: %q}, delay: %q}, params: {recovery: auto, recover_after: \"25m\"}, expect: felt}\n",
		id, observable, op, value, forDur, delay)
}

// A conditional on bakeries.customers fires once, delay after the first
// minute's end at which it has held for for; a hold shorter than for that
// breaks restarts its count from 0; once triggered it is never judged
// again, and fires nothing more.
//
// @test-link [[rule_conditional_timing]]
// @test-link [[specification_conditional_event_state]]
func TestConditionalFiresOnce(t *testing.T) {
	s := defaults()
	s.events = conditionalCrash("rush", "bakeries.customers", ">", "15", "3m", "1h")
	g := newGame(t, s, Options{})
	w := g.schedule.events[0].when

	// Held at two minute ends, then broken: the count restarts.
	stepTo(t, g, 600)
	setCustomers(g, 20)
	stepTo(t, g, 720)
	if w.count != 2 || g.schedule.events[0].tick != -1 {
		t.Fatalf("after two minute ends held: count %d, tick %d", w.count, g.schedule.events[0].tick)
	}
	setCustomers(g, 10)
	stepTo(t, g, 780)
	if w.count != 0 || g.schedule.events[0].tick != -1 {
		t.Fatalf("after a break: count %d, tick %d", w.count, g.schedule.events[0].tick)
	}

	// Held from minute 13: triggered at the third minute's end, tick 959,
	// due at 959 + 1 + 3600.
	setCustomers(g, 20)
	stepTo(t, g, 900)
	if w.count != 2 || g.schedule.events[0].tick != -1 {
		t.Fatalf("held again for two minute ends: count %d, tick %d", w.count, g.schedule.events[0].tick)
	}
	stepTo(t, g, 960)
	const due = 959 + 1 + 3600
	if w.count != 0 || g.schedule.events[0].tick != due || g.Events()[0].Outcome != EventNotFired {
		t.Fatalf("after three minute ends held: count %d, tick %d, %+v", w.count, g.schedule.events[0].tick, g.Events()[0])
	}
	stepTo(t, g, due)
	wantBox(t, g, 0, registry.BoxUp, "vm-1")
	stepTo(t, g, due+1)
	wantBox(t, g, 0, registry.BoxDown, "vm-1")
	if ev := g.Events()[0]; ev.Outcome != EventFiredWithEffect || ev.Tick != due {
		t.Fatalf("after its tick: %+v", ev)
	}

	// Still held, never judged again, never fired again.
	stepTo(t, g, due+2*3600)
	if w.count != 0 || g.schedule.events[0].tick != due {
		t.Errorf("after the firing: count %d, tick %d", w.count, g.schedule.events[0].tick)
	}
	wantBox(t, g, 0, registry.BoxUp, "vm-1")

	left := newGame(t, s, Options{Without: []int{0}})
	setCustomers(left, 20)
	stepTo(t, left, 3600)
	if left.schedule.events[0].tick != -1 || left.schedule.events[0].when.count != 0 {
		t.Errorf("a left-out conditional is judged: %+v", left.schedule.events[0].when)
	}
}

// A conditional names an omniscient observable, hidden ones included, with
// a value in its unit; an unknown observable or a value outside the unit
// is a ConditionalError naming the event.
//
// @test-link [[rule_conditional_timing]]
func TestConditionalChecksItsCondition(t *testing.T) {
	for _, c := range []struct {
		observable, value, code string
	}{
		{"bakeries.satisfaction", "0.4", ""},
		{"app.busy", "0.9", ""},
		{"cash", "1000.5", ""},
		{"nowhere", "1", CodeUnknownObservable},
		{"bakeries.customers", "1.5", CodeInvalidCondition},
		{"cash", "10.125", CodeInvalidCondition},
	} {
		s := defaults()
		s.events = crashAt("c", "app", "2027-01-04T00:10:00Z", "25m") + conditionalCrash("w", c.observable, "<", c.value, "1m", "0s")
		sc, set := load(t, s)
		_, err := New(sc, set, Options{})
		var ce *ConditionalError
		switch {
		case c.code == "" && err != nil:
			t.Errorf("%s < %s: %v", c.observable, c.value, err)
		case c.code != "" && (!errors.As(err, &ce) || ce.Event != 1 || ce.Err.Code != c.code):
			t.Errorf("%s < %s: %v, want %s on event 1", c.observable, c.value, err, c.code)
		}
	}
}

// A game without a conditional encodes without the section; one with it
// restores from its encoding, mid-hold and after its trigger, to the same
// game, and the decoder refuses a negative count, a due tick below -1, or
// a count beside a due tick.
//
// @test-link [[specification_conditional_event_state]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestConditionalEncoding(t *testing.T) {
	s := defaults()
	s.events = conditionalCrash("rush", "bakeries.customers", ">", "15", "3m", "1h")
	g := newGame(t, s, Options{})
	if len(g.optional) != 1 || g.optional[0] != conditionalSection {
		t.Fatalf("optional sections %v", g.optional)
	}
	setCustomers(g, 20)
	for _, at := range []int64{120, 240} { // mid-hold, then triggered
		stepTo(t, g, at)
		r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
		if err != nil {
			t.Fatalf("tick %d: %v", at, err)
		}
		sameGame(t, r, g)
		stepTo(t, g, at+60)
		stepTo(t, r, at+60)
		sameGame(t, r, g)
	}
	stepTo(t, g, 2*3600)
	if g.Events()[0].Outcome != EventFiredWithEffect {
		t.Fatalf("the conditional has not fired: %+v", g.Events()[0])
	}
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)

	for name, corrupt := range map[string]func(*Game){
		"a negative count":         func(c *Game) { c.schedule.events[0].when.count = -1 },
		"a due tick below -1":      func(c *Game) { c.schedule.events[0].tick = -2 },
		"a count beside a due one": func(c *Game) { c.schedule.events[0].when.count, c.schedule.events[0].tick = 1, 7000 },
	} {
		c := newGame(t, s, Options{})
		stepTo(t, c, 1) // a state at tick 0 restores only as the start
		corrupt(c)
		if _, err := Restore(c.sc, c.set, c.Encode(), c.EncodeOutputs()); err == nil {
			t.Errorf("%s: restored", name)
		}
	}
}
