package sim

// The recovery records' names that sim's own code and tests name: the
// package's constants declared again, and the settled result.
//
// @spec-link [[specification_sim_boxlife_api]]
// @spec-link [[specification_sim_recovery_record]]

import "github.com/kluthen/arch_gm/internal/sim/boxlife"

// The recovery in progress on a box.
const (
	recoveryNone      = boxlife.RecoveryNone
	recoveryImage     = boxlife.RecoveryImage
	recoveryReinstall = boxlife.RecoveryReinstall
)

// settled is what the coordinator hands on after a box's change settles
// (facts.go's table of returns).
type settled = boxlife.Settled

const (
	settledNothing          = boxlife.SettledNothing
	settledRestoringChanged = boxlife.SettledRestoringChanged
	settledSwapBooted       = boxlife.SettledSwapBooted
	settledKinds            = boxlife.SettledKinds
)
