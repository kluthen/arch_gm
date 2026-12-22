package sim

// The durability package's names that the packages above sim keep reaching in
// sim (only sim imports the packages under it), and the ones sim's own code
// and tests name: its types as aliases, its constants and its function
// declared again from the package's.
//
// @spec-link [[module_simulation]]

import "github.com/kluthen/arch_gm/internal/sim/durability"

type (
	// CopyInfo is a copy as the player view shows it.
	CopyInfo = durability.CopyInfo
	// CopyPlace is where a copy stands, as the view shows it.
	CopyPlace = durability.CopyPlace
	// DataInfo is a data as the view shows it.
	DataInfo = durability.DataInfo
	// DiskInfo is a removable disk as the view shows it.
	DiskInfo = durability.DiskInfo
	// Estimate is a policy's estimate.
	// @spec-link [[specification_durability_api]]
	Estimate = durability.Estimate
	// LineShare is a line's share of a run's flow.
	LineShare = durability.LineShare
	// LossRecord is a data's loss, as the validator reads it.
	LossRecord = durability.LossRecord
	// PolicyInfo is a policy as the view shows it.
	// @spec-link [[specification_durability_api]]
	PolicyInfo = durability.PolicyInfo
	// PolicyRefusal is a refused policy action.
	PolicyRefusal = durability.PolicyRefusal
	// RestoreChoices are the restores a box may be given.
	RestoreChoices = durability.RestoreChoices
	// RestoreCopy is a copy a restore may take.
	RestoreCopy = durability.RestoreCopy
	// RestoreOutcome is the end of a restore or a test.
	// @spec-link [[specification_durability_api]]
	RestoreOutcome = durability.RestoreOutcome
	// RestoreView is a restore in progress, as the view shows it.
	RestoreView = durability.RestoreView
	// RestoreWhat is what a restore may bring back.
	RestoreWhat = durability.RestoreWhat
	// RestoreWindow is the time window a restore may reach.
	RestoreWindow = durability.RestoreWindow
	// RunInfo is a run in progress.
	RunInfo = durability.RunInfo
	// RunReport is a run's report.
	RunReport = durability.RunReport
	// TargetEstimate is one target's estimate.
	TargetEstimate = durability.TargetEstimate
	// TransferInfo is a transfer in progress.
	TransferInfo = durability.TransferInfo
)

// The notice kinds durability emits.
const (
	NoticeBackupFailed     = durability.NoticeBackupFailed
	NoticeShippingStopped  = durability.NoticeShippingStopped
	NoticeShippingCaughtUp = durability.NoticeShippingCaughtUp
	NoticeBoxEncrypted     = durability.NoticeBoxEncrypted
	NoticeDataLost         = durability.NoticeDataLost
	NoticeRegionOutage     = durability.NoticeRegionOutage
	NoticeTestFinished     = durability.NoticeTestFinished
	NoticeRestoreStarted   = durability.NoticeRestoreStarted
	NoticeRestorePaused    = durability.NoticeRestorePaused
	NoticeRestoreResumed   = durability.NoticeRestoreResumed
	NoticeRestoreFinished  = durability.NoticeRestoreFinished
	NoticeRestoreFailed    = durability.NoticeRestoreFailed
)

// The shipping states.
const (
	ShippingOn      = durability.ShippingOn
	ShippingStopped = durability.ShippingStopped
)

// EgressFreeGB is the free egress a month, in GB.
// @spec-link [[specification_durability_api]]
func EgressFreeGB() float64 { return durability.EgressFreeGB() }
