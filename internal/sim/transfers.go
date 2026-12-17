package sim

// Backup runs and their transfers (MS v0.5 §14.1, §14.4, §20): a run moves
// a copy from its source to its first target, then from the first target
// to each further one, each leg a transfer of its own; each tick a
// transfer asks its source and its target for its asked rate and moves
// what both queues admitted of it.
//
// @spec-link [[specification_sim_transfers]]
// @spec-link [[rule_backup_run]]
// @spec-link [[rule_transfers_progress_tick_by_tick]]
// @spec-link [[rule_line_rate_for_bulk_transfers]]
// @spec-link [[rule_run_fails_loudly_or_silently]]
// @spec-link [[rule_backup_button]]
// @spec-link [[rule_backup_notices]]
// @spec-link [[rule_egress_charged]]

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/disks"
)

// The run's costs (MS v0.5 §14.1): its reads and writes are of 1 MB, and
// a database or a server spends 2,000 ms of CPU per GB it reads.
const (
	transferIOKB    = 1024
	cpuSecondsPerMB = 2.0 / mbPerGB
)

// The phases of a transfer: a run's transfer only moves; a continuous
// policy's standing transfer ships its log segments; restores and tests
// add theirs.
const (
	transferMoving transferPhase = iota
	transferShipping
	// transferRestoring is a restore's copy or log leg, transferReplaying a
	// point-in-time restore's replay: transfers of their own, tied to no
	// policy (to is the restored box's id, the restore its box's).
	transferRestoring
	transferReplaying
	transferPhases
)

// The reasons a run fails and says so (MS v0.5 §21.4).
const (
	reasonTargetFull  = "target_full"
	reasonUnreachable = "unreachable"
	reasonSourceDown  = "source_down"
	reasonLineDown    = "line_down"
)

// NoticeBackupFailed is the notice of a run failed and said so.
const NoticeBackupFailed NoticeKind = "backup_failed"

// transfers are the transfers in progress, in their visiting order (MS
// v0.5.2 §8: moves bytes between boxes).
type transfers []transfer

// transferBook is the rest of the transfers' state: the next sequence
// number; the month's free egress used, in GB; and the transfers' trees in
// the flow's plan, one per transfer in the same order, with relayout, which
// tells that a transfer started or ended since the flow was laid out
// (takeRelayout). The trees and relayout are not state: described again
// from the transfers when a save is read.
type transferBook struct {
	next       int64
	egressUsed float64
	flows      []transferFlow
	relayout   bool
}

// standingTransfer is continuous policy id's standing transfer started at
// t, from its source box src to its first target; numbered by number.
func standingTransfer(id string, src int, set registry.PolicySettings, t int64) transfer {
	return transfer{policy: id, from: src, to: set.Where[0], start: t, phase: transferShipping,
		what: set.What, point: t, usable: true}
}

// restoreLeg is a restore's transfer of that phase started at t: gb to
// move from box from into the restored box to, the copy of what at point,
// usable or not; numbered by number.
func restoreLeg(from int, to string, phase transferPhase, gb float64, what string, point int64, usable bool, t int64) transfer {
	return transfer{from: from, to: to, start: t, phase: phase, kb: gb * kbPerGB,
		what: what, point: point, gb: gb, usable: usable}
}

// number gives transfer x the next sequence number.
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

// transfer is one leg of a run in progress (specification_sim_transfers):
// its sequence number; its policy and its target order (the leg); its
// source box and its target (a box's id, or removable.<box>); the tick it
// started; its phase and the KB still to move; the GB it reserves at its
// target's box (none on removable disks); the KB it moved out of the
// cloud not yet charged. Then the copy it makes: what it protects, its
// point in time, its chain, its size, and whether it is usable; and the
// run's first failure, its reason and target ("" for none), which its
// report names.
type transfer struct {
	seq      int64
	policy   string
	leg      int
	from     int
	to       string
	start    int64
	phase    transferPhase
	kb       float64
	reserved float64
	egressKB float64

	what   string
	point  int64
	chain  int64
	gb     float64
	usable bool

	failReason, failTarget string
}

// visitOrder orders transfers as they are visited: by start tick, policy
// id, target order, then sequence number, which no two share.
func visitOrder(a, b transfer) int {
	return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(a.policy, b.policy), cmp.Compare(a.leg, b.leg),
		cmp.Compare(a.seq, b.seq))
}

// RunInfo is a run in progress as the backup tool reports it: its policy,
// the target being written, its start, and its progress share, the KB
// moved over its expected size.
type RunInfo struct {
	Policy, Target string
	Started        time.Time
	Progress       float64
}

// Runs are the runs in progress, in the order their transfers are visited.
func (g *Game) Runs() []RunInfo {
	out := make([]RunInfo, 0, len(g.dur.transfers))
	for _, x := range g.dur.transfers {
		if x.phase != transferMoving {
			continue
		}
		p := 1.0
		if x.gb > 0 {
			p = 1 - x.kb/(x.gb*kbPerGB)
		}
		out = append(out, RunInfo{Policy: x.policy, Target: x.to, Started: g.clock.Instant(x.point), Progress: p})
	}
	return out
}

// running tells whether a run of the policy is in progress.
func (xs transfers) running(policy string) bool {
	return slices.ContainsFunc(xs, func(x transfer) bool { return x.policy == policy && x.phase != transferShipping })
}

// startsMonth tells whether tick t is 00:00 UTC on a 1st.
func (g *Game) startsMonth(t int64) bool {
	at := g.clock.Instant(t)
	return at.Day() == 1 && (g.clock.Start()+t)%secondsPerDay == 0
}

// startRun starts a run of policy k at t, unless one is in progress: a
// full copy, or for an incremental policy whose full copy is younger than
// full_every, the writes since its last copy, its first leg from the
// source to the first target.
func (g *Game) startRun(k int, t int64) {
	p := &g.dur.policies[k]
	src := g.sourceBox(p.Set().What, 0)
	if src < 0 || g.dur.transfers.running(p.ID()) {
		return
	}
	seq := g.dur.book.next
	x := transfer{policy: p.ID(), from: src, what: p.Set().What, point: t, chain: seq, gb: g.protectedGB(p.Set().What),
		usable: !g.backupBroken(p.ID())}
	if p.Set().Kind == registry.PolicyIncremental {
		if chain, sum, ok := g.dur.copies.extends(p, t); ok {
			x.chain, x.gb = chain, max(x.gb-sum, 0)
		}
	}
	g.startLeg(x, 0, t)
}

// startLeg starts leg k of run x at t, a transfer with the next sequence
// number: from the source for the first, from the first target for the
// others, reserving the copy's size at the target's box. A target without
// the room fails the leg at once, target full; removable disks with none
// in the box, unreachable. Past its last target the run ends.
func (g *Game) startLeg(x transfer, k int, t int64) {
	p := g.dur.policies.index(x.policy)
	if p < 0 {
		return
	}
	where := g.dur.policies[p].Set().Where
	if k >= len(where) {
		g.endRun(x, t)
		return
	}
	x.seq, x.leg, x.to, x.start, x.phase = g.dur.book.next, k, where[k], t, transferMoving
	g.dur.book.next++
	if k > 0 {
		x.from = g.targetBox(where[0])
	}
	x.kb, x.egressKB, x.reserved = x.gb*kbPerGB, 0, 0
	box := g.targetBox(x.to)
	reason := ""
	if _, _, removable := registry.SplitRef(x.to, registry.WhereRemovable); removable {
		_, reason = g.chooseDisk(box, x.gb)
	} else if c, bounded := g.capacityGB(box); bounded && c-g.usedGB(box) < x.gb {
		reason = reasonTargetFull
	} else {
		x.reserved = x.gb
	}
	if reason != "" {
		g.backupFailed(x, reason)
		g.legFailed(failedAt(x, reason), t)
		return
	}
	g.insertTransfer(x)
	g.askHolders()
}

// wayFails is why transfer x cannot move this tick, or "": its source does
// not serve, a line on its way is down, or its target does not serve.
func (g *Game) wayFails(x *transfer) string {
	to := g.targetBox(x.to)
	serves, toServes := g.boxlife.Serves, g.boxlife.Serves
	if x.phase == transferRestoring || x.phase == transferReplaying {
		serves, toServes = g.boxlife.FlowServes, g.boxlife.FlowServes // a restored box serves the restore's own classes
	}
	switch {
	case !serves(x.from):
		return reasonSourceDown
	case x.from != to && g.hardware.Reads().HasHardware() && !g.hardware.Reaches(g.hardware.Place(x.from), g.hardware.Place(to)):
		return reasonLineDown
	case !toServes(to):
		return reasonUnreachable
	}
	return ""
}

// failTransfer fails transfer k and says so: no copy at its target, its
// reservation freed, the egress it made charged; the run goes on as
// legFailed says.
func (g *Game) failTransfer(k int, reason string) {
	x := g.dur.transfers[k]
	g.endTransfer(k)
	g.backupFailed(x, reason)
	g.legFailed(failedAt(x, reason), g.tick)
}

// legFailed goes on after run x's leg failed at t: to its next target from
// the first, or, when the first leg failed, the run ends.
func (g *Game) legFailed(x transfer, t int64) {
	if x.leg > 0 {
		g.startLeg(x, x.leg+1, t)
		return
	}
	g.endRun(x, t)
}

// failedAt is run x with its first failure named: the reason and the
// target of this leg, unless an earlier leg failed.
func failedAt(x transfer, reason string) transfer {
	if x.failReason == "" {
		x.failReason, x.failTarget = reason, x.to
	}
	return x
}

// endTransfer removes transfer k, its egress charged, its trees taken out
// of the flow's plan and its reservation freed.
func (g *Game) endTransfer(k int) {
	g.chargeEgress(&g.dur.transfers[k])
	g.dur.book.flows[k].remove(&g.traffic)
	g.dur.transfers = slices.Delete(g.dur.transfers, k, k+1)
	g.dur.book.flows = slices.Delete(g.dur.book.flows, k, k+1)
	g.dur.book.relayout = true
	g.askHolders()
}

// backupFailed gives the notice of run x failed at its target.
func (g *Game) backupFailed(x transfer, reason string) {
	g.notify(NoticeBackupFailed, Warning, fmt.Sprintf("Backup %s to %s failed: %s.", x.policy, x.to, reason),
		Field{Name: "policy", Value: x.policy}, Field{Name: "target", Value: x.to}, Field{Name: "reason", Value: reason})
}

// dropTransfers stops the run of a changed or deleted policy, and a
// continuous policy's shipping: their transfers go, their reservations
// freed, their egress charged. It gives the run's transfer stopped, if one
// was under way.
func (g *Game) dropTransfers(policy string) (stopped *transfer) {
	for k := len(g.dur.transfers) - 1; k >= 0; k-- {
		if x := g.dur.transfers[k]; x.policy == policy {
			if x.phase == transferMoving {
				stopped = &x
			}
			g.endTransfer(k)
		}
	}
	if stopped != nil {
		g.carryRun(policy, stopped.point, g.tick)
	}
	return stopped
}

// chargeEgress books what transfer x moved out of the cloud not yet
// charged: free within the month's first 100 GB, then at the egress price.
func (g *Game) chargeEgress(x *transfer) {
	if x.egressKB <= 0 {
		return
	}
	gb := x.egressKB / kbPerGB
	x.egressKB = 0
	if _, charged, after := ledger.EgressCharge(gb, g.dur.book.egressUsed); charged == 0 {
		g.dur.book.egressUsed = after
		return
	}
	_, after, failures := g.books.Ledger().Egress(g.tick, g.fleet.ID(x.from), gb, g.dur.book.egressUsed)
	g.dur.book.egressUsed = after
	g.books.AddCash(failures)
}

// leavesCloud tells whether transfer x moves data out of the cloud for a
// site.
func (g *Game) leavesCloud(x *transfer) bool {
	return g.hardware.Place(x.from) == outside && g.hardware.Place(g.targetBox(x.to)) != outside
}

// readStep is the class a transfer makes at its source: 1 MB reads in its
// I/O queue, with 2,000 ms of CPU per GB on a database; a server reads its
// image unqueued, spending its CPU; removable disks read unqueued.
func (g *Game) readStep(x *transfer) (pathStep, bool) {
	if x.phase == transferRestoring || x.phase == transferReplaying {
		return g.restoreRead(x)
	}
	if x.leg > 0 {
		if _, _, removable := registry.SplitRef(g.policyWhere(x)[0], registry.WhereRemovable); removable {
			return pathStep{}, false
		}
	}
	return g.ioStep(x.from)
}

// writeStep is the class a transfer makes at its target: 1 MB writes in
// its I/O queue; removable disks and a server's own disk write unqueued.
func (g *Game) writeStep(x *transfer) (pathStep, bool) {
	if x.phase == transferReplaying {
		return pathStep{}, false // the replay only reads the box's own I/O
	}
	if _, _, removable := registry.SplitRef(x.to, registry.WhereRemovable); removable {
		return pathStep{}, false
	}
	st, ok := g.ioStep(g.targetBox(x.to))
	if ok && st.IOOps == 0 {
		return pathStep{}, false
	}
	return st, ok
}

// ioStep is a transfer's single-step class at box i, called once per MB:
// its I/O when the box has a queue, its CPU when it has a processor.
func (g *Game) ioStep(i int) (pathStep, bool) {
	p := g.fleet.Profile(i)
	st := pathStep{Box: i, Calls: 1, Caller: -1}
	if p.CPU {
		st.CPU = cpuSecondsPerMB
	}
	if p.IO {
		st.IOOps, st.IOKB = 1, transferIOKB
	}
	return st, p.CPU || p.IO
}

// policyWhere is the targets of transfer x's policy.
func (g *Game) policyWhere(x *transfer) []string {
	return g.dur.policies[g.dur.policies.index(x.policy)].Set().Where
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
func (g *Game) lines(a, b int) []lineKey {
	pa, pb := g.hardware.Place(a), g.hardware.Place(b)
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
func (g *Game) lineRate(l lineKey) float64 {
	switch l.kind {
	case lineSwitch:
		return g.siteLineMbps(l.a, kindSwitch, defaultSwitchMbps) / 8
	case lineInternet:
		return g.siteLineMbps(l.a, kindLine, 0) / 8
	}
	return cloudLineMbps / 8.0
}

// askTransfers asks each transfer's asked rate of its trees for the tick:
// the lowest of the rate it asks of its source (the throttle
// or the source disk's, for a further target the first target's), its
// line share, and its target's rate. A line's rate is split equally among
// the transfers crossing it; a share one cannot use is not handed on.
func (g *Game) askTransfers() {
	crossing := map[lineKey]int{} // lookup only, never iterated
	for k := range g.dur.transfers {
		x := &g.dur.transfers[k]
		for _, l := range g.lines(x.from, g.targetBox(x.to)) {
			crossing[l]++
		}
	}
	for k := range g.dur.transfers {
		x := &g.dur.transfers[k]
		to := g.targetBox(x.to)
		var asked float64
		if x.phase == transferRestoring || x.phase == transferReplaying {
			asked = g.restoreAsked(x, to, crossing)
		} else {
			asked = min(g.readMBs(x), g.writeMBs(x.to, to))
			for _, l := range g.lines(x.from, to) {
				asked = min(asked, g.lineRate(l)/float64(crossing[l]))
			}
		}
		switch {
		case x.phase == transferRestoring || x.phase == transferReplaying:
		case x.phase == transferShipping:
			asked = g.shipAsked(x, asked)
		case x.kb <= 0:
			asked = 0 // moved whole, it ends in the next tick's run phase
		}
		f := &g.dur.book.flows[k]
		f.asked = max(asked, 0)
		for _, h := range [...]handle{f.src, f.dst} {
			if h >= 0 {
				g.traffic.Ask(h, f.asked)
			}
		}
	}
}

// readMBs is the rate transfer x asks of its source: for the first leg,
// the throttle or the source disk's mb_s, a dump's at most 100 GB/h; for a
// further one, the first target's rate.
func (g *Game) readMBs(x *transfer) float64 {
	if x.leg > 0 {
		w := g.policyWhere(x)[0]
		return g.writeMBs(w, g.targetBox(w))
	}
	return askedMBs(g.dur.policies[g.dur.policies.index(x.policy)].Set(), g.boxMBs(x.from))
}

// moveTransfers moves each transfer, after the flow, by the lower of what
// its source's and its target's trees admitted of it this tick (its asked
// rate where it is unqueued), at most what it has left, counting what
// leaves the cloud. A transfer with nothing left to move ends in the next
// tick's run phase, so that the flow's layout stays the state's until
// then.
func (g *Game) moveTransfers(t int64) error {
	for k := range g.dur.transfers {
		x := &g.dur.transfers[k]
		f := g.dur.book.flows[k]
		moved := f.asked
		for _, h := range [...]handle{f.src, f.dst} {
			if h >= 0 {
				moved = min(moved, g.traffic.Result(h).Boxes[0].Admitted)
			}
		}
		moved = min(moved, x.kb/transferIOKB)
		g.dur.book.flows[k].moved = moved
		x.kb -= moved * transferIOKB
		if g.leavesCloud(x) {
			x.egressKB += moved * transferIOKB
		}
		if x.phase == transferShipping {
			g.ship(x, moved*transferIOKB, t)
		}
		if !detmath.IsFinite(x.kb) {
			return detmath.CheckFinite(t, flow.Layer, fmt.Sprintf("transfer %d KB to move", x.seq), x.kb)
		}
	}
	g.shipped()
	return nil
}

// finishTransfers ends, at t, the transfers moved whole: each makes its
// copy and its run goes on to its next target. A new leg may land anywhere
// in the order: the scan starts again.
func (g *Game) finishTransfers(t int64) {
	for k := 0; k < len(g.dur.transfers); {
		x := g.dur.transfers[k]
		if x.phase != transferMoving || x.kb > 0 {
			k++
			continue
		}
		g.endTransfer(k)
		if reason := g.makeCopy(x, t); reason != "" {
			g.backupFailed(x, reason)
			g.legFailed(failedAt(x, reason), t)
		} else {
			g.startLeg(x, x.leg+1, t)
		}
		k = 0
	}
}

// heldTransfers is the transfers as a holder: each run's reservation at its
// target box.
type heldTransfers struct{ g *Game }

// Hold adds each transfer's reservation at its target box.
func (h heldTransfers) Hold(s disks.Stored) {
	for _, x := range h.g.dur.transfers {
		if i, ok := h.g.fleet.Index(x.to); ok {
			s.Add(i, x.reserved)
		}
	}
}

// The read methods of the records, for the other owners (MS v0.5.2 §13.2).

// Chain is the transfer's chain.
func (x *transfer) Chain() int64 { return x.chain }

// EgressKB is the transfer's egressKB.
func (x *transfer) EgressKB() float64 { return x.egressKB }

// FailReason is the transfer's failReason.
func (x *transfer) FailReason() string { return x.failReason }

// FailTarget is the transfer's failTarget.
func (x *transfer) FailTarget() string { return x.failTarget }

// From is the transfer's from.
func (x *transfer) From() int { return x.from }

// GB is the transfer's gb.
func (x *transfer) GB() float64 { return x.gb }

// KB is the transfer's kb.
func (x *transfer) KB() float64 { return x.kb }

// Phase is the transfer's phase.
func (x *transfer) Phase() transferPhase { return x.phase }

// Point is the transfer's point.
func (x *transfer) Point() int64 { return x.point }

// Policy is the transfer's policy.
func (x *transfer) Policy() string { return x.policy }

// Reserved is the transfer's reserved.
func (x *transfer) Reserved() float64 { return x.reserved }

// Seq is the transfer's seq.
func (x *transfer) Seq() int64 { return x.seq }

// To is the transfer's to.
func (x *transfer) To() string { return x.to }

// Usable is the transfer's usable.
func (x *transfer) Usable() bool { return x.usable }

// What is the transfer's what.
func (x *transfer) What() string { return x.what }

// EgressUsed is the transfers's egressUsed.
func (b *transferBook) EgressUsed() float64 { return b.egressUsed }

// Next is the transfers's next.
func (b *transferBook) Next() int64 { return b.next }
