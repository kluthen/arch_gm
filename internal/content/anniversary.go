package content

// @spec-link [[rule_segment_traits_are_models]]

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// modelAnniversary is the self-serve billing model on each customer's own
// date; equal to scenario.BillingAnniversary, which says a scenario has
// day-level cash.
const modelAnniversary = "anniversary"

// The anniversary model's periods.
const (
	periodMonth = "month"
	periodYear  = "year"
)

// anniversary is the billing model `anniversary` (MS v0.3 §9.2): the
// ledger books it at the daily batch, from the plan it gives.
type anniversary struct{}

func (anniversary) Trait() string { return registry.TraitBilling }

// Billing marks the model as a billing model.
func (anniversary) Billing() {}

// Anniversary gives the plan: with a month, the monthly price; with a
// year, annual_price (12 × the monthly price when absent), its MRR the
// year's price / 12 rounded down to the micro-unit.
// @spec-link [[rule_anniversary_billing]]
func (anniversary) Anniversary(p registry.Block, pricePerMonth money.Amount) registry.AnniversaryPlan {
	if value(p, "period", registry.Enum).Text != periodYear {
		return registry.AnniversaryPlan{Price: pricePerMonth, MonthlyValue: pricePerMonth}
	}
	price := 12 * pricePerMonth
	if _, ok := p["annual_price"]; ok {
		price = value(p, "annual_price", registry.Money).Money
	}
	return registry.AnniversaryPlan{Yearly: true, Price: price, MonthlyValue: price / 12}
}

// @spec-link [[rule_anniversary_billing]]
// @spec-link [[module_content]]
func anniversaryEntry() registry.Entry[registry.TraitModel] {
	return registry.Entry[registry.TraitModel]{
		Name: modelAnniversary,
		Params: registry.Spec{
			{Name: "period", Type: registry.Enum, Values: []string{periodMonth, periodYear}, Default: periodMonth,
				Doc: "How often a customer pays: month, each month on its billing day; year, each year on its billing date."},
			{Name: "annual_price", Type: registry.Money, Min: "0", Max: "1200000",
				Doc: "With period year: what a customer pays each year, where an annual plan's discount is written. " +
					"12 × price_per_month when absent; unread with period month."},
		},
		Impl: anniversary{},
		Doc: registry.Doc{
			Summary: "Each customer pays at sign-up, then on the same day each month (or each year): customers are " +
				"held in groups by billing day, a day missing from a month billing on its last day.",
			Teaches: "Subscription revenue arrives through the month, on each customer's own date, while payroll " +
				"and hosting fall due on fixed days: cash runs out between paydays even when the year is profitable.",
			WhenToUse: "A self-serve segment whose customers subscribed on their own dates, so revenue comes in every " +
				"day; year for an annual plan, which brings a year's cash up front.",
			TypicalValues: "period month; or period year with annual_price \"490.00\" for a \"49.00\" monthly price " +
				"(two months free).",
			PlayerSees: "Revenue in the billing notice of each day's batch, the ledger's lines per segment, and the " +
				"MRR, a yearly plan's counted at a twelfth of its price.",
		},
	}
}
