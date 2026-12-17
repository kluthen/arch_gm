package durability

// The front's reach for the tests (MS v0.5.2 §12): each of the nine types by
// an exported accessor, whose read and force methods the tests call, never a
// field. The forces are a test seam (spec D611): each is a plain write that
// only test files call, held by TestNoGameCodeCallsAForce.
//
// @spec-link [[specification_durability_api]]

// Policies are the policies.
func (f *Front) Policies() *policies { return &f.policies }

// Copies are the copies.
func (f *Front) Copies() *copies { return &f.copies }

// Estimates are the estimates.
func (f *Front) Estimates() *estimates { return &f.estimates }

// Transfers are the transfers.
func (f *Front) Transfers() TransferSeam { return TransferSeam{&f.transfers} }

// Media are the removable disks' states.
func (f *Front) Media() *media { return &f.media }

// Shipping are the continuous policies' logs.
func (f *Front) Shipping() *shipping { return &f.shipping }

// Choices are the restore choices.
func (f *Front) Choices() *restoreChoices { return &f.choices }

// Restores are the restores and tests.
func (f *Front) Restores() RestoreSeam { return RestoreSeam{&f.restores} }

// Losses are the losses.
func (f *Front) Losses() LossSeam { return LossSeam{&f.losses} }

// Recovery is the restore button's recovery.
func (f *Front) Recovery() *recovery { return &f.recovery }

// ForceStartRun starts a run of policy id on this tick, and hands its outcome
// on as the tick's phases do.
func (f *Front) ForceStartRun(id string) {
	f.handOn(f.transfers.startRun(f.policies.Index(id), *f.lo.Tick))
}

// ForceHoldersAsk has the disks recompute the stored totals from the holders.
func (f *Front) ForceHoldersAsk() { f.holders.ask() }
