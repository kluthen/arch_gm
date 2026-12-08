package content

// @spec-link [[rule_objective_customer_count]]
// @spec-link [[api_registry_entry_interfaces]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// customerCount is the objective `customer_count` (MS §11.6). The scenario
// loader lets its instant on equal the scenario's end, keyed on the name.
type customerCount struct{}

// Due is the last tick before the instant on, or before the end when on is
// absent: the objective is judged on the state after it. An on at the
// start, with no tick before it, is judged after tick 0, whose state has
// the customers of the start (customers change only at a minute's end).
func (customerCount) Due(start, end time.Time, p registry.Block) (int64, bool) {
	on := end
	if _, ok := p["on"]; ok {
		on = value(p, "on", registry.Instant).Instant
	}
	return max(seconds(start, on)-1, 0), true
}

// CashFloor: customer_count is not judged on cash.
func (customerCount) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Judge: at its dated tick, met with at least at_least customers, else
// failed; pending on any other tick.
func (customerCount) Judge(c registry.ObjectiveCheck, p registry.Block) registry.Judgment {
	if !c.Due {
		return registry.Pending
	}
	if c.Customers >= value(p, "at_least", registry.Integer).Int {
		return registry.Met
	}
	return registry.Failed
}

func customerCountEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "customer_count",
		Params: registry.Spec{
			{Name: "at_least", Type: registry.Integer, Unit: "customers", Min: "0", Max: "100000000", Required: true,
				Doc: "The customers to have, all segments together."},
			{Name: "on", Type: registry.Instant,
				Doc: "When the customers are counted: the state after the last tick before this instant. The scenario's end by default, which it may equal."},
		},
		Impl: customerCount{},
		Doc: registry.Doc{
			Summary: "Keep enough customers: met if the customers at the instant on are at least at_least, failed if fewer.",
			Teaches: "Customers lost to bad service are the real cost of an outage, and they do not come back on their own.",
			WhenToUse: "When the lesson is what failures cost in customers: set at_least a little below the starting " +
				"customers, so that one badly handled outage loses the game.",
			TypicalValues: "at_least 8 for 10 starting customers; on left out, to count at the end.",
			PlayerSees:    "The objective in the briefing and the result; the objective_met or objective_failed notice when it is judged.",
		},
	}
}
