package content

import "github.com/kluthen/arch_gm/internal/registry"

// restart is the action `restart` (MS §11.3).
type restart struct{}

var _ registry.RecoveryExcluded = restart{}

// NotOnRecovery: a restart is not offered on an encrypted or restoring box,
// and one queued before the box became so fails with the reason encrypted or
// restoring (MS v0.5 §15.5).
//
// @spec-link [[rule_encrypted_box_cannot_run]]
// @spec-link [[rule_restart_action]]
func (restart) NotOnRecovery() {}

// Available when no restart or resize of the player's is in progress on the
// box, whatever else its state: up, down and restarting after running out
// of memory look the same to the player.
// @spec-link [[api_registry_entry_interfaces]]
func (restart) Available(ownActionInProgress bool) bool { return !ownActionInProgress }

// Apply puts the box restarting for its boot time; it comes up with an
// empty backlog. An out-of-memory restart or an auto-recovery under way is
// replaced. A site box that does not answer the player is left as it is,
// the action failed as unreachable whatever the cause.
// @spec-link [[rule_restart_action]]
// @spec-link [[rule_restart_on_a_site_box]]
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[api_entry_state_access]]
func (restart) Apply(g registry.Game, box int, _ registry.Block) {
	if !g.Answers(box) {
		g.ActionFailed(box, registry.ReasonUnreachable)
		return
	}
	g.Change(box, registry.BoxChange{To: registry.BoxRestarting, For: g.BootTime(box)})
}

func restartEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "restart",
		Params: registry.NoParams,
		Impl:   restart{},
		Words:  registry.Words{Default: "Restart"},
		Doc: registry.Doc{
			Summary: "Turn a box off and on again: it serves nothing for its boot time, then comes back with an empty backlog.",
			Teaches: "The first response to a box in trouble, and its price: a restart clears a stuck or crashed box, " +
				"but every request in flight is lost and the box serves nothing while it boots. " +
				"A site box restarted from afar must be reachable and able to answer, and a failed restart never says why.",
			WhenToUse: "List it in availability.actions whenever the player should be able to recover a box, " +
				"which is almost always: a manual crash needs it.",
			TypicalValues: "None: it takes no parameter. Its downtime is the box's boot_time.",
			PlayerSees: "A Restart action on each box while no restart or resize of theirs is in progress there, and the box " +
				"is neither encrypted nor restoring (one queued before fails with action_failed, reason encrypted or restoring); " +
				"the action_started and action_completed notices, or action_failed (unreachable) for a site box that could not be reached.",
		},
	}
}
