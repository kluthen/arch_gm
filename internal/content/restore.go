package content

// @spec-link [[specification_sim_restore]]
// @spec-link [[specification_sim_recovery_record]]

import "github.com/kluthen/arch_gm/internal/registry"

// restore is the action `restore`: it restores a copy, or a point in time
// of a continuous policy, into the box that holds the data, or, with
// `into`, into another box as a test; on a server or database box down for a
// lost array or encryption, it restores the box's image (a named copy) or
// reinstalls it (no copy named). The simulation starts it; what it may
// restore is checked when it is submitted.
type restore struct{}

var _ registry.RestoreAction = restore{}

// Available is true: a restore bears on no action of the player's on a box;
// the state refuses what cannot be taken.
func (restore) Available(bool) bool { return true }

// OnData marks restore as acting on the data a box holds.
func (restore) OnData() {}

// Apply starts the restore, or fails the action with the reason.
// @spec-link [[rule_restore_button]]
func (restore) Apply(g registry.Game, box int, p registry.Block) { g.Restore(box, p) }

// Refuse is the state's refusal of the restore, as the simulation checks
// it: box_down, restore_running, hardware_work and no_room on their path.
// @spec-link [[rule_restore_button]]
func (restore) Refuse(v registry.StateView, box int, p registry.Block) *registry.Refusal {
	return v.CheckRestore(box, p)
}

// @spec-link [[rule_restore_modes]]
// @spec-link [[rule_restore_test]]
// @spec-link [[rule_bringing_a_box_back]]
func restoreEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name: "restore",
		Params: registry.Spec{
			{Name: registry.RestoreWhat, Type: registry.Text, Required: true,
				Doc: "What to restore: data.<id>, the data the box holds, or image.<box>, the box's own image: with a copy named, " +
					"an image restore; with none, a reinstall of the box."},
			{Name: registry.RestoreMode, Type: registry.Enum, Values: []string{registry.ModeFull, registry.ModePartial, registry.ModePointInTime},
				Default: registry.ModeFull, OmitDefault: true,
				Doc: "full replaces the data with the copy, the box serving nothing meanwhile; partial restores only the share an " +
					"event lost, the box serving, never with into; point_in_time is a full restore to a chosen time of a continuous policy."},
			{Name: registry.RestorePolicy, Type: registry.Identifier,
				Doc: "The policy that made the copy; for point_in_time, the continuous policy."},
			{Name: registry.RestoreAt, Type: registry.Instant,
				Doc: "The copy's point in time; for point_in_time, the chosen time within the policy's restorable window."},
			{Name: registry.RestoreFrom, Type: registry.Text,
				Doc: "The target the copy is read from; for point_in_time, the target of the full copy read first, " +
					"the latest full copy of the data there at or before the chosen time."},
			{Name: registry.RestoreInto, Type: registry.Identifier,
				Doc: "A test's box: another box of the same kind, up, with room for the copy; the restore is then a test."},
		},
		Impl:  restore{},
		Words: registry.Words{Default: "Restore"},
		Doc: registry.Doc{
			Summary: "Restore a copy, or a point in time, of a box's data into the box, or into another box as a test.",
			Teaches: "A backup is only a backup once it has been restored: the restore takes its start, its copy and, " +
				"for a point in time, its replay, an untested copy takes half as long again, and a test measures the time to expect.",
			WhenToUse: "List it in availability.actions, or unlock it, beside set_policy in a scenario about backups, " +
				"with data on a box and policies that copy it; policies on image.<box> let it bring back a server or database " +
				"box down for a lost array or encryption, which a reinstall (reinstall_time, 4 h by default) does with no image.",
			TypicalValues: "Its target is the box that holds the data. A full restore names what, policy, at and from; a point " +
				"in time names the continuous policy, the time and the target of its full copy; into makes a test; " +
				"an image restore names what image.<box> with policy, at and from, a reinstall what alone.",
			PlayerSees: "A Restore action on each box that holds data; restore_started, restore_paused, restore_resumed, " +
				"restore_finished or restore_failed, and test_finished for a test; the box restoring, serving nothing, " +
				"unless the restore is partial; a refusal as box_down, no_room, restore_running or hardware_work, or action_failed, " +
				"its text naming the restore and the reason, with that code met when it applied, copy_gone, or, for an image " +
				"restore or a reinstall, array_ok, no_replacement, or unreachable (a site box from afar needs its console: " +
				"reachable and powered; a cloud box needs none).",
		},
	}
}
