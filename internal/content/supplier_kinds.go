package content

import "github.com/kluthen/arch_gm/internal/registry"

// supplierKind is a supplier kind (MS v0.4 §12.2). It carries no data yet:
// its coverage and clock come with the supplier interface.
// @spec-link [[specification_hardware_kind_registries]]
type supplierKind struct{}

// supplierKindEntries are v0.4's supplier kinds, in the order of MS v0.4
// §12.2.
// @spec-link [[specification_hardware_kind_registries]]
// @spec-link [[rule_supplier_kinds]]
// @spec-link [[module_content]]
func supplierKindEntries() []registry.Entry[registry.SupplierKind] {
	const (
		whenToUse = "The engine derives the suppliers from the scenario; a scenario never names a supplier kind."
		values    = "None: it takes no parameter."
	)
	entry := func(name, summary, teaches, sees string) registry.Entry[registry.SupplierKind] {
		return registry.Entry[registry.SupplierKind]{
			Name: name, Params: registry.NoParams, Impl: supplierKind{},
			Doc: registry.Doc{Summary: summary, Teaches: teaches, WhenToUse: whenToUse, TypicalValues: values, PlayerSees: sees},
		}
	}
	return []registry.Entry[registry.SupplierKind]{
		entry("landlord", "One per shared premises site: its landlord, covering the site's switches and internet lines on the landlord's repair clock.",
			"On shared premises the network is not the player's to fix: a repair ticket and a wait are all there is.",
			"The landlord, by the site's landlord label, with the site's network and its repair clock."),
		entry("isp", "One per internet line model in use: its provider, covering the lines of that model on the model's repair clock.",
			"An internet line is repaired by whoever rents it, on the clock the offer pays for.",
			"The internet service provider, by the model's provider name, with the lines it covers and its repair clock."),
		entry("vendor", "One per support contract model in use: its provider, covering every part of the boxes the contract covers on the model's response clock.",
			"A support contract trades a monthly fee for someone else replacing the parts.",
			"The hardware vendor, by the model's provider name, with the boxes it covers and its response clock."),
	}
}
