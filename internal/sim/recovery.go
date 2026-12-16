package sim

// A box's recovery (MS v0.5 §15.4, §15.5), the coordinator's side: the
// record, boxlife's (boxlife.go), says whether ransomware encrypted the box
// and the image restore or reinstall in progress on it, kept apart from
// v0.4's hardware work (hwWork), which stays as built. An image restore is a
// restore of its own (restore.go, its copy moving through the transfers)
// that the record names; a reinstall is only the record, its end a tick.
// Either puts the box restoring, judged by its power only.
//
// @spec-link [[specification_sim_recovery_record]]
// @spec-link [[rule_bringing_a_box_back]]
// @spec-link [[rule_encrypted_box_cannot_run]]
// @spec-link [[rule_events_during_a_restore]]
// @spec-link [[rule_restore_and_rebuild_exclusive]]
// @spec-link [[rule_restoring_box_state]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The reinstall's mode, as the restore notices and the view name it.
const modeReinstall = "reinstall"

// encrypted tells whether box i is encrypted (boxlife's): the site
// hardware's port.
func (g *Game) encrypted(i int) bool { return g.boxlife.encrypted(i) }

// Recovering tells whether box i is encrypted or restoring: restart and
// resize are not offered on it.
func (g *Game) Recovering(i int) bool {
	return g.boxlife.encrypted(i) || g.fleet.boxes[i].state == registry.BoxRestoring
}

// recoveryReason is why a restart or a resize on box i fails, empty when it
// does not: restoring, else encrypted.
func (g *Game) recoveryReason(i int) string {
	switch {
	case g.fleet.boxes[i].state == registry.BoxRestoring:
		return registry.ReasonRestoring
	case g.boxlife.encrypted(i):
		return registry.ReasonEncrypted
	}
	return ""
}

// hasImage tells whether box i has an image: a server or a database.
func (g *Game) hasImage(i int) bool {
	_, ok := g.sc.Architecture.Boxes[i].Params[registry.ImageGB]
	return ok
}

// downForRecovery tells whether box i is down for a lost array or for
// encryption: what the restore button's image restore and reinstall need.
func (g *Game) downForRecovery(i int) bool {
	return g.fleet.boxes[i].state == registry.BoxDown && (g.boxlife.encrypted(i) || g.arrayLost(i))
}

// arrayLost tells whether site box i's array is lost.
func (g *Game) arrayLost(i int) bool {
	return g.SiteBox(i) && g.hardware.hw.arrays[g.hardware.hw.array[i]].lost
}

// Recoverable tells whether the restore button offers box i an image restore
// or a reinstall: a server or a database down for a lost array or encryption.
func (g *Game) Recoverable(i int) bool { return g.hasImage(i) && g.downForRecovery(i) }

// needsSwap tells whether site box i, its array lost, still has a failed
// member: the box's restore needs none left, as v0.4's reinstall does.
func (g *Game) needsSwap(i int) bool {
	if !g.arrayLost(i) {
		return false
	}
	a := &g.hardware.hw.arrays[g.hardware.hw.array[i]]
	return slices.ContainsFunc(a.disks, func(d int) bool { return g.hardware.hw.parts[d].failed })
}

// reinstallSeconds is the time of box i's reinstall: its hardware's on a
// site, its parameter's in the cloud.
func (g *Game) reinstallSeconds(i int) int64 {
	b := g.sc.Architecture.Boxes[i]
	if b.Hardware != nil {
		return seconds(b.Hardware.ReinstallTime)
	}
	return seconds(b.Params[registry.ReinstallTime].Duration)
}

// beginReinstall starts the reinstall of box i, which is down for a lost
// array or encryption: the box restoring for its reinstall time, then
// booting.
func (g *Game) beginReinstall(i int, t int64) {
	ends := t + g.reinstallSeconds(i)
	g.boxlife.beginReinstall(i, t, ends)
	g.markReach()
	box, what := g.fleet.boxes[i].id, registry.WhatImage+g.fleet.boxes[i].id
	end := registry.InstantText(g.clock.Instant(ends))
	g.notify(NoticeRestoreStarted, Info, fmt.Sprintf("Reinstall of %s started; it ends about %s.", box, end),
		Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "mode", Value: modeReinstall}, Field{Name: "expected_end", Value: end})
}

// enterRestoring puts box i restoring (boxlife's recovery start: nothing in
// its queues, a new generation), then reach re-marked.
func (g *Game) enterRestoring(i int) {
	g.boxlife.startRecovery(i)
	g.markReach()
}

// leaveRestoring puts box i, which was restoring, in state to (boxlife's
// recovery end: nothing in its queues, a new generation, an up box that
// cannot run down), then reach re-marked.
func (g *Game) leaveRestoring(i int, to registry.BoxState) {
	g.boxlife.endRecovery(i, to)
	g.markReach()
}

// recoveryPhase ends, at t, each reinstall whose time has passed, the boxes
// in order.
func (g *Game) recoveryPhase(t int64) {
	for i := range g.fleet.boxes {
		if g.boxlife.reinstallDue(i, t) {
			g.finishReinstall(i)
		}
	}
}

// finishReinstall ends the reinstall on box i: a site box's array applies
// v0.4's reinstall effects, and if a member failed beyond its tolerance
// meanwhile it is lost again and the reinstall fails; otherwise the
// encryption is cleared and the box boots when it can run.
func (g *Game) finishReinstall(i int) {
	box := g.fleet.boxes[i].id
	if g.SiteBox(i) {
		g.hardware.remakeArray(i)
		if g.arrayLost(i) {
			g.endFailed(i, reasonArrayLost)
			return
		}
	}
	g.boxlife.recovered(i)
	g.notify(NoticeReinstallFinished, Info, fmt.Sprintf("Reinstall of %s finished.", g.sc.Architecture.Boxes[i].Label), Field{Name: "box", Value: box})
	g.bootAfterRecovery(i)
}

// bootAfterRecovery boots box i, restoring, now that its recovery is over:
// restarting for its boot time when it can run, else down.
func (g *Game) bootAfterRecovery(i int) {
	g.leaveRestoring(i, registry.BoxDown)
	if g.boxlife.runs(i) {
		g.changeBox(i, registry.BoxChange{To: registry.BoxRestarting, For: g.fleet.boxes[i].spec.BootTime}, g.tick, false)
	}
}

// endFailed fails the recovery of box i, whose restore record, if it had
// one, is gone: the box back in the state it had before, the reason said.
func (g *Game) endFailed(i int, reason string) {
	box, what := g.fleet.boxes[i].id, registry.WhatImage+g.fleet.boxes[i].id
	g.leaveRestoring(i, g.boxlife.abandon(i))
	g.notify(NoticeRestoreFailed, Critical, fmt.Sprintf("The reinstall of %s failed: %s.", box, reason),
		Field{Name: "box", Value: box}, Field{Name: "what", Value: what}, Field{Name: "reason", Value: reason})
}

// failRecovery fails what runs on restoring box i, for the reason (power_lost,
// array_lost, region_outage): the restore's transfer gone and its copy
// untouched, or the reinstall stopped, the box back in the state it had
// before, which is up for a data restore.
func (g *Game) failRecovery(i int, reason string) {
	if g.fleet.boxes[i].state != registry.BoxRestoring {
		return
	}
	before := registry.BoxUp
	switch g.boxlife.recovery(i) {
	case recoveryReinstall:
		g.endFailed(i, reason)
		return
	case recoveryImage:
		before = g.boxlife.abandon(i)
	}
	g.abortRestore(i, reason)
	g.leaveRestoring(i, before)
}

// settleRestoring settles restoring box i, judged by its power only: it
// stays as it is unless it loses power, or, for a data restore, its array
// is lost; a disk failing without losing the array, or the array lost during
// an image restore or a reinstall, lets it carry on.
func (g *Game) settleRestoring(i int) {
	switch r := g.restoreAt(i); {
	case !g.boxlife.hasPower(i):
		g.failRecovery(i, reasonPowerLost)
	case r >= 0 && !g.dur.restores[r].image && g.arrayLost(i):
		g.failRecovery(i, reasonArrayLost)
	}
}

// RegionOutage is a cloud region's outage reaching box i: treated as power
// lost, it fails a restore or a reinstall in progress there, the box back in
// the state it had before. The outage changes a cloud box's reach, not its
// state, so it never overwrites restoring.
//
// @spec-link [[rule_events_during_a_restore]]
func (g *Game) RegionOutage(i int) { g.failRecovery(i, reasonRegionOutage) }

// restoreRunning tells whether the restore button's recovery runs on box i:
// a restore, a test, an image restore or a reinstall.
func (g *Game) restoreRunning(i int) bool { return g.restoreAt(i) >= 0 || g.boxlife.reinstalling(i) }

// reinstallView is the reinstall on box i as the player sees it.
func (g *Game) reinstallView(i int) RestoreView {
	started, end := g.boxlife.reinstallSpan(i)
	p := 0.0
	if end > started {
		p = float64(min(max(g.tick, started), end)-started) / float64(end-started)
	}
	return RestoreView{Box: g.fleet.boxes[i].id, What: registry.WhatImage + g.fleet.boxes[i].id, Mode: modeReinstall, Phase: modeReinstall, Progress: p, ExpectedEnd: end}
}

// checkRecovery refuses a save whose boxes and recoveries do not fit: a box
// up while encrypted, one restoring with no restore in progress (a data or
// an image restore, or a reinstall), a recovery whose box is not restoring or
// whose restore is not the image's, a restore of an image with no record.
func (g *Game) checkRecovery(d *decoder) {
	for i := range g.fleet.boxes {
		if d.Err() != nil {
			return
		}
		if fault := g.recoveryFault(i); fault != "" {
			d.Fail("box %s %s", g.fleet.boxes[i].id, fault)
		}
	}
}

// recoveryFault is what is wrong with box i's state against its restore and
// its recovery record, empty for none.
func (g *Game) recoveryFault(i int) string {
	state := g.fleet.boxes[i].state
	k := g.restoreAt(i)
	kind := g.boxlife.recovery(i)
	_, end := g.boxlife.reinstallSpan(i)
	image := k >= 0 && g.dur.restores[k].image
	restored := k >= 0 && g.dur.restores[k].restoring()
	switch {
	case state == registry.BoxUp && g.boxlife.encrypted(i):
		return "is up while encrypted"
	case state == registry.BoxRestoring && kind != recoveryReinstall && !restored:
		return "is restoring with no restore in progress"
	case kind != recoveryNone && state != registry.BoxRestoring:
		return fmt.Sprintf("has a recovery in progress and is %s", state)
	case (kind == recoveryImage) != image:
		return "has an image restore and a recovery record that do not fit"
	case kind == recoveryReinstall && (k >= 0 || end < g.tick):
		return "has a reinstall that does not fit"
	}
	return ""
}
