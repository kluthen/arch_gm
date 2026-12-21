package sim

// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
// @spec-link [[rule_conditional_timing]]
// @spec-link [[specification_conditional_event_state]]

import (
	"fmt"
	"slices"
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

// conditionalSection is the conditional events' optional state section:
// for each event with a when timing, in file order, without a length, its
// count of consecutive minute ends held and its due tick, -1 until
// triggered.
var conditionalSection = &optionalSection{
	name: "conditional_events",
	present: func(s *scenario.Scenario) bool {
		return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Timing.Kind == scenario.TimingWhen })
	},
	encode: func(g *Game, e *encoder) { g.schedule.encodeConditionals(e) },
	decode: func(g *Game, d *decoder) { g.schedule.decodeConditionals(d) },
}
