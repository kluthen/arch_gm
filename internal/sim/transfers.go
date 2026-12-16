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
	"math"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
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

// transferFlow is a transfer's place in the tick's flow input, laid out
// with it: the journey of its read class at the source and of its write
// class at the target (−1 for a rate cap, unqueued), and its asked rate
// this tick, in MB/s. An output, not state.
type transferFlow struct {
	src, dst int
	asked    float64
	// moved is the rate it moved last tick, in MB/s: what the omniscient
	// view reads.
	moved float64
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
func (g *Game) running(policy string) bool {
	return slices.ContainsFunc(g.dur.transfers, func(x transfer) bool { return x.policy == policy && x.phase != transferShipping })
}

// CheckBackup checks a backup of the policy id (MS v0.5 §14.4): a policy
// that exists, not continuous, with no run in progress. It gives the
// refusal, or nil.
func (g *Game) CheckBackup(id string) *PolicyRefusal {
	k := g.policyIndex(id)
	switch {
	case k < 0:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target", Message: fmt.Sprintf("no policy %q to run", id)}
	case g.dur.policies[k].set.Kind == registry.PolicyContinuous:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("policy %q is continuous: it ships its writes as they happen and has no run", id)}
	case g.running(id):
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("a run of policy %q is in progress", id)}
	}
	return nil
}

// runPhase starts the runs due at t and settles what the state changes of
// the queue phase did to the transfers, before the flow: at a month's
// start, the egress moved before it is charged and the free GB start
// again; the couriers due arrive; each policy due at t starts a run, the
// ones whose run is still in progress skipped and reported so; a transfer
// whose source, way or target fails fails and says so, a continuous
// policy's standing transfer stopping its shipping instead. The flow is
// laid out again when a transfer started or ended since it was.
func (g *Game) runPhase(t int64) {
	g.lossPhase(t)
	if len(g.dur.policies) == 0 && len(g.dur.transfers) == 0 && len(g.dur.media) == 0 && len(g.dur.restores) == 0 && !g.dur.relayout && !g.boxlife.AnyReinstall() {
		return
	}
	if t > 0 && g.startsMonth(t) {
		for k := range g.dur.transfers {
			g.chargeEgress(&g.dur.transfers[k])
		}
		g.dur.egressUsed = 0
	}
	g.finishTransfers(t)
	g.arrivals(t)
	g.restorePhase(t)
	g.recoveryPhase(t)
	for k := range g.dur.policies {
		p := &g.dur.policies[k]
		switch {
		case !g.runDue(p.set, t):
		case g.running(p.id):
			g.report(p.id, runReport{start: t, end: t, outcome: runSkipped})
		default:
			g.startRun(k, t)
		}
	}
	g.policyTests(t)
	g.settleWays()
	if g.dur.relayout {
		g.layoutFlow()
	}
}

// settleWays settles each transfer's way: a standing transfer's shipping, a
// restore's pause or resume, a run's failure, which may start the run's next
// leg anywhere in the order: the scan starts again, each check reading the
// same state.
func (g *Game) settleWays() {
	for k := 0; k < len(g.dur.transfers); {
		x := &g.dur.transfers[k]
		reason := g.wayFails(x)
		switch {
		case x.phase == transferShipping:
			g.shipWay(x, reason)
		case x.phase == transferRestoring || x.phase == transferReplaying:
			g.restoreWay(x, reason)
		case reason != "":
			g.failTransfer(k, reason)
			k = 0
			continue
		}
		k++
	}
}

// startsMonth tells whether tick t is 00:00 UTC on a 1st.
func (g *Game) startsMonth(t int64) bool {
	at := g.clock.Instant(t)
	return at.Day() == 1 && (g.clock.Start()+t)%secondsPerDay == 0
}

// runDue tells whether a policy's schedule starts a run at t: a full or an
// incremental one, at its time of day and every so often after it, counted
// from 00:00 UTC on 1 January 1970.
func (g *Game) runDue(set registry.PolicySettings, t int64) bool {
	every := clk.Seconds(set.Every)
	if set.Kind == registry.PolicyContinuous || every <= 0 {
		return false
	}
	return ((g.clock.Start()+t-set.At)%every+every)%every == 0
}

// BackupNow runs policy id now, as the backup action does in the queue
// phase: a policy deleted or running since the action was checked is not
// run.
func (g *Game) backupNow(id string) {
	if k := g.policyIndex(id); k >= 0 && g.dur.policies[k].set.Kind != registry.PolicyContinuous {
		g.startRun(k, g.tick)
	}
}

// startRun starts a run of policy k at t, unless one is in progress: a
// full copy, or for an incremental policy whose full copy is younger than
// full_every, the writes since its last copy, its first leg from the
// source to the first target.
func (g *Game) startRun(k int, t int64) {
	p := &g.dur.policies[k]
	src := g.sourceBox(p.set.What, 0)
	if src < 0 || g.running(p.id) {
		return
	}
	seq := g.dur.nextTransfer
	x := transfer{policy: p.id, from: src, what: p.set.What, point: t, chain: seq, gb: g.protectedGB(p.set.What),
		usable: !g.backupBroken(p.id)}
	if p.set.Kind == registry.PolicyIncremental {
		if chain, sum, ok := g.extends(p, t); ok {
			x.chain, x.gb = chain, max(x.gb-sum, 0)
		}
	}
	g.startLeg(x, 0, t)
}

// extends finds the chain an incremental run of policy p at t extends: the
// chain of its latest copy at its first target, while that chain's full
// copy is younger than full_every; with the GB of that chain's copies
// there.
func (g *Game) extends(p *policyState, t int64) (chain int64, sum float64, ok bool) {
	target := p.set.Where[0]
	last := -1
	for n, c := range g.dur.copies {
		if c.policy == p.id && c.target == target && (last < 0 || c.point >= g.dur.copies[last].point) {
			last = n
		}
	}
	if last < 0 {
		return 0, 0, false
	}
	chain = g.dur.copies[last].chain
	full := int64(math.MaxInt64)
	for _, c := range g.dur.copies {
		if c.chain == chain && c.target == target {
			full = min(full, c.point)
			sum += c.gb
		}
	}
	return chain, sum, t-full < clk.Seconds(p.set.FullEvery)
}

// startLeg starts leg k of run x at t, a transfer with the next sequence
// number: from the source for the first, from the first target for the
// others, reserving the copy's size at the target's box. A target without
// the room fails the leg at once, target full; removable disks with none
// in the box, unreachable. Past its last target the run ends.
func (g *Game) startLeg(x transfer, k int, t int64) {
	p := g.policyIndex(x.policy)
	if p < 0 {
		return
	}
	where := g.dur.policies[p].set.Where
	if k >= len(where) {
		g.endRun(x, t)
		return
	}
	x.seq, x.leg, x.to, x.start, x.phase = g.dur.nextTransfer, k, where[k], t, transferMoving
	g.dur.nextTransfer++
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
	n, _ := slices.BinarySearchFunc(g.dur.transfers, x, visitOrder)
	g.dur.transfers = slices.Insert(g.dur.transfers, n, x)
	g.dur.relayout = true
	g.restock()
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

// endTransfer removes transfer k, its egress charged and its reservation
// freed.
func (g *Game) endTransfer(k int) {
	g.chargeEgress(&g.dur.transfers[k])
	g.dur.transfers = slices.Delete(g.dur.transfers, k, k+1)
	g.dur.relayout = true
	g.restock()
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
	if _, charged, after := ledger.EgressCharge(gb, g.dur.egressUsed); charged == 0 {
		g.dur.egressUsed = after
		return
	}
	_, after, failures := g.books.Ledger().Egress(g.tick, g.fleet.ID(x.from), gb, g.dur.egressUsed)
	g.dur.egressUsed = after
	g.books.AddCash(failures)
}

// leavesCloud tells whether transfer x moves data out of the cloud for a
// site.
func (g *Game) leavesCloud(x *transfer) bool {
	return g.hardware.Place(x.from) == outside && g.hardware.Place(g.targetBox(x.to)) != outside
}

// reachTransfers marks the boxes the transfers' classes load.
func (g *Game) reachTransfers(reached []bool) {
	for k := range g.dur.transfers {
		x := &g.dur.transfers[k]
		if st, ok := g.readStep(x); ok {
			reached[st.box] = true
		}
		if st, ok := g.writeStep(x); ok {
			reached[st.box] = true
		}
	}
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
	if ok && st.ioOps == 0 {
		return pathStep{}, false
	}
	return st, ok
}

// ioStep is a transfer's single-step class at box i, called once per MB:
// its I/O when the box has a queue, its CPU when it has a processor.
func (g *Game) ioStep(i int) (pathStep, bool) {
	p := g.fleet.Profile(i)
	st := pathStep{box: i, calls: 1, caller: -1}
	if p.CPU {
		st.cpu = cpuSecondsPerMB
	}
	if p.IO {
		st.ioOps, st.ioKB = 1, transferIOKB
	}
	return st, p.CPU || p.IO
}

// policyWhere is the targets of transfer x's policy.
func (g *Game) policyWhere(x *transfer) []string {
	return g.dur.policies[g.policyIndex(x.policy)].set.Where
}

// layoutTransfers appends each transfer's classes to the flow's input,
// after the workloads, in the visiting order: a workload made in play.
func (g *Game) layoutTransfers() {
	g.dur.flows = g.dur.flows[:0]
	for k := range g.dur.transfers {
		x := &g.dur.transfers[k]
		f := transferFlow{src: -1, dst: -1}
		if st, ok := g.readStep(x); ok {
			f.src = len(g.in.Journeys)
			g.layoutPath(workloadThreshold, workloadThreshold, []pathStep{st})
		}
		if st, ok := g.writeStep(x); ok {
			f.dst = len(g.in.Journeys)
			g.layoutPath(workloadThreshold, workloadThreshold, []pathStep{st})
		}
		g.dur.flows = append(g.dur.flows, f)
	}
	g.dur.relayout = false
}

// transferBoxAt reads a box's own fields from the first transfer class at
// it, for each box no journey and no workload crosses.
func (g *Game) transferBoxAt() {
	for k := range g.dur.transfers {
		x, f := &g.dur.transfers[k], g.dur.flows[k]
		if st, ok := g.readStep(x); ok && g.boxAt[st.box].out < 0 {
			g.boxAt[st.box] = boxRef{out: f.src}
		}
		if st, ok := g.writeStep(x); ok && g.boxAt[st.box].out < 0 {
			g.boxAt[st.box] = boxRef{out: f.dst}
		}
	}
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

// askTransfers sets each transfer's asked rate as its classes' arrivals
// for the tick: the lowest of the rate it asks of its source (the throttle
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
		f := &g.dur.flows[k]
		f.asked = max(asked, 0)
		for _, out := range []int{f.src, f.dst} {
			if out >= 0 {
				g.in.Journeys[out].Arrivals = f.asked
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
	return askedMBs(g.dur.policies[g.policyIndex(x.policy)].set, g.boxMBs(x.from))
}

// moveTransfers moves each transfer, after the flow, by the lower of what
// its source and its target admitted of it this tick (its asked rate where
// it is unqueued), at most what it has left, counting what leaves the
// cloud. A transfer with nothing left to move ends in the next tick's run
// phase, so that the flow's layout stays the state's until then.
func (g *Game) moveTransfers(t int64) error {
	for k := range g.dur.transfers {
		x := &g.dur.transfers[k]
		f := g.dur.flows[k]
		moved := f.asked
		for _, out := range []int{f.src, f.dst} {
			if out >= 0 {
				moved = min(moved, g.outs[out].Boxes[0].Admitted)
			}
		}
		moved = min(moved, x.kb/transferIOKB)
		g.dur.flows[k].moved = moved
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

// makeCopy keeps the copy transfer x made at its target at t, its expiry
// and lock from its policy's settings: on removable disks, on the disk the
// rotation takes, which then goes with the courier when the policy carries
// it. It gives why no disk takes it, or "".
func (g *Game) makeCopy(x transfer, t int64) string {
	set := g.dur.policies[g.policyIndex(x.policy)].set
	c := copyState{policy: x.policy, what: x.what, target: x.to, point: x.point, gb: x.gb,
		chain: x.chain, lockEnd: g.lockEnd(set, x.to, x.point), expires: x.point + clk.Seconds(set.Retention), usable: x.usable}
	if _, _, removable := registry.SplitRef(x.to, registry.WhereRemovable); removable {
		part, reason := g.chooseDisk(g.targetBox(x.to), x.gb)
		if reason != "" {
			return reason
		}
		g.writeDisk(part, c, t)
		return ""
	}
	g.dur.copies = append(g.dur.copies, c)
	g.restock()
	return ""
}

// endRun ends run x at t and reports it: failed, naming its first
// failure, or succeeded (a broken backup's run too).
func (g *Game) endRun(x transfer, t int64) {
	g.carryRun(x.policy, x.point, t)
	r := runReport{start: x.point, end: t, gb: x.gb, outcome: runSucceeded}
	if x.failReason != "" {
		r.outcome, r.reason, r.target = runFailed, x.failReason, x.failTarget
	}
	g.report(x.policy, r)
}

// expireCopies deletes, at t, the chains whose every copy has expired and
// is no longer locked.
func (g *Game) expireCopies(t int64) {
	if !slices.ContainsFunc(g.dur.copies, func(c copyState) bool { return c.expires <= t }) {
		return
	}
	keep := map[int64]bool{} // lookup only, never iterated
	for _, c := range g.dur.copies {
		if c.expires > t || c.lockEnd > t {
			keep[c.chain] = true
		}
	}
	n := len(g.dur.copies)
	g.dur.copies = slices.DeleteFunc(g.dur.copies, func(c copyState) bool { return !keep[c.chain] })
	if len(g.dur.copies) != n {
		g.tidyMedia()
		g.restock()
	}
}
