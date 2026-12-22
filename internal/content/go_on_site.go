package content

// @spec-link [[rule_player_location]]

import "github.com/kluthen/arch_gm/internal/registry"

// goOnSite is the action `go_on_site` (MS v0.4 §10): the player's trip to
// a site.
type goOnSite struct{}

var _ registry.TripAction = goOnSite{}

// Available is false: go_on_site never targets a box.
func (goOnSite) Available(bool) bool { return false }

// Apply is never called: go_on_site targets a site.
func (goOnSite) Apply(registry.Game, int, registry.Block) {
	panic("content: go_on_site applied to a box")
}

// Targets is a site.
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[rule_listing_target_kind]]
func (goOnSite) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetSite} }

// AvailableOn a site when the player is not travelling and not on it.
// @spec-link [[rule_go_on_site_action]]
func (goOnSite) AvailableOn(v registry.HardwareView, _ registry.TargetKind, site int) bool {
	_, travelling := v.Trip()
	return !travelling && v.PlayerSite() != site
}

// ApplyOn starts the trip: the travel cost booked now, the player on the
// site after its travel time.
// @spec-link [[rule_go_on_site_action]]
// @spec-link [[api_hardware_action_entries]]
func (goOnSite) ApplyOn(g registry.Game, _ registry.TargetKind, site int, _ registry.Block) {
	g.GoOnSite(site)
}

// Travels marks go_on_site as the player's trip.
func (goOnSite) Travels() {}

func goOnSiteEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "go_on_site",
		Params: registry.NoParams,
		Impl:   goOnSite{},
		Words:  registry.Words{Default: "Go to"},
		Doc: registry.Doc{
			Summary: "Go to a site: its travel cost is booked at once, and the player is on the site after its travel time, " +
				"staying there until they go to another.",
			Teaches: "Hands on site take time and cost money: a server in the office is repaired by whoever goes there.",
			WhenToUse: "List it in availability.actions in a scenario with sites, whenever the player may travel to them: " +
				"a swap by the player from afar travels by itself.",
			TypicalValues: "None: it takes no parameter. Its target is a site's id; its time and cost are the site's travel.",
			PlayerSees: "A Go on site action on each site while they are not travelling and not on it; the travel entry " +
				"in the ledger, then the arrived_on_site notice.",
		},
	}
}
