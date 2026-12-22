package durability

// The restores' read and force methods (MS v0.5.2 §12): what the tests ask of
// the restores' records and the states they set by hand, never their fields.
// The forces are a test seam (spec D611): each is a plain write that only test
// files call, held by TestNoGameCodeCallsAForce.
//

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
)

// RestoreRec is a restore or a test as its records keep it: what the tests
// read and set of it, its mode and its phase by their names, read from the
// record and the phase and leg state split off it (restore_state.go); the
// rest travels with it unread.
// @spec-link [[specification_durability_api]]
type RestoreRec struct {
	Box                  int
	Test                 bool
	Mode, Phase          string
	Policy, From         string
	At, LossAt           int64
	Share, CopyGB, LogGB float64
	Paused               bool

	rest restoreState
}

func restoreRec(r restoreState) RestoreRec {
	return RestoreRec{Box: r.box, Test: r.test, Mode: restoreModeNames[r.mode], Phase: restorePhaseNames[r.stage.phase], Policy: r.policy,
		From: r.from, At: r.at, LossAt: r.lossAt, Share: r.share, CopyGB: r.legs.copyGB, LogGB: r.legs.logGB, Paused: r.stage.paused, rest: r}
}

// state is the record: the hidden state with what the fields say laid over
// it and over the state split off it. A mode or a phase the names do not
// hold, "" among them, panics naming the field: a test says the mode and the
// phase it means.
func (r RestoreRec) state() restoreState {
	s := r.rest
	s.box, s.test, s.policy, s.from, s.at, s.lossAt = r.Box, r.Test, r.Policy, r.From, r.At, r.LossAt
	s.share, s.legs.copyGB, s.legs.logGB, s.stage.paused = r.Share, r.CopyGB, r.LogGB, r.Paused
	k := slices.Index(restoreModeNames, r.Mode)
	if k < 0 {
		panic(fmt.Sprintf("RestoreRec.Mode %q is not a restore mode", r.Mode))
	}
	s.mode = restoreMode(k)
	k = slices.Index(restorePhaseNames, r.Phase)
	if k < 0 {
		panic(fmt.Sprintf("RestoreRec.Phase %q is not a restore phase", r.Phase))
	}
	s.stage.phase = restorePhase(k)
	return s
}

// RestoreReq is a restore's checked request, as the restore choices read it.
type RestoreReq struct{ req restoreReq }

// ForcePartial makes the request a partial restore's.
func (r *RestoreReq) ForcePartial() { r.req.Mode = restorePartial }

// Recs are the restores and tests in progress, in box order.
func (rs RestoreSeam) Recs() []RestoreRec {
	out := make([]RestoreRec, len(*rs.list))
	for k, r := range *rs.list {
		out[k] = restoreRec(r)
	}
	return out
}

// Count is the number of restores and tests in progress.
func (rs RestoreSeam) Count() int { return len(*rs.list) }

// At is the index of the restore into box i, −1 for none.
func (rs RestoreSeam) At(i int) int { return rs.at(i) }

// TransferAt is the index of the transfer moving the restore into box i, −1
// for none.
func (rs RestoreSeam) TransferAt(i int) int { return rs.transferAt(i) }

// ForceSet replaces the restores by these.
func (rs RestoreSeam) ForceSet(recs ...RestoreRec) {
	*rs.list = nil
	for _, r := range recs {
		*rs.list = append(*rs.list, r.state())
	}
}

// ForceRead reads and checks a restore's parameters on box i.
func (rs RestoreSeam) ForceRead(i int, p registry.Block) (RestoreReq, *registry.Refusal) {
	req, ref := rs.choices.read(i, p)
	return RestoreReq{req}, ref
}

// ForceRefusal is why a restore of the request into box i, of gb, cannot
// start now, nil when it can.
func (rs RestoreSeam) ForceRefusal(i int, req RestoreReq, gb float64) *registry.Refusal {
	return rs.choices.refusal(i, req.req, gb, rs.running(req.req.dest(i)))
}

// ForcePlan is the record of the restore of the request on box i, started at
// tick t, or its refusal.
func (rs RestoreSeam) ForcePlan(i int, req RestoreReq, t int64) (RestoreRec, *registry.Refusal) {
	r, ref := rs.plan(i, req.req, t, rs.running(req.req.dest(i)))
	return restoreRec(r), ref
}

// ForceBegin starts restore r.
func (rs RestoreSeam) ForceBegin(r RestoreRec) { rs.begin(r.state()) }

// ForceRegionOutage has the region's outage reach box i.
func (rc *recovery) ForceRegionOutage(i int) { rc.regionOutage(i) }

// HasImage tells whether box i has an image: a server or a database.
func (rc *recovery) HasImage(i int) bool { return rc.hasImage(i) }

// ReinstallSeconds is the time of box i's reinstall.
func (rc *recovery) ReinstallSeconds(i int) int64 { return rc.reinstallSeconds(i) }

// RestoreSeam is the restores' read and force methods, on a type of their own
// so that the restores' method count holds.
// @spec-link [[specification_durability_api]]
type RestoreSeam struct{ *restores }
