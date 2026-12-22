package content

// The tier objectives (MS v0.5 §18): rpo_met and rto_met.
//

import (
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

const paramData = "data"

// tierObjective is the shared body of rpo_met and rto_met: over the whole
// game, judged on the losses settled, and at the end on those unsettled.
type tierObjective struct {
	target func(registry.ObjectiveData) time.Duration
	failed func(registry.ObjectiveData) bool
}

// Modes: the whole game, fixed.
// @spec-link [[api_registry_entry_interfaces]]
func (tierObjective) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{Default: registry.ModeWholeGame}
}

// CashFloor: a tier objective is not judged on cash.
// @spec-link [[api_registry_entry_interfaces]]
func (tierObjective) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Holds: no data it judges, the one it names or every one with the target,
// has a settled loss that failed it, nor, at the game's end, a loss still
// unsettled.
// @spec-link [[specification_sim_losses]]
// @spec-link [[rule_service_tiers_and_objectives]]
// @spec-link [[api_registry_entry_interfaces]]
func (o tierObjective) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	id, one := p[paramData]
	for _, d := range in.Data {
		if (one && d.ID != id.Text) || o.target(d) <= 0 {
			continue
		}
		if o.failed(d) || (in.Final && d.Unsettled) {
			return false
		}
	}
	return true
}

func tierParams() registry.Spec {
	return registry.Spec{{Name: paramData, Type: registry.Identifier,
		Doc: "The data, by its id, whose losses are judged. Every data with a target of this kind by default."}}
}

// @spec-link [[rule_service_tiers_and_objectives]]
func rpoMetEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name:   "rpo_met",
		Params: tierParams(),
		Impl: tierObjective{
			target: func(d registry.ObjectiveData) time.Duration { return d.RPO },
			failed: func(d registry.ObjectiveData) bool { return d.RPOFailed },
		},
		Doc: registry.Doc{
			Summary: "Keep the data's RPO target: each loss is judged when it is settled, failed if its achieved RPO exceeds the data's " +
				"targets.rpo, or if it was settled without a restore; met at the game's end if no settled loss failed it and no loss " +
				"is still unsettled. It takes neither on nor during.",
			Teaches:       "What the business can lose is a requirement to meet with a copy as often, not a wish: a nightly copy gives an RPO of 24 h.",
			WhenToUse:     "On a scenario with data-loss events, over data that carry targets: a tier of 1h and a nightly copy fails it.",
			TypicalValues: "No parameter, to judge every data with an rpo target; data to judge one.",
			PlayerSees:    "The objective in the briefing and the result; the objective_failed notice when it is judged.",
		},
	}
}

// @spec-link [[rule_service_tiers_and_objectives]]
func rtoMetEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name:   "rto_met",
		Params: tierParams(),
		Impl: tierObjective{
			target: func(d registry.ObjectiveData) time.Duration { return d.RTO },
			failed: func(d registry.ObjectiveData) bool { return d.RTOFailed },
		},
		Doc: registry.Doc{
			Summary: "Keep the data's RTO target: each loss is judged when it is settled, failed if its achieved RTO exceeds the data's " +
				"targets.rto, or if it was settled without a restore; met at the game's end if no settled loss failed it and no loss " +
				"is still unsettled. It takes neither on nor during.",
			Teaches:       "How long the business can wait is a requirement the restore's time must meet: a slow copy, an untested one, a far one all cost time.",
			WhenToUse:     "On a scenario with data-loss events, over data that carry targets.",
			TypicalValues: "No parameter, to judge every data with an rto target; data to judge one.",
			PlayerSees:    "The objective in the briefing and the result; the objective_failed notice when it is judged.",
		},
	}
}
