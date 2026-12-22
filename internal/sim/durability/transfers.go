package durability

// Backup runs and their transfers (MS v0.5 §14.1, §14.4, §20): a run moves
// a copy from its source to its first target, then from the first target
// to each further one, each leg a transfer of its own; each tick a
// transfer asks its source and its target for its asked rate and moves
// what both queues admitted of it.
//

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/sim/notice"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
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
	ReasonTargetFull  = "target_full"
	ReasonUnreachable = "unreachable"
	ReasonSourceDown  = "source_down"
	reasonLineDown    = "line_down"
)

// NoticeBackupFailed is the notice of a run failed and said so.
const NoticeBackupFailed notice.Kind = "backup_failed"

// transferList is the transfers in progress, in their visiting order.
type transferList []transfer

// transfers move bytes between boxes (MS v0.5.2 §8): their records and
// book; the policies' and copies' records they read; the estimates and the
// media they ask, read-only; their asks of what they do not hold; the stored
// totals' holders, asked when a reservation changes; and the disks, boxes,
// site hardware, books, flow's plan and its groups, boxes' life, clock,
// tick and outbox. A run's leg that ends or fails is handed back as a
// legOutcome, never handed on by the transfers.
type transfers struct {
	list          *transferList
	book          *transferBook
	policies      *policyList
	copies        *copyList
	est           *estimates
	media         *media
	asks          transferAsks
	holders       *holders
	disk          *disks.Disks
	fleet         *boxes.Fleet
	hardware      *site.Hardware
	books         *books.Books
	traffic       *traffic.Traffic
	transferGroup *traffic.Group
	boxlife       *boxlife.Boxlife
	clock         *clock
	tick          *int64
	outbox        *noticeOutbox
}

// bind hands the transfers their records, the records they read, the types
// they ask, their asks and the lower things they read.
func (ts *transfers) bind(lo Lower, list *transferList, book *transferBook, ps *policyList, cs *copyList, es *estimates, m *media,
	h *holders, asks transferAsks) {
	*ts = transfers{list: list, book: book, policies: ps, copies: cs, est: es, media: m, asks: asks, holders: h,
		disk: lo.Disk, fleet: lo.Fleet, hardware: lo.Hardware, books: lo.Books, traffic: lo.Traffic, transferGroup: lo.TransferGroup,
		boxlife: lo.Boxlife, clock: lo.Clock, tick: lo.Tick, outbox: lo.Outbox}
}

// transferAsks are what the transfers ask of what they do not hold: a
// restore leg's asked rate and read class (the restores'), a standing
// transfer's asked rate and the KB it shipped (the shipping's), and whether
// a broken backup is on what a policy protects (the losses').
type transferAsks interface {
	restoreAsked(x *transfer, to int, crossing map[lineKey]int) float64
	restoreRead(x *transfer) (pathStep, bool)
	shipAsked(x *transfer, asked float64) float64
	broken(policy string) bool
}

// legOutcome is a run's leg as the transfers hand it back once it ends or
// fails, for the front to hand on: its kind, the run and the tick.
type legOutcome struct {
	kind legKind
	x    transfer
	t    int64
}

// legKind is what came of a run's leg.
type legKind uint8

// The kinds of a leg's outcome: none to hand on (the leg runs, or its
// policy is gone); moved whole, its copy to keep; failed, the run to go on;
// the run ended past its last target, its couriers and report to follow.
const (
	outNone legKind = iota
	outLegMoved
	outLegFailed
	outRunEnded
)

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

// transfer is one leg of a run in progress (specification_sim_transfers):
// its sequence number; its policy and its target order (the leg); its
// source box and its target (a box's id, or removable.<box>); the tick it
// started; its phase and the KB still to move; the GB it reserves at its
// target's box (none on removable disks); the KB it moved out of the
// cloud not yet charged. Then the copy it makes: what it protects, its
// point in time, its chain, its size, and whether it is usable; and the
// run's first failure, its reason and target ("" for none), which its
// report names.
// @spec-link [[specification_sim_transfers]]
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
// @spec-link [[specification_sim_transfers]]
// @spec-link [[rule_transfers_progress_tick_by_tick]]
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

// runs are the runs in progress, in the order their transfers are visited.
func (ts *transfers) runs() []RunInfo {
	out := make([]RunInfo, 0, len(*ts.list))
	for _, x := range *ts.list {
		if x.phase != transferMoving {
			continue
		}
		p := 1.0
		if x.gb > 0 {
			p = 1 - x.kb/(x.gb*kbPerGB)
		}
		out = append(out, RunInfo{Policy: x.policy, Target: x.to, Started: ts.clock.Instant(x.point), Progress: p})
	}
	return out
}

// running tells whether a run of the policy is in progress.
func (xs transferList) running(policy string) bool {
	return slices.ContainsFunc(xs, func(x transfer) bool { return x.policy == policy && x.phase != transferShipping })
}

// startsMonth tells whether tick t is 00:00 UTC on a 1st.
func (ts *transfers) startsMonth(t int64) bool {
	at := ts.clock.Instant(t)
	return at.Day() == 1 && (ts.clock.Start()+t)%secondsPerDay == 0
}

// chargeMonth charges, at a month's start, the egress each transfer moved
// before it, and starts the month's free egress again.
// @spec-link [[rule_egress_charged]]
func (ts *transfers) chargeMonth() {
	for k := range *ts.list {
		ts.chargeEgress(&(*ts.list)[k])
	}
	ts.book.resetEgress()
}

// startRun starts a run of policy k at t, unless one is in progress: a
// full copy, or for an incremental policy whose full copy is younger than
// full_every, the writes since its last copy, its first leg from the
// source to the first target; its copy unusable while a broken backup is on
// what it protects (the losses').
// @spec-link [[rule_backup_run]]
// @spec-link [[rule_backup_button]]
func (ts *transfers) startRun(k int, t int64) legOutcome {
	p := &(*ts.policies)[k]
	src := ts.est.sourceBox(p.Set().What, 0)
	if src < 0 || ts.list.running(p.ID()) {
		return legOutcome{}
	}
	seq := ts.book.next
	x := transfer{policy: p.ID(), from: src, what: p.Set().What, point: t, chain: seq, gb: ts.est.protectedGB(p.Set().What),
		usable: !ts.asks.broken(p.ID())}
	if p.Set().Kind == registry.PolicyIncremental {
		if chain, sum, ok := ts.copies.extends(p, t); ok {
			x.chain, x.gb = chain, max(x.gb-sum, 0)
		}
	}
	return ts.startLeg(x, 0, t)
}

// startLeg starts leg k of run x at t, a transfer with the next sequence
// number: from the source for the first, from the first target for the
// others, reserving the copy's size at the target's box. A target without
// the room fails the leg at once, target full; removable disks with none
// in the box (the media's choice), unreachable. Past its last target the
// run ends. It gives what the front hands on.
// @spec-link [[rule_backup_run]]
func (ts *transfers) startLeg(x transfer, k int, t int64) legOutcome {
	p := ts.policies.index(x.policy)
	if p < 0 {
		return legOutcome{}
	}
	where := (*ts.policies)[p].Set().Where
	if k >= len(where) {
		return legOutcome{kind: outRunEnded, x: x, t: t}
	}
	x.seq, x.leg, x.to, x.start, x.phase = ts.book.next, k, where[k], t, transferMoving
	ts.book.next++
	if k > 0 {
		x.from = ts.est.targetBox(where[0])
	}
	x.kb, x.egressKB, x.reserved = x.gb*kbPerGB, 0, 0
	box := ts.est.targetBox(x.to)
	reason := ""
	if _, _, removable := registry.SplitRef(x.to, registry.WhereRemovable); removable {
		_, reason = ts.media.choose(box, x.gb)
	} else if c, bounded := ts.disk.CapacityGB(box); bounded && c-ts.disk.UsedGB(box) < x.gb {
		reason = ReasonTargetFull
	} else {
		x.reserved = x.gb
	}
	if reason != "" {
		return ts.failed(x, reason, t)
	}
	ts.insert(x)
	ts.holders.ask()
	return legOutcome{}
}

// nextLeg starts run x's next leg at t, its leg moved whole and its copy
// kept.
func (ts *transfers) nextLeg(x transfer, t int64) legOutcome { return ts.startLeg(x, x.leg+1, t) }

// wayFails is why transfer x cannot move this tick, or "": its source does
// not serve, a line on its way is down, or its target does not serve.
func (ts *transfers) wayFails(x *transfer) string {
	to := ts.est.targetBox(x.to)
	serves, toServes := ts.boxlife.Serves, ts.boxlife.Serves
	if x.phase == transferRestoring || x.phase == transferReplaying {
		serves, toServes = ts.boxlife.FlowServes, ts.boxlife.FlowServes // a restored box serves the restore's own classes
	}
	switch {
	case !serves(x.from):
		return ReasonSourceDown
	case x.from != to && ts.hardware.HasHardware() && !ts.hardware.Reach().Reaches(ts.hardware.Power().Place(x.from), ts.hardware.Power().Place(to)):
		return reasonLineDown
	case !toServes(to):
		return ReasonUnreachable
	}
	return ""
}

// fail fails transfer k and says so: no copy at its target, its
// reservation freed, the egress it made charged; the front hands the failed
// leg on.
func (ts *transfers) fail(k int, reason string) legOutcome {
	x := (*ts.list)[k]
	ts.end(k)
	return ts.failed(x, reason, *ts.tick)
}

// failed says run x failed at its target at t and hands the leg on, its
// first failure named.
// @spec-link [[rule_run_fails_loudly_or_silently]]
func (ts *transfers) failed(x transfer, reason string, t int64) legOutcome {
	ts.backupFailed(x, reason)
	return legOutcome{kind: outLegFailed, x: failedAt(x, reason), t: t}
}

// legFailed goes on after run x's leg failed at t: to its next target from
// the first, or, when the first leg failed, the run ends.
func (ts *transfers) legFailed(x transfer, t int64) legOutcome {
	if x.leg > 0 {
		return ts.startLeg(x, x.leg+1, t)
	}
	return legOutcome{kind: outRunEnded, x: x, t: t}
}

// failedAt is run x with its first failure named: the reason and the
// target of this leg, unless an earlier leg failed.
func failedAt(x transfer, reason string) transfer {
	if x.failReason == "" {
		x.failReason, x.failTarget = reason, x.to
	}
	return x
}

// end removes transfer k, its egress charged, its trees taken out of the
// flow's plan and its reservation freed.
func (ts *transfers) end(k int) {
	ts.chargeEgress(&(*ts.list)[k])
	ts.book.flows[k].remove(ts.traffic)
	*ts.list = slices.Delete(*ts.list, k, k+1)
	ts.book.flows = slices.Delete(ts.book.flows, k, k+1)
	ts.book.relayout = true
	ts.holders.ask()
}

// backupFailed gives the notice of run x failed at its target.
// @spec-link [[rule_backup_notices]]
func (ts *transfers) backupFailed(x transfer, reason string) {
	ts.outbox.Notify(*ts.tick, NoticeBackupFailed, notice.Warning, fmt.Sprintf("Backup %s to %s failed: %s.", x.policy, x.to, reason),
		notice.Field{Name: "policy", Value: x.policy}, notice.Field{Name: "target", Value: x.to}, notice.Field{Name: "reason", Value: reason})
}

// drop stops the run of a changed or deleted policy, and a continuous
// policy's shipping: their transfers go, their reservations freed, their
// egress charged. It gives the run's transfer stopped, if one was under
// way, whose couriers the policies send.
func (ts *transfers) drop(policy string) (stopped transfer, ok bool) {
	for k := len(*ts.list) - 1; k >= 0; k-- {
		if x := (*ts.list)[k]; x.policy == policy {
			if x.phase == transferMoving {
				stopped, ok = x, true
			}
			ts.end(k)
		}
	}
	return stopped, ok
}

// chargeEgress books what transfer x moved out of the cloud not yet
// charged: free within the month's first 100 GB, then at the egress price.
// @spec-link [[rule_egress_charged]]
func (ts *transfers) chargeEgress(x *transfer) {
	if x.egressKB <= 0 {
		return
	}
	gb := x.egressKB / kbPerGB
	x.egressKB = 0
	if _, charged, after := ledger.EgressCharge(gb, ts.book.egressUsed); charged == 0 {
		ts.book.egressUsed = after
		return
	}
	_, after, failures := ts.books.Ledger().Egress(*ts.tick, ts.fleet.ID(x.from), gb, ts.book.egressUsed)
	ts.book.egressUsed = after
	ts.books.AddCash(failures)
}

// leavesCloud tells whether transfer x moves data out of the cloud for a
// site.
// @spec-link [[rule_egress_charged]]
func (ts *transfers) leavesCloud(x *transfer) bool {
	return ts.hardware.Power().Place(x.from) == outside && ts.hardware.Power().Place(ts.est.targetBox(x.to)) != outside
}

// readStep is the class a transfer makes at its source: 1 MB reads in its
// I/O queue, with 2,000 ms of CPU per GB on a database; a server reads its
// image unqueued, spending its CPU; removable disks read unqueued; a
// restore's legs as the restores say.
func (ts *transfers) readStep(x *transfer) (pathStep, bool) {
	if x.phase == transferRestoring || x.phase == transferReplaying {
		return ts.asks.restoreRead(x)
	}
	if x.leg > 0 {
		if _, _, removable := registry.SplitRef(ts.policyWhere(x)[0], registry.WhereRemovable); removable {
			return pathStep{}, false
		}
	}
	return ts.ioStep(x.from)
}

// writeStep is the class a transfer makes at its target: 1 MB writes in
// its I/O queue; removable disks and a server's own disk write unqueued.
func (ts *transfers) writeStep(x *transfer) (pathStep, bool) {
	if x.phase == transferReplaying {
		return pathStep{}, false // the replay only reads the box's own I/O
	}
	if _, _, removable := registry.SplitRef(x.to, registry.WhereRemovable); removable {
		return pathStep{}, false
	}
	st, ok := ts.ioStep(ts.est.targetBox(x.to))
	if ok && st.IOOps == 0 {
		return pathStep{}, false
	}
	return st, ok
}

// ioStep is a transfer's single-step class at box i, called once per MB:
// its I/O when the box has a queue, its CPU when it has a processor.
func (ts *transfers) ioStep(i int) (pathStep, bool) {
	p := ts.fleet.Profile(i)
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
func (ts *transfers) policyWhere(x *transfer) []string {
	return (*ts.policies)[ts.policies.index(x.policy)].Set().Where
}

// ask asks each transfer's asked rate of its trees for the tick: the
// lowest of the rate it asks of its source (the throttle or the source
// disk's, for a further target the first target's), its line share, and
// its target's rate; a restore's leg and a standing transfer as their
// sources say. A line's rate is split equally among the transfers crossing
// it; a share one cannot use is not handed on.
// @spec-link [[specification_sim_transfers]]
// @spec-link [[rule_transfers_progress_tick_by_tick]]
// @spec-link [[rule_line_rate_for_bulk_transfers]]
func (ts *transfers) ask() {
	if len(*ts.list) == 0 {
		return
	}
	crossing := ts.book.crossingLines()
	for k := range *ts.list {
		x := &(*ts.list)[k]
		for _, l := range ts.lines(x.from, ts.est.targetBox(x.to)) {
			crossing[l]++
		}
	}
	for k := range *ts.list {
		x := &(*ts.list)[k]
		to := ts.est.targetBox(x.to)
		var asked float64
		if x.phase == transferRestoring || x.phase == transferReplaying {
			asked = ts.asks.restoreAsked(x, to, crossing)
		} else {
			asked = min(ts.readMBs(x), ts.est.writeMBs(x.to, to))
			for _, l := range ts.lines(x.from, to) {
				asked = min(asked, ts.lineRate(l)/float64(crossing[l]))
			}
		}
		switch {
		case x.phase == transferRestoring || x.phase == transferReplaying:
		case x.phase == transferShipping:
			asked = ts.asks.shipAsked(x, asked)
		case x.kb <= 0:
			asked = 0 // moved whole, it ends in the next tick's run phase
		}
		f := &ts.book.flows[k]
		f.asked = max(asked, 0)
		for _, h := range [...]handle{f.src, f.dst} {
			if h >= 0 {
				ts.traffic.Ask(h, f.asked)
			}
		}
	}
}

// readMBs is the rate transfer x asks of its source: for the first leg,
// the throttle or the source disk's mb_s, a dump's at most 100 GB/h; for a
// further one, the first target's rate.
func (ts *transfers) readMBs(x *transfer) float64 {
	if x.leg > 0 {
		w := ts.policyWhere(x)[0]
		return ts.est.writeMBs(w, ts.est.targetBox(w))
	}
	return askedMBs((*ts.policies)[ts.policies.index(x.policy)].Set(), ts.est.boxMBs(x.from))
}

// move moves each transfer, after the flow, by the lower of what its
// source's and its target's trees admitted of it this tick (its asked rate
// where it is unqueued), at most what it has left, counting what leaves the
// cloud; a standing transfer's KB shipped as shipping says. A transfer with
// nothing left to move ends in the next tick's run phase, so that the
// flow's layout stays the state's until then.
// @spec-link [[rule_transfers_progress_tick_by_tick]]
func (ts *transfers) move(t int64) error {
	for k := range *ts.list {
		x := &(*ts.list)[k]
		f := ts.book.flows[k]
		moved := f.asked
		for _, h := range [...]handle{f.src, f.dst} {
			if h >= 0 {
				moved = min(moved, ts.traffic.Result(h).Boxes[0].Admitted)
			}
		}
		moved = min(moved, x.kb/transferIOKB)
		ts.book.flows[k].moved = moved
		x.kb -= moved * transferIOKB
		if ts.leavesCloud(x) {
			x.egressKB += moved * transferIOKB
		}
		if !detmath.IsFinite(x.kb) {
			return detmath.CheckFinite(t, flow.Layer, fmt.Sprintf("transfer %d KB to move", x.seq), x.kb)
		}
	}
	return nil
}

// shippedKB is what standing transfer k shipped this tick, in KB, for the
// front to hand to the shipping; ok is false for a transfer that is not a
// standing one.
func (ts *transfers) shippedKB(k int) (x *transfer, kb float64, ok bool) {
	x = &(*ts.list)[k]
	if x.phase != transferShipping {
		return nil, 0, false
	}
	return x, ts.book.flows[k].moved * transferIOKB, true
}

// takeMoved ends, at t, the first transfer in the visiting order moved
// whole, and hands it back for its copy and its next leg; none when no
// transfer is.
func (ts *transfers) takeMoved(t int64) legOutcome {
	for k, x := range *ts.list {
		if x.phase == transferMoving && x.kb <= 0 {
			ts.end(k)
			return legOutcome{kind: outLegMoved, x: x, t: t}
		}
	}
	return legOutcome{}
}

// Hold adds, as a holder of the stored totals, each transfer's reservation
// at its target box.
func (ts *transfers) Hold(s disks.Stored) {
	for _, x := range *ts.list {
		if i, ok := ts.fleet.Index(x.to); ok {
			s.Add(i, x.reserved)
		}
	}
}
