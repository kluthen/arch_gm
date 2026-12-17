package durability

// The restore button's data restores and restore tests (MS v0.5 §15, §16),
// the restores (MS v0.5.2 §8: runs a restore from start to outcome): one
// record per box, its phases in order (start, fetch, copy, log, replay),
// the copy and the replay moving through transfers of their own, a full or
// point-in-time restore putting its box restoring, which serves only the
// restore's classes. What can be restored and why not, and the planning of
// a restore's time and way, are the restore choices' (restore_choices.go).
//
// @spec-link [[specification_sim_restore]]
// @spec-link [[specification_sim_restore_description]]
// @spec-link [[rule_restore_button]]
// @spec-link [[rule_restore_modes]]
// @spec-link [[rule_restore_phases_and_time]]
// @spec-link [[rule_restore_outcomes]]
// @spec-link [[rule_restore_test]]
// @spec-link [[rule_restoring_box_state]]
// @spec-link [[rule_unusable_copy_fails_restore_at_end]]
// @spec-link [[rule_backup_notices]]

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/sim/notice"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// The restore notices (MS v0.5 §21.4).
const (
	NoticeTestFinished    notice.Kind = "test_finished"
	NoticeRestoreStarted  notice.Kind = "restore_started"
	NoticeRestorePaused   notice.Kind = "restore_paused"
	NoticeRestoreResumed  notice.Kind = "restore_resumed"
	NoticeRestoreFinished notice.Kind = "restore_finished"
	NoticeRestoreFailed   notice.Kind = "restore_failed"
)

// The reasons a restore fails (MS v0.5 §21.4).
const (
	reasonCopyUnusable = "copy_unusable"
	reasonPowerLost    = "power_lost"
	reasonArrayLost    = "array_lost"

	reasonRegionOutage = "region_outage"
)

// The restore's fixed times: a start of 30 minutes, 45 untested.
const restoreStartProved = 30 * 60

// The restore modes, by their codes.
const (
	restoreFull restoreMode = iota
	restorePartial
	restorePointInTime
	restoreModes
)

var restoreModeNames = []string{registry.ModeFull, registry.ModePartial, registry.ModePointInTime}

// The phases of a restore, in order: the start, the fetch of a carried
// disk, the copy of the copy, a point in time's log segments, then its
// replay.
const (
	restoreStarting restorePhase = iota
	restoreFetching
	restoreCopying
	restoreLogging
	restoreReplaying
	restorePhases
)

// maxOutcomes is how many restore outcomes the game keeps.
const maxOutcomes = 64

// restoreState is one restore or test, kept per box: the box it restores
// into and the box whose data it is (the same, unless a test); its data, mode,
// copy (its policy, target and point, the full copy a point in time reads
// first) and, for a point in time, the log's target and the chosen time;
// the share it covers; the GB its copy and its log move; whether the copy
// was proved, is usable (hidden) and is a dump's; the removable disk it
// reads (the part's index, −1 for none); the tick it started and the loss it
// answers (the same, with no loss told); the data's size then; its phase,
// the start's end tick, and whether its copy is paused.
type restoreState struct {
	box, src int
	test     bool
	image    bool
	data     int
	mode     restoreMode
	policy   string
	from     string
	logFrom  string
	point    int64
	at       int64
	share    float64
	copyGB   float64
	logGB    float64
	proved   bool
	usable   bool
	dump     bool
	disk     int
	started  int64
	lossAt   int64
	sizeGB   float64
	phase    restorePhase
	end      int64
	paused   bool
}

// restoreOutcome is what a restore made when it ended (MS v0.5 §15.3): its
// tick, data (image.<box> for an image restore), mode, whether it was a test and whether it succeeded, its
// achieved RPO in seconds and in GB, its achieved RTO in seconds.
type restoreOutcome struct {
	tick   int64
	data   string
	mode   restoreMode
	test   bool
	ok     bool
	rpo    int64
	rpoGB  float64
	rto    int64
	policy string
	from   string
	at     int64
}

// RestoreOutcome is a restore's outcome as the result and the validator
// report it.
type RestoreOutcome struct {
	Tick      int64
	Data      string
	Mode      string
	Policy    string
	From      string
	At        int64
	Test      bool
	Succeeded bool
	RPOSecs   int64
	RPOGB     float64
	RTOSecs   int64
}

// restoreAsks are what the restores and the restore choices ask of what they
// do not hold, answered by the front (frontAsks, MS v0.5.2 §8): the
// recovery's reads (whether a box has an image, is down for a lost array or
// encryption, needs a disk swapped, and a reinstall's view) and a site box's
// console (the coordinator's); and the writes: an action failed (the
// coordinator's), a reinstall begun, a box entering and leaving restoring
// and booting after its recovery; the losses a restore covers, uncovers and
// settles, and a broken backup revealed, each handed the restore's
// description (lossCover), never its record.
type restoreAsks interface {
	hasImage(i int) bool
	downForRecovery(i int) bool
	needsSwap(i int) bool
	ConsoleAnswers(i int) bool
	reinstallView(i int) RestoreView
	ActionFailed(kind string, i int, reason string)
	beginReinstall(i int, t int64)
	enterRestoring(i int)
	leaveRestoring(i int, to registry.BoxState)
	bootAfterRecovery(i int)
	cover(c lossCover)
	uncover(c lossCover)
	coverLosses(c lossCover, rpo, rto int64)
	revealBroken(what string)
}

// restores run a restore from start to outcome (MS v0.5.2 §8): the restores
// and tests in progress and the outcomes, their records; the policies',
// copies', logs' and transfers' records they read and the transfers' book; the
// restore choices, the transfers, the estimates and the media they call;
// the stored totals' holders; their asks; and the clock, the tick, the
// boxes, the disks, the site hardware, the boxes' life and the outbox.
type restores struct {
	list      *[]restoreState
	outcomes  *[]restoreOutcome
	policies  *policyList
	copies    *copyList
	ships     *shipList
	moving    *transferList
	book      *transferBook
	choices   *restoreChoices
	transfers *transfers
	estimates *estimates
	media     *media
	holders   *holders
	asks      restoreAsks
	clock     *clock
	tick      *int64
	fleet     *boxes.Fleet
	disk      *disks.Disks
	hardware  *site.Hardware
	boxlife   *boxlife.Boxlife
	outbox    *noticeOutbox
}

// bind hands the restores their records and those they read in dur, the
// types they call, the holders, their asks and the lower things they read.
func (rs *restores) bind(lo Lower, dur *records, cs *restoreChoices, ts *transfers, es *estimates, m *media, h *holders,
	asks restoreAsks) {
	*rs = restores{list: &dur.restores, outcomes: &dur.outcomes, policies: &dur.policies, copies: &dur.copies, ships: &dur.ships,
		moving: &dur.transfers, book: &dur.book, choices: cs, transfers: ts, estimates: es, media: m, holders: h, asks: asks, clock: lo.Clock, tick: lo.Tick,
		fleet: lo.Fleet, disk: lo.Disk, hardware: lo.Hardware, boxlife: lo.Boxlife, outbox: lo.Outbox}
}

// results are the outcomes of the restores and tests that ended, the last
// 64, oldest first.
func (rs *restores) results() []RestoreOutcome {
	out := make([]RestoreOutcome, len(*rs.outcomes))
	for k, o := range *rs.outcomes {
		out[k] = RestoreOutcome{Tick: o.tick, Data: o.data, Mode: restoreModeNames[o.mode], Policy: o.policy, From: o.from, At: o.at, Test: o.test,
			Succeeded: o.ok, RPOSecs: o.rpo, RPOGB: o.rpoGB, RTOSecs: o.rto}
	}
	return out
}

// at is the index of the restore into box i, −1 for none.
func (rs *restores) at(i int) int {
	return slices.IndexFunc(*rs.list, func(r restoreState) bool { return r.box == i })
}

// running tells whether a restore, a test, an image restore or a reinstall
// runs on box i.
func (rs *restores) running(i int) bool { return rs.at(i) >= 0 || rs.boxlife.Reinstalling(i) }

// imageAt tells whether the restore into box i is an image restore; false
// with none.
func (rs *restores) imageAt(i int) bool {
	k := rs.at(i)
	return k >= 0 && (*rs.list)[k].image
}

// restoringAt tells whether the restore into box i puts it restoring: a full
// or a point-in-time restore, not a test; false with none.
func (rs *restores) restoringAt(i int) bool {
	k := rs.at(i)
	return k >= 0 && (*rs.list)[k].restoring()
}

// subject is what restore r restores: the data's id, or image.<box> for an
// image restore.
func (rs *restores) subject(r *restoreState) string {
	if r.image {
		return registry.WhatImage + rs.fleet.ID(r.src)
	}
	return rs.disk.DataID(r.data)
}

// what is subject as the notices and the view name it: data.<id> or
// image.<box>.
func (rs *restores) what(r *restoreState) string {
	if r.image {
		return rs.subject(r)
	}
	return registry.WhatData + rs.subject(r)
}

// imageFits tells whether restore r names what it can: data its box holds,
// or an image restore that is a full, whole restore of the box's own image.
func (r *restoreState) imageFits() bool {
	if !r.image {
		return r.data >= 0
	}
	return !r.test && r.mode == restoreFull && r.share == 1 && r.logGB == 0 && r.box == r.src
}

// restoring tells whether box i is restoring: a full or a point-in-time
// restore into it, not a test.
func (r *restoreState) restoring() bool { return !r.test && r.mode != restorePartial }

// lossCover is restore r as the losses read it: its data, its copy's point,
// whether it is partial, and none for a test or an image restore.
func (r *restoreState) lossCover() lossCover {
	return lossCover{Data: r.data, At: r.at, Partial: r.mode == restorePartial, None: r.test || r.image}
}

// describe is restore r as planning reads it (restorePlan), its current
// phase's transfer left out.
func (r *restoreState) describe() restorePlan {
	return restorePlan{Box: r.box, Phase: r.phase, End: r.end, Disk: r.disk, Proved: r.proved, Dump: r.dump, Mode: r.mode,
		From: r.from, LogFrom: r.logFrom, CopyGB: r.copyGB, LogGB: r.logGB}
}

// fitsTransfer tells whether restore r, whose box is dest, is in the phase
// transfer x, read from box from, belongs to.
func (r *restoreState) fitsTransfer(x transfer, from, dest int) bool {
	if x.Phase() == transferReplaying {
		return r.phase == restoreReplaying && from == dest
	}
	return r.phase == restoreCopying || r.phase == restoreLogging
}

// RestoreView is a restore in progress as the player sees it: the box, what,
// its mode, whether a test, its phase and its progress share of the copy.
type RestoreView struct {
	Box, What, Mode, Phase string
	// Policy, From and At name the copy the restore reads: its policy, its
	// target and its point in time; empty (At zero) for a reinstall.
	Policy, From string
	At           time.Time
	Test         bool
	Progress     float64
	Paused       bool
	// ExpectedEnd is the tick the restore is expected to end at, worked out
	// on each read (MS v0.5 §15.4); −1 when not known: a phase still to run
	// has no rate.
	ExpectedEnd int64
}

var restorePhaseNames = []string{"start", "fetch", "copy", "log", "replay"}

// views are the restores, tests, image restores and reinstalls in progress,
// in box order.
func (rs *restores) views() []RestoreView {
	out := make([]RestoreView, 0, len(*rs.list))
	for i := range rs.fleet.Count() {
		if rs.boxlife.Reinstalling(i) {
			out = append(out, rs.asks.reinstallView(i))
		}
		if k := rs.at(i); k >= 0 {
			out = append(out, rs.view(&(*rs.list)[k]))
		}
	}
	return out
}

// view is restore r as the player sees it.
func (rs *restores) view(r *restoreState) RestoreView {
	p := 0.0
	if r.phase >= restoreCopying {
		p = 1
		if x := rs.transferAt(r.box); x >= 0 {
			if t := &(*rs.moving)[x]; t.GB() > 0 {
				p = 1 - t.KB()/(t.GB()*kbPerGB)
			}
		}
	}
	return RestoreView{Box: rs.fleet.ID(r.box), What: rs.what(r), Mode: restoreModeNames[r.mode],
		Phase: restorePhaseNames[r.phase], Policy: r.policy, From: r.from, At: rs.clock.Instant(r.at), Test: r.test, Progress: p, Paused: r.paused, ExpectedEnd: rs.expectedEnd(r)}
}

// transferAt is the index of the transfer moving the restore into box i, −1
// for none.
func (rs *restores) transferAt(i int) int {
	return slices.IndexFunc(*rs.moving, func(x transfer) bool {
		return (x.Phase() == transferRestoring || x.Phase() == transferReplaying) && indexOfBox(rs.fleet, x.To()) == i
	})
}

// expectedEnd is the tick restore r ends at, planned from its description
// and what its current phase's transfer still moves.
func (rs *restores) expectedEnd(r *restoreState) int64 {
	p := r.describe()
	if x := rs.transferAt(r.box); x >= 0 {
		p.Left, p.Moving = (*rs.moving)[x].KB()/kbPerGB, true
	}
	return rs.choices.expectedEnd(p)
}

// check is the refusal of a restore of the checked parameters p on box i,
// nil when it is accepted: its parameters first (invalid_params), then the
// state's.
func (rs *restores) check(i int, p registry.Block) *registry.Refusal {
	req, refuse := rs.choices.read(i, p)
	if refuse != nil {
		return refuse
	}
	busy := rs.running(req.dest(i))
	if req.Reinstall {
		return rs.choices.refusal(i, req, 0, busy)
	}
	_, refuse = rs.plan(i, req, *rs.tick, busy)
	return refuse
}

// start starts the restore the checked parameters name, applied in the
// queue phase: what changed since it was accepted fails the action, the
// copy gone as copy_gone.
func (rs *restores) start(kind string, i int, p registry.Block) {
	req, refuse := rs.choices.read(i, p)
	var r restoreState
	switch {
	case refuse != nil:
	case req.Reinstall:
		refuse = rs.choices.refusal(i, req, 0, rs.running(req.dest(i)))
	default:
		r, refuse = rs.plan(i, req, *rs.tick, rs.running(req.dest(i)))
	}
	switch {
	case refuse == nil && (req.Image || req.Reinstall) && rs.hardware.SiteBox(i) && !rs.asks.ConsoleAnswers(i):
		// From afar a site box's recovery needs its console, as rebuild_array
		// does (MS v0.5 §15.4); a cloud box needs none.
		rs.asks.ActionFailed(kind, i, registry.ReasonUnreachable)
	case refuse == nil && req.Image && rs.asks.needsSwap(i):
		// What a lost array needs is hidden state: the outcome, as for
		// rebuild_array, never the precondition.
		rs.asks.ActionFailed(kind, i, registry.ReasonNoReplacement)
	case refuse == nil && req.Reinstall:
		rs.asks.beginReinstall(i, *rs.tick)
	case refuse == nil:
		rs.begin(r)
	default:
		reason := refuse.Code
		switch {
		case reason == registry.RefusalInvalidParams && req.Image && refuse.Param == registry.RestoreWhat:
			reason = registry.ReasonArrayOK
		case reason == registry.RefusalInvalidParams:
			reason = registry.ReasonCopyGone
		}
		rs.asks.ActionFailed(kind, i, reason)
	}
}

// plan makes the record of the restore of the request on box i, started at
// tick t, from what the restore choices find and size, or their refusal; busy tells that a restore, a test or a reinstall runs on the box
// it restores into.
func (rs *restores) plan(i int, req restoreReq, t int64, busy bool) (restoreState, *registry.Refusal) {
	c := (*rs.copies)[req.Copy]
	set := (*rs.policies)[rs.policies.index(c.Policy())].Set()
	r := restoreState{box: i, src: i, test: req.Into >= 0, image: req.Image, data: req.Data, mode: req.Mode, policy: c.Policy(), from: c.Target(),
		point: c.Point(), at: c.Point(), share: 1, proved: c.Test() == copyProved, usable: c.Usable(), dump: set.Method == registry.MethodDump,
		disk: -1, started: t, lossAt: t, phase: restoreStarting}
	if r.image {
		r.sizeGB = rs.estimates.imageGB(i)
	} else {
		r.sizeGB = rs.disk.DataGB(req.Data)
	}
	if r.test {
		r.box = req.Into
	}
	r.copyGB = rs.choices.chainGB(c)
	r.usable = rs.choices.chainUsable(c)
	switch req.Mode {
	case restorePartial:
		at, share, ok := rs.choices.toldLoss(req.Data, c.Point())
		if !ok {
			return r, invalidRestore(registry.RestoreMode, "partial offers only a data with a lost share you were told of, which the copy predates")
		}
		r.lossAt, r.share = at, share
		r.copyGB *= share
	case restorePointInTime:
		s := &(*rs.ships)[req.Continuous]
		r.at, r.logFrom = req.At, (*rs.policies)[rs.policies.index(req.Policy)].Set().Where[0]
		r.copyGB = c.GB()
		r.logGB = rs.choices.logKBBetween(s, c.Point(), req.At) / kbPerGB
		r.usable = r.usable && c.Usable() && !slices.ContainsFunc(s.Broken(), func(b [2]int64) bool { return b[0] <= req.At && b[1] >= c.Point() })
	}
	if refuse := rs.choices.refusal(i, req, r.copyGB+r.logGB, busy); refuse != nil {
		return r, refuse
	}
	r.end = t + restoreStartProved
	if !r.proved {
		r.end = t + restoreStartUntested
	}
	if _, _, removable := registry.SplitRef(r.from, registry.WhereRemovable); removable {
		r.disk = rs.choices.copyDisk(c)
	}
	return r, nil
}

// begin starts restore r: the box restoring, unless a partial restore or a
// test, and said so.
func (rs *restores) begin(r restoreState) {
	k, _ := slices.BinarySearchFunc(*rs.list, r.box, func(o restoreState, box int) int { return o.box - box })
	*rs.list = slices.Insert(*rs.list, k, r)
	if r.image {
		rs.boxlife.BeginImage(r.box, r.started)
	}
	if r.restoring() {
		rs.asks.enterRestoring(r.box)
	}
	rs.asks.cover((*rs.list)[k].lossCover())
	rs.holders.ask()
	end := rs.expectedEnd(&(*rs.list)[k])
	what := rs.what(&r)
	endText, endField := "its end is not known yet", "none"
	if end >= 0 {
		endField = registry.InstantText(rs.clock.Instant(end))
		endText = "it ends about " + endField
	}
	text := fmt.Sprintf("Restore of %s into %s started; %s.", what, rs.fleet.ID(r.box), endText)
	if r.test {
		text = fmt.Sprintf("Restore test of %s into %s started; %s.", what, rs.fleet.ID(r.box), endText)
	}
	fields := []notice.Field{{Name: "box", Value: rs.fleet.ID(r.box)}, {Name: "what", Value: what}, {Name: "mode", Value: restoreModeNames[r.mode]}, {Name: "policy", Value: r.policy},
		{Name: "from", Value: r.from}, {Name: "at", Value: registry.InstantText(rs.clock.Instant(r.at))}, {Name: "test", Value: strconv.FormatBool(r.test)},
		{Name: "expected_end", Value: endField}}
	rs.outbox.Notify(*rs.tick, NoticeRestoreStarted, notice.Info, text, fields...)
}

// phase advances, at t, each restore whose phase has ended: the start into
// the fetch of a carried disk or the copy; the fetch when the disk is back;
// a copy, a log or a replay moved whole into the next phase, the last one
// ending the restore.
func (rs *restores) phase(t int64) {
	for k := 0; k < len(*rs.list); {
		r := &(*rs.list)[k]
		n := len(*rs.list)
		switch r.phase {
		case restoreStarting:
			if t >= r.end {
				rs.enterFetch(r, t)
			}
		case restoreFetching:
			rs.fetching(r, t)
		default:
			if x := rs.transferAt(r.box); x >= 0 && (*rs.moving)[x].KB() <= 0 {
				rs.transfers.end(x)
				rs.nextPhase(r, t)
			}
		}
		if len(*rs.list) < n {
			k = 0
			continue
		}
		k++
	}
}

// enterFetch moves restore r from its start to the fetch of its carried
// disk, or to its copy when it needs none.
func (rs *restores) enterFetch(r *restoreState, t int64) {
	r.phase = restoreFetching
	rs.fetching(r, t)
}

// fetching sends a courier for the carried disk the restore reads, once,
// and moves it to its copy when the disk is in its box.
func (rs *restores) fetching(r *restoreState, t int64) {
	if r.disk >= 0 {
		m := rs.media.at(r.disk)
		switch {
		case !m.home() && m.To() == noTrip:
			rs.media.sendCourier(r.disk, -1, t)
			return
		case !m.home():
			return
		}
	}
	r.phase = restoreCopying - 1
	rs.nextPhase(r, t)
}

// nextPhase moves restore r on from a finished phase: a point in time's log
// after the copy, its replay after the log, a phase with nothing to move
// skipped, and the end after the last.
func (rs *restores) nextPhase(r *restoreState, t int64) {
	for {
		r.phase++
		switch {
		case r.phase == restoreCopying && r.copyGB > 0:
			rs.startLeg(r, rs.estimates.targetBox(r.from), transferRestoring, r.copyGB, t)
			return
		case r.phase == restoreLogging && r.mode == restorePointInTime && r.logGB > 0:
			rs.startLeg(r, rs.estimates.targetBox(r.logFrom), transferRestoring, r.logGB, t)
			return
		case r.phase == restoreReplaying && r.mode == restorePointInTime && r.logGB > 0:
			rs.startLeg(r, r.box, transferReplaying, r.logGB, t)
			return
		case r.phase >= restorePhases:
			rs.finish(r.box, t)
			return
		}
	}
}

// startLeg starts the transfer of restore r's phase: gb to move from box
// from into the restored box.
func (rs *restores) startLeg(r *restoreState, from int, phase transferPhase, gb float64, t int64) {
	x := restoreLeg(from, rs.fleet.ID(r.box), phase, gb, rs.what(r), r.point, r.usable, t)
	rs.book.number(&x)
	rs.transfers.insert(x)
	rs.holders.ask()
}

// way settles a restore's copy this tick: paused, said once, while a line
// on its way or the copy's target is down or unreachable; resumed, said,
// when the way is back. The replay is not paused by lines.
func (rs *restores) way(x *transfer, reason string) {
	r := &(*rs.list)[rs.at(indexOfBox(rs.fleet, x.To()))]
	if x.Phase() == transferReplaying {
		return
	}
	if reason == ReasonSourceDown {
		reason = ReasonUnreachable
	}
	box := rs.fleet.ID(r.box)
	switch {
	case reason != "" && !r.paused:
		r.paused = true
		rs.outbox.Notify(*rs.tick, NoticeRestorePaused, notice.Warning, fmt.Sprintf("The restore into %s is paused: %s.", box, reason),
			notice.Field{Name: "box", Value: box}, notice.Field{Name: "reason", Value: reason})
	case reason == "" && r.paused:
		r.paused = false
		rs.outbox.Notify(*rs.tick, NoticeRestoreResumed, notice.Info, fmt.Sprintf("The restore into %s carries on.", box), notice.Field{Name: "box", Value: box})
	}
}

// asked is the rate restore transfer x asks this tick, in MB/s: for the copy
// the lowest of the copy's target, its line share and the box, a dump's at
// most 15 GB/h; for the replay 100 MB/s; both divided by 1.5 for a copy not
// proved; none while paused.
func (rs *restores) asked(x *transfer, to int, crossing map[lineKey]int) float64 {
	r := &(*rs.list)[rs.at(to)]
	p := r.describe()
	var asked float64
	if x.Phase() == transferReplaying {
		asked = replayMBs
	} else {
		from := r.from
		if r.phase == restoreLogging {
			from = r.logFrom
		}
		asked = rs.choices.nominalMBs(p, from, to)
		src := rs.estimates.targetBox(from)
		for _, l := range rs.transfers.lines(src, to) {
			asked = min(asked, rs.transfers.lineRate(l)/float64(crossing[l]))
		}
	}
	if r.paused || x.KB() <= 0 {
		return 0
	}
	return asked / p.slowdown()
}

// read is the class a restore's transfer makes at its source: the replay
// reads the box's own I/O, a copy 1 MB reads at the target, a removable
// disk's unqueued.
func (rs *restores) read(x *transfer) (pathStep, bool) {
	if x.Phase() == transferReplaying {
		return rs.transfers.ioStep(x.From())
	}
	r := &(*rs.list)[rs.at(indexOfBox(rs.fleet, x.To()))]
	from := r.from
	if r.phase == restoreLogging {
		from = r.logFrom
	}
	if _, _, removable := registry.SplitRef(from, registry.WhereRemovable); removable {
		return pathStep{}, false
	}
	return rs.transfers.ioStep(x.From())
}

// finish ends the restore into box i at t: its outcome made and said, the
// box serving again, the data of a full or point-in-time restore the
// copy's, a test's copy proved or failed.
func (rs *restores) finish(i int, t int64) {
	k := rs.at(i)
	r := (*rs.list)[k]
	*rs.list = slices.Delete(*rs.list, k, k+1)
	rs.holders.ask()
	if r.image {
		rs.finishImage(r, t)
		return
	}
	o := restoreOutcome{tick: t, data: rs.subject(&r), mode: r.mode, test: r.test, ok: r.usable, policy: r.policy,
		from: r.from, at: r.at, rto: t - r.lossAt}
	if r.mode == restorePartial {
		o.rpo = r.lossAt - r.point
	} else {
		o.rpo = r.started - r.at
	}
	o.rpoGB = r.share * r.sizeGB
	if r.restoring() {
		rs.boxlife.EndDataRestore(r.box)
	}
	rs.settleCopy(r)
	if !r.usable {
		rs.asks.revealBroken(rs.protects(r.policy)) // a test or a restore met an unusable copy
		rs.asks.uncover(r.lossCover())
	}
	if r.usable && !r.test && r.mode != restorePartial {
		rs.disk.SetDataGB(r.data, r.copyGB+r.logGB) // the copy's size, plus the log replayed for a point in time
	}
	if r.usable {
		rs.asks.coverLosses(r.lossCover(), o.rpo, o.rto)
	}
	rs.addOutcome(o)
	rs.note(r, o, t)
}

// protects is what policy id protects, data.<id> or image.<box>.
func (rs *restores) protects(id string) string {
	if k := rs.policies.index(id); k >= 0 {
		return (*rs.policies)[k].Set().What
	}
	return ""
}

// settleCopy marks the copy restore r read proved by a test, or failed by
// a test or a restore that found it unusable.
func (rs *restores) settleCopy(r restoreState) {
	if c := slices.IndexFunc(*rs.copies, func(c copyState) bool {
		return c.Policy() == r.policy && c.Target() == r.from && c.Point() == r.point
	}); c >= 0 && r.test {
		rs.copies.setTest(c, copyProved)
		if !r.usable {
			rs.copies.setTest(c, copyFailed)
		}
	} else if c >= 0 && !r.usable {
		rs.copies.setTest(c, copyFailed)
	}
}

// note says how restore r ended at t: a test's finish, a copy found
// unusable, or a restore that ended well.
func (rs *restores) note(r restoreState, o restoreOutcome, t int64) {
	box, what := rs.fleet.ID(r.box), rs.what(&r)
	secs := t - r.started
	switch {
	case r.test:
		sev := notice.Info
		if !r.usable {
			sev = notice.Critical // a broken backup revealed must be told at once (D539)
		}
		rs.outbox.Notify(*rs.tick, NoticeTestFinished, sev, fmt.Sprintf("The restore test of %s into %s took %s: the copy is %s.", what, box,
			(timeSecs(secs)), map[bool]string{true: "usable", false: "unusable"}[r.usable]),
			notice.Field{Name: "policy", Value: r.policy}, notice.Field{Name: "from", Value: r.from}, notice.Field{Name: "at", Value: registry.InstantText(rs.clock.Instant(r.at))},
			notice.Field{Name: "box", Value: box}, notice.Field{Name: "usable", Value: strconv.FormatBool(r.usable)}, notice.Field{Name: "duration", Value: intText(secs)})
	case !r.usable:
		rs.outbox.Notify(*rs.tick, NoticeRestoreFailed, notice.Critical, fmt.Sprintf("The restore of %s into %s failed at its end: the copy is unusable.", what, box),
			notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "reason", Value: reasonCopyUnusable},
			notice.Field{Name: "policy", Value: r.policy}, notice.Field{Name: "from", Value: r.from}, notice.Field{Name: "at", Value: registry.InstantText(rs.clock.Instant(r.at))})
	default:
		rs.outbox.Notify(*rs.tick, NoticeRestoreFinished, notice.Info, fmt.Sprintf("The restore of %s into %s finished: RPO %s h (%s GB), RTO %s.", what, box,
			hoursText(o.rpo), gbRound(o.rpoGB), timeSecs(o.rto)),
			notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "mode", Value: restoreModeNames[r.mode]},
			notice.Field{Name: "rpo_hours", Value: hoursText(o.rpo)}, notice.Field{Name: "rpo_gb", Value: gbRound(o.rpoGB)}, notice.Field{Name: "rto", Value: intText(o.rto)})
	}
}

// gbRound is a size in GB to the hundredth, without a trailing zero.
func gbRound(gb float64) string { return strconv.FormatFloat(math.Round(gb*100)/100, 'f', -1, 64) }

// timeSecs is a duration in whole seconds, as hours and minutes.
func timeSecs(s int64) string {
	return fmt.Sprintf("%dh%02dm", s/calendar.SecondsPerHour, s%calendar.SecondsPerHour/calendar.SecondsPerMinute)
}

// hoursText is seconds as hours, to two decimals.
func hoursText(s int64) string {
	return strconv.FormatFloat(float64(s)/calendar.SecondsPerHour, 'f', 2, 64)
}

// addOutcome keeps an outcome, the oldest past 64 dropped.
func (rs *restores) addOutcome(o restoreOutcome) {
	*rs.outcomes = append(*rs.outcomes, o)
	if n := len(*rs.outcomes) - maxOutcomes; n > 0 {
		*rs.outcomes = slices.Delete(*rs.outcomes, 0, n)
	}
}

// abort fails the restore into box i by an event of §15.5 (power lost, its
// array lost, a region's outage): its transfer gone, the copy untouched,
// and said so. The box's state is left to the caller.
func (rs *restores) abort(i int, reason string) {
	k := rs.at(i)
	if k < 0 {
		return
	}
	r := (*rs.list)[k]
	if x := rs.transferAt(i); x >= 0 {
		rs.transfers.end(x)
	}
	*rs.list = slices.Delete(*rs.list, k, k+1)
	rs.asks.uncover(r.lossCover())
	rs.holders.ask()
	tick := *rs.tick
	box, what := rs.fleet.ID(i), rs.what(&r)
	rs.addOutcome(restoreOutcome{tick: tick, data: rs.subject(&r), mode: r.mode, test: r.test, rto: tick - r.lossAt,
		rpo: r.started - r.at, rpoGB: r.share * r.sizeGB, policy: r.policy, from: r.from, at: r.at})
	rs.outbox.Notify(tick, NoticeRestoreFailed, notice.Critical, fmt.Sprintf("The restore of %s into %s failed: %s.", what, box, reason),
		notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "reason", Value: reason},
		notice.Field{Name: "policy", Value: r.policy}, notice.Field{Name: "from", Value: r.from}, notice.Field{Name: "at", Value: registry.InstantText(rs.clock.Instant(r.at))})
}

// finishImage ends the image restore into box r.box at t, its restore record
// gone (MS v0.5 §15.5): a site box's array takes v0.4's reinstall effects,
// and if a member failed beyond its tolerance meanwhile, or the copy is
// unusable, the restore fails and the box is back in the state it had before;
// otherwise the encryption is cleared and the box boots when it can run.
func (rs *restores) finishImage(r restoreState, t int64) {
	i := r.box
	reason := ""
	switch {
	case !r.usable:
		reason = reasonCopyUnusable
	case rs.hardware.SiteBox(i):
		rs.hardware.RemakeArray(i)
		if rs.hardware.Reads().ArrayLost(i) {
			reason = reasonArrayLost
		}
	}
	rs.settleCopy(r)
	box, what := rs.fleet.ID(i), rs.what(&r)
	o := restoreOutcome{tick: t, data: rs.subject(&r), mode: r.mode, ok: reason == "", policy: r.policy, from: r.from, at: r.at, rto: t - r.lossAt,
		rpo: r.started - r.at, rpoGB: r.sizeGB}
	rs.addOutcome(o)
	if reason != "" {
		rs.asks.leaveRestoring(i, rs.boxlife.Abandon(i))
		rs.outbox.Notify(*rs.tick, NoticeRestoreFailed, notice.Critical, fmt.Sprintf("The restore of %s into %s failed at its end: %s.", what, box, reason),
			notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "reason", Value: reason},
			notice.Field{Name: "policy", Value: r.policy}, notice.Field{Name: "from", Value: r.from}, notice.Field{Name: "at", Value: registry.InstantText(rs.clock.Instant(r.at))})
		return
	}
	rs.boxlife.Recovered(i)
	rs.outbox.Notify(*rs.tick, NoticeRestoreFinished, notice.Info, fmt.Sprintf("The restore of %s into %s finished: RPO %s h (%s GB), RTO %s.", what, box,
		hoursText(o.rpo), gbRound(o.rpoGB), timeSecs(o.rto)),
		notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "mode", Value: restoreModeNames[r.mode]},
		notice.Field{Name: "rpo_hours", Value: hoursText(o.rpo)}, notice.Field{Name: "rpo_gb", Value: gbRound(o.rpoGB)}, notice.Field{Name: "rto", Value: intText(o.rto)})
	rs.asks.bootAfterRecovery(i)
}

// tests starts, at t, the restore test each policy with test_every is due
// for: of its latest copy, into its test box, a copy it cannot take
// skipped.
func (rs *restores) tests(t int64) {
	for k := range *rs.policies {
		p := &(*rs.policies)[k]
		every := clk.Seconds(p.Set().TestEvery)
		if every <= 0 || p.Set().TestInto == "" || ((rs.clock.Start()+t-p.Set().At)%every+every)%every != 0 {
			continue
		}
		into, ok := rs.fleet.Index(p.Set().TestInto)
		_, id, isData := registry.SplitRef(p.Set().What, registry.WhatData)
		if !ok || !isData {
			continue
		}
		copies := *rs.copies
		latest := -1
		for n, c := range copies {
			if c.Policy() == p.ID() && (latest < 0 || c.Point() >= copies[latest].Point()) {
				latest = n
			}
		}
		d := rs.disk.DataIndex(id)
		if latest < 0 || d < 0 {
			continue
		}
		c := copies[latest]
		req := restoreReq{Data: d, Mode: restoreFull, Policy: p.ID(), From: c.Target(), At: c.Point(), Copy: latest, Into: into, Continuous: -1}
		if r, refuse := rs.plan(rs.disk.DataBox(d), req, t, rs.running(into)); refuse == nil {
			rs.begin(r)
		}
	}
}

// Hold adds each running test's copy and log GB on its box: a test uses the
// room of its box while it runs; the other restores hold nothing.
func (rs *restores) Hold(s disks.Stored) {
	for _, r := range *rs.list {
		if r.test {
			s.Add(r.box, r.copyGB+r.logGB)
		}
	}
}

// encode writes the restores in progress, then the outcomes.
func (rs *restores) encode(e *encoder) {
	e.Int(int64(len(*rs.list)))
	for _, r := range *rs.list {
		e.String(rs.fleet.ID(r.box))
		e.String(rs.fleet.ID(r.src))
		e.Bool(r.test)
		e.String(rs.subject(&r))
		e.Byte(uint8(r.mode))
		e.String(r.policy)
		e.String(r.from)
		e.String(r.logFrom)
		e.Int(r.point)
		e.Int(r.at)
		e.Float(r.share)
		e.Float(r.copyGB)
		e.Float(r.logGB)
		e.Bool(r.proved)
		e.Bool(r.usable)
		e.Bool(r.dump)
		part := ""
		if r.disk >= 0 {
			part = rs.hardware.Reads().PartID(r.disk)
		}
		e.String(part)
		e.Int(r.started)
		e.Int(r.lossAt)
		e.Float(r.sizeGB)
		e.Byte(uint8(r.phase))
		e.Int(r.end)
		e.Bool(r.paused)
	}
	e.Int(int64(len(*rs.outcomes)))
	for _, o := range *rs.outcomes {
		e.Int(o.tick)
		e.String(o.data)
		e.Byte(uint8(o.mode))
		e.Bool(o.test)
		e.Bool(o.ok)
		e.Int(o.rpo)
		e.Float(o.rpoGB)
		e.Int(o.rto)
		e.String(o.policy)
		e.String(o.from)
		e.Int(o.at)
	}
}

// decode reads what encode writes, refusing a box, data, disk or copy the
// scenario or the section does not hold, a box with two restores, a restore
// whose box is not in the state its mode gives it, and a figure out of
// range.
func (rs *restores) decode(d *decoder) {
	n := d.Count(8)
	if d.Err() == nil && n > rs.fleet.Count() {
		d.Fail("durability: %d restores for %d boxes", n, rs.fleet.Count())
		return
	}
	for range n {
		r := rs.decodeOne(d)
		if d.Err() != nil {
			return
		}
		rs.checkOne(d, r)
		if d.Err() != nil {
			return
		}
		*rs.list = append(*rs.list, r)
	}
	for range d.Count(8) {
		o := restoreOutcome{tick: d.Int(), data: d.String(), mode: restoreMode(d.Enum(uint8(restoreModes), "restore mode")), test: d.Bool(), ok: d.Bool(),
			rpo: d.Int(), rpoGB: d.Float(), rto: d.Int(), policy: d.String(), from: d.String(), at: d.Int()}
		if d.Err() == nil && (!detmath.IsFinite(o.rpoGB) || o.rpoGB < 0 || o.rto < 0) {
			d.Fail("durability: a restore outcome out of range")
		}
		if d.Err() != nil {
			return
		}
		*rs.outcomes = append(*rs.outcomes, o)
	}
	if d.Err() == nil && len(*rs.outcomes) > maxOutcomes {
		d.Fail("durability: %d restore outcomes, more than %d", len(*rs.outcomes), maxOutcomes)
	}
}

// decodeOne reads one restore, its data and its disk resolved.
func (rs *restores) decodeOne(d *decoder) restoreState {
	r := restoreState{disk: -1}
	r.box, r.src = rs.decodeBox(d), rs.decodeBox(d)
	r.test = d.Bool()
	data := d.String()
	r.mode = restoreMode(d.Enum(uint8(restoreModes), "restore mode"))
	r.policy, r.from, r.logFrom = d.String(), d.String(), d.String()
	r.point, r.at, r.share, r.copyGB, r.logGB = d.Int(), d.Int(), d.Float(), d.Float(), d.Float()
	r.proved, r.usable, r.dump = d.Bool(), d.Bool(), d.Bool()
	part := d.String()
	r.started, r.lossAt, r.sizeGB = d.Int(), d.Int(), d.Float()
	r.phase = restorePhase(d.Enum(uint8(restorePhases), "restore phase"))
	r.end, r.paused = d.Int(), d.Bool()
	if d.Err() != nil {
		return r
	}
	if prefix, ref, _ := registry.SplitRef(data, registry.WhatImage); prefix != "" {
		r.image = ref == rs.fleet.ID(r.src) && rs.asks.hasImage(r.src)
		r.data = -1
	} else {
		r.data = rs.disk.DataIndexOn(data, r.src)
	}
	if part != "" {
		k, ok := -1, false
		if rs.hardware.Reads().HasHardware() {
			k, ok = rs.hardware.Reads().PartIndex(part)
		}
		if !ok || rs.hardware.Reads().PartKind(k) != kindRemovable {
			d.Fail("durability: a restore reads %q, no removable disk", part)
			return r
		}
		r.disk = k
	}
	return r
}

// decodeBox reads a box's id, refusing one the scenario does not hold.
func (rs *restores) decodeBox(d *decoder) int {
	id := d.String()
	if d.Err() != nil {
		return 0
	}
	i, ok := rs.fleet.Index(id)
	if !ok {
		d.Fail("durability: a restore on box %q, which the scenario does not hold", id)
	}
	return i
}

// checkOne refuses a restore decoded out of order, twice on a box, on data
// not its source's, with a figure out of range, a test that is not into
// another box, its box not up or restoring as its mode gives, or a policy
// the section does not hold.
func (rs *restores) checkOne(d *decoder, r restoreState) {
	box := rs.fleet.ID(r.box)
	state := rs.fleet.State(r.box)
	fig := []float64{r.share, r.copyGB, r.logGB, r.sizeGB}
	switch {
	case !r.imageFits():
		d.Fail("durability: a restore into box %s of data or an image it does not hold, or an image restore that is not whole", box)
	case slices.ContainsFunc(*rs.list, func(o restoreState) bool { return o.box >= r.box }):
		d.Fail("durability: restores out of order or twice on box %s", box)
	case r.test != (r.box != r.src) || (r.test && r.mode == restorePartial):
		d.Fail("durability: the restore into box %s is a test only when it is into another box", box)
	case slices.ContainsFunc(fig, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }) || r.share <= 0 || r.share > 1:
		d.Fail("durability: the restore into box %s has a figure out of range", box)
	case rs.policies.index(r.policy) < 0:
		d.Fail("durability: the restore into box %s copies a policy the section does not hold", box)
	case r.restoring() != (state == registry.BoxRestoring):
		d.Fail("durability: box %s is %s under a restore that does not fit it", box, state)
	case r.phase == restoreStarting && r.end < r.started:
		d.Fail("durability: the restore into box %s ends before it starts", box)
	}
}

// fits tells whether the restore at index k, whose box is dest, is in the
// phase transfer x, read from box from, belongs to.
func (rs *restores) fits(k int, x transfer, from, dest int) bool {
	return (*rs.list)[k].fitsTransfer(x, from, dest)
}
