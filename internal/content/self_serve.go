package content

// @spec-link [[req_simplest_catalogue]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// selfServe is the segment kind `self_serve` (MS §11.2).
type selfServe struct{}

// Traits: activity and journey named by the scenario; the others default to
// v0.1's models, and signals to none. No renewal: a self_serve customer
// leaves through churn.
// @spec-link [[rule_segment_traits_are_models]]
func (selfServe) Traits() []registry.TraitRule {
	return []registry.TraitRule{
		{Trait: registry.TraitActivity, Required: true, Models: []string{customers.ModelWeeklyTable}},
		{Trait: registry.TraitJourney, Required: true, Models: []string{modelRequestResponse, modelJourneyMix}},
		{Trait: registry.TraitSatisfaction, Models: []string{customers.ModelAsymmetricStock, customers.ModelPeakEnd}, Default: customers.ModelAsymmetricStock},
		{Trait: registry.TraitChurn, Models: []string{customers.ModelLinearHazard, customers.ModelRememberedHazard}, Default: customers.ModelLinearHazard},
		{Trait: registry.TraitAcquisition, Models: []string{customers.ModelSteadyRate, customers.ModelBass}, Default: customers.ModelSteadyRate},
		{Trait: registry.TraitBilling, Models: []string{modelMonthlyCalendar, modelAnniversary}, Default: modelMonthlyCalendar},
		{Trait: registry.TraitSignals, Models: []string{modelNoSignals, customers.ModelDelayedSignals}, Default: modelNoSignals},
	}
}

// Segment reads the segment's own parameters.
func (selfServe) Segment(p registry.Block) registry.SegmentSpec {
	return registry.SegmentSpec{
		InitialCustomers: value(p, "initial_customers", registry.Integer).Int,
		PricePerMonth:    value(p, "price_per_month", registry.Money).Money,
		UTCOffset:        value(p, "utc_offset", registry.UTCOffset).UTCOffset,
	}
}

// @spec-link [[module_content]]
func selfServeEntry() registry.Entry[registry.SegmentKind] {
	return registry.Entry[registry.SegmentKind]{
		Name: customers.KindSelfServe,
		Params: registry.Spec{
			{Name: "initial_customers", Type: registry.Integer, Unit: "customers", Min: "0", Max: "100000", Required: true,
				Doc: "Customers subscribed at the start of the game."},
			{Name: "price_per_month", Type: registry.Money, Min: "0", Max: "100000", Required: true,
				Doc: "The monthly subscription each customer pays, billed on the 1st."},
			{Name: "utc_offset", Type: registry.UTCOffset, Required: true,
				Doc: "The segment's local time, a fixed offset from UTC (\"+01:00\"): its activity table is read at that time."},
		},
		Impl: selfServe{},
		Doc: registry.Doc{
			Summary: "Small customers who sign up and cancel on their own, paying a monthly subscription.",
			Teaches: "Only what customers perceive counts: they use the service at their own hours, remember bad " +
				"service, leave when they are unhappy, and bring others by word of mouth when they are happy.",
			WhenToUse: "Customers who sign up on their own and pay a monthly price, such as a small business tool's; one " +
				"segment kind among several (contract for business accounts). Name its activity and its journey; " +
				"satisfaction is asymmetric_stock, churn linear_hazard, acquisition steady_rate, billing monthly_calendar " +
				"and signals none, each with its defaults, unless set.",
			TypicalValues: "initial_customers 10 to a few hundred; price_per_month \"49.00\" for a small business tool; " +
				"utc_offset the customers' own, such as \"+01:00\".",
			PlayerSees: "The segment's customer count, its MRR, and the notices when customers join or leave; " +
				"never its satisfaction, which only the post-mortem shows.",
		},
	}
}
