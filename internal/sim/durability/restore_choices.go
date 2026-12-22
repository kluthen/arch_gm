package durability

// The restore choices (MS v0.5.2 §8: what can be restored, from what, and
// why not): a restore's request read from its parameters and checked, the
// copy it names found, the restore planned from it or refused; and the
// planning of a restore's time and way, from a description of the restore
// (restorePlan), never its running record.
//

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
func (cs *restoreChoices) bind(lo Lower, dur *records, sh *shipping, es *estimates, m *media, asks restoreAsks) {
	*cs = restoreChoices{policies: &dur.policies, copies: &dur.copies, ships: &dur.ships, media: &dur.media, loss: &dur.loss,
		shipping: sh, estimates: es, trips: m, asks: asks, clock: lo.Clock, tick: lo.Tick, sc: lo.Scenario, fleet: lo.Fleet,
		disk: lo.Disk, hardware: lo.Hardware}
}

// restoreReq is a restore's request, read from its parameters: the data,
// the mode, the copy named, a test's box (−1 for none), and for a point in
// time, the chosen tick and the continuous policy's log.
type restoreReq struct {
	Data       int
	Image      bool
	Reinstall  bool
	Mode       restoreMode
	Policy     string
	From       string
	At         int64
	Copy       int
	Into       int
	Continuous int
}

// dest is the box the request on box i restores into: a test's box, or i.
func (req restoreReq) dest(i int) int {
	if req.Into >= 0 {
		return req.Into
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
	return (*cs.loss)[k].told(since)
}

// read reads and checks a restore's parameters on box i: invalid_params on
// the parameter that fails (MS v0.5 §21.3).
// @spec-link [[rule_restore_modes]]
func (cs *restoreChoices) read(i int, p registry.Block) (restoreReq, *registry.Refusal) {
	req := restoreReq{Into: -1, Continuous: -1}
	ref, image, refuse := readWhat(p[registry.RestoreWhat].Text)
	if refuse != nil {
		return req, refuse
	}
	if image {
		return cs.readImage(i, ref, p)
	}
	req.Data = cs.disk.DataIndexOn(ref, i)
	if req.Data < 0 {
		return req, invalidRestore(registry.RestoreWhat, fmt.Sprintf("box %s holds no data %q", cs.fleet.ID(i), ref))
	}
	mode := p[registry.RestoreMode].Text
	if mode == "" {
		mode = registry.ModeFull
	}
	req.Mode = restoreMode(slices.Index(restoreModeNames, mode))
	if req.Mode >= restoreModes {
		return req, invalidRestore(registry.RestoreMode, "mode is not full, partial or point_in_time")
	}
	if refuse := cs.readInto(i, &req, p[registry.RestoreInto].Text); refuse != nil {
		return req, refuse
	}
	if _, _, ok := cs.toldLoss(req.Data, math.MinInt64); req.Mode == restorePartial && !ok {
		return req, invalidRestore(registry.RestoreMode, "partial offers only a data with a lost share you were told of")
	}
	req.Policy, req.From = p[registry.RestorePolicy].Text, p[registry.RestoreFrom].Text
	at, ok := p[registry.RestoreAt]
	if !ok {
		return req, invalidRestore(registry.RestoreAt, "at is missing")
	}
	req.At = cs.clock.TicksTo(at.Instant)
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
	req := restoreReq{Into: -1, Continuous: -1, Data: -1, Image: true}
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
		req.Reinstall = true
		return req, nil
	case !hasAt:
		return req, invalidRestore(registry.RestoreAt, "at is missing")
	}
	req.Policy, req.From = policy, from
	req.At = cs.clock.TicksTo(p[registry.RestoreAt].Instant)
	return req, cs.findCopy(&req, registry.WhatImage+id)
}

// readInto reads a test's box: another box of the kind of box i, never
// beside a partial restore.
// @spec-link [[rule_restore_test]]
func (cs *restoreChoices) readInto(i int, req *restoreReq, into string) *registry.Refusal {
	if into == "" {
		return nil
	}
	k, ok := cs.fleet.Index(into)
	switch {
	case !ok || k == i || cs.sc.Architecture.Boxes[k].Kind != cs.sc.Architecture.Boxes[i].Kind:
		return invalidRestore(registry.RestoreInto, fmt.Sprintf("%q is no other box of the kind of %s", into, cs.fleet.ID(i)))
	case req.Mode == restorePartial:
		return invalidRestore(registry.RestoreMode, "a partial restore is never a test: it takes no into")
	}
	req.Into = k
	return nil
}

// findCopy finds the copy a request names (MS v0.5 §21.3): for a full or a
// partial restore the copy at that point on that target, of a policy of the
// data; for a point in time, the latest full copy at the target at or
// before the chosen time, within the continuous policy's restorable window.
func (cs *restoreChoices) findCopy(req *restoreReq, what string) *registry.Refusal {
	k := cs.policies.index(req.Policy)
	if req.Policy == "" || k < 0 {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("no policy %q", req.Policy))
	}
	set := (*cs.policies)[k].Set()
	if req.Mode == restorePointInTime {
		return cs.findPointInTime(req, set, what)
	}
	if set.What != what {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("policy %q does not copy %s", req.Policy, what))
	}
	if !slices.Contains(set.Where, req.From) {
		return invalidRestore(registry.RestoreFrom, fmt.Sprintf("%q is no target of policy %q", req.From, req.Policy))
	}
	req.Copy = slices.IndexFunc(*cs.copies, func(c copyState) bool {
		return c.Policy() == req.Policy && c.Target() == req.From && c.Point() == req.At
	})
	if req.Copy < 0 {
		return invalidRestore(registry.RestoreAt, fmt.Sprintf("policy %q has no copy at %s on %s", req.Policy, registry.InstantText(cs.clock.Instant(req.At)), req.From))
	}
	return nil
}

// findPointInTime finds the full copy a point-in-time request reads first.
func (cs *restoreChoices) findPointInTime(req *restoreReq, set registry.PolicySettings, what string) *registry.Refusal {
	if set.Kind != registry.PolicyContinuous || set.What != what {
		return invalidRestore(registry.RestorePolicy, fmt.Sprintf("policy %q is no continuous policy of %s", req.Policy, what))
	}
	req.Continuous = cs.ships.index(req.Policy)
	from, to, ok := cs.shipping.window(req.Policy)
	if !ok || req.At < cs.clock.TicksTo(from) || req.At > cs.clock.TicksTo(to) {
		return invalidRestore(registry.RestoreAt, fmt.Sprintf("%s is outside policy %q's restorable window", registry.InstantText(cs.clock.Instant(req.At)), req.Policy))
	}
	req.Copy = -1
	copies := *cs.copies
	for n, c := range copies {
		if c.What() == what && c.Target() == req.From && c.Point() <= req.At && c.Point() >= (*cs.ships)[req.Continuous].Since() &&
			cs.fullCopy(c) && (req.Copy < 0 || c.Point() >= copies[req.Copy].Point()) {
			req.Copy = n
		}
	}
	if req.Copy < 0 {
		return invalidRestore(registry.RestoreFrom, fmt.Sprintf("no full copy of %s on %q at or before %s", what, req.From, registry.InstantText(cs.clock.Instant(req.At))))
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
// @spec-link [[rule_restore_button]]
func (cs *restoreChoices) refusal(i int, req restoreReq, gb float64, busy bool) *registry.Refusal {
	dest := req.dest(i)
	id := cs.fleet.ID(dest)
	// A test's refusals name its parameter into, a restore's its target.
	state := func(code, msg string) *registry.Refusal {
		r := &registry.Refusal{Code: code, Path: "target", Message: msg}
		if req.Into >= 0 {
			r.Path, r.Param = "", registry.RestoreInto
		}
		return r
	}
	switch {
	case busy:
		return state(registry.RefusalRestoreRunning, fmt.Sprintf("a restore, a test or a reinstall is already running on box %s", id))
	case req.Image && cs.hardware.Work().OwnWorkInProgress(dest):
		return state(registry.RefusalHardwareWork, fmt.Sprintf("box %s has a rebuild or a reinstall in progress", id))
	case req.Image && !cs.asks.downForRecovery(dest):
		return invalidRestore(registry.RestoreWhat, fmt.Sprintf("box %s is not down for a lost array or encryption", id))
	case req.Image:
		return nil
	case cs.fleet.State(dest) != registry.BoxUp:
		return state(registry.RefusalBoxDown, fmt.Sprintf("box %s is %s: data is restored only into a box that is up", id, cs.fleet.State(dest)))
	case cs.hardware.Work().OwnWorkInProgress(dest):
		return state(registry.RefusalHardwareWork, fmt.Sprintf("box %s has a rebuild or a reinstall in progress", id))
	}
	if c, bounded := cs.disk.CapacityGB(dest); bounded && req.Mode != restorePartial {
		held := cs.disk.StoredOn(dest)
		if req.Into >= 0 {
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

// copyDisk is the removable disk holding copy c, −1 for none.
func (cs *restoreChoices) copyDisk(c copyState) int {
	for _, m := range *cs.media {
		if m.Policy() == c.Policy() && m.Point() == c.Point() && registry.WhereRemovable+cs.fleet.ID(cs.hardware.Parts().At(m.Part())) == c.Target() {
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
// @spec-link [[specification_sim_restore_description]]
type restorePlan struct {
	Box     int
	Phase   restorePhase
	End     int64
	Disk    int
	Proved  bool
	Dump    bool
	Mode    restoreMode
	From    string
	LogFrom string
	CopyGB  float64
	LogGB   float64
	Left    float64
	Moving  bool
}

// slowdown is the divisor of a restore's asked rates: 1.5 for a copy not
// proved by a test.
func (p restorePlan) slowdown() float64 {
	if p.Proved {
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
// @spec-link [[specification_sim_restore_description]]
// @spec-link [[rule_restore_phases_and_time]]
func (cs *restoreChoices) expectedEnd(p restorePlan) int64 {
	tick := *cs.tick
	end := max(tick, p.End)
	if p.Phase > restoreStarting {
		end = tick
	}
	slow := p.slowdown()
	if p.Phase <= restoreFetching && p.Disk >= 0 {
		m := cs.trips.at(p.Disk)
		switch {
		case m.To() != noTrip:
			end += max(m.Arrives()-tick, 0)
		case m.At() >= 0:
			end += clk.Seconds(cs.sc.Hardware.Sites[cs.hardware.Power().Place(cs.hardware.Parts().At(p.Disk))].Travel.Time)
		}
	}
	none := false
	left := func(phase restorePhase, gb, mbs float64) {
		if p.Phase > phase {
			return
		}
		if p.Phase == phase && p.Moving {
			gb = p.Left
		}
		s := TransferSeconds(gb, mbs/slow)
		if s < 0 {
			none = true
			return
		}
		end += s
	}
	left(restoreCopying, p.CopyGB, cs.nominalMBs(p, p.From, p.Box))
	if p.Mode == restorePointInTime {
		left(restoreLogging, p.LogGB, cs.nominalMBs(p, p.LogFrom, p.Box))
		left(restoreReplaying, p.LogGB, replayMBs)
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
// @spec-link [[rule_restore_phases_and_time]]
func (cs *restoreChoices) nominalMBs(p restorePlan, from string, dest int) float64 {
	src := cs.estimates.targetBox(from)
	rate := cs.estimates.writeMBs(from, src)
	if _, _, removable := registry.SplitRef(from, registry.WhereRemovable); removable && p.Disk >= 0 && from == p.From {
		rate = cs.hardware.Inventory().RemovableMBs(p.Disk)
	}
	rate = min(rate, cs.estimates.boxMBs(dest))
	if src != dest {
		rate = min(rate, cs.estimates.lineMBs(src, dest))
	}
	if p.Dump {
		rate = min(rate, DumpRestoreMBs)
	}
	return rate
}
