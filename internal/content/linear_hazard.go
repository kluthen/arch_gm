package content

// @spec-link [[req_simplest_catalogue]]
// @spec-link [[rule_segment_traits_are_models]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// linearHazard is the churn model `linear_hazard` (MS §8.3, §8.5), wrapping
// customers' own.
type linearHazard struct{}

func (linearHazard) Trait() string { return registry.TraitChurn }

// Churn builds the model.
func (linearHazard) Churn(p registry.Block) customers.Churn {
	return customers.NewLinearHazard(linearHazardParams(p))
}

// @spec-link [[module_content]]
func linearHazardParams(p registry.Block) customers.LinearHazardParams {
	return customers.LinearHazardParams{
		Threshold:                value(p, "threshold", registry.Decimal).Decimal,
		BasePerMonth:             value(p, "base_per_month", registry.Decimal).Decimal,
		DissatisfiedPerActiveDay: value(p, "dissatisfied_per_active_day", registry.Decimal).Decimal,
	}
}

// @spec-link [[module_content]]
func linearHazardEntry() registry.Entry[registry.TraitModel] {
	d := customers.DefaultLinearHazardParams()
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelLinearHazard,
		Params: registry.Spec{
			{Name: "threshold", Type: registry.Decimal, Min: "0.05", Max: "0.95", Default: registry.DecimalText(d.Threshold),
				Doc: "The satisfaction under which customers start leaving because of the service."},
			{Name: "base_per_month", Type: registry.Decimal, Unit: "share per month", Min: "0", Max: "0.5", Default: registry.DecimalText(d.BasePerMonth),
				Doc: "The share of customers leaving in a 30-day month for other reasons, whatever the service (base churn)."},
			{Name: "dissatisfied_per_active_day", Type: registry.Decimal, Unit: "share per active day", Min: "0", Max: "1", Default: registry.DecimalText(d.DissatisfiedPerActiveDay),
				Doc: "The share of customers leaving in a day of full activity at zero satisfaction; it scales with the shortfall below threshold."},
		},
		Impl: linearHazard{},
		Doc: registry.Doc{
			Summary: "Customers leave at a base rate whatever happens, and faster while they are unhappy with the service.",
			Teaches: "Churn is a lagging indicator: unhappy customers leave over the following days, " +
				"and some leave anyway, so even a perfect service must keep winning customers.",
			WhenToUse: "The v0.1 churn model, taken by default; raise base_per_month for a cheap product, lower it for a costly one.",
			TypicalValues: "threshold 0.70, base_per_month 0.03 (between low-price and higher-price self-serve SaaS), " +
				"dissatisfied_per_active_day 0.30.",
			PlayerSees: "The customers_lost notice, with how many left unhappy with the service and how many for other reasons.",
		},
	}
}
