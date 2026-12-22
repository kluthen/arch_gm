// @spec-link [[rule_loss_shock_on_customers]]

package content

// @spec-link [[req_simplest_catalogue]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// asymmetricStock is the satisfaction model `asymmetric_stock` (MS §8.2,
// §8.5), wrapping customers' own. The scenario loader keys its stage 3
// check on the names rise_time and fall_time.
type asymmetricStock struct{}

// @spec-link [[rule_segment_traits_are_models]]
func (asymmetricStock) Trait() string { return registry.TraitSatisfaction }

// Satisfaction builds the model and gives its adequacy.
func (asymmetricStock) Satisfaction(p registry.Block) (customers.Satisfaction, float64) {
	params := asymmetricStockParams(p)
	return customers.NewAsymmetricStock(params), params.Adequacy
}

// @spec-link [[module_content]]
func asymmetricStockParams(p registry.Block) customers.AsymmetricStockParams {
	return customers.AsymmetricStockParams{
		Initial:  value(p, "initial", registry.Decimal).Decimal,
		Adequacy: value(p, "adequacy", registry.Decimal).Decimal,
		FallTime: value(p, "fall_time", registry.Duration).Duration,
		RiseTime: value(p, "rise_time", registry.Duration).Duration,
	}
}

// @spec-link [[module_content]]
func asymmetricStockEntry() registry.Entry[registry.TraitModel] {
	d := customers.DefaultAsymmetricStockParams()
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelAsymmetricStock,
		Params: registry.Spec{
			{Name: "initial", Type: registry.Decimal, Min: "0", Max: "1", Default: registry.DecimalText(d.Initial),
				Doc: "Satisfaction at the start, from 0 to 1."},
			{Name: "adequacy", Type: registry.Decimal, Min: "0", Max: "1", Default: registry.DecimalText(d.Adequacy),
				Doc: "The Apdex under which a minute counts as bad service, for the validator and the post-mortem."},
			{Name: "fall_time", Type: registry.Duration, Unit: "s", Min: "1m", Max: "30d", Default: durationText(d.FallTime),
				Doc: "How fast satisfaction falls toward a worse Apdex, in active time."},
			{Name: "rise_time", Type: registry.Duration, Unit: "s", Min: "1m", Max: "90d", Default: durationText(d.RiseTime),
				Doc: "How fast satisfaction climbs back toward a better Apdex, in active time; at least fall_time."},
		},
		Impl: asymmetricStock{},
		Doc: registry.Doc{
			Summary: "Customers' remembered experience: it falls fast on bad service and recovers slowly.",
			Teaches: "Trust is lost faster than it is won back: an hour of bad service in business hours costs " +
				"days of good service to repair, and a minute nobody uses the service changes nothing, except a lost data settled that minute: its shock takes " +
				"S to S · (1 − b/2), traffic or not.",
			WhenToUse:     "The v0.1 satisfaction model, taken by default; set its parameters to make customers more or less forgiving.",
			TypicalValues: "initial 0.95 (a healthy service), adequacy 0.85, fall_time 1h, rise_time 72h.",
			PlayerSees: "Nothing during play: satisfaction is hidden, felt only through customers leaving and not " +
				"joining. The post-mortem shows it.",
		},
	}
}
