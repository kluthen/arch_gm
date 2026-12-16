package sim

// A box's life (specs/versions/v0.5.2/master-spec.md §6.2): the one route by
// which a box changes state, one command per row of the box-state table, each
// with its guard and a new generation; the questions whether a box runs,
// serves and is reached; and what it owns for them, the boxes' recovery
// records and the cloud region's outage.
//
// @spec-link [[specification_sim_boxlife]]
// @spec-link [[specification_sim_boxes_state_route]]
// @spec-link [[specification_sim_recovery_record]]
// @spec-link [[req_box_states]]
// @spec-link [[rule_restoring_box_state]]
// @spec-link [[rule_encrypted_box_cannot_run]]
// @spec-link [[specification_sim_fact_routing]]

import (
	"fmt"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/site"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// The recovery in progress on a box, by its code in the encoding.
const (
	recoveryNone recoveryKind = iota
	recoveryImage
	recoveryReinstall
	recoveryKinds
)

// recoveryState is a box's recovery record: whether it is encrypted, the
// recovery in progress (none, an image restore or a reinstall), the state the
// box had before it, and, for a reinstall, the tick it started and the tick
// it ends.
type recoveryState struct {
	encrypted bool
	kind      recoveryKind
	before    registry.BoxState
	started   int64
	end       int64
}

// boxlife decides each box's state. It owns the recovery records, nil until a
// box is first encrypted or recovered, and the tick a cloud region's outage in
// progress ends, 0 for none. It holds, from build, the boxes, the site
// hardware and the disks, which it calls downward in a fixed order; nothing
// below calls it.
type boxlife struct {
	rec         []recoveryState
	regionUntil int64

	boxes *boxes.Fleet
	site  *site.Hardware
	disks *disks
}

// build hands boxlife what it calls.
func (l *boxlife) build(boxes *boxes.Fleet, site *site.Hardware, disks *disks) {
	l.boxes, l.site, l.disks = boxes, site, disks
}

// The commands, one per row of the table (MS v0.5.2 §6.2).

// change is a change by command or fault: box i, in any state but restoring,
// goes to c.To (down, restarting or resizing) from tick from, its boot ended,
// its queues emptied, a new generation, a completion due c.For later when
// c.For is above 0, and for a resize billed at c.Size from now. Whether it can
// run is not checked. player says the change is the player's own. It returns
// the completion's tick, −1 for none.
func (l *boxlife) change(i int, c registry.BoxChange, from int64, player bool) (pending int64) {
	l.site.EndBoot(i)
	if l.boxes.State(i) == registry.BoxRestoring {
		// A restoring box leaves it by its recovery's end or failure only
		// (MS v0.5 §15.5): never by a change.
		panic(fmt.Sprintf("sim: box %s: a change to %v while restoring", l.boxes.ID(i), c.To))
	}
	switch c.To {
	case registry.BoxDown, registry.BoxRestarting:
	case registry.BoxResizing:
		if c.Size == "" {
			panic(fmt.Sprintf("sim: box %s: a resize without a size", l.boxes.ID(i)))
		}
		l.boxes.Bill(i, c.Size)
	default:
		panic(fmt.Sprintf("sim: box %s: a change to %v", l.boxes.ID(i), c.To))
	}
	pending = -1
	if c.For > 0 {
		pending = from + clk.Seconds(c.For)
	}
	l.boxes.SetState(i, c.To)
	l.boxes.EmptyQueue(i)
	l.boxes.Await(i, player, pending)
	l.disks.dropIO(i)
	return pending
}

// complete is box i's completion at generation gen, at tick t: dropped
// unless it is due, its generation still the box's. The box, down for an
// auto-recovery, restarting or resizing, has its boot ended and comes up at
// the size it is billed at, its queues kept; one that cannot run goes down
// instead, by the row above. own says the completion ends the player's own
// restart or resize, kind which.
func (l *boxlife) complete(i int, gen, t int64) (kind string, own bool) {
	if !l.boxes.Due(i, gen, t) {
		return "", false
	}
	switch st := l.boxes.State(i); st {
	case registry.BoxDown, registry.BoxRestarting, registry.BoxResizing:
	default:
		panic(fmt.Sprintf("sim: box %s: a completion while %v", l.boxes.ID(i), st))
	}
	l.site.EndBoot(i)
	if !l.runs(i) {
		l.change(i, registry.BoxChange{To: registry.BoxDown}, t, false)
		return "", false
	}
	kind, own = l.boxes.Completion(i)
	l.boxes.SetState(i, registry.BoxUp)
	l.boxes.RunBilled(i)
	l.boxes.Await(i, false, -1)
	return kind, own
}

// startRecovery is a recovery's start: box i, in any state but restoring,
// is restoring, its queues emptied, a new generation; its boot is not ended
// and whether it can run is not checked.
func (l *boxlife) startRecovery(i int) {
	if st := l.boxes.State(i); st == registry.BoxRestoring {
		panic(fmt.Sprintf("sim: box %s: a recovery starts while %v", l.boxes.ID(i), st))
	}
	l.boxes.SetState(i, registry.BoxRestoring)
	l.boxes.EmptyQueue(i)
	l.boxes.Await(i, false, -1)
	l.disks.dropIO(i)
}

// endRecovery is a recovery's end: box i, restoring, goes to state to (down,
// or the state it had before), its queues emptied, a new generation; a box
// that would be up and cannot run is down.
func (l *boxlife) endRecovery(i int, to registry.BoxState) {
	if st := l.boxes.State(i); st != registry.BoxRestoring {
		panic(fmt.Sprintf("sim: box %s: a recovery ends while %v", l.boxes.ID(i), st))
	}
	if to == registry.BoxUp && !l.runs(i) {
		to = registry.BoxDown
	}
	l.boxes.SetState(i, to)
	l.boxes.EmptyQueue(i)
	l.boxes.Await(i, false, -1)
	l.disks.dropIO(i)
}

// endDataRestore is a data restore's end: box i, restoring, is up with a new
// generation. Its queues are not emptied and whether it can run is not
// checked: today's behaviour, kept and named.
func (l *boxlife) endDataRestore(i int) {
	if st := l.boxes.State(i); st != registry.BoxRestoring {
		panic(fmt.Sprintf("sim: box %s: a data restore ends while %v", l.boxes.ID(i), st))
	}
	l.boxes.SetState(i, registry.BoxUp)
	l.boxes.Await(i, false, -1)
}

// settled is what settle returns for the coordinator to hand on: nothing, or
// one of two things a box's change means for another receiver (facts.go's
// table of returns).
type settled uint8

const (
	// settledNothing is nothing to hand on.
	settledNothing settled = iota
	// settledRestoringChanged is "a restoring box changed", for durability to
	// judge.
	settledRestoringChanged
	// settledSwapBooted is "the swap booted the box", for the site hardware to
	// mark the boot as the player's.
	settledSwapBooted
	settledKinds
)

// The site hardware's facts it receives (facts.go).

// settle brings box i in line with its hardware at tick t, its equipment
// changed: a restoring box is durability's to judge, returned as "a restoring
// box changed"; else down, with no return, when it can no
// longer run and is not down already; booting (restarting for its boot time)
// when it was down for want of a power supply, unpowered, and now can run,
// which, the player's own swap having made the change, returns "the swap
// booted the box".
func (l *boxlife) settle(i int, unpowered, swap bool, t int64) settled {
	switch st := l.boxes.State(i); {
	case st == registry.BoxRestoring:
		return settledRestoringChanged
	case !l.runs(i):
		if st != registry.BoxDown {
			l.change(i, registry.BoxChange{To: registry.BoxDown}, t, false)
		}
	case unpowered && st == registry.BoxDown:
		l.change(i, registry.BoxChange{To: registry.BoxRestarting, For: l.boxes.BootTime(i)}, t, false)
		if swap {
			return settledSwapBooted
		}
	}
	return settledNothing
}

// powerBack boots box i at tick t, its site's power back: restarting for its
// boot time unless it is up, restoring or encrypted.
func (l *boxlife) powerBack(i int, t int64) {
	if st := l.boxes.State(i); st == registry.BoxUp || st == registry.BoxRestoring || l.encrypted(i) {
		return
	}
	l.change(i, registry.BoxChange{To: registry.BoxRestarting, For: l.boxes.BootTime(i)}, t, false)
}

// reinstallEnded boots box i at tick t, its array's reinstall ended, when it
// is down and can run, and tells the site hardware when the boot ends: the
// reinstall's last step.
func (l *boxlife) reinstallEnded(i int, t int64) {
	if l.boxes.State(i) != registry.BoxDown || !l.runs(i) {
		return
	}
	l.site.AwaitBoot(i, l.change(i, registry.BoxChange{To: registry.BoxRestarting, For: l.boxes.BootTime(i)}, t, false))
}

// The questions.

// runs tells whether box i can run: an encrypted box never can, tested
// before the rest; then the hardware's say, always for a box with no site.
func (l *boxlife) runs(i int) bool {
	if l.encrypted(i) {
		return false
	}
	return l.site.Runs(i)
}

// serves tells whether box i serves this tick: up and reached by one of its
// callers.
func (l *boxlife) serves(i int) bool {
	return l.boxes.State(i) == registry.BoxUp && l.reachedByCallers(i)
}

// flowServes tells whether box i is in the flow's service this tick: it
// serves, or it is restoring, serving only the restore's classes (MS v0.5
// §15.5; the others are marked unreached).
func (l *boxlife) flowServes(i int) bool {
	st := l.boxes.State(i)
	return (st == registry.BoxUp || st == registry.BoxRestoring) && l.reachedByCallers(i)
}

// reachedByCallers tells whether one of box i's callers reaches it, or it
// has none: no region outage cuts it off, and the hardware's reach flag.
func (l *boxlife) reachedByCallers(i int) bool {
	if l.regionBlocks(i) {
		return false
	}
	return l.site.Reached(i)
}

// regionBlocks tells whether a region outage in progress cuts box i off: a
// box with no site, in the cloud.
func (l *boxlife) regionBlocks(i int) bool { return l.regionUntil > 0 && l.site.Place(i) == outside }

// hasPower tells whether box i has its power: a box with no site always; a
// site box with its site on and a working power supply. A restoring box is
// judged by it alone (MS v0.5 §15.5).
func (l *boxlife) hasPower(i int) bool {
	return !l.site.SiteBox(i) || (l.site.SitePowered(i) && l.site.Powered(i))
}

// PlayerReaches tells whether the player reaches box i, its metrics and a
// remote action: not while a region outage cuts it off; then the hardware's
// say. It answers the site hardware's Reacher.
func (l *boxlife) PlayerReaches(i int) bool {
	return !l.regionBlocks(i) && l.site.PlayerReaches(i)
}

// encrypted tells whether box i is encrypted: it cannot run.
func (l *boxlife) encrypted(i int) bool { return l.rec != nil && l.rec[i].encrypted }

// The recovery records.

// record is box i's recovery record, made on first use.
func (l *boxlife) record(i int) *recoveryState {
	if l.rec == nil {
		l.rec = make([]recoveryState, l.boxes.Count())
	}
	return &l.rec[i]
}

// encrypt marks box i encrypted, and tells whether it already was.
func (l *boxlife) encrypt(i int) (was bool) {
	r := l.record(i)
	was, r.encrypted = r.encrypted, true
	return was
}

// Recovery is the recovery in progress on box i.
func (l *boxlife) Recovery(i int) recoveryKind {
	if l.rec == nil {
		return recoveryNone
	}
	return l.rec[i].kind
}

// RegionUntil is the tick the cloud region's outage in progress ends, 0 for
// none.
func (l *boxlife) RegionUntil() int64 { return l.regionUntil }

// reinstalling tells whether a reinstall of the restore button runs on box i.
func (l *boxlife) reinstalling(i int) bool { return l.Recovery(i) == recoveryReinstall }

// anyReinstall tells whether a reinstall runs on some box: the tick's
// recovery phase has work.
func (l *boxlife) anyReinstall() bool {
	for i := range l.rec {
		if l.rec[i].kind == recoveryReinstall {
			return true
		}
	}
	return false
}

// reinstallDue tells whether the reinstall on box i ends at t: its time has
// passed.
func (l *boxlife) reinstallDue(i int, t int64) bool {
	return l.reinstalling(i) && t >= l.rec[i].end
}

// reinstallSpan is the tick the reinstall on box i started and the tick it
// ends; zero without one.
func (l *boxlife) reinstallSpan(i int) (started, end int64) {
	if l.rec == nil {
		return 0, 0
	}
	return l.rec[i].started, l.rec[i].end
}

// beginReinstall records the reinstall of box i, from t to end, with the
// state the box has, and starts its recovery.
func (l *boxlife) beginReinstall(i int, t, end int64) {
	r := l.record(i)
	r.kind, r.before, r.started, r.end = recoveryReinstall, l.boxes.State(i), t, end
	l.startRecovery(i)
}

// beginImage records the image restore of box i, started at t, with the
// state the box has; its restore starts the recovery.
func (l *boxlife) beginImage(i int, t int64) {
	r := l.record(i)
	r.kind, r.before, r.started, r.end = recoveryImage, l.boxes.State(i), t, 0
}

// recovered ends box i's recovery that succeeded: none in progress, the
// encryption cleared.
func (l *boxlife) recovered(i int) {
	r := l.record(i)
	r.kind, r.encrypted = recoveryNone, false
}

// abandon ends box i's recovery that failed: none in progress; before is the
// state the box had before it.
func (l *boxlife) abandon(i int) (before registry.BoxState) {
	r := l.record(i)
	r.kind = recoveryNone
	return r.before
}

// The cloud region's outage.

// startRegionOutage makes a region outage last until end, and tells whether
// that lengthens the one in progress, or starts one.
func (l *boxlife) startRegionOutage(end int64) bool {
	if end <= l.regionUntil {
		return false
	}
	l.regionUntil = end
	return true
}

// endRegionOutage ends, at t, a region outage whose time has passed, and
// tells whether it did.
func (l *boxlife) endRegionOutage(t int64) bool {
	if l.regionUntil == 0 || t < l.regionUntil {
		return false
	}
	l.regionUntil = 0
	return true
}

// boxlife's parts of the durability section (MS v0.5.2 §11.2).

// encodeRegion writes the region outage's end tick, 0 for none.
func (l *boxlife) encodeRegion(e *encoder) { e.Int(l.regionUntil) }

// decodeRegion reads what encodeRegion writes, refusing a negative tick.
func (l *boxlife) decodeRegion(d *decoder) {
	l.regionUntil = d.Int()
	if d.Err() == nil && l.regionUntil < 0 {
		d.Fail("durability: a region outage ends at tick %d", l.regionUntil)
	}
}

// encodeRecovery writes the recovery group, the durability section's last:
// per box in scenario order, whether it is encrypted and the recovery in
// progress; for one, the state the box had before, and for a reinstall its
// start and end.
func (l *boxlife) encodeRecovery(e *encoder) {
	for i := range l.boxes.Count() {
		var r recoveryState
		if l.rec != nil {
			r = l.rec[i]
		}
		e.Bool(r.encrypted)
		e.Byte(uint8(r.kind))
		if r.kind != recoveryNone {
			e.Byte(boxes.StateCode(r.before))
		}
		if r.kind == recoveryReinstall {
			e.Int(r.started)
			e.Int(r.end)
		}
	}
}

// decodeRecovery reads what encodeRecovery writes, refusing a kind or a
// state out of range, a recovery on a box that has no image (hasImage), a
// recovery that begins from a state other than down, and a reinstall that
// ends before it starts.
func (l *boxlife) decodeRecovery(d *decoder, hasImage func(i int) bool) {
	l.rec = make([]recoveryState, l.boxes.Count())
	for i := range l.rec {
		r := &l.rec[i]
		r.encrypted = d.Bool()
		r.kind = recoveryKind(d.Enum(uint8(recoveryKinds), "recovery"))
		if r.kind != recoveryNone {
			r.before = registry.BoxUp + registry.BoxState(d.Enum(boxes.StateCode(registry.BoxRestoring)+1, "box state"))
		}
		if r.kind == recoveryReinstall {
			r.started, r.end = d.Int(), d.Int()
		}
		switch {
		case d.Err() != nil:
			return
		case r.kind != recoveryNone && !hasImage(i):
			d.Fail("durability: box %s has a recovery and no image", l.boxes.ID(i))
		case r.kind != recoveryNone && r.before != registry.BoxDown:
			d.Fail("durability: the recovery of box %s begins from %s, not down", l.boxes.ID(i), r.before)
		case r.kind == recoveryReinstall && (r.started < 0 || r.end < r.started):
			d.Fail("durability: the reinstall of box %s ends before it starts", l.boxes.ID(i))
		}
	}
}
