package durability

// The transfers described to the flow (MS v0.5.2 §7.3): each transfer's
// classes are one-step trees in traffic's transfers group, described once,
// in the visiting order, and taken out when the transfer ends; the lines a
// transfer crosses and their rates.
//

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// transferBook is the rest of the transfers' state: the next sequence
// number; the month's free egress used, in GB; and the transfers' trees in
// the flow's plan, one per transfer in the same order, with relayout, which
// tells that a transfer started or ended since the flow was laid out
// (takeRelayout); and the count of transfers crossing each line, the
// tick's asks' (crossingLines). The trees, relayout and crossing are not
// state: described again from the transfers when a save is read.
type transferBook struct {
	next       int64
	egressUsed float64
	flows      []transferFlow
	relayout   bool
	crossing   map[lineKey]int
}

// number gives transfer x the next sequence number.
// @spec-link [[specification_sim_transfers]]
func (b *transferBook) number(x *transfer) {
	x.seq = b.next
	b.next++
}

// setWaiting sets what a continuous policy's standing transfer has left to
// move: the log waiting at its source, in KB.
func (x *transfer) setWaiting(kb float64) { x.kb = kb }

// resetEgress starts a month's free egress again, once what the transfers
// moved out of the cloud before it is charged.
func (b *transferBook) resetEgress() { b.egressUsed = 0 }

// rates are transfer k's asked rate this tick and the rate it moved last
// tick, in MB/s.
func (b *transferBook) rates(k int) (asked, moved float64) {
	return b.flows[k].asked, b.flows[k].moved
}

// layoutPending tells whether a transfer started or ended since the flow
// was last laid out.
func (b *transferBook) layoutPending() bool { return b.relayout }

// takeRelayout tells whether a transfer started or ended since the flow was
// last laid out, and forgets it: the layout follows.
func (b *transferBook) takeRelayout() bool {
	r := b.relayout
	b.relayout = false
	return r
}

// transferFlow is a transfer's trees in the flow's plan, kept beside it in
// the visiting order (transferBook.flows): the one-step tree of its read
// class at the source and of its write class at the target (−1 for a rate
// cap, unqueued), each described once, when the transfer enters the
// visiting order and when a save is read; and its asked rate this tick, in
// MB/s. Not state.
type transferFlow struct {
	src, dst handle
	asked    float64
	// moved is the rate it moved last tick, in MB/s: what the omniscient
	// view reads.
	moved float64
}

// trees is the number of trees f has in the plan.
func (f transferFlow) trees() int {
	n := 0
	for _, h := range [...]handle{f.src, f.dst} {
		if h >= 0 {
			n++
		}
	}
	return n
}

// remove takes f's trees out of the plan tr, each once.
// @spec-link [[specification_sim_traffic_transfers]]
func (f transferFlow) remove(tr *traffic.Traffic) {
	for _, h := range [...]handle{f.src, f.dst} {
		if h >= 0 {
			tr.Remove(h)
		}
	}
}

// transferTree is the call tree of a transfer's class st: one step, at a
// workload's Apdex threshold and timeout, giving the box its own fields
// when no earlier tree does, never marked (the transfer settles its way
// itself, wayFails).
func transferTree(st pathStep) callTree {
	return callTree{ApdexT: traffic.WorkloadThreshold, Timeout: traffic.WorkloadThreshold, Path: []pathStep{st}, OwnsBoxes: true, Unmarked: true}
}

// insert puts transfer x in the visiting order and describes its classes to
// the flow's plan at the same place (trees); the flow is laid out again at
// the run phase's layout step.
// @spec-link [[specification_sim_transfers]]
func (ts *transfers) insert(x transfer) {
	n, _ := slices.BinarySearchFunc(*ts.list, x, visitOrder)
	*ts.list = slices.Insert(*ts.list, n, x)
	ts.book.flows = slices.Insert(ts.book.flows, n, ts.trees(n))
	ts.book.relayout = true
}

// insertStanding numbers and inserts continuous policy id's standing
// transfer, started at t from its source box src.
func (ts *transfers) insertStanding(id string, src int, set registry.PolicySettings, t int64) {
	x := standingTransfer(id, src, set, t)
	ts.book.number(&x)
	ts.insert(x)
}

// crossingLines is the count of transfers crossing each line, emptied for
// the tick's asks: kept on the book so that the asks a restore's leg makes
// through the transfers' asks reuse it each tick.
func (b *transferBook) crossingLines() map[lineKey]int {
	if b.crossing == nil {
		b.crossing = map[lineKey]int{} // lookup only, never iterated
	}
	clear(b.crossing)
	return b.crossing
}

// removeTrees takes the transfers' trees out of the flow's plan, as a save
// is read over the built game's.
func (b *transferBook) removeTrees(tr *traffic.Traffic) {
	for _, f := range b.flows {
		f.remove(tr)
	}
}

// describe puts the transfers' trees in the flow's plan, in the visiting
// order, once a save's transfers are read.
func (ts *transfers) describe() {
	for n := range *ts.list {
		ts.book.flows = append(ts.book.flows, ts.trees(n))
	}
}

// trees describes transfer n's classes to the flow's plan, in the
// transfers' group after the trees of the transfers before it in the
// visiting order (spec D606): its read class at the source, then its write
// class at the target, as readStep and writeStep give them.
// @spec-link [[specification_sim_traffic_transfers]]
func (ts *transfers) trees(n int) transferFlow {
	at := 0
	for _, f := range ts.book.flows[:n] {
		at += f.trees()
	}
	x := &(*ts.list)[n]
	f := transferFlow{src: -1, dst: -1}
	if st, ok := ts.readStep(x); ok {
		f.src = ts.traffic.Insert(*ts.transferGroup, at, transferTree(st))
		at++
	}
	if st, ok := ts.writeStep(x); ok {
		f.dst = ts.traffic.Insert(*ts.transferGroup, at, transferTree(st))
	}
	return f
}

// lineKey names a line a transfer crosses: a site's switch, a site's
// internet line, or the cloud line between two cloud boxes.
type lineKey struct {
	kind lineKind
	a, b int
}

// The kinds of line.
const (
	lineSwitch lineKind = iota
	lineInternet
	lineCloud
)

// lines are the lines between boxes a and b (MS v0.5 §14.1): none on one
// box; within a site, its switch; between two cloud boxes, their cloud
// line; otherwise each end's site's internet line.
// @spec-link [[specification_sim_transfers]]
func (ts *transfers) lines(a, b int) []lineKey {
	pa, pb := ts.hardware.Power().Place(a), ts.hardware.Power().Place(b)
	switch {
	case a == b:
		return nil
	case pa == outside && pb == outside:
		return []lineKey{{kind: lineCloud, a: min(a, b), b: max(a, b)}}
	case pa == pb:
		return []lineKey{{kind: lineSwitch, a: pa}}
	}
	var out []lineKey
	for _, s := range []int{pa, pb} {
		if s != outside {
			out = append(out, lineKey{kind: lineInternet, a: s})
		}
	}
	return out
}

// lineRate is a line's rate in MB/s: a switch's, 1,000 Mbit/s without a
// switch model; an internet line's; a cloud line's 1,000 Mbit/s.
func (ts *transfers) lineRate(l lineKey) float64 {
	switch l.kind {
	case lineSwitch:
		return ts.est.siteLineMbps(l.a, kindSwitch, defaultSwitchMbps) / 8
	case lineInternet:
		return ts.est.siteLineMbps(l.a, kindLine, 0) / 8
	}
	return cloudLineMbps / 8.0
}
