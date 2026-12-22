package durability

// A box's recovery (MS v0.5 §15.4, §15.5), the restores' side: the record,
// boxlife's (package boxlife), says whether ransomware encrypted the box
// and the image restore or reinstall in progress on it, kept apart from
// v0.4's hardware work (hwWork), which stays as built. An image restore is a
// restore of its own (restore.go, its copy moving through the transfers)
// that the record names; a reinstall is only the record, its end a tick.
// Either puts the box restoring, judged by its power only.
//
// @spec-link [[rule_restore_and_rebuild_exclusive]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/sim/notice"

	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/site"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The reinstall's mode, as the restore notices and the view name it.
const modeReinstall = "reinstall"

// recovery is a box's recovery, the restore button's image restore and
// reinstall and what fails them: the restores it aborts, and the scenario,
// the clock and the tick, the boxes, the site hardware, the boxes' life
// (which holds the recovery records) and the outbox.
type recovery struct {
	restores *restores
	sc       *scenario.Scenario
	clock    *clock
	tick     *int64
	fleet    *boxes.Fleet
	hardware *site.Hardware
	boxlife  *boxlife.Boxlife
	outbox   *noticeOutbox
}

// bind hands the recovery the restores and the lower things it reads.
func (rc *recovery) bind(lo Lower, rs *restores) {
	*rc = recovery{restores: rs, sc: lo.Scenario, clock: lo.Clock, tick: lo.Tick, fleet: lo.Fleet, hardware: lo.Hardware, boxlife: lo.Boxlife,
		outbox: lo.Outbox}
}

// recovering tells whether box i is encrypted or restoring: restart and
// resize are not offered on it.
// @spec-link [[rule_encrypted_box_cannot_run]]
func (rc *recovery) recovering(i int) bool {
	return rc.boxlife.Encrypted(i) || rc.fleet.State(i) == registry.BoxRestoring
}

// reason is why a restart or a resize on box i fails, empty when it
// does not: restoring, else encrypted.
// @spec-link [[rule_encrypted_box_cannot_run]]
func (rc *recovery) reason(i int) string {
	switch {
	case rc.fleet.State(i) == registry.BoxRestoring:
		return registry.ReasonRestoring
	case rc.boxlife.Encrypted(i):
		return registry.ReasonEncrypted
	}
	return ""
}

// hasImage tells whether box i has an image: a server or a database.
func (rc *recovery) hasImage(i int) bool {
	_, ok := rc.sc.Architecture.Boxes[i].Params[registry.ImageGB]
	return ok
}

// downForRecovery tells whether box i is down for a lost array or for
// encryption: what the restore button's image restore and reinstall need.
func (rc *recovery) downForRecovery(i int) bool {
	return rc.fleet.State(i) == registry.BoxDown && (rc.boxlife.Encrypted(i) || rc.arrayLost(i))
}

// arrayLost tells whether site box i's array is lost.
func (rc *recovery) arrayLost(i int) bool {
	return rc.hardware.Arrays().ArrayLost(i)
}

// recoverable tells whether the restore button offers box i an image
// restore or a reinstall: a server or a database down for a lost array or
// encryption.
// @spec-link [[rule_bringing_a_box_back]]
func (rc *recovery) recoverable(i int) bool { return rc.hasImage(i) && rc.downForRecovery(i) }

// needsSwap tells whether site box i, its array lost, still has a failed
// member: the box's restore needs none left, as v0.4's reinstall does.
// @spec-link [[rule_bringing_a_box_back]]
func (rc *recovery) needsSwap(i int) bool {
	if !rc.arrayLost(i) {
		return false
	}
	return rc.hardware.Arrays().ArrayHasFailedDisk(i)
}

// reinstallSeconds is the time of box i's reinstall: its hardware's on a
// site, its parameter's in the cloud.
func (rc *recovery) reinstallSeconds(i int) int64 {
	b := rc.sc.Architecture.Boxes[i]
	if b.Hardware != nil {
		return clk.Seconds(b.Hardware.ReinstallTime)
	}
	return clk.Seconds(b.Params[registry.ReinstallTime].Duration)
}

// beginReinstall starts the reinstall of box i, which is down for a lost
// array or encryption: the box restoring for its reinstall time, then
// booting.
func (rc *recovery) beginReinstall(i int, t int64) {
	ends := t + rc.reinstallSeconds(i)
	rc.boxlife.BeginReinstall(i, t, ends)
	box, what := rc.fleet.ID(i), registry.WhatImage+rc.fleet.ID(i)
	end := registry.InstantText(rc.clock.Instant(ends))
	rc.outbox.Notify(*rc.tick, NoticeRestoreStarted, notice.Info, fmt.Sprintf("Reinstall of %s started; it ends about %s.", box, end),
		notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "mode", Value: modeReinstall}, notice.Field{Name: "expected_end", Value: end})
}

// enterRestoring puts box i restoring (boxlife's recovery start: nothing in
// its queues, a new generation).
func (rc *recovery) enterRestoring(i int) {
	rc.boxlife.StartRecovery(i)
}

// leaveRestoring puts box i, which was restoring, in state to (boxlife's
// recovery end: nothing in its queues, a new generation, an up box that
// cannot run down).
func (rc *recovery) leaveRestoring(i int, to registry.BoxState) {
	rc.boxlife.EndRecovery(i, to)
}

// phase ends, at t, each reinstall whose time has passed, the boxes in
// order.
func (rc *recovery) phase(t int64) {
	for i := range rc.fleet.Count() {
		if rc.boxlife.ReinstallDue(i, t) {
			rc.finishReinstall(i)
		}
	}
}

// finishReinstall ends the reinstall on box i: a site box's array applies
// v0.4's reinstall effects, and if a member failed beyond its tolerance
// meanwhile it is lost again and the reinstall fails; otherwise the
// encryption is cleared and the box boots when it can run.
// @spec-link [[specification_sim_recovery_record]]
// @spec-link [[rule_bringing_a_box_back]]
func (rc *recovery) finishReinstall(i int) {
	box := rc.fleet.ID(i)
	if rc.hardware.Parts().SiteBox(i) {
		rc.hardware.Arrays().RemakeArray(i)
		if rc.arrayLost(i) {
			rc.endFailed(i, reasonArrayLost)
			return
		}
	}
	rc.boxlife.Recovered(i)
	rc.outbox.Notify(*rc.tick, site.NoticeReinstallFinished, notice.Info, fmt.Sprintf("Reinstall of %s finished.", rc.sc.Architecture.Boxes[i].Label),
		notice.Field{Name: "box", Value: box})
	rc.bootAfterRecovery(i)
}

// bootAfterRecovery boots box i, restoring, now that its recovery is over:
// restarting for its boot time when it can run, else down.
func (rc *recovery) bootAfterRecovery(i int) {
	rc.leaveRestoring(i, registry.BoxDown)
	if rc.boxlife.Runs(i) {
		rc.boxlife.Change(i, registry.BoxChange{To: registry.BoxRestarting, For: rc.fleet.BoxSpec(i).BootTime}, *rc.tick, false)
	}
}

// endFailed fails the recovery of box i, whose restore record, if it had
// one, is gone: the box back in the state it had before, the reason said.
func (rc *recovery) endFailed(i int, reason string) {
	box, what := rc.fleet.ID(i), registry.WhatImage+rc.fleet.ID(i)
	rc.leaveRestoring(i, rc.boxlife.Abandon(i))
	rc.outbox.Notify(*rc.tick, NoticeRestoreFailed, notice.Critical, fmt.Sprintf("The reinstall of %s failed: %s.", box, reason),
		notice.Field{Name: "box", Value: box}, notice.Field{Name: "what", Value: what}, notice.Field{Name: "reason", Value: reason})
}

// fail fails what runs on restoring box i, for the reason (power_lost,
// array_lost, region_outage): the restore's transfer gone and its copy
// untouched, or the reinstall stopped, the box back in the state it had
// before, which is up for a data restore.
// @spec-link [[rule_events_during_a_restore]]
func (rc *recovery) fail(i int, reason string) {
	if rc.fleet.State(i) != registry.BoxRestoring {
		return
	}
	before := registry.BoxUp
	switch rc.boxlife.Recovery(i) {
	case recoveryReinstall:
		rc.endFailed(i, reason)
		return
	case recoveryImage:
		before = rc.boxlife.Abandon(i)
	}
	rc.restores.abort(i, reason)
	rc.leaveRestoring(i, before)
}

// failInto fails the restore, test, image restore or reinstall into box i,
// if any, for the reason; a restoring box leaves its state as the recovery
// says (MS v0.5 §15.5).
func (rc *recovery) failInto(i int, reason string) {
	switch {
	case rc.fleet.State(i) == registry.BoxRestoring:
		rc.fail(i, reason)
	case rc.restores.at(i) >= 0:
		rc.restores.abort(i, reason)
	}
}

// settle settles restoring box i, judged by its power only: it
// stays as it is unless it loses power, or, for a data restore, its array
// is lost; a disk failing without losing the array, or the array lost during
// an image restore or a reinstall, lets it carry on.
// @spec-link [[rule_events_during_a_restore]]
// @spec-link [[rule_restoring_box_state]]
func (rc *recovery) settle(i int) {
	switch r := rc.restores.at(i); {
	case !rc.boxlife.HasPower(i):
		rc.fail(i, reasonPowerLost)
	case r >= 0 && !rc.restores.imageAt(i) && rc.arrayLost(i):
		rc.fail(i, reasonArrayLost)
	}
}

// regionOutage is a cloud region's outage reaching box i: treated as power
// lost, it fails a restore or a reinstall in progress there, the box back in
// the state it had before. The outage changes a cloud box's reach, not its
// state, so it never overwrites restoring.
//
// @spec-link [[rule_events_during_a_restore]]
func (rc *recovery) regionOutage(i int) { rc.fail(i, reasonRegionOutage) }

// reinstallView is the reinstall on box i as the player sees it.
func (rc *recovery) reinstallView(i int) RestoreView {
	started, end := rc.boxlife.ReinstallSpan(i)
	p := 0.0
	if end > started {
		p = float64(min(max(*rc.tick, started), end)-started) / float64(end-started)
	}
	return RestoreView{Box: rc.fleet.ID(i), What: registry.WhatImage + rc.fleet.ID(i), Mode: modeReinstall, Phase: modeReinstall, Progress: p, ExpectedEnd: end}
}

// check refuses a save whose boxes and recoveries do not fit: a box
// up while encrypted, one restoring with no restore in progress (a data or
// an image restore, or a reinstall), a recovery whose box is not restoring or
// whose restore is not the image's, a restore of an image with no record.
func (rc *recovery) check(d *decoder) {
	for i := range rc.fleet.Count() {
		if d.Err() != nil {
			return
		}
		if fault := rc.fault(i); fault != "" {
			d.Fail("box %s %s", rc.fleet.ID(i), fault)
		}
	}
}

// fault is what is wrong with box i's state against its restore and
// its recovery record, empty for none.
// @spec-link [[specification_sim_recovery_record]]
func (rc *recovery) fault(i int) string {
	state := rc.fleet.State(i)
	k := rc.restores.at(i)
	kind := rc.boxlife.Recovery(i)
	_, end := rc.boxlife.ReinstallSpan(i)
	image := rc.restores.imageAt(i)
	restored := rc.restores.restoringAt(i)
	switch {
	case state == registry.BoxUp && rc.boxlife.Encrypted(i):
		return "is up while encrypted"
	case state == registry.BoxRestoring && kind != recoveryReinstall && !restored:
		return "is restoring with no restore in progress"
	case kind != recoveryNone && state != registry.BoxRestoring:
		return fmt.Sprintf("has a recovery in progress and is %s", state)
	case (kind == recoveryImage) != image:
		return "has an image restore and a recovery record that do not fit"
	case kind == recoveryReinstall && (k >= 0 || end < *rc.tick):
		return "has a reinstall that does not fit"
	}
	return ""
}
