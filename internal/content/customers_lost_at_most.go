package content

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The causes customers_lost_at_most counts.
const (
	lostUnhappy = "unhappy"
	lostOther   = "other"
	lostAny     = "any"
)

// customersLostAtMost is the objective `customers_lost_at_most` (MS v0.3
// §10): during the whole game by default; on: T is the period from the
// start to T. Only the customers lost inside its period count, accounts
// lost at renewal by their cause.
type customersLostAtMost struct{}

// Modes: on and during, during the whole game by default, on counting from
// the start.
// @spec-link [[rule_objective_on_or_during]]
func (customersLostAtMost) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeDuring, OnFromStart: true}
}

// CashFloor: customers_lost_at_most is not judged on cash.
func (customersLostAtMost) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Count is the customers lost since the start for its cause, in its
// segment when it names one, else in every segment.
// @spec-link [[rule_objective_customers_lost_at_most]]
// @spec-link [[api_registry_entry_interfaces]]
func (customersLostAtMost) Count(in registry.ObjectiveInputs, p registry.Block) int64 {
	id, one := p["segment"]
	cause := value(p, "cause", registry.Enum).Text
	var n int64
	for _, s := range in.Segments {
		if one && s.ID != id.Text {
			continue
		}
		if cause != lostOther {
			n += s.LostUnhappy
		}
		if cause != lostUnhappy {
			n += s.LostOther
		}
	}
	return n
}

// Holds: at most count lost inside its period.
// @spec-link [[rule_objective_customers_lost_at_most]]
// @spec-link [[api_registry_entry_interfaces]]
func (c customersLostAtMost) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	return c.Count(in, p)-in.Since <= value(p, "count", registry.Integer).Int
}

func customersLostAtMostEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "customers_lost_at_most",
		Params: registry.Spec{
			{Name: "count", Type: registry.Integer, Unit: "customers", Min: "0", Max: "100000000", Required: true,
				Doc: "The most customers that may be lost inside the period for the cause; contract accounts lost at renewal count, by their cause."},
			{Name: "segment", Type: registry.Identifier,
				Doc: "The segment whose losses count, by its id. Every segment's by default."},
			{Name: "cause", Type: registry.Enum, Values: []string{lostUnhappy, lostOther, lostAny}, Default: lostUnhappy,
				Doc: "Which losses count: unhappy with the service, other reasons, or any."},
		},
		Impl: customersLostAtMost{},
		Doc: registry.Doc{
			Summary: "Keep the customers lost within a bound: failed as soon as more than count are lost inside its period for the cause " +
				"(the whole game by default; with on, from the start to on), met when the period ends with at most count lost.",
			Teaches: "Every customer lost to bad service is a cost the business feels long after the outage: reliability is kept customers.",
			WhenToUse: "When the lesson is what an outage costs in customers, whatever is won meanwhile: a bound on the losses " +
				"cannot be offset by acquisition, as a customer_count can.",
			TypicalValues: "count 2 with cause unhappy over the whole game, for ten customers; during a hard week for a sharper lesson.",
			PlayerSees:    "The objective in the briefing and the result; the objective_met or objective_failed notice when it is judged.",
		},
	}
}
