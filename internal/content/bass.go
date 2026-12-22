package content

// @spec-link [[req_full_customer_model]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// bass is the acquisition model `bass` (MS v0.3 §7.4), wrapping customers'
// own. The scenario loader keys its stage 3 check against the initial
// customers on the name market_size.
type bass struct{}

func (bass) Trait() string { return registry.TraitAcquisition }

// Acquisition builds the model.
func (bass) Acquisition(p registry.Block) customers.Acquisition {
	return customers.NewBass(bassParams(p))
}

// @spec-link [[module_content]]
func bassParams(p registry.Block) customers.BassParams {
	return customers.BassParams{
		MarketSize: value(p, "market_size", registry.Integer).Int,
		Innovation: value(p, "innovation", registry.Decimal).Decimal,
		Imitation:  value(p, "imitation", registry.Decimal).Decimal,
	}
}

// @spec-link [[rule_bass_acquisition]]
// @spec-link [[module_content]]
func bassEntry() registry.Entry[registry.TraitModel] {
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelBass,
		Params: registry.Spec{
			{Name: "market_size", Type: registry.Integer, Unit: "customers", Min: "1", Max: "10000000", Required: true,
				Doc: "Customers the market holds, at least the initial customers: the prospects are those not yet customers nor turned away."},
			{Name: "innovation", Type: registry.Decimal, Unit: "share per year", Min: "0", Max: "1", Default: registry.DecimalText(customers.DefaultInnovation),
				Doc: "The share of prospects a year who come on their own, scaled by the company's reputation."},
			{Name: "imitation", Type: registry.Decimal, Unit: "share per year", Min: "0", Max: "5", Default: registry.DecimalText(customers.DefaultImitation),
				Doc: "How strongly word of mouth spreads, a year, with the share of the market already customers: good word of mouth brings prospects, bad word of mouth turns them away for good."},
		},
		Impl: bass{},
		Doc: registry.Doc{
			Summary: "Growth by word of mouth and reputation: happy customers bring others, unhappy ones turn prospects away, " +
				"and the company's reputation scales how many come.",
			Teaches: "Growth runs on how customers remember being served: with a remembered satisfaction above one half " +
				"word of mouth brings prospects, below it turns them away for good, and a social spike dents the " +
				"company's reputation for weeks.",
			WhenToUse: "A self_serve segment whose growth should depend on the service, with peak_end satisfaction; " +
				"market_size is required.",
			TypicalValues: "market_size a few times the initial customers to thousands; innovation 0.03 and " +
				"imitation 0.38 a year, the classic Bass averages.",
			PlayerSees: "The customers_won notice; the prospects turned away only in the result and the post-mortem, " +
				"as customers not won. The reputation is hidden.",
		},
	}
}
