package durability

// The view's reads, as the coordinator's exported reads and its judgment
// call them (MS v0.5.2 §10.3): each a delegation to the type that answers it.
//
// @spec-link [[specification_durability_api]]
// @spec-link [[specification_sim_durability_receivers]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// RunReports are policy id's last runs' reports, oldest first.
func (v View) RunReports(id string) []RunReport { return v.f.policies.reports(id) }

// Policies are the policies, in creation order.
func (v View) Policies() []PolicyInfo { return v.f.policies.infos(v.f.losses.revealedBroken) }

// CheckPolicyAction checks a policy action of that kind on the policy id.
func (v View) CheckPolicyAction(kind, id string, b registry.Block, given []string) *PolicyRefusal {
	return v.f.policies.checkAction(kind, id, b, given)
}

// CheckBackup checks a backup of the policy id.
func (v View) CheckBackup(id string) *PolicyRefusal { return v.f.policies.checkBackup(id) }

// Copies are the copies.
func (v View) Copies() []CopyInfo { return v.f.copies.infos() }

// Estimate is the estimate of policy id with the settings set.
func (v View) Estimate(id string, set registry.PolicySettings) Estimate {
	return v.f.estimates.estimate(id, set)
}

// Runs are the runs in progress.
func (v View) Runs() []RunInfo { return v.f.transfers.runs() }

// Disks are the removable disks.
func (v View) Disks() []DiskInfo { return v.f.media.infos() }

// Window is the window of time policy id's log covers.
func (v View) Window(id string) (from, to time.Time, ok bool) { return v.f.shipping.window(id) }

// RestoreOutcomes are the last restores and tests that ended.
func (v View) RestoreOutcomes() []RestoreOutcome { return v.f.restores.results() }

// RestoreRunning tells whether a restore is in progress into box i.
func (v View) RestoreRunning(i int) bool { return v.f.restores.running(i) }

// HoldsData tells whether box i holds data a restore could take.
func (v View) HoldsData(i int) bool { return v.f.choices.holdsData(i) }

// Restores are the restores and tests in progress.
func (v View) Restores() []RestoreView { return v.f.restores.views() }

// CheckRestore checks a restore into box i with the parameters p.
func (v View) CheckRestore(i int, p registry.Block) *registry.Refusal {
	return v.f.restores.check(i, p)
}

// BrokenBackups are the backups' broken states revealed, by target.
func (v View) BrokenBackups() map[string]string { return v.f.losses.brokenStates() }

// LostShare is the share of data id lost.
func (v View) LostShare(id string) float64 { return v.f.losses.lostShareOf(id) }

// LossRecords are the losses' records.
func (v View) LossRecords() []LossRecord { return v.f.losses.records() }

// Recovering tells whether box i is recovering.
func (v View) Recovering(i int) bool { return v.f.recovery.recovering(i) }

// Recoverable tells whether box i can be recovered.
func (v View) Recoverable(i int) bool { return v.f.recovery.recoverable(i) }

// RecoveryReason is why box i cannot take the action now for a recovery in
// progress, "" when it can.
func (v View) RecoveryReason(i int) string { return v.f.recovery.reason(i) }

// EventTarget is the index of the data or the backup an event's target names.
func (v View) EventTarget(k registry.TargetKind, target string) (int, bool) {
	return v.f.losses.target(k, target)
}

// ObjectiveData are the data's states the objectives judge.
func (v View) ObjectiveData() []registry.ObjectiveData { return v.f.losses.objectiveData() }

// AnyShock tells whether a loss is waiting for the customers' minute.
func (v View) AnyShock() bool { return v.f.losses.anyShock() }

// ShocksFor are the losses' shocks on the boxes that calls tells of.
func (v View) ShocksFor(calls func(box int) bool) []float64 { return v.f.losses.shocksFor(calls) }

// CheckRecovery refuses a decoded game whose boxes and recovery records do
// not agree.
func (v View) CheckRecovery(d *decoder) { v.f.recovery.check(d) }
