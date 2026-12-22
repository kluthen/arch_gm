package content

import "github.com/kluthen/arch_gm/internal/registry"

// swapPart is the action `swap_part` (MS v0.4 §10): a spare from the
// shelf replaces a part, by a doer.
type swapPart struct{}

var _ registry.ModelAction = swapPart{}

// Available is false: swap_part never targets a box.
func (swapPart) Available(bool) bool { return false }

// Apply is never called: swap_part targets a part.
func (swapPart) Apply(registry.Game, int, registry.Block) {
	panic("content: swap_part applied to a box")
}

// Targets is a part.
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[rule_listing_target_kind]]
func (swapPart) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetPart} }

// AvailableOn a part with a spare to put in its place and no swap of it
// waiting for the player's arrival. Whether it failed is not read: a
// working part may be swapped too.
// @spec-link [[rule_swap_part_action]]
func (a swapPart) AvailableOn(v registry.HardwareView, kind registry.TargetKind, part int) bool {
	return !v.Awaiting(kind, part) && len(a.ModelChoices(v, kind, part)) > 0
}

// ModelChoices are the spares at the part's site of its kind; for a disk,
// at least as large as the one it replaces.
// @spec-link [[rule_swap_part_action]]
// @spec-link [[api_hardware_listing_options]]
func (swapPart) ModelChoices(v registry.HardwareView, kind registry.TargetKind, part int) []registry.ModelChoice {
	site := v.SiteOf(kind, part)
	models := v.Models()
	var cur registry.ModelFacts
	for _, m := range models {
		if m.ID == v.PartModel(part) {
			cur = m
		}
	}
	var out []registry.ModelChoice
	for _, m := range models {
		if m.Kind == cur.Kind && m.CapacityGB >= cur.CapacityGB && m.Spare && v.Spares(site, m.ID) > 0 {
			out = append(out, registry.ModelChoice{Model: m.ID})
		}
	}
	return out
}

// HandsFree: a swap always needs hands.
// @spec-link [[rule_who_acts_on_a_repair]]
func (swapPart) HandsFree(registry.HardwareView, registry.Block) bool { return false }

// ApplyOn swaps the part for the spare, by the doer the simulation
// resolved.
// @spec-link [[rule_swap_part_action]]
// @spec-link [[api_hardware_action_entries]]
func (swapPart) ApplyOn(g registry.Game, _ registry.TargetKind, part int, p registry.Block) {
	g.SwapPart(part, p[registry.ParamModel].Text, p[registry.ParamBy].Text)
}

// byParam is the doer of a repair needing hands (MS v0.4 §9.2), optional:
// left out, the listing's default doer.
// @spec-link [[rule_who_acts_on_a_repair]]
var byParam = registry.Param{Name: registry.ParamBy, Type: registry.Enum,
	Values: []string{registry.DoerSelf, registry.DoerRemoteHands, registry.DoerContractor},
	Doc: "Who does it: self (the player, on site or travelling there), remote_hands or contractor (the site's, " +
		"at once, at their cost). Left out, the listing's default doer."}

func swapPartEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name: "swap_part",
		Params: registry.Spec{
			{Name: registry.ParamModel, Type: registry.Identifier, Required: true,
				Doc: "The spare put in: a model on the part's site's shelf, of the part's kind; for a disk, at least as large."},
			byParam,
		},
		Impl:  swapPart{},
		Words: registry.Words{Default: "Swap"},
		Doc: registry.Doc{
			Summary: "Replace a part by a spare from its site's shelf: a new part, installed now, by the player on site, " +
				"the site's remote hands or contractor at their cost, or the player from afar on arrival.",
			Teaches: "A spare on the shelf turns a failure into a short repair; a swapped disk leaves its array degraded until a rebuild.",
			WhenToUse: "List it in availability.actions in a scenario with sites, whenever the player may repair parts: " +
				"give the sites spares, or let them order some.",
			TypicalValues: "A spare's model and a doer; a power supply swap boots a box down for want of one, a disk swap " +
				"needs rebuild_array after it.",
			PlayerSees: "A Swap part action on each part with a spare for it, each doer with its delay and cost; " +
				"the part_swapped notice, and the doer's fee or the travel in the ledger.",
		},
	}
}
