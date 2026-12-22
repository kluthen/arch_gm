package content

// @spec-link [[req_full_customer_model]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// rememberedHazard is the churn model `remembered_hazard` (MS v0.3 §7.2):
// linear_hazard on the remembered satisfaction, with its parameters,
// defaults and two causes.
type rememberedHazard struct{}

func (rememberedHazard) Trait() string { return registry.TraitChurn }

// Churn builds the model.
// @spec-link [[rule_remembered_hazard_churn]]
func (rememberedHazard) Churn(p registry.Block) customers.Churn {
	return customers.NewRememberedHazard(linearHazardParams(p))
}

// @spec-link [[rule_remembered_hazard_churn]]
// @spec-link [[module_content]]
func rememberedHazardEntry() registry.Entry[registry.TraitModel] {
	params := linearHazardEntry().Params
	params = append(params[:0:0], params...)
	params[0].Doc = "The remembered satisfaction under which customers start leaving because of the service."
	return registry.Entry[registry.TraitModel]{
		Name:   customers.ModelRememberedHazard,
		Params: params,
		Impl:   rememberedHazard{},
		Doc: registry.Doc{
			Summary: "Customers leave at a base rate whatever happens, and faster while they remember being badly served.",
			Teaches: "Customers leave on how they remember being served, not only on how they feel this minute: " +
				"repeated short incidents cost customers once the segment's patience is passed.",
			WhenToUse: "With the satisfaction model peak_end, whose memories it reads; with asymmetric_stock it " +
				"churns exactly as linear_hazard.",
			TypicalValues: "As linear_hazard: threshold 0.70, base_per_month 0.03, dissatisfied_per_active_day 0.30.",
			PlayerSees:    "The customers_lost notice, with how many left unhappy with the service and how many for other reasons.",
		},
	}
}
