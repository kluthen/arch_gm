package content

// @spec-link [[req_simplest_catalogue]]
// @spec-link [[rule_segment_traits_are_models]]
// @spec-link [[module_content]]

import "github.com/kluthen/arch_gm/internal/registry"

// modelMonthlyCalendar is the v0.1 billing model's name.
const modelMonthlyCalendar = "monthly_calendar"

// monthlyCalendar is the billing model `monthly_calendar` (MS §9.2). It
// has no behaviour: the calendar is the ledger's.
type monthlyCalendar struct{}

func (monthlyCalendar) Trait() string { return registry.TraitBilling }

// Billing marks the model as a billing model.
func (monthlyCalendar) Billing() {}

func monthlyCalendarEntry() registry.Entry[registry.TraitModel] {
	return registry.Entry[registry.TraitModel]{
		Name:   modelMonthlyCalendar,
		Params: registry.NoParams,
		Impl:   monthlyCalendar{},
		Doc: registry.Doc{
			Summary: "Every customer is billed the monthly price on the 1st of each month, in UTC.",
			Teaches: "Revenue arrives once a month while hosting and expenses run all month: cash flow, " +
				"not profit, decides whether the business survives until the next bill.",
			WhenToUse:     "The v0.1 billing model, taken by default; it takes no parameter.",
			TypicalValues: "None: it takes no parameter.",
			PlayerSees:    "The billing notice each 1st, with revenue, charges, expenses and the balance, and the ledger's lines.",
		},
	}
}
