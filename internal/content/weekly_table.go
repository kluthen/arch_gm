package content

// @spec-link [[req_simplest_catalogue]]
// @spec-link [[rule_segment_traits_are_models]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// weeklyTable is the activity model `weekly_table` (MS §10.4), wrapping
// customers' own.
type weeklyTable struct{}

func (weeklyTable) Trait() string { return registry.TraitActivity }

// Activity builds the model from its two tables.
// @spec-link [[module_content]]
func (weeklyTable) Activity(p registry.Block) customers.Activity {
	return customers.NewWeeklyTable(hours(p, "weekdays"), hours(p, "weekend"))
}

// @spec-link [[module_content]]
func weeklyTableEntry() registry.Entry[registry.TraitModel] {
	share := func() *registry.Param { return &registry.Param{Type: registry.Decimal, Min: "0", Max: "1"} }
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelWeeklyTable,
		Params: registry.Spec{
			{Name: "weekdays", Type: registry.List, Unit: "share of customers", MinItems: 24, MaxItems: 24, Elem: share(), Required: true,
				Doc: "Monday to Friday: the share of customers active in each local hour, 00 to 23, each from 0 to 1."},
			{Name: "weekend", Type: registry.List, Unit: "share of customers", MinItems: 24, MaxItems: 24, Elem: share(), Required: true,
				Doc: "Saturday and Sunday: the share of customers active in each local hour, 00 to 23, each from 0 to 1."},
		},
		Impl: weeklyTable{},
		Doc: registry.Doc{
			Summary: "When customers use the service: one share of active customers per local hour, weekdays and weekend.",
			Teaches: "Traffic follows the customers' day: a failure at 3 a.m. local time may go unnoticed, " +
				"the same failure at 10 a.m. is felt by everyone.",
			WhenToUse: "Every self_serve segment names it. Shape it on the business: office hours for a business " +
				"tool, evenings and weekends for a consumer one.",
			TypicalValues: "Office hours: 0 at night, 0.3 at 08:00 and 18:00, 1 from 09:00 to 17:00 with 0.8 at lunch; " +
				"a weekend of zeros for a tool used only at work. The value holds for the whole hour.",
			PlayerSees: "Nothing directly: the traffic it drives shows in the boxes' cpu and mem.",
		},
	}
}
