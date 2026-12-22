package content

// @spec-link [[rule_objective_on_or_during]]

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// survive is the objective `survive` (MS v0.3 §10): over the whole game,
// neither on nor during.
type survive struct{}

// Modes: the whole game, fixed.
// @spec-link [[rule_objective_survive]]
// @spec-link [[api_registry_entry_interfaces]]
func (survive) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{Default: registry.ModeWholeGame}
}

// CashFloor: survive is judged on bankruptcy, not on a floor of its own.
// @spec-link [[api_registry_entry_interfaces]]
func (survive) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Holds: not bankrupt.
// @spec-link [[rule_objective_survive]]
// @spec-link [[api_registry_entry_interfaces]]
func (survive) Holds(in registry.ObjectiveInputs, _ registry.Block) bool { return !in.Bankrupt }

func surviveEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name:   "survive",
		Params: registry.NoParams,
		Impl:   survive{},
		Doc: registry.Doc{
			Summary:       "Stay in business until the end: met at the end if the game was not lost, failed at bankruptcy. It takes neither on nor during.",
			Teaches:       "A business that runs out of cash is over, however good its service: every choice is paid for.",
			WhenToUse:     "The usual first objective of every scenario.",
			TypicalValues: "None: it takes no parameter.",
			PlayerSees:    "The objective in the briefing and the result; the objective_failed notice at bankruptcy.",
		},
	}
}
