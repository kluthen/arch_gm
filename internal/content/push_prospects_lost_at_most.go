package content

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// paramPush is the marketing push an objective judged over a push names.
const paramPush = "push"

// pushProspectsLostAtMost is the objective `push_prospects_lost_at_most`
// (MS §15.1): over its push, from its start to its end, at most at_most of
// the push's prospects not won.
type pushProspectsLostAtMost struct{}

// Modes: the fixed push mode, taking neither on nor during.
// @spec-link [[rule_objective_push_prospects_lost_at_most]]
func (pushProspectsLostAtMost) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{Default: registry.ModePush}
}

// CashFloor: push_prospects_lost_at_most is not judged on cash.
func (pushProspectsLostAtMost) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Count is the push's prospects not won so far, rounded down.
// @spec-link [[rule_objective_push_prospects_lost_at_most]]
// @spec-link [[specification_push_prospects_lost_count]]
// @spec-link [[api_registry_entry_interfaces]]
func (pushProspectsLostAtMost) Count(in registry.ObjectiveInputs, p registry.Block) int64 {
	pu, _ := in.Push(value(p, paramPush, registry.Identifier).Text)
	return pu.NotWon
}

// Holds: at most at_most of the push's prospects not won.
// @spec-link [[rule_objective_push_prospects_lost_at_most]]
// @spec-link [[api_registry_entry_interfaces]]
func (k pushProspectsLostAtMost) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	return k.Count(in, p) <= value(p, "at_most", registry.Integer).Int
}

func pushProspectsLostAtMostEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "push_prospects_lost_at_most",
		Params: registry.Spec{
			{Name: paramPush, Type: registry.Identifier, Required: true,
				Doc: "The marketing_push event whose prospects count, by its id: its timing fixed (at) or windowed, never background or conditional (when)."},
			{Name: "at_most", Type: registry.Integer, Unit: "prospects", Min: "0", Max: "1000000", Required: true,
				Doc: "The most of the push's prospects that may go unwon to poor service."},
		},
		Impl: pushProspectsLostAtMost{},
		Doc: registry.Doc{
			Summary: "Meet a launch's visitors well: over its push, from the push's start to its end, failed as soon as more than " +
				"at_most of the push's prospects are not won (each minute's arrivals × conversion × (1 − q), summed and rounded down), " +
				"met at the push's end otherwise. Takes neither on nor during: the push sets its period.",
			Teaches: "A launch is judged on how the service met its visitors, not on how many marketing brought: a prospect who meets a slow service does not sign up.",
			WhenToUse: "When marketing runs a push and the lesson is whether the platform holds under it: the player owns the service " +
				"the visitors meet, never how many come. Name the target as marketing's in the briefing, and the player's part as this objective.",
			TypicalValues: "at_most about a tenth of what the push converts with the service holding: 60 for a push of 6,000 prospects converting 10%.",
			PlayerSees: "The objective in the briefing and the result, over the push with its start and end once announced; " +
				"the objective_met or objective_failed notice when it is judged.",
		},
	}
}
