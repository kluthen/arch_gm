package content

// @spec-link [[api_hardware_game_surface]]
// @spec-link [[rule_box_changes_unannounced]]

import "github.com/kluthen/arch_gm/internal/registry"

// networkOutage is the event kind network_outage (MS v0.4 §8.4): its site
// is offline for its duration.
type networkOutage struct{}

// @spec-link [[rule_event_target_and_expect_by_kind]]
func (networkOutage) Target() registry.TargetKind { return registry.TargetSite }

// @spec-link [[rule_event_declares_felt_or_unnoticed]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (networkOutage) Expects() []string { return []string{expectFelt, expectUnnoticed} }

// Fire starts the site's outage; an outage during an outage has an effect
// only when it ends later.
// @spec-link [[rule_network_outage_event]]
func (networkOutage) Fire(g registry.Game, site int, p registry.Block) bool {
	return g.StartOutage(site, value(p, paramDuration, registry.DurationOrRange).Range)
}

func networkOutageEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "network_outage",
		Params: registry.Spec{
			durationParam("How long the site is offline: a duration, or {from, to}, drawn uniformly in whole seconds " +
				"at each occurrence, both ends included; from may not be after to."),
		},
		Impl: networkOutage{},
		Doc: registry.Doc{
			Summary: "The site is offline for the duration: its line may work, but the network beyond it is down (the " +
				"landlord's router rebooting, the provider's incident). Its boxes keep running and reach one another " +
				"through the site's switch; nothing outside reaches them: the segments' requests through them fail, " +
				"and a player elsewhere sees no data. An outage during an outage has an effect only when it ends later.",
			Teaches: "A running server nobody can reach serves nobody: from outside, an unreachable box looks exactly like a " +
				"dead one.",
			WhenToUse: "To cut a site off without touching its gear: expect felt when a segment's requests go through it " +
				"during its business hours, unnoticed at night. Use a background timing for a rate of outages, and " +
				"{from, to} for outages of varying length.",
			TypicalValues: "A 10-minute router reboot; a 1- to 3-hour provider incident; a few outages a year in the " +
				"background, {from: 5m, to: 3h}.",
			PlayerSees: "Nothing announces it: the site's boxes show no data from elsewhere, and their requests fail, " +
				"until the outage ends.",
		},
	}
}
