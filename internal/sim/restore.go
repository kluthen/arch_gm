package sim

// The restore button's data restores and restore tests (MS v0.5 §15, §16):
// one record per box, its phases in order (start, fetch, copy, log, replay),
// the copy and the replay moving through transfers of their own, a full or
// point-in-time restore putting its box restoring, which serves only the
// restore's classes.
//
// @spec-link [[specification_sim_restore]]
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

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The restore notices (MS v0.5 §21.4).
const (
	NoticeTestFinished    NoticeKind = "test_finished"
	NoticeRestoreStarted  NoticeKind = "restore_started"
	NoticeRestorePaused   NoticeKind = "restore_paused"
	NoticeRestoreResumed  NoticeKind = "restore_resumed"
	NoticeRestoreFinished NoticeKind = "restore_finished"
	NoticeRestoreFailed   NoticeKind = "restore_failed"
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

// RestoreOutcomes are the outcomes of the restores and tests that ended,
// the last 64, oldest first.
func (g *Game) RestoreOutcomes() []RestoreOutcome {
	out := make([]RestoreOutcome, len(g.dur.outcomes))
	for k, o := range g.dur.outcomes {
		out[k] = RestoreOutcome{Tick: o.tick, Data: o.data, Mode: restoreModeNames[o.mode], Policy: o.policy, From: o.from, At: o.at, Test: o.test,
			Succeeded: o.ok, RPOSecs: o.rpo, RPOGB: o.rpoGB, RTOSecs: o.rto}
	}
	return out
}

// restoreAt is the index of the restore into box i, −1 for none.
func (g *Game) restoreAt(i int) int {
	return slices.IndexFunc(g.dur.restores, func(r restoreState) bool { return r.box == i })
}

// RestoreRunning tells whether a restore, a test, an image restore or a
// reinstall runs on box i.
func (g *Game) RestoreRunning(i int) bool { return g.restoreRunning(i) }

// subject is what restore r restores: the data's id, or image.<box> for an
// image restore.
func (g *Game) subject(r *restoreState) string {
	if r.image {
		return registry.WhatImage + g.fleet.boxes[r.src].id
	}
	return g.disk.data[r.data].id
}

// what is subject as the notices and the view name it: data.<id> or
// image.<box>.
func (g *Game) what(r *restoreState) string {
	if r.image {
		return g.subject(r)
	}
	return registry.WhatData + g.subject(r)
}

// HoldsData tells whether box i holds data of its own.
func (g *Game) HoldsData(i int) bool { return g.disk.dataAt[i] >= 0 }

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

// toldLoss is the loss of data k a partial restore restores (MS v0.5 §15.1,
// D527): the losses the team told the player of, at or after tick since (a
// copy's point); its tick is the earliest's, its share their sum capped at
// 1. ok is false with none.
func (g *Game) toldLoss(k int, since int64) (at int64, share float64, ok bool) {
	for _, l := range g.disk.data[k].losses {
		if !l.noticed || l.tick < since {
			continue
		}
		if !ok {
			at, ok = l.tick, true
		}
		share += l.share
	}
	return at, min(share, 1), ok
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

// Restores are the restores, tests, image restores and reinstalls in
// progress, in box order.
func (g *Game) Restores() []RestoreView {
	out := make([]RestoreView, 0, len(g.dur.restores))
	for i := range g.fleet.boxes {
		if g.reinstalling(i) {
			out = append(out, g.reinstallView(i))
		}
		if k := g.restoreAt(i); k >= 0 {
			out = append(out, g.restoreView(&g.dur.restores[k]))
		}
	}
	return out
}

// restoreView is restore r as the player sees it.
func (g *Game) restoreView(r *restoreState) RestoreView {
	p := 0.0
	if r.phase >= restoreCopying {
		p = 1
		if x := g.restoreTransfer(r.box); x >= 0 {
			if t := &g.dur.transfers[x]; t.gb > 0 {
				p = 1 - t.kb/(t.gb*kbPerGB)
			}
		}
	}
	return RestoreView{Box: g.fleet.boxes[r.box].id, What: g.what(r), Mode: restoreModeNames[r.mode],
		Phase: restorePhaseNames[r.phase], Policy: r.policy, From: r.from, At: g.clock.Instant(r.at), Test: r.test, Progress: p, Paused: r.paused, ExpectedEnd: g.expectedEnd(r)}
}

// restoreTransfer is the index of the transfer moving the restore into box i,
// −1 for none.
func (g *Game) restoreTransfer(i int) int {
	return slices.IndexFunc(g.dur.transfers, func(x transfer) bool {
		return (x.phase == transferRestoring || x.phase == transferReplaying) && g.fleet.boxByID[x.to] == i
	})
}

// restoreReq is a restore's request, read from its parameters: the data,
// the mode, the copy named, a test's box (−1 for none), and for a point in
// time, the chosen tick and the continuous policy's log.
type restoreReq struct {
	data       int
	image      bool
	reinstall  bool
	mode       restoreMode
	policy     string
	from       string
	at         int64
	copy       int
	into       int
	continuous int
}

func invalidRestore(param, msg string) *registry.Refusal {
	return &registry.Refusal{Code: registry.RefusalInvalidParams, Param: param, Message: msg}
}

// readRestore reads and checks a restore's parameters on box i: invalid_params
// on the parameter that fails (MS v0.5 §21.3).
func (g *Game) readRestore(i int, p registry.Block) (restoreReq, *registry.Refusal) {
	req := restoreReq{into: -1, continuous: -1}
	ref, image, refuse := g.readWhat(i, p[registry.RestoreWhat].Text)
	if refuse != nil {
		return req, refuse
	}
	if image {
		return g.readImage(i, ref, p)
	}
	req.data = slices.IndexFunc(g.disk.data, func(d dataState) bool { return d.id == ref && d.box == i })
	if req.data < 0 {
		return req, invalidRestore(registry.RestoreWhat, fmt.Sprintf("box %s holds no data %q", g.fleet.boxes[i].id, ref))
	}
	mode := p[registry.RestoreMode].Text
	if mode == "" {
		mode = registry.ModeFull
	}
	req.mode = restoreMode(slices.Index(restoreModeNames, mode))
	if req.mode >= restoreModes {
		return req, invalidRestore(registry.RestoreMode, "mode is not full, partial or point_in_time")
	}
	if refuse := g.readInto(i, &req, p[registry.RestoreInto].Text); refuse != nil {
		return req, refuse
	}
	if _, _, ok := g.toldLoss(req.data, math.MinInt64); req.mode == restorePartial && !ok {
		return req, invalidRestore(registry.RestoreMode, "partial offers only a data with a lost share you were told of")
	}
	req.policy, req.from = p[registry.RestorePolicy].Text, p[registry.RestoreFrom].Text
	at, ok := p[registry.RestoreAt]
	if !ok {
		return req, invalidRestore(registry.RestoreAt, "at is missing")
	}
	req.at = g.clock.TicksTo(at.Instant)
	return req, g.findCopy(&req, registry.WhatData+ref)
}

// readWhat reads what a restore restores: the id of the data it names, or,
// for an image (image true), the box.
func (g *Game) readWhat(i int, what string) (ref string, image bool, refuse *registry.Refusal) {
	prefix, ref, _ := registry.SplitRef(what, registry.WhatData, registry.WhatImage)
	if prefix == "" {
		return "", false, invalidRestore(registry.RestoreWhat, "what is data.<id>, the data the box holds, or image.<box>, the box's image")
	}
	return ref, prefix == registry.WhatImage, nil
}

// readImage reads an image restore's, or a reinstall's, parameters on box i
// (MS v0.5 §15.4, §21.3): what is the box's own image; the copy is named by
// policy, at and from, a reinstall naming none; mode is full, into is none.
// Only a server or database box down for a lost array or encryption takes
// one, as the offer lists it.
func (g *Game) readImage(i int, ref string, p registry.Block) (restoreReq, *registry.Refusal) {
	req := restoreReq{into: -1, continuous: -1, data: -1, image: true}
	id := g.fleet.boxes[i].id
	_, hasAt := p[registry.RestoreAt]
	policy, from := p[registry.RestorePolicy].Text, p[registry.RestoreFrom].Text
	switch {
	case ref != id || !g.hasImage(i):
		return req, invalidRestore(registry.RestoreWhat, fmt.Sprintf("%q is not the image of a server or a database box %s", registry.WhatImage+ref, id))
	case p[registry.RestoreMode].Text != "" && p[registry.RestoreMode].Text != registry.ModeFull:
		return req, invalidRestore(registry.RestoreMode, "an image is restored in full")
	case p[registry.RestoreInto].Text != "":
		return req, invalidRestore(registry.RestoreInto, "an image restore is never a test: it takes no into")
	case policy == "" && from == "" && !hasAt:
		req.reinstall = true
		return req, nil
	case !hasAt:
		return req, invalidRestore(registry.RestoreAt, "at is missing")
	}
	req.policy, req.from = policy, from
	req.at = g.clock.TicksTo(p[registry.RestoreAt].Instant)
	return req, g.findCopy(&req, registry.WhatImage+id)
}

// readInto reads a test's box: another box of the kind of box i, never
// beside a partial restore.
func (g *Game) readInto(i int, req *restoreReq, into string) *registry.Refusal {
	if into == "" {
		return nil
	}
	k, ok := g.fleet.boxByID[into]
	switch {
	case !ok || k == i || g.sc.Architecture.Boxes[k].Kind != g.sc.Architecture.Boxes[i].Kind:
		return invalidRestore(registry.RestoreInto, fmt.Sprintf("%q is no other box of the kind of %s", into, g.fleet.boxes[i].id))
	case req.mode == restorePartial:
		return invalidRestore(registry.RestoreMode, "a partial restore is never a test: it takes no into")
	}
	req.into = k
	return nil
}

// findCopy finds the copy a request names (MS v0.5 §21.3): for a full or a
// partial restore the copy at that point on that target, of a policy of the
// data; for a point in time, the latest full copy at the target at or
// before the chosen time, within the continuous policy's restorable window.
func (g *Game) findCopy(req *restoreReq, what string) *registry.Refusal {
	k := g.policyIndex(req.policy)
	if req.policy == "" || k < 0 {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("no policy %q", req.policy))
	}
	set := g.dur.policies[k].set
	if req.mode == restorePointInTime {
		return g.findPointInTime(req, set, what)
	}
	if set.What != what {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("policy %q does not copy %s", req.policy, what))
	}
	if !slices.Contains(set.Where, req.from) {
		return invalidRestore(registry.RestoreFrom, fmt.Sprintf("%q is no target of policy %q", req.from, req.policy))
	}
	req.copy = slices.IndexFunc(g.dur.copies, func(c copyState) bool {
		return c.policy == req.policy && c.target == req.from && c.point == req.at
	})
	if req.copy < 0 {
		return invalidRestore(registry.RestoreAt, fmt.Sprintf("policy %q has no copy at %s on %s", req.policy, registry.InstantText(g.clock.Instant(req.at)), req.from))
	}
	return nil
}

// findPointInTime finds the full copy a point-in-time request reads first.
func (g *Game) findPointInTime(req *restoreReq, set registry.PolicySettings, what string) *registry.Refusal {
	if set.Kind != registry.PolicyContinuous || set.What != what {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("policy %q is no continuous policy of %s", req.policy, what))
	}
	req.continuous = g.shipIndex(req.policy)
	from, to, ok := g.Window(req.policy)
	if !ok || req.at < g.clock.TicksTo(from) || req.at > g.clock.TicksTo(to) {
		return invalidRestore(registry.RestoreAt, fmt.Sprintf("%s is outside policy %q's restorable window", registry.InstantText(g.clock.Instant(req.at)), req.policy))
	}
	req.copy = -1
	for n, c := range g.dur.copies {
		if c.what == what && c.target == req.from && c.point <= req.at && c.point >= g.dur.ships[req.continuous].since &&
			g.fullCopy(c) && (req.copy < 0 || c.point >= g.dur.copies[req.copy].point) {
			req.copy = n
		}
	}
	if req.copy < 0 {
		return invalidRestore(registry.RestoreFrom, fmt.Sprintf("no full copy of %s on %q at or before %s", what, req.from, registry.InstantText(g.clock.Instant(req.at))))
	}
	return nil
}

// fullCopy tells whether copy c is a chain's full copy, its first.
func (g *Game) fullCopy(c copyState) bool {
	for _, o := range g.dur.copies {
		if o.chain == c.chain && o.target == c.target && o.point < c.point {
			return false
		}
	}
	return true
}

// chainGB is the GB of copy c's chain at its target, up to c: the full copy
// and the incrementals after it.
func (g *Game) chainGB(c copyState) float64 {
	var sum float64
	for _, o := range g.dur.copies {
		if o.chain == c.chain && o.target == c.target && o.point <= c.point {
			sum += o.gb
		}
	}
	return sum
}

// chainUsable tells whether every copy of c's chain, up to c, is usable.
func (g *Game) chainUsable(c copyState) bool {
	for _, o := range g.dur.copies {
		if o.chain == c.chain && o.target == c.target && o.point <= c.point && !o.usable {
			return false
		}
	}
	return true
}

// logKBBetween is the KB of the log a continuous policy shipped between two
// ticks: each UTC day's figure is spread evenly over the part of that day
// the log covers, from the later of the day's start and the log's start to
// the earlier of the day's end and the close of the last segment shipped
// whole (MS v0.5 §15.2).
func (g *Game) logKBBetween(s *shipState, from, to int64) float64 {
	var kb float64
	for _, l := range s.log {
		ds := l.day*secondsPerDay - g.clock.Start()
		lo, hi := max(ds, s.since), min(ds+secondsPerDay, s.shipped)
		if hi <= lo {
			continue
		}
		if over := min(to, hi) - max(from, lo); over > 0 {
			kb += l.kb * float64(over) / float64(hi-lo)
		}
	}
	return kb
}

// restoreRefusal is why a restore of the request into box i cannot start now,
// nil when it can: the state's refusals (MS v0.5 §21.3), box_down,
// restore_running and hardware_work on the target, no_room on the target of a
// restore or params.into of a test.
func (g *Game) restoreRefusal(i int, req restoreReq, gb float64) *registry.Refusal {
	dest := i
	if req.into >= 0 {
		dest = req.into
	}
	id := g.fleet.boxes[dest].id
	// A test's refusals name its parameter into, a restore's its target.
	state := func(code, msg string) *registry.Refusal {
		r := &registry.Refusal{Code: code, Path: "target", Message: msg}
		if req.into >= 0 {
			r.Path, r.Param = "", registry.RestoreInto
		}
		return r
	}
	switch {
	case g.restoreRunning(dest):
		return state(registry.RefusalRestoreRunning, fmt.Sprintf("a restore, a test or a reinstall is already running on box %s", id))
	case req.image && g.OwnWorkInProgress(dest):
		return state(registry.RefusalHardwareWork, fmt.Sprintf("box %s has a rebuild or a reinstall in progress", id))
	case req.image && !g.downForRecovery(dest):
		return invalidRestore(registry.RestoreWhat, fmt.Sprintf("box %s is not down for a lost array or encryption", id))
	case req.image:
		return nil
	case g.fleet.boxes[dest].state != registry.BoxUp:
		return state(registry.RefusalBoxDown, fmt.Sprintf("box %s is %s: data is restored only into a box that is up", id, g.fleet.boxes[dest].state))
	case g.OwnWorkInProgress(dest):
		return state(registry.RefusalHardwareWork, fmt.Sprintf("box %s has a rebuild or a reinstall in progress", id))
	}
	if c, bounded := g.capacityGB(dest); bounded && req.mode != restorePartial {
		held := g.disk.stored[dest]
		if req.into >= 0 {
			held = g.usedGB(dest)
		}
		if held+gb > c {
			return state(registry.RefusalNoRoom, fmt.Sprintf("box %s lacks the room for %s GB of the copy", id, gbText(gb)))
		}
	}
	return nil
}

// gbText is a size in GB, to the tenth.
func gbText(gb float64) string { return strconv.FormatFloat(math.Ceil(gb*10)/10, 'f', -1, 64) }

// planRestore makes the restore of the request on box i, started at tick t,
// or the refusal.
func (g *Game) planRestore(i int, req restoreReq, t int64) (restoreState, *registry.Refusal) {
	c := g.dur.copies[req.copy]
	set := g.dur.policies[g.policyIndex(c.policy)].set
	r := restoreState{box: i, src: i, test: req.into >= 0, image: req.image, data: req.data, mode: req.mode, policy: c.policy, from: c.target,
		point: c.point, at: c.point, share: 1, proved: c.test == copyProved, usable: c.usable, dump: set.Method == registry.MethodDump,
		disk: -1, started: t, lossAt: t, phase: restoreStarting}
	if r.image {
		r.sizeGB = g.imageGB(i)
	} else {
		r.sizeGB = g.disk.data[req.data].gb
	}
	if r.test {
		r.box = req.into
	}
	r.copyGB = g.chainGB(c)
	r.usable = g.chainUsable(c)
	switch req.mode {
	case restorePartial:
		at, share, ok := g.toldLoss(req.data, c.point)
		if !ok {
			return r, invalidRestore(registry.RestoreMode, "partial offers only a data with a lost share you were told of, which the copy predates")
		}
		r.lossAt, r.share = at, share
		r.copyGB *= share
	case restorePointInTime:
		s := &g.dur.ships[req.continuous]
		r.at, r.logFrom = req.at, g.dur.policies[g.policyIndex(req.policy)].set.Where[0]
		r.copyGB = c.gb
		r.logGB = g.logKBBetween(s, c.point, req.at) / kbPerGB
		r.usable = r.usable && c.usable && !slices.ContainsFunc(s.broken, func(b [2]int64) bool { return b[0] <= req.at && b[1] >= c.point })
	}
	if refuse := g.restoreRefusal(i, req, r.copyGB+r.logGB); refuse != nil {
		return r, refuse
	}
	r.end = t + restoreStartProved
	if !r.proved {
		r.end = t + restoreStartUntested
	}
	if _, _, removable := registry.SplitRef(r.from, registry.WhereRemovable); removable {
		r.disk = g.copyDisk(c)
	}
	return r, nil
}

// copyDisk is the removable disk holding copy c, −1 for none.
func (g *Game) copyDisk(c copyState) int {
	for _, m := range g.dur.media {
		if m.policy == c.policy && m.point == c.point && registry.WhereRemovable+g.fleet.boxes[g.hardware.hw.parts[m.part].at].id == c.target {
			return m.part
		}
	}
	return -1
}

// CheckRestore is the refusal of a restore of the checked parameters p on
// box i, nil when it is accepted: its parameters first (invalid_params), then
// the state's.
func (g *Game) CheckRestore(i int, p registry.Block) *registry.Refusal {
	req, refuse := g.readRestore(i, p)
	if refuse != nil {
		return refuse
	}
	if req.reinstall {
		return g.restoreRefusal(i, req, 0)
	}
	_, refuse = g.planRestore(i, req, g.tick)
	return refuse
}

// restoreStart starts the restore the checked parameters name, applied in
// the queue phase: what changed since it was accepted fails the action, the
// copy gone as copy_gone.
func (g *Game) restoreStart(kind string, i int, p registry.Block) {
	req, refuse := g.readRestore(i, p)
	var r restoreState
	switch {
	case refuse != nil:
	case req.reinstall:
		refuse = g.restoreRefusal(i, req, 0)
	default:
		r, refuse = g.planRestore(i, req, g.tick)
	}
	switch {
	case refuse == nil && (req.image || req.reinstall) && g.SiteBox(i) && !g.consoleAnswers(i):
		// From afar a site box's recovery needs its console, as rebuild_array
		// does (MS v0.5 §15.4); a cloud box needs none.
		g.actionFailed(kind, i, registry.ReasonUnreachable)
	case refuse == nil && req.image && g.needsSwap(i):
		// What a lost array needs is hidden state: the outcome, as for
		// rebuild_array, never the precondition.
		g.actionFailed(kind, i, registry.ReasonNoReplacement)
	case refuse == nil && req.reinstall:
		g.beginReinstall(i, g.tick)
	case refuse == nil:
		g.beginRestore(r)
	default:
		reason := refuse.Code
		switch {
		case reason == registry.RefusalInvalidParams && req.image && refuse.Param == registry.RestoreWhat:
			reason = registry.ReasonArrayOK
		case reason == registry.RefusalInvalidParams:
			reason = registry.ReasonCopyGone
		}
		g.actionFailed(kind, i, reason)
	}
}

// beginRestore starts restore r: the box restoring, unless a partial
// restore or a test, and said so.
func (g *Game) beginRestore(r restoreState) {
	k, _ := slices.BinarySearchFunc(g.dur.restores, r.box, func(o restoreState, box int) int { return o.box - box })
	g.dur.restores = slices.Insert(g.dur.restores, k, r)
	if r.image {
		rec := g.rec(r.box)
		rec.kind, rec.before, rec.started, rec.end = recoveryImage, g.fleet.boxes[r.box].state, r.started, 0
	}
	if r.restoring() {
		g.enterRestoring(r.box)
	}
	g.cover(&g.dur.restores[k])
	g.restock()
	end := g.expectedEnd(&g.dur.restores[k])
	what := g.what(&r)
	endText, endField := "its end is not known yet", "none"
	if end >= 0 {
		endField = registry.InstantText(g.clock.Instant(end))
		endText = "it ends about " + endField
	}
	text := fmt.Sprintf("Restore of %s into %s started; %s.", what, g.fleet.boxes[r.box].id, endText)
	if r.test {
		text = fmt.Sprintf("Restore test of %s into %s started; %s.", what, g.fleet.boxes[r.box].id, endText)
	}
	fields := []Field{{Name: "box", Value: g.fleet.boxes[r.box].id}, {Name: "what", Value: what}, {Name: "mode", Value: restoreModeNames[r.mode]}, {Name: "policy", Value: r.policy},
		{Name: "from", Value: r.from}, {Name: "at", Value: registry.InstantText(g.clock.Instant(r.at))}, {Name: "test", Value: strconv.FormatBool(r.test)},
		{Name: "expected_end", Value: endField}}
	g.notify(NoticeRestoreStarted, Info, text, fields...)
}

// expectedEnd is the tick restore r ends at, worked out from where it
// stands and never saved: its current phase's remaining transfer (its fixed
// end for the start) and the phases after it at their nominal rates from
// now, a carried disk's travel added while it is not yet fetched. A paused
// restore's is worked out as if the way came back now. It is −1, not known,
// when a phase still to run has no rate.
//
// @spec-link [[specification_restore_expected_end]]
func (g *Game) expectedEnd(r *restoreState) int64 {
	end := max(g.tick, r.end)
	if r.phase > restoreStarting {
		end = g.tick
	}
	slow := g.slowdown(r)
	if r.phase <= restoreFetching && r.disk >= 0 {
		m := g.medium(r.disk)
		switch {
		case m.to != noTrip:
			end += max(m.arrives-g.tick, 0)
		case m.at >= 0:
			end += seconds(g.sc.Hardware.Sites[g.hardware.place(g.hardware.hw.parts[r.disk].at)].Travel.Time)
		}
	}
	none := false
	left := func(phase restorePhase, gb, mbs float64) {
		if r.phase > phase {
			return
		}
		if r.phase == phase {
			if x := g.restoreTransfer(r.box); x >= 0 {
				gb = g.dur.transfers[x].kb / kbPerGB
			}
		}
		s := transferSeconds(gb, mbs/slow)
		if s < 0 {
			none = true
			return
		}
		end += s
	}
	left(restoreCopying, r.copyGB, g.restoreNominalMBs(r, r.from, r.box))
	if r.mode == restorePointInTime {
		left(restoreLogging, r.logGB, g.restoreNominalMBs(r, r.logFrom, r.box))
		left(restoreReplaying, r.logGB, replayMBs)
	}
	if none {
		return -1
	}
	return end
}

// slowdown is the divisor of a restore's asked rates: 1.5 for a copy not
// proved by a test.
func (g *Game) slowdown(r *restoreState) float64 {
	if r.proved {
		return 1
	}
	return untestedSlowdown
}

// restoreNominalMBs is the rate a restore's copy phase asks reading from
// target `from` into box dest, before the slowdown and the line's sharing:
// the lowest of the target's read rate (a removable disk's own), the box's
// disk and the line, a dump's at most 15 GB/h.
func (g *Game) restoreNominalMBs(r *restoreState, from string, dest int) float64 {
	src := g.targetBox(from)
	rate := g.writeMBs(from, src)
	if _, _, removable := registry.SplitRef(from, registry.WhereRemovable); removable && r.disk >= 0 && from == r.from {
		rate = float64(g.hardware.hw.models[g.hardware.hw.parts[r.disk].model].Removable.MBs)
	}
	rate = min(rate, g.boxMBs(dest))
	if src != dest {
		rate = min(rate, g.lineMBs(src, dest))
	}
	if r.dump {
		rate = min(rate, dumpRestoreMBs)
	}
	return rate
}

// restorePhase advances, at t, each restore whose phase has ended: the start
// into the fetch of a carried disk or the copy; the fetch when the disk is
// back; a copy, a log or a replay moved whole into the next phase, the last
// one ending the restore.
func (g *Game) restorePhase(t int64) {
	for k := 0; k < len(g.dur.restores); {
		r := &g.dur.restores[k]
		n := len(g.dur.restores)
		switch r.phase {
		case restoreStarting:
			if t >= r.end {
				g.enterFetch(r, t)
			}
		case restoreFetching:
			g.fetching(r, t)
		default:
			if x := g.restoreTransfer(r.box); x >= 0 && g.dur.transfers[x].kb <= 0 {
				g.endTransfer(x)
				g.nextPhase(r, t)
			}
		}
		if len(g.dur.restores) < n {
			k = 0
			continue
		}
		k++
	}
}

// enterFetch moves restore r from its start to the fetch of its carried
// disk, or to its copy when it needs none.
func (g *Game) enterFetch(r *restoreState, t int64) {
	r.phase = restoreFetching
	g.fetching(r, t)
}

// fetching sends a courier for the carried disk the restore reads, once,
// and moves it to its copy when the disk is in its box.
func (g *Game) fetching(r *restoreState, t int64) {
	if r.disk >= 0 {
		m := g.medium(r.disk)
		switch {
		case !m.home() && m.to == noTrip:
			g.sendCourier(r.disk, -1, t)
			return
		case !m.home():
			return
		}
	}
	r.phase = restoreCopying - 1
	g.nextPhase(r, t)
}

// nextPhase moves restore r on from a finished phase: a point in time's log
// after the copy, its replay after the log, a phase with nothing to move
// skipped, and the end after the last.
func (g *Game) nextPhase(r *restoreState, t int64) {
	for {
		r.phase++
		switch {
		case r.phase == restoreCopying && r.copyGB > 0:
			g.startRestoreLeg(r, g.targetBox(r.from), transferRestoring, r.copyGB, t)
			return
		case r.phase == restoreLogging && r.mode == restorePointInTime && r.logGB > 0:
			g.startRestoreLeg(r, g.targetBox(r.logFrom), transferRestoring, r.logGB, t)
			return
		case r.phase == restoreReplaying && r.mode == restorePointInTime && r.logGB > 0:
			g.startRestoreLeg(r, r.box, transferReplaying, r.logGB, t)
			return
		case r.phase >= restorePhases:
			g.finishRestore(r.box, t)
			return
		}
	}
}

// startRestoreLeg starts the transfer of restore r's phase: gb to move from
// box from into the restored box.
func (g *Game) startRestoreLeg(r *restoreState, from int, phase transferPhase, gb float64, t int64) {
	x := transfer{seq: g.dur.nextTransfer, from: from, to: g.fleet.boxes[r.box].id, start: t, phase: phase, kb: gb * kbPerGB,
		what: g.what(r), point: r.point, gb: gb, usable: r.usable}
	g.dur.nextTransfer++
	n, _ := slices.BinarySearchFunc(g.dur.transfers, x, visitOrder)
	g.dur.transfers = slices.Insert(g.dur.transfers, n, x)
	g.dur.relayout = true
	g.restock()
}

// restoreWay settles a restore's copy this tick: paused, said once, while
// a line on its way or the copy's target is down or unreachable; resumed,
// said, when the way is back. The replay is not paused by lines.
func (g *Game) restoreWay(x *transfer, reason string) {
	r := &g.dur.restores[g.restoreAt(g.fleet.boxByID[x.to])]
	if x.phase == transferReplaying {
		return
	}
	if reason == reasonSourceDown {
		reason = reasonUnreachable
	}
	box := g.fleet.boxes[r.box].id
	switch {
	case reason != "" && !r.paused:
		r.paused = true
		g.notify(NoticeRestorePaused, Warning, fmt.Sprintf("The restore into %s is paused: %s.", box, reason),
			Field{Name: "box", Value: box}, Field{Name: "reason", Value: reason})
	case reason == "" && r.paused:
		r.paused = false
		g.notify(NoticeRestoreResumed, Info, fmt.Sprintf("The restore into %s carries on.", box), Field{Name: "box", Value: box})
	}
}

// restoreAsked is the rate restore transfer x asks this tick, in MB/s: for
// the copy the lowest of the copy's target, its line share and the box,
// a dump's at most 15 GB/h; for the replay 100 MB/s; both divided by 1.5
// for a copy not proved; none while paused.
func (g *Game) restoreAsked(x *transfer, to int, crossing map[lineKey]int) float64 {
	r := &g.dur.restores[g.restoreAt(to)]
	var asked float64
	if x.phase == transferReplaying {
		asked = replayMBs
	} else {
		from := r.from
		if r.phase == restoreLogging {
			from = r.logFrom
		}
		asked = g.restoreNominalMBs(r, from, to)
		src := g.targetBox(from)
		for _, l := range g.lines(src, to) {
			asked = min(asked, g.lineRate(l)/float64(crossing[l]))
		}
	}
	if r.paused || x.kb <= 0 {
		return 0
	}
	return asked / g.slowdown(r)
}

// restoreRead is the class a restore's transfer makes at its source: the
// replay reads the box's own I/O, a copy 1 MB reads at the target, a
// removable disk's unqueued.
func (g *Game) restoreRead(x *transfer) (pathStep, bool) {
	if x.phase == transferReplaying {
		return g.ioStep(x.from)
	}
	r := &g.dur.restores[g.restoreAt(g.fleet.boxByID[x.to])]
	from := r.from
	if r.phase == restoreLogging {
		from = r.logFrom
	}
	if _, _, removable := registry.SplitRef(from, registry.WhereRemovable); removable {
		return pathStep{}, false
	}
	return g.ioStep(x.from)
}

// finishRestore ends the restore into box i at t: its outcome made and
// said, the box serving again, the data of a full or point-in-time restore
// the copy's, a test's copy proved or failed.
func (g *Game) finishRestore(i int, t int64) {
	k := g.restoreAt(i)
	r := g.dur.restores[k]
	g.dur.restores = slices.Delete(g.dur.restores, k, k+1)
	g.restock()
	if r.image {
		g.finishImage(r, t)
		return
	}
	o := restoreOutcome{tick: t, data: g.subject(&r), mode: r.mode, test: r.test, ok: r.usable, policy: r.policy,
		from: r.from, at: r.at, rto: t - r.lossAt}
	if r.mode == restorePartial {
		o.rpo = r.lossAt - r.point
	} else {
		o.rpo = r.started - r.at
	}
	o.rpoGB = r.share * r.sizeGB
	if r.restoring() {
		b := &g.fleet.boxes[r.box]
		b.state, b.gen, b.own, b.pending = registry.BoxUp, b.gen+1, false, -1
		g.markReach()
	}
	g.settleCopy(r)
	if !r.usable {
		g.revealBroken(g.protects(r.policy)) // a test or a restore met an unusable copy
		g.uncover(&r)
	}
	if r.usable && !r.test && r.mode != restorePartial {
		g.disk.data[r.data].gb = r.copyGB + r.logGB // the copy's size, plus the log replayed for a point in time
	}
	if r.usable {
		g.coverLosses(&r, o, t)
		g.markReach()
	}
	g.addOutcome(o)
	g.noteRestore(r, o, t)
}

// protects is what policy id protects, data.<id> or image.<box>.
func (g *Game) protects(id string) string {
	if k := g.policyIndex(id); k >= 0 {
		return g.dur.policies[k].set.What
	}
	return ""
}

// settleCopy marks the copy restore r read proved by a test, or failed by
// a test or a restore that found it unusable.
func (g *Game) settleCopy(r restoreState) {
	if c := slices.IndexFunc(g.dur.copies, func(c copyState) bool {
		return c.policy == r.policy && c.target == r.from && c.point == r.point
	}); c >= 0 && r.test {
		g.dur.copies[c].test = copyProved
		if !r.usable {
			g.dur.copies[c].test = copyFailed
		}
	} else if c >= 0 && !r.usable {
		g.dur.copies[c].test = copyFailed
	}
}

// noteRestore says how restore r ended at t: a test's finish, a copy found
// unusable, or a restore that ended well.
func (g *Game) noteRestore(r restoreState, o restoreOutcome, t int64) {
	box, what := g.fleet.boxes[r.box].id, g.what(&r)
	secs := t - r.started
	switch {
	case r.test:
		sev := Info
		if !r.usable {
			sev = Critical // a broken backup revealed must be told at once (D539)
		}
		g.notify(NoticeTestFinished, sev, fmt.Sprintf("The restore test of %s into %s took %s: the copy is %s.", what, box,
			(timeSecs(secs)), map[bool]string{true: "usable", false: "unusable"}[r.usable]),
			Field{Name: "policy", Value: r.policy}, Field{Name: "from", Value: r.from}, Field{Name: "at", Value: registry.InstantText(g.clock.Instant(r.at))},
			Field{Name: "box", Value: box}, Field{Name: "usable", Value: strconv.FormatBool(r.usable)}, Field{Name: "duration", Value: intText(secs)})
	case !r.usable:
		g.notify(NoticeRestoreFailed, Critical, fmt.Sprintf("The restore of %s into %s failed at its end: the copy is unusable.", what, box),
			Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "reason", Value: reasonCopyUnusable},
			Field{Name: "policy", Value: r.policy}, Field{Name: "from", Value: r.from}, Field{Name: "at", Value: registry.InstantText(g.clock.Instant(r.at))})
	default:
		g.notify(NoticeRestoreFinished, Info, fmt.Sprintf("The restore of %s into %s finished: RPO %s h (%s GB), RTO %s.", what, box,
			hoursText(o.rpo), gbRound(o.rpoGB), timeSecs(o.rto)),
			Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "mode", Value: restoreModeNames[r.mode]},
			Field{Name: "rpo_hours", Value: hoursText(o.rpo)}, Field{Name: "rpo_gb", Value: gbRound(o.rpoGB)}, Field{Name: "rto", Value: intText(o.rto)})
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
func (g *Game) addOutcome(o restoreOutcome) {
	g.dur.outcomes = append(g.dur.outcomes, o)
	if n := len(g.dur.outcomes) - maxOutcomes; n > 0 {
		g.dur.outcomes = slices.Delete(g.dur.outcomes, 0, n)
	}
}

// abortRestore fails the restore into box i by an event of §15.5 (power
// lost, its array lost, a region's outage): its transfer gone, the copy
// untouched, and said so. The box's state is left to the caller.
func (g *Game) abortRestore(i int, reason string) {
	k := g.restoreAt(i)
	if k < 0 {
		return
	}
	r := g.dur.restores[k]
	if x := g.restoreTransfer(i); x >= 0 {
		g.endTransfer(x)
	}
	g.dur.restores = slices.Delete(g.dur.restores, k, k+1)
	g.uncover(&r)
	g.restock()
	box, what := g.fleet.boxes[i].id, g.what(&r)
	g.addOutcome(restoreOutcome{tick: g.tick, data: g.subject(&r), mode: r.mode, test: r.test, rto: g.tick - r.lossAt,
		rpo: r.started - r.at, rpoGB: r.share * r.sizeGB, policy: r.policy, from: r.from, at: r.at})
	g.notify(NoticeRestoreFailed, Critical, fmt.Sprintf("The restore of %s into %s failed: %s.", what, box, reason),
		Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "reason", Value: reason},
		Field{Name: "policy", Value: r.policy}, Field{Name: "from", Value: r.from}, Field{Name: "at", Value: registry.InstantText(g.clock.Instant(r.at))})
}

// finishImage ends the image restore into box r.box at t, its restore record
// gone (MS v0.5 §15.5): a site box's array takes v0.4's reinstall effects,
// and if a member failed beyond its tolerance meanwhile, or the copy is
// unusable, the restore fails and the box is back in the state it had before;
// otherwise the encryption is cleared and the box boots when it can run.
func (g *Game) finishImage(r restoreState, t int64) {
	i := r.box
	rec := g.rec(i)
	reason := ""
	switch {
	case !r.usable:
		reason = reasonCopyUnusable
	case g.SiteBox(i):
		g.hardware.remakeArray(i)
		if g.arrayLost(i) {
			reason = reasonArrayLost
		}
	}
	g.settleCopy(r)
	box, what := g.fleet.boxes[i].id, g.what(&r)
	o := restoreOutcome{tick: t, data: g.subject(&r), mode: r.mode, ok: reason == "", policy: r.policy, from: r.from, at: r.at, rto: t - r.lossAt,
		rpo: r.started - r.at, rpoGB: r.sizeGB}
	g.addOutcome(o)
	if reason != "" {
		before := rec.before
		rec.kind = recoveryNone
		g.leaveRestoring(i, before)
		g.notify(NoticeRestoreFailed, Critical, fmt.Sprintf("The restore of %s into %s failed at its end: %s.", what, box, reason),
			Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "reason", Value: reason},
			Field{Name: "policy", Value: r.policy}, Field{Name: "from", Value: r.from}, Field{Name: "at", Value: registry.InstantText(g.clock.Instant(r.at))})
		return
	}
	rec.kind, rec.encrypted = recoveryNone, false
	g.notify(NoticeRestoreFinished, Info, fmt.Sprintf("The restore of %s into %s finished: RPO %s h (%s GB), RTO %s.", what, box,
		hoursText(o.rpo), gbRound(o.rpoGB), timeSecs(o.rto)),
		Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "mode", Value: restoreModeNames[r.mode]},
		Field{Name: "rpo_hours", Value: hoursText(o.rpo)}, Field{Name: "rpo_gb", Value: gbRound(o.rpoGB)}, Field{Name: "rto", Value: intText(o.rto)})
	g.bootAfterRecovery(i)
}

// policyTests starts, at t, the restore test each policy with test_every
// is due for: of its latest copy, into its test box, a copy it cannot take
// skipped.
func (g *Game) policyTests(t int64) {
	for k := range g.dur.policies {
		p := &g.dur.policies[k]
		every := seconds(p.set.TestEvery)
		if every <= 0 || p.set.TestInto == "" || ((g.clock.Start()+t-p.set.At)%every+every)%every != 0 {
			continue
		}
		into, ok := g.fleet.boxByID[p.set.TestInto]
		_, id, isData := registry.SplitRef(p.set.What, registry.WhatData)
		if !ok || !isData {
			continue
		}
		latest := -1
		for n, c := range g.dur.copies {
			if c.policy == p.id && (latest < 0 || c.point >= g.dur.copies[latest].point) {
				latest = n
			}
		}
		d := slices.IndexFunc(g.disk.data, func(d dataState) bool { return d.id == id })
		if latest < 0 || d < 0 {
			continue
		}
		c := g.dur.copies[latest]
		req := restoreReq{data: d, mode: restoreFull, policy: p.id, from: c.target, at: c.point, copy: latest, into: into, continuous: -1}
		if r, refuse := g.planRestore(g.disk.data[d].box, req, t); refuse == nil {
			g.beginRestore(r)
		}
	}
}

// markRestoring marks unreached, on top of the call's reach, every class of
// the segments' journeys, pushes and workloads at a restoring box: it serves
// only the restore's own classes.
func (g *Game) markRestoring() {
	if g.hardware.hw == nil && !g.disk.backups {
		return
	}
	mark := func(out int, path []pathStep) {
		cls := g.in.Journeys[out].Path
		for k, st := range path {
			restoring := g.fleet.boxes[st.box].state == registry.BoxRestoring
			if g.hardware.hw == nil {
				cls[k].Unreached = restoring // nothing else marks a class unreached
			} else if restoring {
				cls[k].Unreached = true
			}
		}
	}
	for i := range g.market.segments {
		for _, j := range g.market.segments[i].journeys {
			if j.out >= 0 {
				mark(j.out, j.path)
			}
		}
	}
	for i := range g.market.pushes {
		p := &g.market.pushes[i]
		for k, j := range p.journeys(g.market.segments) {
			mark(p.out+k, j.path)
		}
	}
	for i := range g.workloads {
		if w := &g.workloads[i]; w.out >= 0 {
			mark(w.out, w.path)
		}
	}
}

func (g *Game) encodeRestores(e *encoder) {
	e.Int(int64(len(g.dur.restores)))
	for _, r := range g.dur.restores {
		e.String(g.fleet.boxes[r.box].id)
		e.String(g.fleet.boxes[r.src].id)
		e.Bool(r.test)
		e.String(g.subject(&r))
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
			part = g.hardware.hw.parts[r.disk].id
		}
		e.String(part)
		e.Int(r.started)
		e.Int(r.lossAt)
		e.Float(r.sizeGB)
		e.Byte(uint8(r.phase))
		e.Int(r.end)
		e.Bool(r.paused)
	}
	e.Int(int64(len(g.dur.outcomes)))
	for _, o := range g.dur.outcomes {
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

// decodeRestores reads what encodeRestores writes, refusing a box, data,
// disk or copy the scenario or the section does not hold, a box with two
// restores, a restore whose box is not in the state its mode gives it,
// and a figure out of range.
func (g *Game) decodeRestores(d *decoder) {
	n := d.Count(8)
	if d.Err() == nil && n > len(g.fleet.boxes) {
		d.Fail("durability: %d restores for %d boxes", n, len(g.fleet.boxes))
		return
	}
	for range n {
		r := g.decodeRestore(d)
		if d.Err() != nil {
			return
		}
		g.checkRestore(d, r)
		if d.Err() != nil {
			return
		}
		g.dur.restores = append(g.dur.restores, r)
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
		g.dur.outcomes = append(g.dur.outcomes, o)
	}
	if d.Err() == nil && len(g.dur.outcomes) > maxOutcomes {
		d.Fail("durability: %d restore outcomes, more than %d", len(g.dur.outcomes), maxOutcomes)
	}
}

// decodeRestore reads one restore, its data and its disk resolved.
func (g *Game) decodeRestore(d *decoder) restoreState {
	r := restoreState{disk: -1}
	r.box, r.src = g.restoreBox(d), g.restoreBox(d)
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
		r.image = ref == g.fleet.boxes[r.src].id && g.hasImage(r.src)
		r.data = -1
	} else {
		r.data = slices.IndexFunc(g.disk.data, func(dd dataState) bool { return dd.id == data && dd.box == r.src })
	}
	if part != "" {
		k, ok := -1, false
		if g.hardware.hw != nil {
			k, ok = g.hardware.hw.partByID[part]
		}
		if !ok || g.hardware.hw.parts[k].kind != kindRemovable {
			d.Fail("durability: a restore reads %q, no removable disk", part)
			return r
		}
		r.disk = k
	}
	return r
}

// restoreBox reads a box's id, refusing one the scenario does not hold.
func (g *Game) restoreBox(d *decoder) int {
	id := d.String()
	if d.Err() != nil {
		return 0
	}
	i, ok := g.fleet.boxByID[id]
	if !ok {
		d.Fail("durability: a restore on box %q, which the scenario does not hold", id)
	}
	return i
}

// checkRestore refuses a restore decoded out of order, twice on a box, on
// data not its source's, with a figure out of range, a test that is not
// into another box, its box not up or restoring as its mode gives, or a
// policy the section does not hold.
func (g *Game) checkRestore(d *decoder, r restoreState) {
	box := g.fleet.boxes[r.box].id
	state := g.fleet.boxes[r.box].state
	fig := []float64{r.share, r.copyGB, r.logGB, r.sizeGB}
	switch {
	case !r.imageFits():
		d.Fail("durability: a restore into box %s of data or an image it does not hold, or an image restore that is not whole", box)
	case slices.ContainsFunc(g.dur.restores, func(o restoreState) bool { return o.box >= r.box }):
		d.Fail("durability: restores out of order or twice on box %s", box)
	case r.test != (r.box != r.src) || (r.test && r.mode == restorePartial):
		d.Fail("durability: the restore into box %s is a test only when it is into another box", box)
	case slices.ContainsFunc(fig, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }) || r.share <= 0 || r.share > 1:
		d.Fail("durability: the restore into box %s has a figure out of range", box)
	case g.policyIndex(r.policy) < 0:
		d.Fail("durability: the restore into box %s copies a policy the section does not hold", box)
	case r.restoring() != (state == registry.BoxRestoring):
		d.Fail("durability: box %s is %s under a restore that does not fit it", box, state)
	case r.phase == restoreStarting && r.end < r.started:
		d.Fail("durability: the restore into box %s ends before it starts", box)
	}
}

// checkRestoreTransfer refuses a restore's transfer that its restore does
// not hold: a policy or a leg of its own, a box that is not the restored
// one, a phase the restore is not in, a second one for the same restore, or
// a figure negative or not finite.
func (g *Game) checkRestoreTransfer(d *decoder, x transfer, leg int64, from int, fromOK bool) {
	dest, destOK := g.fleet.boxByID[x.to]
	k := -1
	if destOK {
		k = g.restoreAt(dest)
	}
	switch {
	case x.seq < 0 || x.seq >= g.dur.nextTransfer ||
		slices.ContainsFunc(g.dur.transfers, func(o transfer) bool { return o.seq == x.seq }):
		d.Fail("durability: transfer %d out of sequence or twice", x.seq)
	case x.policy != "" || leg != 0 || x.failReason != "" || x.failTarget != "" || !fromOK || k < 0:
		d.Fail("durability: transfer %d is a restore's, with no policy, leg or failure, from and into boxes the scenario holds", x.seq)
	case !g.restoreFitsTransfer(g.dur.restores[k], x, from, dest):
		d.Fail("durability: transfer %d does not fit the phase of the restore into box %s", x.seq, x.to)
	case g.restoreTransfer(dest) >= 0:
		d.Fail("durability: two transfers for the restore into box %s", x.to)
	case slices.ContainsFunc([]float64{x.kb, x.reserved, x.egressKB, x.gb}, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }):
		d.Fail("durability: transfer %d has a figure negative or not finite", x.seq)
	}
}

// restoreFitsTransfer tells whether restore r, whose box is dest, is in the
// phase transfer x, read from box from, belongs to.
func (g *Game) restoreFitsTransfer(r restoreState, x transfer, from, dest int) bool {
	if x.phase == transferReplaying {
		return r.phase == restoreReplaying && from == dest
	}
	return r.phase == restoreCopying || r.phase == restoreLogging
}
