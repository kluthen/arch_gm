package content

// @spec-link [[api_hardware_game_surface]]
// @spec-link [[rule_box_changes_unannounced]]

import "github.com/kluthen/arch_gm/internal/registry"

// powerCut is the event kind power_cut (MS v0.4 §8.4): its site loses
// power for its duration.
type powerCut struct{}

// @spec-link [[rule_event_target_and_expect_by_kind]]
func (powerCut) Target() registry.TargetKind { return registry.TargetSite }

// @spec-link [[rule_event_declares_felt_or_unnoticed]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (powerCut) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire cuts the site's power; a cut during a cut has an effect only when
// it ends later.
// @spec-link [[rule_power_cut_event]]
func (powerCut) Fire(g registry.Game, site int, p registry.Block) bool {
	return g.CutPower(site, value(p, paramDuration, registry.DurationOrRange).Range)
}

// durationParam is a power cut's or a network outage's duration.
// @spec-link [[rule_power_cut_event]]
func durationParam(doc string) registry.Param {
	return registry.Param{Name: paramDuration, Type: registry.DurationOrRange, Unit: "s", Min: "1m", Max: "7d", Required: true, Doc: doc}
}

func powerCutEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "power_cut",
		Params: registry.Spec{
			durationParam("How long the power is out: a duration, or {from, to}, drawn uniformly in whole seconds " +
				"at each occurrence, both ends included; from may not be after to."),
		},
		Impl: powerCut{},
		Doc: registry.Doc{
			Summary: "The site's power goes out for the duration. On an office everything runs on its UPS, if it has a " +
				"working one, for the UPS's runtime; on shared premises the player's UPS feeds the player's boxes only, " +
				"the landlord's switch and line being off for the whole cut. Without a working UPS, or once its battery " +
				"runs out, the site is off and every box on it goes down. When the power returns, the switches and lines " +
				"work at once and each box that is not up boots. A cut during a cut has an effect only when it ends later.",
			Teaches: "A UPS covers short cuts, and only those: a cut longer than its runtime takes the site down anyway, " +
				"and a UPS whose battery has worn out covers nothing.",
			WhenToUse: "To test a site's power: a short cut a working UPS covers, expect unnoticed; a long cut, or one on " +
				"a site whose UPS has failed, expect felt. Use a background timing for a rate of cuts, and {from, to} " +
				"for cuts of varying length.",
			TypicalValues: "A 20-minute cut a 50-minute UPS covers; a 2- to 4-hour cut in business hours; a few cuts a year " +
				"in the background, {from: 5m, to: 2h}.",
			PlayerSees: "Nothing announces it: boxes go quiet when the site goes off, and boot when the power returns.",
		},
	}
}
