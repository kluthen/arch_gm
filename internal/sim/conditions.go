package sim

// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// ConditionalError is a conditional event whose condition the game cannot
// judge: an observable it does not have, or a value that does not fit the
// observable's unit. Event is the event's index in the scenario.
// @spec-link [[specification_conditional_event_state]]
type ConditionalError struct {
	Event int
	Err   *ConditionError
}

func (e *ConditionalError) Error() string {
	return fmt.Sprintf("sim: event %d: %v", e.Event, e.Err)
}

// The when timing's parameters the simulation reads.
// @spec-link [[rule_conditional_timing]]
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
// @spec-link [[specification_conditional_event_state]]
var conditionalSection = &optionalSection{
	name: "conditional_events",
	present: func(s *scenario.Scenario) bool {
		return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Timing.Kind == scenario.TimingWhen })
	},
	encode: func(g *Game, e *encoder) { g.schedule.encodeConditionals(e) },
	decode: func(g *Game, d *decoder) { g.schedule.decodeConditionals(d) },
}

// The coordinator's optional sections of its own types: they read the game,
// which the types' own files do not.

// sinceSection is the counts the counting objectives took at their
// period's start (specification_objective_mode), in index order: present
// when the scenario has an objective of a counting kind (its Counts, read
// from the registry at load) whose period starts after the start.
var sinceSection = &optionalSection{
	name: "objective counts",
	present: func(s *scenario.Scenario) bool {
		for _, o := range s.Objectives {
			if o.Counts && o.Mode.Mode == registry.ModeDuring && o.Mode.From.After(s.Start) {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.objectives.encodeSince(e) },
	decode: func(g *Game, d *decoder) { g.objectives.decodeSince(d) },
}

// availabilitySection is the availability as game state
// (specification_availability_state), present when an offer may widen it:
// the actions' count and each one's name, so a registry gaining an action
// encodes a game as before, then per box its sizes' count and each size's
// index in the scenario's catalogue. Decoding refuses a name the action
// registry lacks, and checks the whole equals the scenario's block widened
// by the accepted offers, which the offers section, read before it,
// derived.
var availabilitySection = &optionalSection{
	name: "availability",
	present: func(s *scenario.Scenario) bool {
		return market.HasEffect(s, scenario.EffectUnlockActions, effectUnlockSizes)
	},
	encode: func(g *Game, e *encoder) { g.availability.encode(e) },
	decode: func(g *Game, d *decoder) { g.availability.decode(d) },
}
