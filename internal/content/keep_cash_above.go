package content

// @spec-link [[rule_objective_keep_cash_above]]
// @spec-link [[api_registry_entry_interfaces]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// keepCashAbove is the objective `keep_cash_above` (MS §11.6). Its failure
// comes from the ledger's cash check result, which tests its floor; it
// never compares the balance itself.
type keepCashAbove struct{}

// Due: keep_cash_above is not dated.
func (keepCashAbove) Due(_, _ time.Time, _ registry.Block) (int64, bool) { return 0, false }

// CashFloor is the amount the ledger's cash checks keep the balance above.
func (keepCashAbove) CashFloor(p registry.Block) (money.Amount, bool) {
	return value(p, "amount", registry.Money).Money, true
}

// Judge: failed when the tick's cash check result lists it, met at the end,
// pending until then.
func (keepCashAbove) Judge(c registry.ObjectiveCheck, _ registry.Block) registry.Judgment {
	switch {
	case c.CashFailed:
		return registry.Failed
	case c.End:
		return registry.Met
	}
	return registry.Pending
}

func keepCashAboveEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "keep_cash_above",
		Params: registry.Spec{
			{Name: "amount", Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true,
				Doc: "The floor: after any cash batch, a balance below it fails the objective."},
		},
		Impl: keepCashAbove{},
		Doc: registry.Doc{
			Summary:       "Keep a cash cushion: failed after any cash batch that leaves the balance below amount, met at the end if it never failed.",
			Teaches:       "Runway: a business needs cash in reserve for the bad month, not just a positive balance at the end.",
			WhenToUse:     "When the lesson is cost: over-provisioned hosting or a costly fix that the business cannot afford.",
			TypicalValues: "amount a month or two of costs, such as \"100.00\" for a business spending about $100 a month.",
			PlayerSees:    "The objective in the briefing and the result; the objective_failed notice after the billing that breaks it.",
		},
	}
}
