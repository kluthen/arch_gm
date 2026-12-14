// @spec-link [[specification_sim_restore]]

package registry

// The restore action's parameters and modes (MS v0.5 §15.1, §21.3, D525),
// named here for the entry and for the simulation that reads them.
const (
	RestoreWhat   = "what"
	RestoreMode   = "mode"
	RestorePolicy = "policy"
	RestoreAt     = "at"
	RestoreFrom   = "from"
	RestoreInto   = "into"

	ModeFull        = "full"
	ModePartial     = "partial"
	ModePointInTime = "point_in_time"
)
