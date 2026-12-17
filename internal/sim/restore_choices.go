package sim

// The restore choices (MS v0.5.2 §8: what can be restored, from what, and
// why not): a restore's request read from its parameters and checked, the
// copy it names found, the restore planned from it or refused; and the
// planning of a restore's time and way, from a description of the restore
// (restorePlan), never its running record.
//
// @spec-link [[specification_sim_restore_description]]
// @spec-link [[rule_restore_button]]
// @spec-link [[rule_restore_modes]]
// @spec-link [[rule_restore_phases_and_time]]
// @spec-link [[rule_restore_test]]

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// restoreChoices are what can be restored, from what, and why not (MS
// v0.5.2 §8): the policies', copies', logs', removable disks' and losses'
// records they read; the shipping's windows, the estimates' rates and the
// media's trips; their asks of the recovery; and the clock, the tick, the
// scenario, the boxes, the disks and the site hardware.
type restoreChoices struct {
	policies  *policyList
	copies    *copyList
	ships     *shipList
	media     *mediumList
	loss      *[]dataLoss
	shipping  *shipping
	estimates *estimates
	trips     *media
	asks      restoreAsks
	clock     *clock
	tick      *int64
	sc        *scenario.Scenario
	fleet     *boxes.Fleet
	disk      *disks.Disks
	hardware  *site.Hardware
}

// bind hands the restore choices the records they read in dur, the types
// they read, their asks and the lower things they read.
func (cs *restoreChoices) bind(lo lower, dur *durabilityState, sh *shipping, es *estimates, m *media, asks restoreAsks) {
	*cs = restoreChoices{policies: &dur.policies, copies: &dur.copies, ships: &dur.ships, media: &dur.media, loss: &dur.loss,
		shipping: sh, estimates: es, trips: m, asks: asks, clock: lo.clock, tick: lo.tick, sc: lo.sc, fleet: lo.fleet,
		disk: lo.disk, hardware: lo.hardware}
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

// dest is the box the request on box i restores into: a test's box, or i.
func (req restoreReq) dest(i int) int {
	if req.into >= 0 {
		return req.into
	}
	return i
}

func invalidRestore(param, msg string) *registry.Refusal {
	return &registry.Refusal{Code: registry.RefusalInvalidParams, Param: param, Message: msg}
}

// holdsData tells whether box i holds data of its own.
func (cs *restoreChoices) holdsData(i int) bool { return cs.disk.DataOn(i) >= 0 }

// toldLoss is the loss of data k a partial restore restores (MS v0.5 §15.1,
// D527): the losses the team told the player of, at or after tick since (a
// copy's point); its tick is the earliest's, its share their sum capped at
// 1. ok is false with none.
func (cs *restoreChoices) toldLoss(k int, since int64) (at int64, share float64, ok bool) {
	for _, l := range (*cs.loss)[k].losses {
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

// read reads and checks a restore's parameters on box i: invalid_params on
// the parameter that fails (MS v0.5 §21.3).
func (cs *restoreChoices) read(i int, p registry.Block) (restoreReq, *registry.Refusal) {
	req := restoreReq{into: -1, continuous: -1}
	ref, image, refuse := readWhat(p[registry.RestoreWhat].Text)
	if refuse != nil {
		return req, refuse
	}
	if image {
		return cs.readImage(i, ref, p)
	}
	req.data = cs.disk.DataIndexOn(ref, i)
	if req.data < 0 {
		return req, invalidRestore(registry.RestoreWhat, fmt.Sprintf("box %s holds no data %q", cs.fleet.ID(i), ref))
	}
	mode := p[registry.RestoreMode].Text
	if mode == "" {
		mode = registry.ModeFull
	}
	req.mode = restoreMode(slices.Index(restoreModeNames, mode))
	if req.mode >= restoreModes {
		return req, invalidRestore(registry.RestoreMode, "mode is not full, partial or point_in_time")
	}
	if refuse := cs.readInto(i, &req, p[registry.RestoreInto].Text); refuse != nil {
		return req, refuse
	}
	if _, _, ok := cs.toldLoss(req.data, math.MinInt64); req.mode == restorePartial && !ok {
		return req, invalidRestore(registry.RestoreMode, "partial offers only a data with a lost share you were told of")
	}
	req.policy, req.from = p[registry.RestorePolicy].Text, p[registry.RestoreFrom].Text
	at, ok := p[registry.RestoreAt]
	if !ok {
		return req, invalidRestore(registry.RestoreAt, "at is missing")
	}
	req.at = cs.clock.TicksTo(at.Instant)
	return req, cs.findCopy(&req, registry.WhatData+ref)
}

// readWhat reads what a restore restores: the id of the data it names, or,
// for an image (image true), the box.
func readWhat(what string) (ref string, image bool, refuse *registry.Refusal) {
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
func (cs *restoreChoices) readImage(i int, ref string, p registry.Block) (restoreReq, *registry.Refusal) {
	req := restoreReq{into: -1, continuous: -1, data: -1, image: true}
	id := cs.fleet.ID(i)
	_, hasAt := p[registry.RestoreAt]
	policy, from := p[registry.RestorePolicy].Text, p[registry.RestoreFrom].Text
	switch {
	case ref != id || !cs.asks.hasImage(i):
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
	req.at = cs.clock.TicksTo(p[registry.RestoreAt].Instant)
	return req, cs.findCopy(&req, registry.WhatImage+id)
}

// readInto reads a test's box: another box of the kind of box i, never
// beside a partial restore.
func (cs *restoreChoices) readInto(i int, req *restoreReq, into string) *registry.Refusal {
	if into == "" {
		return nil
	}
	k, ok := cs.fleet.Index(into)
	switch {
	case !ok || k == i || cs.sc.Architecture.Boxes[k].Kind != cs.sc.Architecture.Boxes[i].Kind:
		return invalidRestore(registry.RestoreInto, fmt.Sprintf("%q is no other box of the kind of %s", into, cs.fleet.ID(i)))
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
func (cs *restoreChoices) findCopy(req *restoreReq, what string) *registry.Refusal {
	k := cs.policies.index(req.policy)
	if req.policy == "" || k < 0 {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("no policy %q", req.policy))
	}
	set := (*cs.policies)[k].Set()
	if req.mode == restorePointInTime {
		return cs.findPointInTime(req, set, what)
	}
	if set.What != what {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("policy %q does not copy %s", req.policy, what))
	}
	if !slices.Contains(set.Where, req.from) {
		return invalidRestore(registry.RestoreFrom, fmt.Sprintf("%q is no target of policy %q", req.from, req.policy))
	}
	req.copy = slices.IndexFunc(*cs.copies, func(c copyState) bool {
		return c.Policy() == req.policy && c.Target() == req.from && c.Point() == req.at
	})
	if req.copy < 0 {
		return invalidRestore(registry.RestoreAt, fmt.Sprintf("policy %q has no copy at %s on %s", req.policy, registry.InstantText(cs.clock.Instant(req.at)), req.from))
	}
	return nil
}

// findPointInTime finds the full copy a point-in-time request reads first.
func (cs *restoreChoices) findPointInTime(req *restoreReq, set registry.PolicySettings, what string) *registry.Refusal {
	if set.Kind != registry.PolicyContinuous || set.What != what {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("policy %q is no continuous policy of %s", req.policy, what))
	}
	req.continuous = cs.ships.index(req.policy)
	from, to, ok := cs.shipping.window(req.policy)
	if !ok || req.at < cs.clock.TicksTo(from) || req.at > cs.clock.TicksTo(to) {
		return invalidRestore(registry.RestoreAt, fmt.Sprintf("%s is outside policy %q's restorable window", registry.InstantText(cs.clock.Instant(req.at)), req.policy))
	}
	req.copy = -1
	copies := *cs.copies
	for n, c := range copies {
		if c.What() == what && c.Target() == req.from && c.Point() <= req.at && c.Point() >= (*cs.ships)[req.continuous].Since() &&
			cs.fullCopy(c) && (req.copy < 0 || c.Point() >= copies[req.copy].Point()) {
			req.copy = n
		}
	}
	if req.copy < 0 {
		return invalidRestore(registry.RestoreFrom, fmt.Sprintf("no full copy of %s on %q at or before %s", what, req.from, registry.InstantText(cs.clock.Instant(req.at))))
	}
	return nil
}

// fullCopy tells whether copy c is a chain's full copy, its first.
func (cs *restoreChoices) fullCopy(c copyState) bool {
	for _, o := range *cs.copies {
		if o.Chain() == c.Chain() && o.Target() == c.Target() && o.Point() < c.Point() {
			return false
		}
	}
	return true
}

// chainGB is the GB of copy c's chain at its target, up to c: the full copy
// and the incrementals after it.
func (cs *restoreChoices) chainGB(c copyState) float64 {
	var sum float64
	for _, o := range *cs.copies {
		if o.Chain() == c.Chain() && o.Target() == c.Target() && o.Point() <= c.Point() {
			sum += o.GB()
		}
	}
	return sum
}

// chainUsable tells whether every copy of c's chain, up to c, is usable.
func (cs *restoreChoices) chainUsable(c copyState) bool {
	for _, o := range *cs.copies {
		if o.Chain() == c.Chain() && o.Target() == c.Target() && o.Point() <= c.Point() && !o.Usable() {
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
func (cs *restoreChoices) logKBBetween(s *shipState, from, to int64) float64 {
	var kb float64
	for _, l := range s.Log() {
		ds := l.Day()*secondsPerDay - cs.clock.Start()
		lo, hi := max(ds, s.Since()), min(ds+secondsPerDay, s.Shipped())
		if hi <= lo {
			continue
		}
		if over := min(to, hi) - max(from, lo); over > 0 {
			kb += l.KB() * float64(over) / float64(hi-lo)
		}
	}
	return kb
}

// refusal is why a restore of the request into box i cannot start now, nil
// when it can: the state's refusals (MS v0.5 §21.3), box_down,
// restore_running (busy: a restore, a test or a reinstall runs on the box
// it restores into) and hardware_work on the target, no_room on the target
// of a restore or params.into of a test.
func (cs *restoreChoices) refusal(i int, req restoreReq, gb float64, busy bool) *registry.Refusal {
	dest := req.dest(i)
	id := cs.fleet.ID(dest)
	// A test's refusals name its parameter into, a restore's its target.
	state := func(code, msg string) *registry.Refusal {
		r := &registry.Refusal{Code: code, Path: "target", Message: msg}
		if req.into >= 0 {
			r.Path, r.Param = "", registry.RestoreInto
		}
		return r
	}
	switch {
	case busy:
		return state(registry.RefusalRestoreRunning, fmt.Sprintf("a restore, a test or a reinstall is already running on box %s", id))
	case req.image && cs.hardware.OwnWorkInProgress(dest):
		return state(registry.RefusalHardwareWork, fmt.Sprintf("box %s has a rebuild or a reinstall in progress", id))
	case req.image && !cs.asks.downForRecovery(dest):
		return invalidRestore(registry.RestoreWhat, fmt.Sprintf("box %s is not down for a lost array or encryption", id))
	case req.image:
		return nil
	case cs.fleet.State(dest) != registry.BoxUp:
		return state(registry.RefusalBoxDown, fmt.Sprintf("box %s is %s: data is restored only into a box that is up", id, cs.fleet.State(dest)))
	case cs.hardware.OwnWorkInProgress(dest):
		return state(registry.RefusalHardwareWork, fmt.Sprintf("box %s has a rebuild or a reinstall in progress", id))
	}
	if c, bounded := cs.disk.CapacityGB(dest); bounded && req.mode != restorePartial {
		held := cs.disk.StoredOn(dest)
		if req.into >= 0 {
			held = cs.disk.UsedGB(dest)
		}
		if held+gb > c {
			return state(registry.RefusalNoRoom, fmt.Sprintf("box %s lacks the room for %s GB of the copy", id, gbText(gb)))
		}
	}
	return nil
}

// gbText is a size in GB, to the tenth.
func gbText(gb float64) string { return strconv.FormatFloat(math.Ceil(gb*10)/10, 'f', -1, 64) }

// plan makes the restore of the request on box i, started at tick t, or the
// refusal; busy tells that a restore, a test or a reinstall runs on the box
// it restores into.
func (cs *restoreChoices) plan(i int, req restoreReq, t int64, busy bool) (restoreState, *registry.Refusal) {
	c := (*cs.copies)[req.copy]
	set := (*cs.policies)[cs.policies.index(c.Policy())].Set()
	r := restoreState{box: i, src: i, test: req.into >= 0, image: req.image, data: req.data, mode: req.mode, policy: c.Policy(), from: c.Target(),
		point: c.Point(), at: c.Point(), share: 1, proved: c.Test() == copyProved, usable: c.Usable(), dump: set.Method == registry.MethodDump,
		disk: -1, started: t, lossAt: t, phase: restoreStarting}
	if r.image {
		r.sizeGB = cs.estimates.imageGB(i)
	} else {
		r.sizeGB = cs.disk.DataGB(req.data)
	}
	if r.test {
		r.box = req.into
	}
	r.copyGB = cs.chainGB(c)
	r.usable = cs.chainUsable(c)
	switch req.mode {
	case restorePartial:
		at, share, ok := cs.toldLoss(req.data, c.Point())
		if !ok {
			return r, invalidRestore(registry.RestoreMode, "partial offers only a data with a lost share you were told of, which the copy predates")
		}
		r.lossAt, r.share = at, share
		r.copyGB *= share
	case restorePointInTime:
		s := &(*cs.ships)[req.continuous]
		r.at, r.logFrom = req.at, (*cs.policies)[cs.policies.index(req.policy)].Set().Where[0]
		r.copyGB = c.GB()
		r.logGB = cs.logKBBetween(s, c.Point(), req.at) / kbPerGB
		r.usable = r.usable && c.Usable() && !slices.ContainsFunc(s.Broken(), func(b [2]int64) bool { return b[0] <= req.at && b[1] >= c.Point() })
	}
	if refuse := cs.refusal(i, req, r.copyGB+r.logGB, busy); refuse != nil {
		return r, refuse
	}
	r.end = t + restoreStartProved
	if !r.proved {
		r.end = t + restoreStartUntested
	}
	if _, _, removable := registry.SplitRef(r.from, registry.WhereRemovable); removable {
		r.disk = cs.copyDisk(c)
	}
	return r, nil
}

// copyDisk is the removable disk holding copy c, −1 for none.
func (cs *restoreChoices) copyDisk(c copyState) int {
	for _, m := range *cs.media {
		if m.Policy() == c.Policy() && m.Point() == c.Point() && registry.WhereRemovable+cs.fleet.ID(cs.hardware.Reads().PartAt(m.Part())) == c.Target() {
			return m.Part()
		}
	}
	return -1
}

// restorePlan is a restore as planning reads it, copied out of the restore
// when asked (specification_sim_restore_description): the box it restores
// into, its phase and the start's end tick, the removable disk it reads (−1
// for none), whether its copy was proved and is a dump's, its mode, the
// copy's and the log's targets and GB; and, for its current phase, the GB
// its transfer still moves (moving false while it has none).
type restorePlan struct {
	box     int
	phase   restorePhase
	end     int64
	disk    int
	proved  bool
	dump    bool
	mode    restoreMode
	from    string
	logFrom string
	copyGB  float64
	logGB   float64
	left    float64
	moving  bool
}

// slowdown is the divisor of a restore's asked rates: 1.5 for a copy not
// proved by a test.
func (p restorePlan) slowdown() float64 {
	if p.proved {
		return 1
	}
	return untestedSlowdown
}

// expectedEnd is the tick the restore p describes ends at, worked out from
// where it stands and never saved: its current phase's remaining transfer
// (its fixed end for the start) and the phases after it at their nominal
// rates from now, a carried disk's travel added while it is not yet
// fetched. A paused restore's is worked out as if the way came back now. It
// is −1, not known, when a phase still to run has no rate.
//
// @spec-link [[specification_restore_expected_end]]
func (cs *restoreChoices) expectedEnd(p restorePlan) int64 {
	tick := *cs.tick
	end := max(tick, p.end)
	if p.phase > restoreStarting {
		end = tick
	}
	slow := p.slowdown()
	if p.phase <= restoreFetching && p.disk >= 0 {
		m := cs.trips.at(p.disk)
		switch {
		case m.To() != noTrip:
			end += max(m.Arrives()-tick, 0)
		case m.At() >= 0:
			end += clk.Seconds(cs.sc.Hardware.Sites[cs.hardware.Place(cs.hardware.Reads().PartAt(p.disk))].Travel.Time)
		}
	}
	none := false
	left := func(phase restorePhase, gb, mbs float64) {
		if p.phase > phase {
			return
		}
		if p.phase == phase && p.moving {
			gb = p.left
		}
		s := transferSeconds(gb, mbs/slow)
		if s < 0 {
			none = true
			return
		}
		end += s
	}
	left(restoreCopying, p.copyGB, cs.nominalMBs(p, p.from, p.box))
	if p.mode == restorePointInTime {
		left(restoreLogging, p.logGB, cs.nominalMBs(p, p.logFrom, p.box))
		left(restoreReplaying, p.logGB, replayMBs)
	}
	if none {
		return -1
	}
	return end
}

// nominalMBs is the rate the restore p describes asks reading from target
// `from` into box dest, before the slowdown and the line's sharing: the
// lowest of the target's read rate (a removable disk's own), the box's disk
// and the line, a dump's at most 15 GB/h.
func (cs *restoreChoices) nominalMBs(p restorePlan, from string, dest int) float64 {
	src := cs.estimates.targetBox(from)
	rate := cs.estimates.writeMBs(from, src)
	if _, _, removable := registry.SplitRef(from, registry.WhereRemovable); removable && p.disk >= 0 && from == p.from {
		rate = cs.hardware.Reads().RemovableMBs(p.disk)
	}
	rate = min(rate, cs.estimates.boxMBs(dest))
	if src != dest {
		rate = min(rate, cs.estimates.lineMBs(src, dest))
	}
	if p.dump {
		rate = min(rate, dumpRestoreMBs)
	}
	return rate
}
