package sim

// The transfers described to the flow (MS v0.5.2 §7.3): each transfer's
// classes are one-step trees in traffic's transfers group, described once,
// in the visiting order, and taken out when the transfer ends.
//
// @spec-link [[specification_sim_traffic_transfers]]
// @spec-link [[specification_sim_transfers]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// transferFlow is a transfer's trees in the flow's plan, kept beside it in
// the visiting order (durabilityState.flows): the one-step tree of its read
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

// insertTransfer puts transfer x in the visiting order and describes its
// classes to the flow's plan at the same place (transferTrees); the flow is
// laid out again at the run phase's layout step.
func (g *Game) insertTransfer(x transfer) {
	n, _ := slices.BinarySearchFunc(g.dur.transfers, x, visitOrder)
	g.dur.transfers = slices.Insert(g.dur.transfers, n, x)
	g.dur.book.flows = slices.Insert(g.dur.book.flows, n, g.transferTrees(n))
	g.dur.book.relayout = true
}

// removeTrees takes the transfers' trees out of the flow's plan, as a save
// is read over the built game's.
func (b *transferBook) removeTrees(tr *traffic.Traffic) {
	for _, f := range b.flows {
		f.remove(tr)
	}
}

// describeTransfers puts the transfers' trees in the flow's plan, in the
// visiting order, once a save's transfers are read.
func (g *Game) describeTransfers() {
	for n := range g.dur.transfers {
		g.dur.book.flows = append(g.dur.book.flows, g.transferTrees(n))
	}
}

// transferTrees describes transfer n's classes to the flow's plan, in the
// transfers' group after the trees of the transfers before it in the
// visiting order (spec D606): its read class at the source, then its write
// class at the target, as readStep and writeStep give them.
func (g *Game) transferTrees(n int) transferFlow {
	at := 0
	for _, f := range g.dur.book.flows[:n] {
		at += f.trees()
	}
	x := &g.dur.transfers[n]
	f := transferFlow{src: -1, dst: -1}
	if st, ok := g.readStep(x); ok {
		f.src = g.traffic.Insert(g.groups.transfers, at, transferTree(st))
		at++
	}
	if st, ok := g.writeStep(x); ok {
		f.dst = g.traffic.Insert(g.groups.transfers, at, transferTree(st))
	}
	return f
}
