package content

// @spec-link [[req_simplest_catalogue]]
// @spec-link [[rule_segment_traits_are_models]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// steadyRate is the acquisition model `steady_rate` (MS §8.4, §8.5),
// wrapping customers' own.
type steadyRate struct{}

func (steadyRate) Trait() string { return registry.TraitAcquisition }

// Acquisition builds the model.
func (steadyRate) Acquisition(p registry.Block) customers.Acquisition {
	return customers.NewSteadyRate(steadyRateParams(p))
}

// steadyRateParams reads the parameters, an absent market_size as
// customers.NoMarketSize.
// @spec-link [[module_content]]
func steadyRateParams(p registry.Block) customers.SteadyRateParams {
	market := customers.NoMarketSize
	if _, ok := p["market_size"]; ok {
		market = value(p, "market_size", registry.Integer).Int
	}
	return customers.SteadyRateParams{
		PerMonth:         value(p, "per_month", registry.Decimal).Decimal,
		Threshold:        value(p, "threshold", registry.Decimal).Decimal,
		IndependentShare: value(p, "independent_share", registry.Decimal).Decimal,
		MarketSize:       market,
	}
}

// @spec-link [[module_content]]
func steadyRateEntry() registry.Entry[registry.TraitModel] {
	d := customers.DefaultSteadyRateParams()
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelSteadyRate,
		Params: registry.Spec{
			{Name: "per_month", Type: registry.Decimal, Unit: "customers per month", Min: "0", Max: "10000", Default: registry.DecimalText(d.PerMonth),
				Doc: "Sign-ups in a 30-day month with full word of mouth."},
			{Name: "threshold", Type: registry.Decimal, Min: "0", Max: "0.95", Default: registry.DecimalText(d.Threshold),
				Doc: "The satisfaction at or under which word of mouth stops, leaving only the independent share."},
			{Name: "independent_share", Type: registry.Decimal, Min: "0", Max: "1", Default: registry.DecimalText(d.IndependentShare),
				Doc: "The share of sign-ups that comes whatever the service: search, ads, chance."},
			{Name: "market_size", Type: registry.Integer, Unit: "customers", Min: "0",
				Doc: "Customers the market holds; sign-ups slow as it fills. Absent: the market never fills. At least the initial customers."},
		},
		Impl: steadyRate{},
		Doc: registry.Doc{
			Summary: "New customers sign up at a steady rate, more of them while existing customers are happy.",
			Teaches: "Growth depends on the service: unhappy customers stop recommending it, and the customers " +
				"not won are a cost no bill shows.",
			WhenToUse: "The v0.1 acquisition model, taken by default with no sign-ups; set per_month for a growing business.",
			TypicalValues: "per_month 4 for a small business tool, 0 for none; threshold 0.70; independent_share 0.05; " +
				"market_size left out unless the market is small.",
			PlayerSees: "The customers_won notice; the customers not won only in the result and the post-mortem.",
		},
	}
}
