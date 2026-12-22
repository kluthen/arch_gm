package content

// @spec-link [[rule_lost_array_is_an_outage_only]]

import "github.com/kluthen/arch_gm/internal/registry"

// rebuildArray is the action `rebuild_array` (MS v0.4 §10): the player
// opens the window of risk when they choose.
type rebuildArray struct{}

var _ registry.ArrayAction = rebuildArray{}
var _ registry.RefusingAction = rebuildArray{}

// Refuse refuses a rebuild while a restore, a test, an image restore or a
// reinstall of the restore button runs on the box: the restore button and
// v0.4's rebuild exclude each other (MS v0.5 §15.5).
//
// @spec-link [[rule_restore_and_rebuild_exclusive]]
//
// @spec-link [[rule_restoring_box_state]]
func (rebuildArray) Refuse(v registry.StateView, box int, _ registry.Block) *registry.Refusal {
	if v.RestoreRunning(box) {
		return &registry.Refusal{Code: registry.RefusalRestoreRunning, Path: "target",
			Message: "a restore, a test or a reinstall runs on box " + v.BoxID(box) + ": the array is not rebuilt meanwhile"}
	}
	return nil
}

// OnArray marks it an action on a site box's array.
// @spec-link [[api_registry_entry_interfaces]]
func (rebuildArray) OnArray() {}

// Available when no rebuild or reinstall of the player's is in progress on
// the box: one in progress runs to its scheduled end, but a rebuild halted
// by a disk's failure, that loses its array or is of a disk it copies onto,
// and announced.
// @spec-link [[rule_rebuild_array_action]]
func (rebuildArray) Available(ownWorkInProgress bool) bool { return !ownWorkInProgress }

// Apply starts a rebuild or a reinstall, or fails with the reason: what
// the array needs is hidden state, so it is the outcome, never the
// precondition.
// @spec-link [[rule_rebuild_array_action]]
func (rebuildArray) Apply(g registry.Game, box int, _ registry.Block) { g.RebuildArray(box) }

func rebuildArrayEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "rebuild_array",
		Params: registry.NoParams,
		Impl:   rebuildArray{},
		Words:  registry.Words{Default: "Rebuild array of"},
		Doc: registry.Doc{
			Summary: "Rebuild a site box's disk array onto a swapped-in disk, or reinstall a lost array once every failed disk is swapped: " +
				"from afar when the box's console answers, or on site.",
			Teaches: "Making an array whole again takes hours and reads the other disks, and on big disks an unreadable sector " +
				"can lose the array: the window of risk is the player's to open.",
			WhenToUse: "List it in availability.actions in a scenario whose boxes have disk arrays, whenever the player may swap a disk.",
			TypicalValues: "None: it takes no parameter. A rebuild lasts the new disk's capacity over its rebuild rate " +
				"(4,000 GB at 150 MB/s is about 7.4 hours); a reinstall the box's reinstall_time, then its boot time.",
			PlayerSees: "A Rebuild array action on each site box while no rebuild or reinstall of theirs is in progress there; " +
				"the rebuild_started, rebuild_finished, rebuild_failed and reinstall_finished notices, " +
				"or action_failed with unreachable, no_replacement or array_ok.",
		},
	}
}
