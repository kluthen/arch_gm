package content

// @spec-link [[req_sites]]

import "github.com/kluthen/arch_gm/internal/registry"

// siteKind is a site kind (MS v0.4 §6.1): whether the site's network is the
// company's own.
type siteKind struct{ ownsNetwork bool }

// @spec-link [[specification_hardware_kind_registries]]
func (k siteKind) OwnsNetwork() bool { return k.ownsNetwork }

// siteKindEntries are v0.4's site kinds, in the order of MS v0.4 §6.1.
// @spec-link [[specification_hardware_kind_registries]]
// @spec-link [[module_content]]
func siteKindEntries() []registry.Entry[registry.SiteKind] {
	const values = "None: the site's traits are written on the site."
	entry := func(name string, owns bool, summary, teaches, whenToUse, sees string) registry.Entry[registry.SiteKind] {
		return registry.Entry[registry.SiteKind]{
			Name: name, Params: registry.NoParams, Impl: siteKind{owns},
			Doc: registry.Doc{Summary: summary, Teaches: teaches, WhenToUse: whenToUse, TypicalValues: values, PlayerSees: sees},
		}
	}
	return []registry.Entry[registry.SiteKind]{
		entry("office", true,
			"The company's own office: its own switches and internet lines, swapped by the player and repaired by the internet service provider on a repair ticket.",
			"Owning the network is owning its repairs: the player travels, keeps spares and swaps the parts.",
			"For a company running its own servers in its own premises.",
			"An office site: its network among the company's parts."),
		entry("shared", false,
			"Shared premises, an incubator or a coworking space: every switch and line on the site is the landlord's, repaired on a repair ticket only.",
			"Somebody else's network is somebody else's schedule: the player can only open a repair ticket and wait.",
			"For a young company hosted in an incubator or a coworking space.",
			"A shared premises site: its network listed as the landlord's, the landlord among the suppliers."),
	}
}
