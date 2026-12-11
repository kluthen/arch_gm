package content

// @spec-link [[rule_resize_action]]
// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[api_entry_state_access]]

import "github.com/kluthen/arch_gm/internal/registry"

// resize is the action `resize` (MS §11.3): a stop-and-start vertical
// scaling.
type resize struct{}

// Available on the same condition as restart: no restart or resize of the
// player's in progress on the box.
func (resize) Available(ownActionInProgress bool) bool { return !ownActionInProgress }

// Apply puts the box resizing to p.size for its boot time, billed at the
// new size from now. Whether p.size is allowed for the box, and differs
// from its current size, was checked when the action was submitted.
func (resize) Apply(g registry.Game, box int, p registry.Block) {
	g.Change(box, registry.BoxChange{
		To:   registry.BoxResizing,
		For:  g.BootTime(box),
		Size: value(p, "size", registry.Identifier).Text,
	})
}

func resizeEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name: "resize",
		Params: registry.Spec{
			{Name: "size", Type: registry.Identifier, Required: true,
				Doc: "The new size: one the scenario allows for this box, other than its current one."},
		},
		Impl:  resize{},
		Words: registry.Words{Default: "Resize"},
		Doc: registry.Doc{
			Summary: "Move a box to another size: it is down for its boot time, billed at the new size from now, then up at the new size.",
			Teaches: "Vertical scaling, with its real costs: like a stop-and-start resize of a cloud machine, it " +
				"costs downtime, so resizing in business hours is felt, and the bigger size costs more every month.",
			WhenToUse: "List it in availability.actions, with the sizes each box may have in availability.sizes, " +
				"when the scenario's lesson includes capacity: a box too small for the load, or one paid for and idle.",
			TypicalValues: "Two or three sizes per box, each about double the one before in vCPUs, RAM and price.",
			PlayerSees: "A Resize action on each box while no restart or resize of theirs is in progress there, " +
				"listing the other sizes allowed with their vCPUs, RAM, disk and price; the action_started and action_completed notices.",
		},
	}
}
