package content

// @spec-link [[api_registry_entry_interfaces]]
// @spec-link [[api_entry_state_access]]

import (
	"fmt"
	"math"
	"strconv"

	"github.com/kluthen/arch_gm/internal/registry"
)

// resize is the action `resize` (MS §11.3): a stop-and-start vertical
// scaling.
type resize struct{}

var _ registry.RefusingAction = resize{}
var _ registry.RecoveryExcluded = resize{}

// NotOnRecovery: a resize is not offered on an encrypted or restoring box,
// and one queued before the box became so fails with the reason encrypted or
// restoring (MS v0.5 §15.5).
//
// @spec-link [[rule_encrypted_box_cannot_run]]
// @spec-link [[rule_resize_action]]
func (resize) NotOnRecovery() {}

// Refuse refuses a size whose disk cannot hold the box's data and the
// copies kept there: disk_too_small on size (MS v0.5 §21.3), the server's
// backstop to the offer's marks.
//
// @spec-link [[rule_disk_full_rejects_writes]]
// @spec-link [[rule_resize_action]]
func (resize) Refuse(v registry.StateView, box int, p registry.Block) *registry.Refusal {
	size := value(p, "size", registry.Identifier).Text
	used, disk := v.DataGB(box), v.SizeDiskGB(size)
	if used <= float64(disk) {
		return nil
	}
	return &registry.Refusal{Code: registry.RefusalDiskTooSmall, Param: "size",
		Message: fmt.Sprintf("the box %q holds %s GB, more than the size %q's %d GB disk", v.BoxID(box), gbText(used), size, disk)}
}

// gbText is a size in GB rounded up to the tenth, so that a box refused
// never reads as fitting.
func gbText(gb float64) string {
	return strconv.FormatFloat(math.Ceil(gb*10)/10, 'f', -1, 64)
}

// Available on the same condition as restart: no restart or resize of the
// player's in progress on the box.
func (resize) Available(ownActionInProgress bool) bool { return !ownActionInProgress }

// Apply puts the box resizing to p.size for its boot time, billed at the
// new size from now. Whether p.size is allowed for the box, and differs
// from its current size, was checked when the action was submitted.
// @spec-link [[rule_resize_action]]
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
				Doc: "The new size: one the scenario allows for this box, other than its current one, " +
					"whose disk holds the box's data (else disk_too_small)."},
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
			PlayerSees: "A Resize action on each box while no restart or resize of theirs is in progress there and it is " +
				"neither encrypted nor restoring, " +
				"listing the other sizes allowed with their vCPUs, RAM, disk and price; the action_started and action_completed notices; " +
				"a size whose disk cannot hold the box's data refused as disk_too_small.",
		},
	}
}
