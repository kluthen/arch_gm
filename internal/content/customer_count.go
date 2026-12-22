package content

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// customerCount is the objective `customer_count` (MS v0.3 §10): on the
// end by default, or held during a period.
type customerCount struct{}

// Modes: on and during, on the end by default.
// @spec-link [[rule_objective_customer_count]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[api_registry_entry_interfaces]]
func (customerCount) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeOn}
}

// CashFloor: customer_count is not judged on cash.
// @spec-link [[api_registry_entry_interfaces]]
func (customerCount) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Holds: at least at_least customers, in its segment when it names one,
// else in every segment.
// @spec-link [[rule_objective_customer_count]]
// @spec-link [[rule_objective_customer_count_per_segment]]
// @spec-link [[api_registry_entry_interfaces]]
func (customerCount) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	n := in.Customers
	if id, ok := p["segment"]; ok {
		s, _ := in.Segment(id.Text)
		n = s.Customers
	}
	return n >= value(p, "at_least", registry.Integer).Int
}

// @spec-link [[rule_guidance_customer_count_is_a_floor]]
func customerCountEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "customer_count",
		Params: registry.Spec{
			{Name: "at_least", Type: registry.Integer, Unit: "customers", Min: "0", Max: "100000000", Required: true,
				Doc: "The customers to have: the segment's when segment is given (a contract segment's accounts), else all segments together."},
			{Name: "segment", Type: registry.Identifier,
				Doc: "The segment whose customers count, by its id. Every segment's by default."},
		},
		Impl: customerCount{},
		Doc: registry.Doc{
			Summary: "Keep enough customers: met if the customers at the instant on are at least at_least, failed if fewer; " +
				"held during a period, failed at the first minute's end in it with fewer.",
			Teaches: "Customers lost to bad service are the real cost of an outage, and they do not come back on their own.",
			WhenToUse: "When the lesson is what failures cost in customers: set at_least a little below the starting " +
				"customers, so that one badly handled outage loses the game. Never above the starting customers, unless an " +
				"offer in the scenario can bring them (an objective the offer adds, or a deal the briefing names): a count above " +
				"the start is otherwise growth the player has no lever for.",
			TypicalValues: "at_least 8 for 10 starting customers; on and during left out, to count at the end.",
			PlayerSees:    "The objective in the briefing and the result; the objective_met or objective_failed notice when it is judged.",
		},
	}
}
