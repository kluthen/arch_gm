package durability

// The data-loss events and their records (MS v0.5 §17, §18, §19): a loss is
// recorded per data when it happens, fails its share of the calls at the
// data's box until a restore covers it, and is judged by the data's tier when
// it is settled. The broken backup's three states live here too; ransomware
// and the region's outage, which lose data, are the front's routines
// (durability.go).
//
// A loss carries its settling record (settled, restored, the achieved RPO
// and RTO, b), saved, and losses.settle makes it, once: at the end of the
// restore that covers it, or settle_after after the loss, a covering restore
// running holding the deadline. The b it makes waits for the minute's end in
// the front's shocks, which the customers read.
//
// @spec-link [[specification_sim_losses]]

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kluthen/arch_gm/internal/sim/notice"

	"github.com/kluthen/arch_gm/internal/sim/boxes"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The notices of the losses (MS v0.5 §21.4).
const (
	NoticeBoxEncrypted notice.Kind = "box_encrypted"
	NoticeDataLost     notice.Kind = "data_lost"
	NoticeRegionOutage notice.Kind = "region_outage"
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

// dataLoss is one data's loss record, durability's, indexed as the data are:
// its losses not yet restored, oldest first, and whether a settled loss failed
// its tier's RPO or RTO objective.
type dataLoss struct {
	losses               []lossState
	rpoFailed, rtoFailed bool
}

// told is the loss of this data a partial restore restores (MS v0.5 §15.1,
// D527): the losses the team told the player of, at or after tick since (a
// copy's point); its tick is the earliest's, its share their sum capped at
// 1. ok is false with none.
func (d *dataLoss) told(since int64) (at int64, share float64, ok bool) {
	for _, l := range d.losses {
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

// lossCover is a restore as the losses read it when it covers, uncovers or
// settles them (MS v0.5 §19), copied out of the restore: the data it
// restores, the copy's point it restores from, whether it is partial (it
// covers the told losses only), and none for a test or an image restore,
// which cover no loss.
type lossCover struct {
	Data    int
	At      int64
	Partial bool
	None    bool
}

// losses are what was lost, and whether the targets were met (MS v0.5.2
// §8): each data's loss records, the broken backups' states and the shocks
// waiting for the customers' minute, their records; the policies' records
// they read (what a policy protects); the recovery (whether a box has an
// image); and the scenario, the tick, the boxes, the disks, the flow's plan
// (the share lost at a box) and the outbox.
type losses struct {
	loss     *[]dataLoss
	broken   *[]brokenState
	shocks   *[]shock
	policies *policyList
	recovery *recovery
	sc       *scenario.Scenario
	tick     *int64
	fleet    *boxes.Fleet
	disk     *disks.Disks
	traffic  *traffic.Traffic
	outbox   *noticeOutbox
}

// bind hands the losses their records and the policies' in rec, the
// recovery and the lower things they read.
func (ls *losses) bind(lo Lower, rec *records, rc *recovery) {
	*ls = losses{loss: &rec.loss, broken: &rec.broken, shocks: &rec.shocks, policies: &rec.policies, recovery: rc, sc: lo.Scenario,
		tick: lo.Tick, fleet: lo.Fleet, disk: lo.Disk, traffic: lo.Traffic, outbox: lo.Outbox}
}

// build takes the scenario's backup_broken events, pending.
func (ls *losses) build() { *ls.broken = ls.brokenEvents() }

// brokenEvents lists the scenario's backup_broken events, pending.
func (ls *losses) brokenEvents() []brokenState {
	var out []brokenState
	for i, ev := range ls.sc.Events {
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
func (ls *losses) backupBroken(policy string) bool {
	k := ls.policies.index(policy)
	if k < 0 {
		return false
	}
	what := (*ls.policies)[k].Set().What
	return slices.ContainsFunc(*ls.broken, func(b brokenState) bool {
		return b.target == what && (b.state == brokenActive || b.state == brokenRevealed)
	})
}

// revealedBroken tells whether a broken backup on what is revealed and not
// yet ended.
func (ls *losses) revealedBroken(what string) bool {
	return slices.ContainsFunc(*ls.broken, func(b brokenState) bool {
		return b.target == what && b.state == brokenRevealed
	})
}

// revealBroken reveals the active broken backups on the target a test or a
// restore met an unusable copy of.
// @spec-link [[rule_broken_backup]]
func (ls *losses) revealBroken(what string) {
	for i := range *ls.broken {
		if b := &(*ls.broken)[i]; b.target == what && b.state == brokenActive {
			b.state = brokenRevealed
		}
	}
}

// endBroken ends the revealed broken backups on the target a policy was
// re-saved on.
// @spec-link [[rule_broken_backup]]
func (ls *losses) endBroken(what string) {
	for i := range *ls.broken {
		if b := &(*ls.broken)[i]; b.target == what && b.state == brokenRevealed {
			b.state = brokenEnded
		}
	}
}

// brokenStates are the states of the backup_broken events, by event id, as
// the omniscient view and the tests read them.
func (ls *losses) brokenStates() map[string]string {
	out := map[string]string{}
	for _, b := range *ls.broken {
		out[ls.sc.Events[b.event].ID] = [...]string{"pending", "active", "revealed", "ended"}[b.state]
	}
	return out
}

// lostShare is the share of data k that is lost: its losses' shares added
// up, capped at 1.
func (ls *losses) lostShare(k int) float64 {
	var s float64
	for _, l := range (*ls.loss)[k].losses {
		s += l.share
	}
	return min(s, 1)
}

// lostShareOf is the share of data id that is lost, 0 for none or an
// unknown data: the omniscient view's figure.
func (ls *losses) lostShareOf(id string) float64 {
	if k := ls.disk.DataIndex(id); k >= 0 {
		return ls.lostShare(k)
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

// records are the losses the data carry, per data in scenario order, each
// data's in the order they happened: those not put back by a restore.
func (ls *losses) records() []LossRecord {
	var out []LossRecord
	for k, d := range *ls.loss {
		for _, l := range d.losses {
			out = append(out, LossRecord{Data: ls.disk.DataID(k), Tick: l.tick, Share: l.share, Settled: l.settled, Restored: l.restored,
				RPOSecs: l.rpo, RTOSecs: l.rto, B: l.b})
		}
	}
	return out
}

// anyLost tells whether some data has a loss.
func (ls *losses) anyLost() bool {
	return slices.ContainsFunc(*ls.loss, func(d dataLoss) bool { return len(d.losses) > 0 })
}

// tellLost tells traffic the share of data k that is lost, on its box: the
// calls that fail there read it (MS v0.5 §19). It follows every change of
// the data's losses: a loss started, one dropped for the cap, the losses a
// restore gave back, and a save's.
// @spec-link [[rule_lost_data_leaves_box_serving]]
func (ls *losses) tellLost(k int) {
	ls.traffic.SetLost(ls.disk.DataBox(k), ls.lostShare(k))
}

// lose records a loss of the share of data k at the tick being processed:
// said when noticed, the box left serving, its calls failing that share
// until a restore.
// @spec-link [[rule_data_deleted_event]]
// @spec-link [[rule_slow_corruption]]
func (ls *losses) lose(k int, share float64, noticed bool, cause string) {
	d := &(*ls.loss)[k]
	if len(d.losses) >= maxLosses {
		d.losses = slices.Delete(d.losses, 0, 1)
	}
	d.losses = append(d.losses, lossState{tick: *ls.tick, share: share, noticed: noticed})
	ls.tellLost(k)
	if noticed {
		ls.outbox.Notify(*ls.tick, NoticeDataLost, notice.Critical, fmt.Sprintf("Data %s is lost (%s): share %s.", ls.disk.DataID(k), cause, gbRound(share)),
			notice.Field{Name: "data", Value: registry.WhatData + ls.disk.DataID(k)}, notice.Field{Name: "cause", Value: cause}, notice.Field{Name: "share", Value: gbRound(share)})
	}
}

// breakBackup makes the backups of the target of backup_broken event
// number event unusable from now; false when it is already active or
// revealed.
func (ls *losses) breakBackup(event int) bool {
	for i := range *ls.broken {
		b := &(*ls.broken)[i]
		if b.event != event {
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

// settleDue settles at t, without a restore, the losses whose deadline has
// come (MS v0.5 §19): a loss a restore in progress covers waits for its end,
// and one whose restore failed settles at the first tick after.
// @spec-link [[rule_loss_settles_once]]
func (ls *losses) settleDue(t int64) {
	if !ls.anyLost() {
		return
	}
	after := ls.settleAfter()
	for k := range ls.disk.DataCount() {
		for n := range (*ls.loss)[k].losses {
			if l := &(*ls.loss)[k].losses[n]; !l.settled && !l.covered && t >= l.tick+after {
				ls.settle(k, l, false, 0, 0)
			}
		}
	}
}

// settleAfter is how long after a loss with no restore it is settled, in
// seconds: the scenario's, 72 h when it sets none.
func (ls *losses) settleAfter() int64 {
	if ls.sc.SettleAfter == 0 {
		return clk.Seconds(scenario.DefaultSettleAfter)
	}
	return clk.Seconds(ls.sc.SettleAfter)
}

// shock is a settled loss's b waiting for the minute's end: the data it was
// lost from, so the segments who call its box.
type shock struct {
	data int
	b    float64
}

// anyShock tells whether a settled loss's shock waits for the minute.
func (ls *losses) anyShock() bool { return len(*ls.shocks) > 0 }

// clearShocks empties the shocks, once the customers' minute felt them.
func (ls *losses) clearShocks() { *ls.shocks = (*ls.shocks)[:0] }

// shocksFor are the shocks of the minute's settled losses that a segment
// feels, in loss order: those of data at a box one of its journeys calls
// (calls, MS v0.5 §19).
// @spec-link [[rule_loss_shock_on_customers]]
func (ls *losses) shocksFor(calls func(box int) bool) []float64 {
	var out []float64
	for _, sh := range *ls.shocks {
		if calls(ls.disk.DataBox(sh.data)) {
			out = append(out, sh.b)
		}
	}
	return out
}

// arrayLost loses the data of site box i, whose array was just lost (MS
// v0.5 §17: a lost array loses the data on it where data is declared).
// @spec-link [[rule_lost_array_loses_declared_data]]
func (ls *losses) arrayLost(i int) {
	if k := ls.disk.DataOn(i); k >= 0 {
		ls.lose(k, 1, true, site.CauseArrayLost)
	}
}

// cover marks the losses restore c covers (MS v0.5 §19): those of its data
// since its copy's point, or for a partial restore the told ones. A test and
// an image restore cover none.
// @spec-link [[rule_slow_corruption]]
func (ls *losses) cover(c lossCover) {
	if c.None {
		return
	}
	for n := range (*ls.loss)[c.Data].losses {
		l := &(*ls.loss)[c.Data].losses[n]
		l.covered = l.tick >= c.At && (!c.Partial || l.noticed)
	}
}

// uncover marks no loss of restore c's data covered: the restore ended
// without giving the data back.
// @spec-link [[rule_events_during_a_restore]]
func (ls *losses) uncover(c lossCover) {
	if c.None {
		return
	}
	for n := range (*ls.loss)[c.Data].losses {
		(*ls.loss)[c.Data].losses[n].covered = false
	}
}

// coverLosses ends restore c's cover (a usable restore, ended with an
// achieved RPO and RTO of rpo and rto): each loss it covers is gone, the
// data back, and each not settled yet is settled by it, with one shock for
// the restore (MS v0.5 §19, D535):
// b = min(1, achieved RPO hours / 24 x share), the share 1 for a full and a
// point-in-time restore, the shares of the losses it settles, capped at 1,
// for a partial one.
// @spec-link [[rule_loss_shock_on_customers]]
// @spec-link [[rule_loss_settles_once]]
func (ls *losses) coverLosses(c lossCover, rpo, rto int64) {
	if c.None {
		return
	}
	d := &(*ls.loss)[c.Data]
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
	ls.tellLost(c.Data)
	if !c.Partial {
		share = 1
	}
	b := min(1, float64(rpo)/calendar.SecondsPerHour/calendar.HoursPerDay*min(share, 1))
	for _, l := range settling {
		ls.recordSettled(c.Data, &l, true, rpo, rto, b)
	}
	if len(settling) > 0 && b > 0 {
		*ls.shocks = append(*ls.shocks, shock{data: c.Data, b: b})
	}
}

// settle settles loss l of data k on its own, once (MS v0.5 §19): a
// loss settled without a restore has b its share; it judges the loss by the
// data's tier (MS v0.5 §18) and keeps b as the shock for the customers' next
// minute. It returns b.
// @spec-link [[rule_loss_shock_on_customers]]
func (ls *losses) settle(k int, l *lossState, restored bool, rpo, rto int64) float64 {
	b := l.share
	if restored {
		b = min(1, float64(rpo)/calendar.SecondsPerHour/calendar.HoursPerDay*l.share)
	}
	ls.recordSettled(k, l, restored, rpo, rto, b)
	if l.b > 0 {
		*ls.shocks = append(*ls.shocks, shock{data: k, b: l.b})
	}
	return l.b
}

// recordSettled writes loss l's settling record, with b, and judges it by
// the data's tier; b is 0 for an achieved RPO of 0.
// @spec-link [[rule_zero_loss_changes_nothing]]
func (ls *losses) recordSettled(k int, l *lossState, restored bool, rpo, rto int64, b float64) {
	l.settled, l.restored, l.rpo, l.rto = true, restored, rpo, rto
	l.b = b
	if restored && rpo == 0 {
		l.b = 0
	}
	ls.judge(k, restored, rpo, rto)
}

// judge judges a loss settled of data k by its tier: rpo_met fails when
// the achieved RPO exceeds the target, rto_met when the achieved RTO does,
// both when no restore settled it.
// @spec-link [[rule_service_tiers_and_objectives]]
func (ls *losses) judge(k int, restored bool, rpo, rto int64) {
	d := &(*ls.loss)[k]
	t := ls.targets(k)
	if t.RPO > 0 && (!restored || rpo > clk.Seconds(t.RPO)) {
		d.rpoFailed = true
	}
	if t.RTO > 0 && (!restored || rto > clk.Seconds(t.RTO)) {
		d.rtoFailed = true
	}
}

// targets are data k's tier targets.
func (ls *losses) targets(k int) scenario.Targets {
	return ls.sc.Architecture.Boxes[ls.disk.DataBox(k)].Data.Targets
}

// objectiveData are the data's figures the tier objectives are judged on.
// @spec-link [[rule_service_tiers_and_objectives]]
func (ls *losses) objectiveData() []registry.ObjectiveData {
	if ls.disk.DataCount() == 0 {
		return nil
	}
	out := make([]registry.ObjectiveData, ls.disk.DataCount())
	for k, d := range *ls.loss {
		t := ls.targets(k)
		out[k] = registry.ObjectiveData{ID: ls.disk.DataID(k), RPO: t.RPO, RTO: t.RTO, RPOFailed: d.rpoFailed, RTOFailed: d.rtoFailed,
			Unsettled: slices.ContainsFunc(d.losses, func(l lossState) bool { return !l.settled })}
	}
	return out
}

// target resolves the target of a data-loss event of kind k.
func (ls *losses) target(k registry.TargetKind, target string) (int, bool) {
	if k == registry.TargetData {
		return ls.targetData(target)
	}
	return ls.targetBackup(target)
}

// targetBackup resolves a backup_broken target, data.<id> or image.<box>:
// a data's index, or the data count plus the box's index.
func (ls *losses) targetBackup(target string) (int, bool) {
	prefix, id, _ := registry.SplitRef(target, registry.WhatData, registry.WhatImage)
	switch prefix {
	case registry.WhatData:
		if k := ls.disk.DataIndex(id); k >= 0 {
			return k, true
		}
	case registry.WhatImage:
		if i, ok := ls.fleet.Index(id); ok && ls.recovery.hasImage(i) {
			return ls.disk.DataCount() + i, true
		}
	}
	return 0, false
}

// targetData resolves a data_deleted target, data.<id>.
// @spec-link [[rule_data_deleted_event]]
func (ls *losses) targetData(target string) (int, bool) {
	id, ok := strings.CutPrefix(target, registry.WhatData)
	if !ok {
		return 0, false
	}
	k := ls.disk.DataIndex(id)
	return k, k >= 0
}

// The losses' group of the durability section (group 5): per data in
// scenario order, its losses, a count then each, then whether a settled loss
// failed its rpo_met and its rto_met.
func (ls *losses) encode(e *encoder) {
	for _, d := range *ls.loss {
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
	e.Int(int64(len(*ls.shocks)))
	for _, sh := range *ls.shocks {
		e.Int(int64(sh.data))
		e.Float(sh.b)
	}
}

// decode reads what encode writes, refusing a count above its
// cap, a tick beyond the game's, and a figure out of range.
func (ls *losses) decode(d *decoder) {
	for k := range ls.disk.DataCount() {
		dt := &(*ls.loss)[k]
		dt.losses = nil
		n := d.Count(8)
		if d.Err() == nil && n > maxLosses {
			d.Fail("durability: data %s has %d losses, more than %d", ls.disk.DataID(k), n, maxLosses)
		}
		for range n {
			if d.Err() != nil {
				return
			}
			dt.losses = append(dt.losses, ls.decodeLoss(d, ls.disk.DataID(k)))
		}
		dt.rpoFailed, dt.rtoFailed = d.Bool(), d.Bool()
		ls.tellLost(k)
	}
	*ls.shocks = nil
	n := d.Count(8)
	for range n {
		sh := shock{data: int(d.Int()), b: d.Float()}
		switch {
		case d.Err() != nil:
			return
		case sh.data < 0 || sh.data >= ls.disk.DataCount() || !detmath.IsFinite(sh.b) || sh.b <= 0 || sh.b > 1:
			d.Fail("durability: a shock out of range")
			return
		}
		*ls.shocks = append(*ls.shocks, sh)
	}
}

// decodeLoss reads one loss of data id.
func (ls *losses) decodeLoss(d *decoder, id string) lossState {
	l := lossState{tick: d.Int(), share: d.Float(), noticed: d.Bool(), covered: d.Bool(), settled: d.Bool(),
		restored: d.Bool(), rpo: d.Int(), rto: d.Int(), b: d.Float()}
	switch {
	case d.Err() != nil:
	case l.tick < 0 || l.tick > *ls.tick || l.rpo < 0 || l.rto < 0:
		d.Fail("durability: a loss of data %s out of range", id)
	case !detmath.IsFinite(l.share) || l.share <= 0 || l.share > 1 || !detmath.IsFinite(l.b) || l.b < 0 || l.b > 1:
		d.Fail("durability: a loss of data %s has a figure out of range", id)
	case l.restored && !l.settled:
		d.Fail("durability: a loss of data %s restored and not settled", id)
	}
	return l
}

// The broken backups' group (group 8): each backup_broken event's state.
// The section then keeps the region outage's end tick, boxlife's part.
func (ls *losses) encodeBroken(e *encoder) {
	for _, b := range *ls.broken {
		e.Byte(uint8(b.state))
	}
}

// decodeBroken reads what encodeBroken writes.
func (ls *losses) decodeBroken(d *decoder) {
	*ls.broken = ls.brokenEvents()
	for i := range *ls.broken {
		(*ls.broken)[i].state = brokenPhase(d.Enum(uint8(brokenStates), "broken backup state"))
	}
}
