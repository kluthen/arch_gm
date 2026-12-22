package content

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// mrrAtLeast is the objective `mrr_at_least` (MS v0.3 §10): on the end by
// default, or held during a period.
type mrrAtLeast struct{}

// Modes: on and during, on the end by default.
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[api_registry_entry_interfaces]]
func (mrrAtLeast) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeOn}
}

// CashFloor: mrr_at_least is not judged on cash.
// @spec-link [[api_registry_entry_interfaces]]
func (mrrAtLeast) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Holds: the MRR, its segment's when it names one, at least amount.
// @spec-link [[rule_objective_mrr_at_least]]
// @spec-link [[api_registry_entry_interfaces]]
func (mrrAtLeast) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	mrr := in.MRR
	if id, ok := p["segment"]; ok {
		s, _ := in.Segment(id.Text)
		mrr = s.MRR
	}
	return mrr >= value(p, "amount", registry.Money).Money
}

// @spec-link [[rule_guidance_mrr_at_least_floor_unless_offer]]
func mrrAtLeastEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "mrr_at_least",
		Params: registry.Spec{
			{Name: "amount", Type: registry.Money, Min: "0", Max: "1000000000", Required: true,
				Doc: "The monthly recurring revenue to reach: the segment's when segment is given, else all segments together."},
			{Name: "segment", Type: registry.Identifier,
				Doc: "The segment whose MRR counts, by its id. Every segment's by default."},
		},
		Impl: mrrAtLeast{},
		Doc: registry.Doc{
			Summary: "Reach a level of recurring revenue: met if the MRR is at least amount at the instant on (the end by default), " +
				"or throughout a period during; failed otherwise, when seen.",
			Teaches: "Revenue that recurs is what a subscription business lives on: growth is kept customers, not one good month.",
			WhenToUse: "At or below the starting MRR, a floor on revenue kept. Above it only when an offer in the scenario can " +
				"bring it, the briefing saying who brings such deals: the lesson is whether to take the deal and carry it.",
			TypicalValues: "amount a little below the starting MRR, such as \"450.00\" for ten customers at 49.00; on left out, to judge at the end.",
			PlayerSees:    "The objective in the briefing and the result; the objective_met or objective_failed notice when it is judged.",
		},
	}
}
