// @spec-link [[rule_lost_array_loses_declared_data]]
// @spec-link [[rule_zero_loss_changes_nothing]]
// @spec-link [[rule_loss_shock_on_customers]]
// @spec-link [[rule_loss_settles_once]]

package sim

// The data-loss events and their records (MS v0.5 §17, §18, §19): a loss is
// recorded per data when it happens, fails its share of the calls at the
// data's box until a restore covers it, and is judged by the data's tier when
// it is settled. The broken backup's three states, the region outage's reach
// and ransomware's encryption live here too.
//
// A loss carries its settling record (settled, restored, the achieved RPO
// and RTO, b), saved, and settleLoss makes it, once: at the end of the
// restore that covers it, or settle_after after the loss, a covering restore
// running holding the deadline. The b it makes waits for the minute's end in
// the durability state's shocks, which the customers read.
//
// @spec-link [[specification_sim_losses]]
// @spec-link [[rule_data_deleted_event]]
// @spec-link [[rule_ransomware_event]]
// @spec-link [[rule_region_outage_event]]
// @spec-link [[rule_broken_backup]]
// @spec-link [[rule_slow_corruption]]
// @spec-link [[rule_lost_data_leaves_box_serving]]
// @spec-link [[rule_service_tiers_and_objectives]]
// @spec-link [[rule_events_during_a_restore]]

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The notices of the losses (MS v0.5 §21.4).
const (
	NoticeBoxEncrypted NoticeKind = "box_encrypted"
	NoticeDataLost     NoticeKind = "data_lost"
	NoticeRegionOutage NoticeKind = "region_outage"
)

// The causes of a loss, as data_lost names them.
const (
	causeDataDeleted = "data_deleted"
	causeRansomware  = "ransomware"
	causeRegion      = "region_outage"
)

// reasonRansomware is the reason a restore fails when ransomware encrypts
// its box or deletes its copy (MS v0.5 §15.5, §21.4).
const reasonRansomware = "ransomware"

// maxLosses is how many losses a data keeps.
const maxLosses = 4096

// lossState is one loss of a data: its tick, its share, whether the team
// noticed it, whether a restore in progress covers it, and its settling
// record: settled once, with whether a restore settled it, the achieved
// RPO and RTO in seconds then, and b, the shock it gives the customers.
type lossState struct {
	tick     int64
	share    float64
	noticed  bool
	covered  bool
	settled  bool
	restored bool
	rpo, rto int64
	b        float64
}

// The states of a backup_broken event, by their codes: before its time, then
// active, revealed, ended.
const (
	brokenPending brokenPhase = iota
	brokenActive
	brokenRevealed
	brokenEnded
	brokenStates
)

// brokenState is one backup_broken event: its index among the events, its
// target (data.<id> or image.<box>) and its state.
type brokenState struct {
	event  int
	target string
	state  brokenPhase
}

// brokenEvents lists the scenario's backup_broken events, pending.
func (g *Game) brokenEvents() []brokenState {
	var out []brokenState
	for i, ev := range g.sc.Events {
		if ev.Kind == eventBackupBroken {
			out = append(out, brokenState{event: i, target: ev.Target})
		}
	}
	return out
}

// eventBackupBroken is the event kind backup_broken.
const eventBackupBroken = "backup_broken"

// backupBroken tells whether a broken backup is active, or revealed and not
// yet ended, on the target the policy protects: its runs then make unusable
// copies that report success.
func (g *Game) backupBroken(policy string) bool {
	k := g.policyIndex(policy)
	if k < 0 {
		return false
	}
	what := g.dur.policies[k].set.What
	return slices.ContainsFunc(g.dur.broken, func(b brokenState) bool {
		return b.target == what && (b.state == brokenActive || b.state == brokenRevealed)
	})
}

// revealedBroken tells whether a broken backup on what is revealed and not
// yet ended.
func (g *Game) revealedBroken(what string) bool {
	return slices.ContainsFunc(g.dur.broken, func(b brokenState) bool {
		return b.target == what && b.state == brokenRevealed
	})
}

// revealBroken reveals the active broken backups on the target a test or a
// restore met an unusable copy of.
func (g *Game) revealBroken(what string) {
	for i := range g.dur.broken {
		if b := &g.dur.broken[i]; b.target == what && b.state == brokenActive {
			b.state = brokenRevealed
		}
	}
}

// endBroken ends the revealed broken backups on the target a policy was
// re-saved on.
func (g *Game) endBroken(what string) {
	for i := range g.dur.broken {
		if b := &g.dur.broken[i]; b.target == what && b.state == brokenRevealed {
			b.state = brokenEnded
		}
	}
}

// BrokenBackups are the states of the backup_broken events, by event id, as
// the omniscient view and the tests read them.
func (g *Game) BrokenBackups() map[string]string {
	out := map[string]string{}
	for _, b := range g.dur.broken {
		out[g.events[b.event].id] = [...]string{"pending", "active", "revealed", "ended"}[b.state]
	}
	return out
}

// lostShare is the share of data k that is lost: its losses' shares added
// up, capped at 1.
func (g *Game) lostShare(k int) float64 {
	var s float64
	for _, l := range g.disk.data[k].losses {
		s += l.share
	}
	return min(s, 1)
}

// LostShare is the share of data id that is lost, 0 for none or an unknown
// data: the omniscient view's figure.
func (g *Game) LostShare(id string) float64 {
	for k := range g.disk.data {
		if g.disk.data[k].id == id {
			return g.lostShare(k)
		}
	}
	return 0
}

// LossRecord is a loss the data still carries, as the validator's report
// reads it (MS v0.5 §15.3, §23): its data, tick and share, whether it was
// settled, whether a restore settled it, and its achieved RPO and RTO in
// seconds then, and the shock b it gave.
type LossRecord struct {
	Data              string
	Tick              int64
	Share             float64
	Settled, Restored bool
	RPOSecs, RTOSecs  int64
	B                 float64
}

// LossRecords are the losses the data carry, per data in scenario order,
// each data's in the order they happened: those not put back by a restore.
func (g *Game) LossRecords() []LossRecord {
	var out []LossRecord
	for _, d := range g.disk.data {
		for _, l := range d.losses {
			out = append(out, LossRecord{Data: d.id, Tick: l.tick, Share: l.share, Settled: l.settled, Restored: l.restored,
				RPOSecs: l.rpo, RTOSecs: l.rto, B: l.b})
		}
	}
	return out
}

// anyLost tells whether some data has a loss.
func (g *Game) anyLost() bool {
	return slices.ContainsFunc(g.disk.data, func(d dataState) bool { return len(d.losses) > 0 })
}

// markLost sets, on every class of the flow's input at a box holding lost
// data, the lost share of the calls that fail there (MS v0.5 §19); the
// classes elsewhere, and all of them once nothing is lost, are set to 0.
func (g *Game) markLost() {
	if !g.anyLost() && !g.lostMarked {
		return
	}
	g.lostMarked = g.anyLost()
	mark := func(out int, path []pathStep) {
		cls := g.in.Journeys[out].Path
		for k, st := range path {
			cls[k].Lost = 0
			if d := g.disk.dataAt[st.box]; d >= 0 {
				cls[k].Lost = g.lostShare(d)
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

// loseData records a loss of the share of data k at the tick being
// processed: said when noticed, the box left serving, its calls failing that
// share until a restore.
func (g *Game) loseData(k int, share float64, noticed bool, cause string) {
	d := &g.disk.data[k]
	if len(d.losses) >= maxLosses {
		d.losses = slices.Delete(d.losses, 0, 1)
	}
	d.losses = append(d.losses, lossState{tick: g.tick, share: share, noticed: noticed})
	if noticed {
		g.notify(NoticeDataLost, Critical, fmt.Sprintf("Data %s is lost (%s): share %s.", d.id, cause, gbRound(share)),
			Field{Name: "data", Value: registry.WhatData + d.id}, Field{Name: "cause", Value: cause}, Field{Name: "share", Value: gbRound(share)})
	}
	g.markReach()
}

// DeleteData is an operator's deletion of data k (MS v0.5 §17).
func (e *entryGame) DeleteData(k int, share float64, noticed bool) bool {
	e.g.loseData(k, share, noticed, causeDataDeleted)
	return true
}

// BreakBackup makes the backups of the target unusable from now, on behalf of
// the event being fired.
func (e *entryGame) BreakBackup(int) bool {
	g := e.g
	for i := range g.dur.broken {
		b := &g.dur.broken[i]
		if b.event != int(e.origin.index) {
			continue
		}
		if b.state != brokenPending && b.state != brokenEnded {
			return false
		}
		b.state = brokenActive
		return true
	}
	return false
}

// failRestoreInto fails the restore, test, image restore or reinstall into
// box i, if any, for the reason; a restoring box leaves its state as the
// recovery says (MS v0.5 §15.5).
func (g *Game) failRestoreInto(i int, reason string) {
	switch {
	case g.fleet.boxes[i].state == registry.BoxRestoring:
		g.failRecovery(i, reason)
	case g.restoreAt(i) >= 0:
		g.abortRestore(i, reason)
	}
}

// Ransomware is the attacker with credentials (MS v0.5 §17): every copy
// lost but those under an object lock and the removable disks carried off,
// every data lost, every server and database box encrypted and down, a
// restore or a test on it failed, reason ransomware.
func (e *entryGame) Ransomware() bool {
	g := e.g
	effect := false
	kept := g.dur.copies[:0:0]
	for _, c := range g.dur.copies {
		if g.spared(c) {
			kept = append(kept, c)
		} else {
			effect = true
		}
	}
	g.dur.copies = kept
	if g.ransomLogs() {
		effect = true
	}
	for i := range g.fleet.boxes {
		if !g.hasImage(i) {
			continue
		}
		wasEncrypted := g.encrypted(i)
		g.rec(i).encrypted = true
		if g.restoreAt(i) >= 0 || g.reinstalling(i) {
			effect = true
		}
		g.failRestoreInto(i, reasonRansomware)
		if wasEncrypted {
			continue
		}
		effect = true
		if g.fleet.boxes[i].state != registry.BoxDown {
			g.changeBox(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
		}
		g.notify(NoticeBoxEncrypted, Critical, fmt.Sprintf("Box %s is encrypted: pay or restore. Ransom note: your files are gone.", g.fleet.boxes[i].id),
			Field{Name: "box", Value: g.fleet.boxes[i].id})
	}
	for k := range g.disk.data {
		g.loseData(k, 1, true, causeRansomware)
		effect = true
	}
	g.restock()
	g.markReach()
	return effect
}

// spared tells whether copy c survives ransomware: under an object lock
// still in force, or on a removable disk carried away from its box.
func (g *Game) spared(c copyState) bool {
	if c.lockEnd > g.tick {
		return true
	}
	if _, _, removable := registry.SplitRef(c.target, registry.WhereRemovable); removable {
		d := g.copyDisk(c)
		return d >= 0 && !g.medium(d).home()
	}
	return false
}

// cloudBox tells whether box i is rented in the cloud: it stands on no site.
func (g *Game) cloudBox(i int) bool { return g.hardware.place(i) == outside }

// regionBlocks tells whether a region outage in progress cuts box i off.
func (g *Game) regionBlocks(i int) bool { return g.dur.regionUntil > 0 && g.cloudBox(i) }

// RegionOutage starts a cloud region's outage (MS v0.5 §17): every cloud box
// stops serving and cannot be reached until it ends, its state unchanged, a
// restore it reaches failed; with dataLost their data and copies are gone.
func (e *entryGame) RegionOutage(d registry.DurationRange, dataLost bool) bool {
	g := e.g
	end := g.tick + g.drawDuration(e.origin, d)
	effect := false
	if end > g.dur.regionUntil {
		g.dur.regionUntil, effect = end, true
		g.notify(NoticeRegionOutage, Warning, fmt.Sprintf("The cloud region is out until about %s.", registry.InstantText(g.clock.Instant(end))),
			Field{Name: "until", Value: registry.InstantText(g.clock.Instant(end))})
	}
	for i := range g.fleet.boxes {
		if g.cloudBox(i) {
			g.failRestoreInto(i, reasonRegionOutage)
		}
	}
	if dataLost {
		for k := range g.disk.data {
			if g.cloudBox(g.disk.data[k].box) {
				g.loseData(k, 1, true, causeRegion)
				effect = true
			}
		}
		kept := g.dur.copies[:0:0]
		for _, c := range g.dur.copies {
			if _, _, removable := registry.SplitRef(c.target, registry.WhereRemovable); removable || !g.cloudBox(g.targetBox(c.target)) {
				kept = append(kept, c)
			} else {
				effect = true
			}
		}
		g.dur.copies = kept
		if g.regionLogs() {
			effect = true
		}
		g.restock()
	}
	g.markReach()
	return effect
}

// ransomLogs applies ransomware to the continuous policies' logs (MS v0.5
// §17): the log waiting at the source is lost with its data; the log
// shipped is lost, but the segments closed within the policy's object lock
// before the attack, the log then starting at the oldest of them (the whole
// shipped log without a lock). It tells whether any log was touched.
func (g *Game) ransomLogs() bool {
	touched := false
	for k := range g.dur.ships {
		s := &g.dur.ships[k]
		if g.dropWaiting(s) {
			touched = true
		}
		lock := seconds(g.dur.policies[g.policyIndex(s.policy)].set.ObjectLock)
		if len(s.log) == 0 && len(s.broken) == 0 {
			continue
		}
		touched = true
		if lock <= 0 {
			g.dropLog(s)
			continue
		}
		keep := g.tick - lock
		if keep <= s.since {
			continue
		}
		s.log = slices.DeleteFunc(s.log, func(l logDay) bool {
			ds := l.day*secondsPerDay - g.clock.Start()
			lo, hi := max(ds, s.since), min(ds+secondsPerDay, s.shipped)
			return hi <= keep || hi <= lo
		})
		g.keepLogFrom(s, keep)
		s.broken = slices.DeleteFunc(s.broken, func(b [2]int64) bool { return b[1] < keep })
	}
	g.restock()
	return touched
}

// keepLogFrom shortens the shipped log of s to what closed at or after tick
// keep: each UTC day's KB, spread evenly over the part of the day the log
// covers, keeps the share of that part from keep on; the log starts at keep.
func (g *Game) keepLogFrom(s *shipState, keep int64) {
	for n := range s.log {
		l := &s.log[n]
		ds := l.day*secondsPerDay - g.clock.Start()
		lo, hi := max(ds, s.since), min(ds+secondsPerDay, s.shipped)
		if from := max(lo, keep); hi > lo && from > lo {
			l.kb *= float64(hi-from) / float64(hi-lo)
		}
	}
	s.since = max(s.since, keep)
}

// regionLogs applies a region outage with data_lost to the continuous
// policies' logs (MS v0.5 §17): a log shipped to a cloud target and one
// waiting at a cloud source are lost whole. It tells whether any was.
func (g *Game) regionLogs() bool {
	touched := false
	for k := range g.dur.ships {
		s := &g.dur.ships[k]
		set := g.dur.policies[g.policyIndex(s.policy)].set
		if src := g.sourceBox(set.What, 0); src >= 0 && g.cloudBox(src) && g.dropWaiting(s) {
			touched = true
		}
		if _, _, removable := registry.SplitRef(set.Where[0], registry.WhereRemovable); !removable && g.cloudBox(g.targetBox(set.Where[0])) &&
			(len(s.log) > 0 || len(s.broken) > 0) {
			g.dropLog(s)
			touched = true
		}
	}
	g.restock()
	return touched
}

// lossPhase ends, at t, a region outage whose time has passed, and settles,
// without a restore, the losses whose deadline has come (MS v0.5 §19): a
// loss a restore in progress covers waits for its end, and one whose restore
// failed settles at the first tick after.
func (g *Game) lossPhase(t int64) {
	if g.dur.regionUntil > 0 && t >= g.dur.regionUntil {
		g.dur.regionUntil = 0
		g.markReach()
	}
	if !g.anyLost() {
		return
	}
	after := g.settleAfter()
	for k := range g.disk.data {
		for n := range g.disk.data[k].losses {
			if l := &g.disk.data[k].losses[n]; !l.settled && !l.covered && t >= l.tick+after {
				g.settleLoss(k, l, false, 0, 0)
			}
		}
	}
}

// settleAfter is how long after a loss with no restore it is settled, in
// seconds: the scenario's, 72 h when it sets none.
func (g *Game) settleAfter() int64 {
	if g.sc.SettleAfter == 0 {
		return seconds(scenario.DefaultSettleAfter)
	}
	return seconds(g.sc.SettleAfter)
}

// shock is a settled loss's b waiting for the minute's end: the data it was
// lost from, so the segments who call its box.
type shock struct {
	data int
	b    float64
}

// shocksFor are the shocks of the minute's settled losses that segment s
// feels, in loss order: those of data at a box a step of one of its journeys
// calls (MS v0.5 §19).
func (g *Game) shocksFor(s *segment) []float64 {
	var out []float64
	for _, sh := range g.dur.shocks {
		box := g.disk.data[sh.data].box
		if slices.ContainsFunc(s.journeys, func(j journey) bool {
			return slices.ContainsFunc(j.path, func(st pathStep) bool { return st.box == box })
		}) {
			out = append(out, sh.b)
		}
	}
	return out
}

// arrayLostData loses the data of site box i, whose array was just lost
// (MS v0.5 §17: a lost array loses the data on it where data is declared).
func (g *Game) arrayLostData(i int) {
	if k := g.disk.dataAt[i]; k >= 0 {
		g.loseData(k, 1, true, causeArrayLost)
	}
}

// cover marks the losses restore r covers (MS v0.5 §19): those of its data
// since its copy's point, or for a partial restore the told ones. A test and
// an image restore cover none.
func (g *Game) cover(r *restoreState) {
	if r.test || r.image {
		return
	}
	for n := range g.disk.data[r.data].losses {
		l := &g.disk.data[r.data].losses[n]
		l.covered = l.tick >= r.at && (r.mode != restorePartial || l.noticed)
	}
}

// uncover marks no loss of restore r's data covered: the restore ended
// without giving the data back.
func (g *Game) uncover(r *restoreState) {
	if r.test || r.image {
		return
	}
	for n := range g.disk.data[r.data].losses {
		g.disk.data[r.data].losses[n].covered = false
	}
}

// coverLosses ends restore r's cover (a usable restore, ended with outcome
// o at t): each loss it covers is gone, the data back, and each not settled
// yet is settled by it, with one shock for the restore (MS v0.5 §19, D535):
// b = min(1, achieved RPO hours / 24 x share), the share 1 for a full and a
// point-in-time restore, the shares of the losses it settles, capped at 1,
// for a partial one.
func (g *Game) coverLosses(r *restoreState, o restoreOutcome, t int64) {
	if r.test || r.image {
		return
	}
	d := &g.disk.data[r.data]
	var kept []lossState
	var settling []lossState
	var share float64
	for n := range d.losses {
		l := d.losses[n]
		if !l.covered {
			kept = append(kept, l)
			continue
		}
		if !l.settled {
			settling = append(settling, l)
			share += l.share
		}
	}
	d.losses = kept
	if r.mode != restorePartial {
		share = 1
	}
	b := min(1, float64(o.rpo)/calendar.SecondsPerHour/calendar.HoursPerDay*min(share, 1))
	for _, l := range settling {
		g.recordSettled(r.data, &l, true, o.rpo, o.rto, b)
	}
	if len(settling) > 0 && b > 0 {
		g.dur.shocks = append(g.dur.shocks, shock{data: r.data, b: b})
	}
}

// settleLoss settles loss l of data k on its own, once (MS v0.5 §19): a
// loss settled without a restore has b its share; it judges the loss by the
// data's tier (MS v0.5 §18) and keeps b as the shock for the customers' next
// minute. It returns b.
func (g *Game) settleLoss(k int, l *lossState, restored bool, rpo, rto int64) float64 {
	b := l.share
	if restored {
		b = min(1, float64(rpo)/calendar.SecondsPerHour/calendar.HoursPerDay*l.share)
	}
	g.recordSettled(k, l, restored, rpo, rto, b)
	if l.b > 0 {
		g.dur.shocks = append(g.dur.shocks, shock{data: k, b: l.b})
	}
	return l.b
}

// recordSettled writes loss l's settling record, with b, and judges it by
// the data's tier; b is 0 for an achieved RPO of 0.
func (g *Game) recordSettled(k int, l *lossState, restored bool, rpo, rto int64, b float64) {
	l.settled, l.restored, l.rpo, l.rto = true, restored, rpo, rto
	l.b = b
	if restored && rpo == 0 {
		l.b = 0
	}
	g.judgeLoss(k, restored, rpo, rto)
}

// judgeLoss judges a loss settled of data k by its tier: rpo_met fails when
// the achieved RPO exceeds the target, rto_met when the achieved RTO does,
// both when no restore settled it.
func (g *Game) judgeLoss(k int, restored bool, rpo, rto int64) {
	d := &g.disk.data[k]
	t := g.dataTargets(k)
	if t.RPO > 0 && (!restored || rpo > seconds(t.RPO)) {
		d.rpoFailed = true
	}
	if t.RTO > 0 && (!restored || rto > seconds(t.RTO)) {
		d.rtoFailed = true
	}
}

// dataTargets are data k's tier targets.
func (g *Game) dataTargets(k int) scenario.Targets {
	return g.sc.Architecture.Boxes[g.disk.data[k].box].Data.Targets
}

// objectiveData are the data's figures the tier objectives are judged on.
func (g *Game) objectiveData() []registry.ObjectiveData {
	if len(g.disk.data) == 0 {
		return nil
	}
	out := make([]registry.ObjectiveData, len(g.disk.data))
	for k, d := range g.disk.data {
		t := g.dataTargets(k)
		out[k] = registry.ObjectiveData{ID: d.id, RPO: t.RPO, RTO: t.RTO, RPOFailed: d.rpoFailed, RTOFailed: d.rtoFailed,
			Unsettled: slices.ContainsFunc(d.losses, func(l lossState) bool { return !l.settled })}
	}
	return out
}

// lossTarget resolves the target of a data-loss event of kind k.
func (g *Game) lossTarget(k registry.TargetKind, target string) (int, bool) {
	if k == registry.TargetData {
		return g.eventTargetData(target)
	}
	return g.eventTargetBackup(target)
}

// eventTargetBackup resolves a backup_broken target, data.<id> or
// image.<box>: a data's index, or the data count plus the box's index.
func (g *Game) eventTargetBackup(target string) (int, bool) {
	prefix, id, _ := registry.SplitRef(target, registry.WhatData, registry.WhatImage)
	switch prefix {
	case registry.WhatData:
		if k := slices.IndexFunc(g.disk.data, func(d dataState) bool { return d.id == id }); k >= 0 {
			return k, true
		}
	case registry.WhatImage:
		if i, ok := g.fleet.boxByID[id]; ok && g.hasImage(i) {
			return len(g.disk.data) + i, true
		}
	}
	return 0, false
}

// eventTargetData resolves a data_deleted target, data.<id>.
func (g *Game) eventTargetData(target string) (int, bool) {
	id, ok := strings.CutPrefix(target, registry.WhatData)
	if !ok {
		return 0, false
	}
	k := slices.IndexFunc(g.disk.data, func(d dataState) bool { return d.id == id })
	return k, k >= 0
}

// The losses' group of the durability section (group 5): per data in
// scenario order, its losses, a count then each, then whether a settled loss
// failed its rpo_met and its rto_met.
func (g *Game) encodeLosses(e *encoder) {
	for _, d := range g.disk.data {
		e.Int(int64(len(d.losses)))
		for _, l := range d.losses {
			e.Int(l.tick)
			e.Float(l.share)
			e.Bool(l.noticed)
			e.Bool(l.covered)
			e.Bool(l.settled)
			e.Bool(l.restored)
			e.Int(l.rpo)
			e.Int(l.rto)
			e.Float(l.b)
		}
		e.Bool(d.rpoFailed)
		e.Bool(d.rtoFailed)
	}
	e.Int(int64(len(g.dur.shocks)))
	for _, sh := range g.dur.shocks {
		e.Int(int64(sh.data))
		e.Float(sh.b)
	}
}

// decodeLosses reads what encodeLosses writes, refusing a count above its
// cap, a tick beyond the game's, and a figure out of range.
func (g *Game) decodeLosses(d *decoder) {
	for k := range g.disk.data {
		dt := &g.disk.data[k]
		dt.losses = nil
		n := d.Count(8)
		if d.Err() == nil && n > maxLosses {
			d.Fail("durability: data %s has %d losses, more than %d", dt.id, n, maxLosses)
		}
		for range n {
			if d.Err() != nil {
				return
			}
			dt.losses = append(dt.losses, g.decodeLoss(d, dt.id))
		}
		dt.rpoFailed, dt.rtoFailed = d.Bool(), d.Bool()
	}
	g.dur.shocks = nil
	n := d.Count(8)
	for range n {
		sh := shock{data: int(d.Int()), b: d.Float()}
		switch {
		case d.Err() != nil:
			return
		case sh.data < 0 || sh.data >= len(g.disk.data) || !detmath.IsFinite(sh.b) || sh.b <= 0 || sh.b > 1:
			d.Fail("durability: a shock out of range")
			return
		}
		g.dur.shocks = append(g.dur.shocks, sh)
	}
}

// decodeLoss reads one loss of data id.
func (g *Game) decodeLoss(d *decoder, id string) lossState {
	l := lossState{tick: d.Int(), share: d.Float(), noticed: d.Bool(), covered: d.Bool(), settled: d.Bool(),
		restored: d.Bool(), rpo: d.Int(), rto: d.Int(), b: d.Float()}
	switch {
	case d.Err() != nil:
	case l.tick < 0 || l.tick > g.tick || l.rpo < 0 || l.rto < 0:
		d.Fail("durability: a loss of data %s out of range", id)
	case !detmath.IsFinite(l.share) || l.share <= 0 || l.share > 1 || !detmath.IsFinite(l.b) || l.b < 0 || l.b > 1:
		d.Fail("durability: a loss of data %s has a figure out of range", id)
	case l.restored && !l.settled:
		d.Fail("durability: a loss of data %s restored and not settled", id)
	}
	return l
}

// The broken backups' group (group 8): each backup_broken event's state; and
// the region outage's end tick, 0 for none, which the section also keeps.
func (g *Game) encodeBroken(e *encoder) {
	for _, b := range g.dur.broken {
		e.Byte(uint8(b.state))
	}
	e.Int(g.dur.regionUntil)
}

// decodeBroken reads what encodeBroken writes.
func (g *Game) decodeBroken(d *decoder) {
	g.dur.broken = g.brokenEvents()
	for i := range g.dur.broken {
		g.dur.broken[i].state = brokenPhase(d.Enum(uint8(brokenStates), "broken backup state"))
	}
	g.dur.regionUntil = d.Int()
	if d.Err() == nil && g.dur.regionUntil < 0 {
		d.Fail("durability: a region outage ends at tick %d", g.dur.regionUntil)
	}
}
