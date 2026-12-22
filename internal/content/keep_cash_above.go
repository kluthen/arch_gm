package content

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// keepCashAbove is the objective `keep_cash_above` (MS v0.3 §10): during
// the whole game by default. Held during a period, its failures come from
// the ledger's cash check result, which tests its floor; at an instant on,
// the balance then is compared.
type keepCashAbove struct{}

// Modes: on and during, during the whole game by default.
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[api_registry_entry_interfaces]]
func (keepCashAbove) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeDuring}
}

// CashFloor is the amount the ledger's cash checks keep the balance above.
// @spec-link [[rule_objective_keep_cash_above]]
// @spec-link [[api_registry_entry_interfaces]]
func (keepCashAbove) CashFloor(p registry.Block) (money.Amount, bool) {
	return value(p, "amount", registry.Money).Money, true
}

// Holds: the balance at or above amount.
// @spec-link [[rule_objective_keep_cash_above]]
// @spec-link [[api_registry_entry_interfaces]]
func (keepCashAbove) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	return in.Balance >= value(p, "amount", registry.Money).Money
}

func keepCashAboveEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "keep_cash_above",
		Params: registry.Spec{
			{Name: "amount", Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true,
				Doc: "The floor: after any cash batch in its period, a balance below it fails the objective; at an instant on, the balance then."},
		},
		Impl: keepCashAbove{},
		Doc: registry.Doc{
			Summary: "Keep a cash cushion: failed after any cash batch in its period (the whole game by default) that leaves the balance below amount, " +
				"met at the period's end if it never failed; with on, judged on the balance at that instant.",
			Teaches:       "Runway: a business needs cash in reserve for the bad month, not just a positive balance at the end.",
			WhenToUse:     "When the lesson is cost: over-provisioned hosting or a costly fix that the business cannot afford.",
			TypicalValues: "amount a month or two of costs, such as \"100.00\" for a business spending about $100 a month.",
			PlayerSees:    "The objective in the briefing and the result; the objective_failed notice after the billing that breaks it.",
		},
	}
}
