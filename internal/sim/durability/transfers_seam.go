package durability

// The transfers' read and force methods (MS v0.5.2 §12): what the tests ask
// of the transfers' records and book and the states they set by hand, never
// their fields. The forces are a test seam (spec D611): each is a plain write
// that only test files call, held by TestNoGameCodeCallsAForce.
//

// TransferRec is a transfer as its records keep it; its phase, its failure
// and what it carries travel with it unread, Shipping tells its phase.
// @spec-link [[specification_durability_api]]
type TransferRec struct {
	Seq                    int64
	Policy                 string
	Leg, From              int
	To                     string
	Start                  int64
	KB, Reserved           float64
	EgressKB               float64
	What                   string
	Point, Chain           int64
	GB                     float64
	Usable, Shipping       bool // Shipping is read only: a force does not change the phase
	failReason, failTarget string
	phase                  transferPhase
}

func transferRec(x transfer) TransferRec {
	return TransferRec{Seq: x.seq, Policy: x.policy, Leg: x.leg, From: x.from, To: x.to, Start: x.start, KB: x.kb,
		Reserved: x.reserved, EgressKB: x.egressKB, What: x.what, Point: x.point, Chain: x.chain, GB: x.gb, Usable: x.usable,
		Shipping: x.phase == transferShipping, failReason: x.failReason, failTarget: x.failTarget, phase: x.phase}
}

func (r TransferRec) state() transfer {
	return transfer{seq: r.Seq, policy: r.Policy, leg: r.Leg, from: r.From, to: r.To, start: r.Start, phase: r.phase, kb: r.KB,
		reserved: r.Reserved, egressKB: r.EgressKB, what: r.What, point: r.Point, chain: r.Chain, gb: r.GB, usable: r.Usable,
		failReason: r.failReason, failTarget: r.failTarget}
}

// FlowRec is a transfer's flow as the book keeps it: its two trees and the
// rate it asked this tick, in MB/s.
// @spec-link [[specification_durability_api]]
type FlowRec struct {
	Src, Dst handle
	Asked    float64
}

// Recs are the transfers in progress, in their visiting order.
func (ts TransferSeam) Recs() []TransferRec {
	out := make([]TransferRec, len(*ts.list))
	for k, x := range *ts.list {
		out[k] = transferRec(x)
	}
	return out
}

// Count is the number of transfers in progress.
func (ts TransferSeam) Count() int { return len(*ts.list) }

// Running tells whether policy id has a run moving.
func (ts TransferSeam) Running(id string) bool { return ts.list.running(id) }

// Flows are the book's flows, in the transfers' order.
func (ts TransferSeam) Flows() []FlowRec {
	out := make([]FlowRec, len(ts.book.flows))
	for k, f := range ts.book.flows {
		out[k] = FlowRec{Src: f.src, Dst: f.dst, Asked: f.asked}
	}
	return out
}

// BookNext is the transfers' next sequence number.
func (ts TransferSeam) BookNext() int64 { return ts.book.next }

// EgressUsed is the month's free egress used, in GB.
func (ts TransferSeam) EgressUsed() float64 { return ts.book.egressUsed }

// LayoutPending tells whether a transfer started or ended since the flow was
// last laid out.
func (ts TransferSeam) LayoutPending() bool { return ts.book.layoutPending() }

// ForceEdit has edit change transfer k's record.
func (ts TransferSeam) ForceEdit(k int, edit func(*TransferRec)) {
	r := transferRec((*ts.list)[k])
	edit(&r)
	(*ts.list)[k] = r.state()
}

// ForceRepeat appends a copy of transfer k's record.
func (ts TransferSeam) ForceRepeat(k int) { *ts.list = append(*ts.list, (*ts.list)[k]) }

// ForceBookNext sets the next sequence number.
func (ts TransferSeam) ForceBookNext(n int64) { ts.book.next = n }

// ForceEgressUsed sets the month's free egress used, in GB.
func (ts TransferSeam) ForceEgressUsed(gb float64) { ts.book.egressUsed = gb }

// ForceEgressPair has the first transfer moved gb of egress and a transfer
// finished, of the same run and carrying egress of its own, come after it in
// the visiting order, with the free egress used so far.
func (ts TransferSeam) ForceEgressPair(movingGB, doneGB, usedGB float64) {
	moving := (*ts.list)[0]
	moving.egressKB = movingGB * kbPerGB
	done := moving
	done.seq, done.kb, done.egressKB = ts.book.next, 0, doneGB*kbPerGB
	ts.book.next++
	(*ts.list)[0] = moving
	ts.insert(done) // after moving in the visiting order: its sequence number is later
	ts.book.egressUsed = usedGB
}

// TransferSeam is the transfers' read and force methods, on a type of their
// own so that the transfers' method count holds.
// @spec-link [[specification_durability_api]]
type TransferSeam struct{ *transfers }
