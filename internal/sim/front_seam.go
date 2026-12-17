package sim

// The front's reach for the tests (MS v0.5.2 §12): each of the nine types by
// an exported accessor, whose read and force methods the tests call, never a
// field. The forces are a test seam (spec D611): each is a plain write that
// only test files call, held by TestNoGameCodeCallsAForce.
//
// @spec-link [[specification_durability_api]]

// Policies are the policies.
func (f *front) Policies() *policies { return &f.policies }

// Copies are the copies.
func (f *front) Copies() *copies { return &f.copies }

// Estimates are the estimates.
func (f *front) Estimates() *estimates { return &f.estimates }

// Transfers are the transfers.
func (f *front) Transfers() TransferSeam { return TransferSeam{&f.transfers} }

// Media are the removable disks' states.
func (f *front) Media() *media { return &f.media }

// Shipping are the continuous policies' logs.
func (f *front) Shipping() *shipping { return &f.shipping }

// Choices are the restore choices.
func (f *front) Choices() *restoreChoices { return &f.choices }

// Restores are the restores and tests.
func (f *front) Restores() RestoreSeam { return RestoreSeam{&f.restores} }

// Losses are the losses.
func (f *front) Losses() LossSeam { return LossSeam{&f.losses} }

// Recovery is the restore button's recovery.
func (f *front) Recovery() *recovery { return &f.recovery }

// ForceStartRun starts a run of policy id on this tick, and hands its outcome
// on as the tick's phases do.
func (f *front) ForceStartRun(id string) {
	f.handOn(f.transfers.startRun(f.policies.Index(id), *f.lo.tick))
}

// ForceHoldersAsk has the disks recompute the stored totals from the holders.
func (f *front) ForceHoldersAsk() { f.holders.ask() }
