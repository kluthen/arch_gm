package view

// SharedDocs describe the fields of the types both JSON schemas (the API's
// and the stream's) state, by the Go type's name and the field's JSON name:
// the restores' outcomes and the omniscient backups block.
var SharedDocs = map[string]string{
	"view.RestoreOutcome.tick":                "The tick the restore ended.",
	"view.RestoreOutcome.time":                "That tick's instant.",
	"view.RestoreOutcome.data":                "The data restored; the box's id for an image restore.",
	"view.RestoreOutcome.mode":                "full, partial or point_in_time.",
	"view.RestoreOutcome.policy":              "The policy of the copy read.",
	"view.RestoreOutcome.test":                "Whether it was a test.",
	"view.RestoreOutcome.succeeded":           "Whether it ended well.",
	"view.RestoreOutcome.rpo_seconds":         "The achieved RPO, in seconds.",
	"view.RestoreOutcome.rpo_gb":              "The achieved RPO, in GB: the share restored times the data's size at the restore's start.",
	"view.RestoreOutcome.rto_seconds":         "The achieved RTO, from the loss to the restore's end, in seconds.",
	"view.Result.restore_outcomes":            "The last 64 restores' and tests' outcomes, oldest first; absent when there are none.",
	"view.OmniscientDurability.data":          "Each data's size and lost share.",
	"view.OmniscientDurability.copies":        "Each copy's usability, in the order of durability.copies.",
	"view.OmniscientDurability.transfers":     "Each transfer in progress, with its rate and its share of the lines it crosses.",
	"view.OmniscientData.id":                  "The data's id.",
	"view.OmniscientData.box":                 "The box holding it.",
	"view.OmniscientData.gb":                  "Its size now, in GB.",
	"view.OmniscientData.lost_share":          "The share of it that is lost, from 0 to 1.",
	"view.OmniscientCopy.policy":              "The policy that made the copy.",
	"view.OmniscientCopy.target":              "Where it is kept.",
	"view.OmniscientCopy.at":                  "Its point in time.",
	"view.OmniscientCopy.usable":              "Whether the copy can be restored.",
	"view.OmniscientTransfer.kind":            "run, shipping, restore or replay.",
	"view.OmniscientTransfer.policy":          "The policy it belongs to; absent for a restore's.",
	"view.OmniscientTransfer.from":            "The source box.",
	"view.OmniscientTransfer.to":              "The target.",
	"view.OmniscientTransfer.asked_rate_mb_s": "The rate it asked this tick, in MB/s.",
	"view.OmniscientTransfer.moved_rate_mb_s": "The rate it moved last tick, in MB/s.",
	"view.OmniscientTransfer.lines":           "The lines it crosses, each with its share of the line's rate.",
	"view.LineShare.line":                     "The line: switch:<site>, internet:<site> or cloud:<box>:<box>.",
	"view.LineShare.share":                    "The share of the line's rate the transfer has: the rate split equally among the transfers crossing it.",
}
