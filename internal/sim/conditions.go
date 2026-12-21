package sim

// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
// @spec-link [[rule_conditional_timing]]
// @spec-link [[specification_conditional_event_state]]

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/scenario"
)

// CheckCondition checks a condition in the player scope,
// CheckConditionIn(text, false). The session's check of alert_set and the
// alert engine both call it, so a condition accepted at submission always
// applies and an alert rule never watches an omniscient-only observable.
func (g *Game) CheckCondition(text string) (Condition, error) {
	return g.monitoring.CheckCondition(text, false)
}

// CheckConditionIn checks a condition in a scope, in this order: its
// syntax (invalid_condition); its name, an observable of the scope
// (unknown_observable); its limit, which fits the observable's unit, or
// =nodata, on an observable that can lack data (invalid_condition). The
// player scope (omniscient false) holds the game's player observables,
// the player view's; the omniscient scope holds every observable.
func (g *Game) CheckConditionIn(text string, omniscient bool) (Condition, error) {
	return g.monitoring.CheckCondition(text, omniscient)
}

// conditional is a conditional event's condition, on an omniscient
// observable, and its progress (specification_conditional_event_state).
type conditional struct {
	cond    Condition
	minutes int64 // for, in whole minutes
	delay   int64 // delay, in seconds
	count   int64 // the consecutive minute ends at which the condition held
}

// ConditionalError is a conditional event whose condition the game cannot
// judge: an observable it does not have, or a value that does not fit the
// observable's unit. Event is the event's index in the scenario.
type ConditionalError struct {
	Event int
	Err   *ConditionError
}

func (e *ConditionalError) Error() string {
	return fmt.Sprintf("sim: event %d: %v", e.Event, e.Err)
}

func newConditional(ev scenario.Event) *conditional {
	return &conditional{
		minutes: int64(ev.Timing.Params[timingFor].Duration / time.Minute),
		delay:   int64(ev.Timing.Delay / time.Second),
	}
}

// The when timing's parameters the simulation reads.
const (
	timingObservable = "observable"
	timingOp         = "op"
	timingValue      = "value"
	timingFor        = "for"
)

// buildConditionals checks each conditional event's condition in the
// omniscient scope, as an alert condition is: the observable's name, and
// the value in its unit (money exactly, a count or a percent a whole
// number, a number as its float64).
func (g *Game) buildConditionals() error {
	for i := range g.events {
		w := g.events[i].when
		if w == nil {
			continue
		}
		p := g.sc.Events[i].Timing.Params
		text := p[timingObservable].Text + p[timingOp].Text + strconv.FormatFloat(p[timingValue].Decimal, 'f', -1, 64)
		c, err := g.CheckConditionIn(text, true)
		if err != nil {
			var ce *ConditionError
			if errors.As(err, &ce) {
				return &ConditionalError{Event: i, Err: ce}
			}
			return err
		}
		w.cond = c
	}
	return nil
}

// evaluateConditionals judges, at the minute's end t, each conditional
// event neither triggered nor left out, in file order, on its observable as
// the minute leaves it: held, its count grows, else restarts from 0; once
// the count reaches for, the event is due at t + 1 + delay and never judged
// again. It draws nothing and announces nothing.
func (g *Game) evaluateConditionals(t int64) {
	for i := range g.events {
		e := &g.events[i]
		w := e.when
		if w == nil || e.tick >= 0 || e.outcome == EventLeftOut {
			continue
		}
		if !w.cond.Holds(g.value(w.cond.Observable, t+1)) {
			w.count = 0
			continue
		}
		w.count++
		if w.count >= w.minutes {
			e.tick, w.count = t+1+w.delay, 0
		}
	}
}

// conditionalSection is the conditional events' optional state section:
// for each event with a when timing, in file order, without a length, its
// count of consecutive minute ends held and its due tick, -1 until
// triggered.
var conditionalSection = &optionalSection{
	name: "conditional_events",
	present: func(s *scenario.Scenario) bool {
		return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Timing.Kind == scenario.TimingWhen })
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.events {
			if w := g.events[i].when; w != nil {
				e.Int(w.count)
				e.Int(g.events[i].tick)
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.events {
			ev := &g.events[i]
			w := ev.when
			if w == nil {
				continue
			}
			w.count, ev.tick = d.Int(), d.Int()
			if d.Err() == nil && (w.count < 0 || ev.tick < -1 || (w.count != 0 && ev.tick != -1)) {
				d.Fail("conditional event %s: count %d and due tick %d", ev.id, w.count, ev.tick)
			}
		}
	},
}
