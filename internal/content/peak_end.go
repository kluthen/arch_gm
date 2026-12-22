// @spec-link [[rule_loss_shock_on_customers]]

package content

// @spec-link [[req_full_customer_model]]

import (
	"strconv"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// peakEnd is the satisfaction model `peak_end` (MS v0.3 §7.1), wrapping
// customers' own. Its stock takes asymmetric_stock's parameters, under the
// same names, so the loader's rise_time check holds for it too.
type peakEnd struct{}

func (peakEnd) Trait() string { return registry.TraitSatisfaction }

// Satisfaction builds the model and gives its adequacy.
func (peakEnd) Satisfaction(p registry.Block) (customers.Satisfaction, float64) {
	params := peakEndParams(p)
	return customers.NewPeakEnd(params), params.Stock.Adequacy
}

func peakEndParams(p registry.Block) customers.PeakEndParams {
	return customers.PeakEndParams{
		Stock:             asymmetricStockParams(p),
		WorstWeight:       value(p, "worst_weight", registry.Decimal).Decimal,
		WorstHalfLife:     value(p, "worst_half_life", registry.Duration).Duration,
		Patience:          value(p, "patience", registry.Integer).Int,
		GrievanceHalfLife: value(p, "grievance_half_life", registry.Duration).Duration,
		GrievancePenalty:  value(p, "grievance_penalty", registry.Decimal).Decimal,
	}
}

// @spec-link [[rule_remembered_satisfaction]]
// @spec-link [[rule_worst_episode_remembered]]
// @spec-link [[rule_grievance_per_incident]]
// @spec-link [[module_content]]
func peakEndEntry() registry.Entry[registry.TraitModel] {
	d := customers.DefaultPeakEndParams()
	stock := asymmetricStockEntry().Params
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelPeakEnd,
		Params: append(stock[:len(stock):len(stock)],
			registry.Param{Name: "worst_weight", Type: registry.Decimal, Min: "0", Max: "0.9", Default: registry.DecimalText(d.WorstWeight),
				Doc: "The worst episode's weight in the remembered satisfaction; the stock takes the rest."},
			registry.Param{Name: "worst_half_life", Type: registry.Duration, Unit: "s", Min: "1h", Max: "90d", Default: durationText(d.WorstHalfLife),
				Doc: "How fast the worst episode fades, in calendar time: it halves every worst_half_life."},
			registry.Param{Name: "patience", Type: registry.Integer, Unit: "incidents", Min: "0", Max: "20", Default: strconv.FormatInt(d.Patience, 10),
				Doc: "The grievances the segment shrugs off; each one beyond costs grievance_penalty."},
			registry.Param{Name: "grievance_half_life", Type: registry.Duration, Unit: "s", Min: "1d", Max: "365d", Default: durationText(d.GrievanceHalfLife),
				Doc: "How fast grievances fade, in calendar time: they halve every grievance_half_life."},
			registry.Param{Name: "grievance_penalty", Type: registry.Decimal, Min: "0", Max: "1", Default: registry.DecimalText(d.GrievancePenalty),
				Doc: "What each grievance past patience takes off the remembered satisfaction."},
		),
		Impl: peakEnd{},
		Doc: registry.Doc{
			Summary: "Customers remember the worst moment and count the incidents: the satisfaction stock, a fading worst " +
				"episode and grievances past a patience make one remembered satisfaction.",
			Teaches: "Customers judge an experience by its worst moment and by how often it went wrong: one bad hour " +
				"costs more than an average says, and the fifth short outage this month costs more than the first. " +
				"A lost data settled gives the stock asymmetric_stock's shock, raises the worst episode to at least " +
				"the shock's size b and adds one grievance.",
			WhenToUse: "With remembered_hazard churn or bass acquisition, which read the remembered satisfaction; " +
				"with only linear_hazard and steady_rate its memories change nothing but the segment's signals.",
			TypicalValues: "asymmetric_stock's initial, adequacy, fall_time and rise_time; worst_weight 0.3, " +
				"worst_half_life 7d, patience 2, grievance_half_life 30d, grievance_penalty 0.1.",
			PlayerSees: "Nothing during play: the stock, the worst episode, the grievances and the remembered " +
				"satisfaction are hidden, felt only through customers leaving and not joining.",
		},
	}
}
