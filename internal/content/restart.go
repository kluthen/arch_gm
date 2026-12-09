package content

// @spec-link [[rule_restart_action]]
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[api_entry_state_access]]

import "github.com/kluthen/arch_gm/internal/registry"

// restart is the action `restart` (MS §11.3).
type restart struct{}

// Available when no restart or resize of the player's is in progress on the
// box, whatever else its state: up, down and restarting after running out
// of memory look the same to the player.
func (restart) Available(ownActionInProgress bool) bool { return !ownActionInProgress }

// Apply puts the box restarting for its boot time; it comes up with an
// empty backlog. An out-of-memory restart or an auto-recovery under way is
// replaced.
func (restart) Apply(g registry.Game, box int, _ registry.Block) {
	g.Change(box, registry.BoxChange{To: registry.BoxRestarting, For: g.BootTime(box)})
}

func restartEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "restart",
		Params: registry.NoParams,
		Impl:   restart{},
		Doc: registry.Doc{
			Summary: "Turn a box off and on again: it serves nothing for its boot time, then comes back with an empty backlog.",
			Teaches: "The first response to a box in trouble, and its price: a restart clears a stuck or crashed box, " +
				"but every request in flight is lost and the box serves nothing while it boots.",
			WhenToUse: "List it in availability.actions whenever the player should be able to recover a box, " +
				"which is almost always: a manual crash needs it.",
			TypicalValues: "None: it takes no parameter. Its downtime is the box's boot_time.",
			PlayerSees: "A Restart action on each box while no restart or resize of theirs is in progress there; " +
				"the action_started and action_completed notices.",
		},
	}
}
