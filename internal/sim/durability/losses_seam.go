package durability

// The losses' read and force methods (MS v0.5.2 §12): what the tests ask of
// the losses' records and the states they set by hand, never their fields.
// The forces are a test seam (spec D611): each is a plain write that only test
// files call, held by TestNoGameCodeCallsAForce.
//

import "fmt"

// LossStateRec is one loss of a data as its records keep it.
// @spec-link [[specification_durability_api]]
type LossStateRec struct {
	Tick                                int64
	Share                               float64
	Noticed, Covered, Settled, Restored bool
	RPO, RTO                            int64
	B                                   float64
}

// ShockRec is a loss's shock for the customers' next minute: the data and the
// share b of its satisfaction.
// @spec-link [[specification_durability_api]]
type ShockRec struct {
	Data int
	B    float64
}

func lossStateRec(l lossState) LossStateRec {
	return LossStateRec{Tick: l.tick, Share: l.share, Noticed: l.noticed, Covered: l.covered, Settled: l.settled,
		Restored: l.restored, RPO: l.rpo, RTO: l.rto, B: l.b}
}

func (r LossStateRec) state() lossState {
	return lossState{tick: r.Tick, share: r.Share, noticed: r.Noticed, covered: r.Covered, settled: r.Settled,
		restored: r.Restored, rpo: r.RPO, rto: r.RTO, b: r.B}
}

// States are data k's losses, in the order they happened.
func (ls LossSeam) States(k int) []LossStateRec {
	out := make([]LossStateRec, len((*ls.loss)[k].losses))
	for i, l := range (*ls.loss)[k].losses {
		out[i] = lossStateRec(l)
	}
	return out
}

// Failed tells whether data k failed its RPO and its RTO.
func (ls LossSeam) Failed(k int) (rpo, rto bool) {
	return (*ls.loss)[k].rpoFailed, (*ls.loss)[k].rtoFailed
}

// ShockRecs are the shocks waiting for the customers' next minute, in loss
// order.
func (ls LossSeam) ShockRecs() []ShockRec {
	out := make([]ShockRec, len(*ls.shocks))
	for i, s := range *ls.shocks {
		out[i] = ShockRec{Data: s.data, B: s.b}
	}
	return out
}

// ShockCount is the number of shocks waiting.
func (ls LossSeam) ShockCount() int { return len(*ls.shocks) }

// Told tells whether data k has a loss told, since the tick.
func (ls LossSeam) Told(k int, since int64) bool {
	_, _, ok := (*ls.loss)[k].told(since)
	return ok
}

// ForceStates replaces data k's losses by these and tells traffic the share
// lost.
func (ls LossSeam) ForceStates(k int, recs ...LossStateRec) {
	(*ls.loss)[k].losses = nil
	for _, r := range recs {
		(*ls.loss)[k].losses = append((*ls.loss)[k].losses, r.state())
	}
	ls.tellLost(k)
}

// ForceEdit has edit change data k's loss i.
func (ls LossSeam) ForceEdit(k, i int, edit func(*LossStateRec)) {
	r := lossStateRec((*ls.loss)[k].losses[i])
	edit(&r)
	(*ls.loss)[k].losses[i] = r.state()
}

// ForceSettle settles data k's loss i as restored or not, with its RPO and
// RTO; it gives b.
func (ls LossSeam) ForceSettle(k, i int, restored bool, rpo, rto int64) float64 {
	return ls.settle(k, &(*ls.loss)[k].losses[i], restored, rpo, rto)
}

// ForceSettleNew settles a loss of that share, kept nowhere, of data k.
func (ls LossSeam) ForceSettleNew(k int, share float64, restored bool, rpo, rto int64) float64 {
	return ls.settle(k, &lossState{share: share}, restored, rpo, rto)
}

// ForceBrokenActive has an active backup_broken event, the event'th, on
// target.
func (ls LossSeam) ForceBrokenActive(event int, target string) {
	*ls.broken = []brokenState{{event: event, target: target, state: brokenActive}}
}

// Facts is data k's losses, with their cover, as one text: what the order
// tests compare.
func (ls LossSeam) Facts(k int) string { return fmt.Sprintf("%+v", (*ls.loss)[k].losses) }

// LossSeam is the losses' read and force methods, on a type of their own so
// that the losses' method count holds.
// @spec-link [[specification_durability_api]]
type LossSeam struct{ *losses }
