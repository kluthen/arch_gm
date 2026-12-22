package durability

// The front's reach for the tests (MS v0.5.2 §12): one method, Seam, whose
// seam reaches each of the ten types by an exported accessor, whose read and
// force methods the tests call, never a field. The forces are a test seam
// (spec D611): each is a plain write that only test files call, held by
// TestNoGameCodeCallsAForce.
//

// Seam is the front's test seam: the accessors and forces the tests call,
// on a type of their own so that the front's method count holds. It holds
// the front and nothing else.
// @spec-link [[specification_sim_durability_seam]]
type Seam struct{ f *Front }

// Seam is the front's test seam.
// @spec-link [[specification_durability_api]]
// @spec-link [[specification_sim_durability_seam]]
func (f *Front) Seam() Seam { return Seam{f} }

// Policies are the policies.
func (s Seam) Policies() *policies { return &s.f.policies }

// Copies are the copies.
func (s Seam) Copies() *copies { return &s.f.copies }

// Estimates are the estimates.
func (s Seam) Estimates() *estimates { return &s.f.estimates }

// Transfers are the transfers.
func (s Seam) Transfers() TransferSeam { return TransferSeam{&s.f.transfers} }

// Media are the removable disks' states.
func (s Seam) Media() *media { return &s.f.media }

// Shipping are the continuous policies' logs.
func (s Seam) Shipping() *shipping { return &s.f.shipping }

// Choices are the restore choices.
func (s Seam) Choices() *restoreChoices { return &s.f.choices }

// Restores are the restores and tests.
func (s Seam) Restores() RestoreSeam { return RestoreSeam{&s.f.restores} }

// Losses are the losses.
func (s Seam) Losses() LossSeam { return LossSeam{&s.f.losses} }

// Recovery is the restore button's recovery.
func (s Seam) Recovery() *recovery { return &s.f.recovery }

// ForceStartRun starts a run of policy id on this tick, and hands its outcome
// on as the tick's phases do.
func (s Seam) ForceStartRun(id string) {
	s.f.handOn(s.f.transfers.startRun(s.f.policies.Index(id), *s.f.lo.Tick))
}

// ForceHoldersAsk has the disks recompute the stored totals from the holders.
func (s Seam) ForceHoldersAsk() { s.f.holders.ask() }
