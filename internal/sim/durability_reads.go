package sim

// Durability's exported reads (MS v0.5.2 §10.3): the reads the view, the
// session, the availability and the validator make of the backups, each a
// one-line delegation to the type that answers it, on the coordinator until
// the views take them (chunk 26).
//
// @spec-link [[specification_sim_durability_receivers]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// RunReports are policy id's last runs' reports, oldest first.
func (g *Game) RunReports(id string) []RunReport { return g.front.Reads().RunReports(id) }

// Policies are the game's policies, in creation order.
func (g *Game) Policies() []PolicyInfo { return g.front.Reads().Policies() }

// CheckPolicyAction checks a policy action of that kind on the policy id
// with the checked parameters b, given the names the player sent; it gives
// the refusal, or nil.
func (g *Game) CheckPolicyAction(kind, id string, b registry.Block, given []string) *PolicyRefusal {
	return g.front.Reads().CheckPolicyAction(kind, id, b, given)
}

// CheckBackup checks a backup of the policy id (MS v0.5 §14.4); it gives
// the refusal, or nil.
func (g *Game) CheckBackup(id string) *PolicyRefusal { return g.front.Reads().CheckBackup(id) }

// Copies are the game's copies, in the order they were made.
func (g *Game) Copies() []CopyInfo { return g.front.Reads().Copies() }

// Estimate is the estimate of a policy with these checked settings, saved
// under id: from the game as it is now.
func (g *Game) Estimate(id string, set registry.PolicySettings) Estimate {
	return g.front.Reads().Estimate(id, set)
}

// Runs are the runs in progress, in the order their transfers are visited.
func (g *Game) Runs() []RunInfo { return g.front.Reads().Runs() }

// Disks are the game's removable disks, in the part list's order.
func (g *Game) Disks() []DiskInfo { return g.front.Reads().Disks() }

// Window is continuous policy id's restorable window (MS v0.5 §14.2); ok
// false while there is none.
func (g *Game) Window(id string) (from, to time.Time, ok bool) { return g.front.Reads().Window(id) }

// RestoreOutcomes are the outcomes of the restores and tests that ended,
// the last 64, oldest first.
func (g *Game) RestoreOutcomes() []RestoreOutcome { return g.front.Reads().RestoreOutcomes() }

// RestoreRunning tells whether a restore, a test, an image restore or a
// reinstall runs on box i.
func (g *Game) RestoreRunning(i int) bool { return g.front.Reads().RestoreRunning(i) }

// HoldsData tells whether box i holds data of its own.
func (g *Game) HoldsData(i int) bool { return g.front.Reads().HoldsData(i) }

// Restores are the restores, tests, image restores and reinstalls in
// progress, in box order.
func (g *Game) Restores() []RestoreView { return g.front.Reads().Restores() }

// CheckRestore is the refusal of a restore of the checked parameters p on
// box i, nil when it is accepted: its parameters first (invalid_params), then
// the state's.
func (g *Game) CheckRestore(i int, p registry.Block) *registry.Refusal {
	return g.front.Reads().CheckRestore(i, p)
}

// Policies' and runs' timing, the copies' places and use, the transfers and
// the free egress, as the view reads them (durability's view).

// NextRun is the instant policy id's next scheduled run starts, ok false
// for a continuous policy, which has none, and for an unknown id.
func (g *Game) NextRun(id string) (time.Time, bool) { return g.front.Reads().NextRun(id) }

// CheckEstimate is the refusal of the checked settings b of an unsaved
// policy under id (the policy it would replace, "" for none), the way
// set_policy refuses them (invalid_params), nil when the estimate can be
// given.
func (g *Game) CheckEstimate(id string, b registry.Block) *PolicyRefusal {
	return g.front.Reads().CheckEstimate(id, b)
}

// CopyPlaces are the copies' places, in Copies' order.
func (g *Game) CopyPlaces() []CopyPlace { return g.front.Reads().CopyPlaces() }

// CopyUsable tells, for each copy in Copies' order, whether it is usable:
// the omniscient view's figure, never the player's.
func (g *Game) CopyUsable() []bool { return g.front.Reads().CopyUsable() }

// EgressUsed is the free egress this month has used, in GB.
func (g *Game) EgressUsed() float64 { return g.front.Reads().EgressUsed() }

// Transfers are the transfers in progress, in the order they are visited.
func (g *Game) Transfers() []TransferInfo { return g.front.Reads().Transfers() }

// RestoreChoices are box i's restore choices, empty for a box with neither
// data nor recovery to offer.
func (g *Game) RestoreChoices(i int) RestoreChoices { return g.front.Reads().RestoreChoices(i) }

// Data are the game's data, in the boxes' order.
func (g *Game) Data() []DataInfo { return g.front.Reads().Data() }

// PolicyChoices are what set_policy accepts now (MS v0.5 §21.3, D542).
func (g *Game) PolicyChoices() []scenario.PolicyChoice { return g.front.Reads().PolicyChoices() }

// PolicySourceMBs is the source disk's rate of a policy on what, the figure
// the estimate shows as its source_mb_s; false for no source.
func (g *Game) PolicySourceMBs(what string) (float64, bool) {
	return g.front.Reads().PolicySourceMBs(what)
}

// The losses' and the recovery's reads.

// BrokenBackups are the states of the backup_broken events, by event id, as
// the omniscient view and the tests read them.
func (g *Game) BrokenBackups() map[string]string { return g.front.Reads().BrokenBackups() }

// LostShare is the share of data id that is lost, 0 for none or an unknown
// data: the omniscient view's figure.
func (g *Game) LostShare(id string) float64 { return g.front.Reads().LostShare(id) }

// LossRecords are the losses the data carry, per data in scenario order,
// each data's in the order they happened: those not put back by a restore.
func (g *Game) LossRecords() []LossRecord { return g.front.Reads().LossRecords() }

// Recovering tells whether box i is encrypted or restoring: restart and
// resize are not offered on it.
func (g *Game) Recovering(i int) bool { return g.front.Reads().Recovering(i) }

// Recoverable tells whether the restore button offers box i an image restore
// or a reinstall: a server or a database down for a lost array or encryption.
func (g *Game) Recoverable(i int) bool { return g.front.Reads().Recoverable(i) }
