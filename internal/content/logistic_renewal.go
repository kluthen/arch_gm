package content

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// logisticRenewal is the renewal model `logistic_renewal` (MS v0.3 §7.3),
// wrapping customers' own.
type logisticRenewal struct{}

// @spec-link [[rule_traits_renewal_and_signals]]
func (logisticRenewal) Trait() string { return registry.TraitRenewal }

// Renewal builds the model.
// @spec-link [[rule_renewal_by_draw]]
func (logisticRenewal) Renewal(p registry.Block) customers.Renewal {
	return customers.NewLogisticRenewal(logisticRenewalParams(p))
}

// @spec-link [[module_content]]
func logisticRenewalParams(p registry.Block) customers.LogisticRenewalParams {
	return customers.LogisticRenewalParams{
		RenewBase:   value(p, "renew_base", registry.Decimal).Decimal,
		Steepness:   value(p, "steepness", registry.Decimal).Decimal,
		Threshold:   value(p, "threshold", registry.Decimal).Decimal,
		NoticeAhead: value(p, "notice_ahead", registry.Duration).Duration,
	}
}

// @spec-link [[rule_renewal_outlook]]
// @spec-link [[module_content]]
func logisticRenewalEntry() registry.Entry[registry.TraitModel] {
	d := customers.DefaultLogisticRenewalParams()
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelLogisticRenewal,
		Params: registry.Spec{
			{Name: "renew_base", Type: registry.Decimal, Min: "0", Max: "1", Default: registry.DecimalText(d.RenewBase),
				Doc: "The chance of renewing after a term of perfect service: some accounts leave anyway."},
			{Name: "steepness", Type: registry.Decimal, Min: "1", Max: "50", Default: registry.DecimalText(d.Steepness),
				Doc: "How sharply the chance of renewing falls as the remembered satisfaction drops past threshold."},
			{Name: "threshold", Type: registry.Decimal, Min: "0.05", Max: "0.95", Default: registry.DecimalText(d.Threshold),
				Doc: "The remembered satisfaction at which the chance of renewing is half renew_base; an account lost below it left unhappy with the service."},
			{Name: "notice_ahead", Type: registry.Duration, Unit: "s", Min: "0s", Max: "90d", Default: durationText(d.NoticeAhead),
				Doc: "How long before a renewal the account manager gives the outlook, or at the start if that is later."},
		},
		Impl: logisticRenewal{},
		Doc: registry.Doc{
			Summary: "Each account renews at the end of its term with a probability that rises with how the whole term " +
				"went and how it ends, drawn from the account's own random stream.",
			Teaches: "A renewal stays uncertain: the player's service changes the odds, not the draw, so the player hedges " +
				"rather than computes, and the account manager's read is the one hint ahead of it.",
			WhenToUse: "The contract default and its only renewal model; lower renew_base for a market where accounts move " +
				"for budgets and mergers, raise threshold for demanding customers.",
			TypicalValues: "renew_base 0.95, steepness 15, threshold 0.70, notice_ahead 30d: about 0.86 at a remembered " +
				"satisfaction of 0.85, 0.45 at 0.70, 0.05 at 0.50.",
			PlayerSees: "The renewal_upcoming notice with the account manager's outlook, on track or at risk, then " +
				"account_renewed or account_lost; never the probability.",
		},
	}
}
