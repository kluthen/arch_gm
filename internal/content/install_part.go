package content

// @spec-link [[specification_spares_and_orders_state]]

import "github.com/kluthen/arch_gm/internal/registry"

// installPart is the action `install_part` (MS v0.4 §10): a new part from
// the shelf, a power supply into a box's free bay or a switch or a UPS on a
// site, by a doer; or an internet line subscribed, installed by its
// provider.
type installPart struct{}

var _ registry.ModelAction = installPart{}

// Available is false: on a box, install_part reads the hardware, through
// AvailableOn.
func (installPart) Available(bool) bool { return false }

// Apply is never called: the simulation calls ApplyOn.
func (installPart) Apply(registry.Game, int, registry.Block) {
	panic("content: install_part applied through Apply")
}

// Targets are a box (a power supply) and a site (a switch, a UPS, a line).
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[rule_listing_target_kind]]
func (installPart) Targets() []registry.TargetKind {
	return []registry.TargetKind{registry.TargetBox, registry.TargetSite}
}

// AvailableOn a box or a site with a model to install in a free place.
// @spec-link [[api_hardware_action_entries]]
func (a installPart) AvailableOn(v registry.HardwareView, kind registry.TargetKind, target int) bool {
	return len(a.ModelChoices(v, kind, target)) > 0
}

// ModelChoices are, at a free place of their kind at the target, the
// spares on its site's shelf and, on a site, the internet lines shown in
// the shop. A disk is never installed: an array's level is fixed. An
// enclosure's free place is only in an object storage box on a site that
// has none, a removable disk's only in a site box, at most 8 (spec D495):
// a box in the cloud has none.
//
// @spec-link [[specification_part_kind_enclosure]]
// @spec-link [[specification_part_kind_removable_disk]]
// @spec-link [[rule_install_part_action]]
// @spec-link [[api_hardware_listing_options]]
func (installPart) ModelChoices(v registry.HardwareView, kind registry.TargetKind, target int) []registry.ModelChoice {
	site := v.SiteOf(kind, target)
	if site < 0 {
		return nil
	}
	want := registry.PlaceSite
	if kind == registry.TargetBox {
		want = registry.PlaceBox
	}
	var out []registry.ModelChoice
	for _, m := range v.Models() {
		if m.Place != want || !v.Holds(site, m.ID) || v.Free(kind, target, m.Kind) < 1 {
			continue
		}
		if (m.Spare && v.Spares(site, m.ID) > 0) || (m.Monthly && m.Shown) {
			out = append(out, registry.ModelChoice{Model: m.ID})
		}
	}
	return out
}

// HandsFree for a line: its provider installs it, and a by given with it
// is refused (invalid_params), on every site.
// @spec-link [[rule_who_acts_on_a_repair]]
func (installPart) HandsFree(v registry.HardwareView, p registry.Block) bool {
	return isLine(v, p[registry.ParamModel].Text)
}

// isLine tells whether the model is rented by the month: on a site, an
// internet line.
func isLine(v registry.HardwareView, model string) bool {
	for _, m := range v.Models() {
		if m.ID == model {
			return m.Monthly
		}
	}
	return false
}

// ApplyOn installs the spare, by the doer the simulation resolved, or
// subscribes the line, which the simulation hands over with no doer.
// @spec-link [[rule_install_part_action]]
// @spec-link [[api_hardware_action_entries]]
func (installPart) ApplyOn(g registry.Game, kind registry.TargetKind, target int, p registry.Block) {
	model := p[registry.ParamModel].Text
	if _, hands := p[registry.ParamBy]; !hands {
		g.SubscribeLine(target, model)
		return
	}
	place := registry.PlaceSite
	if kind == registry.TargetBox {
		place = registry.PlaceBox
	}
	g.InstallSpare(place, target, model, p[registry.ParamBy].Text)
}

func installPartEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name: "install_part",
		Params: registry.Spec{
			{Name: registry.ParamModel, Type: registry.Identifier, Required: true,
				Doc: "The model installed: a spare on the site's shelf with a free place for it (a box's second power supply, " +
					"an object storage box's enclosure when it has none, a site's second switch, its UPS), " +
					"or an internet line shown in the shop with a free place for it, " +
					"given without by: a line with a by is refused, on every site."},
			byParam,
		},
		Impl: installPart{},
		Words: registry.Words{Default: "Install a part in",
			On: map[registry.TargetKind]string{registry.TargetSite: "Install a part at"}},
		Doc: registry.Doc{
			Summary: "Add a part: a spare power supply into a box's free bay, or a spare switch or UPS on a site, by a doer as a swap is; " +
				"or subscribe an internet line, which its provider installs after its lead time and which pays its monthly fee " +
				"from the first 1st after that, at the shop's price on the day it was subscribed.",
			Teaches: "Protection can be bought during play: a second power supply, a UPS, a second switch or internet line.",
			WhenToUse: "List it in availability.actions in a scenario with sites, whenever the player may add redundancy; " +
				"an array's level is the game master's and never changes, so no disk is ever installed.",
			TypicalValues: "A spare's model and a doer, or a line's model (no doer). The new part takes the id part-<n>.",
			PlayerSees: "An Install part action on each site box with a free power supply bay and on each site with a free place, " +
				"each model with its price and lead time and each doer with its delay and cost; the part_installed or line_installed notice.",
		},
	}
}
