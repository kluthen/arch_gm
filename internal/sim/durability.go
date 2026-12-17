package sim

// The durability section's registration and its save parts' calls into the
// front (package durability): the coordinator's.
//
// @spec-link [[specification_state_durability_section]]
// @spec-link [[rule_saves_resume_with_backups_in_flight]]
// @spec-link [[rule_state_encoded_only_when_present]]

import "github.com/kluthen/arch_gm/internal/sim/durability"

// durabilitySection is the durability's optional state section
// (specification_state_durability_section), registered right after the
// data section: its parts (Front.EncodeParts), the policies, the copies, the
// next transfer sequence number, the restores, the transfers in progress,
// the losses, the logs, the removable disks, the broken backups, the
// region's outage, the month's free egress used so far and the recovery
// records. It is present when the scenario declares policies or an image_gb
// other than the default, makes a policy action (set_policy, backup)
// available or unlockable, or has object storage.
var durabilitySection = &optionalSection{
	name:    "durability",
	present: durability.Present,
	presentIn: func(g *Game) bool {
		return g.fleet.AnyStores() || durability.PolicyActionReachable(g.sc, g.set)
	},
	encode: func(g *Game, e *encoder) { g.front.EncodeParts(e) },
	decode: func(g *Game, d *decoder) { g.front.DecodeParts(d) },
}
