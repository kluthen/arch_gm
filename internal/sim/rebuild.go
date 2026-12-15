package sim

// @spec-link [[rule_rebuild_array_action]]
// @spec-link [[specification_known_hardware_projection]]
// @spec-link [[rule_rebuild_window]]
// @spec-link [[rule_lost_array_is_an_outage_only]]
// @spec-link [[rule_restart_on_a_site_box]]
// @spec-link [[rule_hardware_notice_kinds]]
// @spec-link [[rule_array_levels_and_states]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[specification_hardware_state_section]]
// @spec-link [[specification_v04_view_documents]]

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
)

// The notice kinds of the player's rebuilds and of an action that failed
// (MS v0.4 §12), each equal to its registry entry's name.
const (
	NoticeRebuildStarted    NoticeKind = "rebuild_started"
	NoticeRebuildFinished   NoticeKind = "rebuild_finished"
	NoticeRebuildFailed     NoticeKind = "rebuild_failed"
	NoticeReinstallFinished NoticeKind = "reinstall_finished"
	NoticeActionFailed      NoticeKind = "action_failed"
)

// The causes of a rebuild_failed.
const (
	causeUnreadableSector = "unreadable_sector"
	causeMemberFailed     = "member_failed"
)

// ArrayRebuilding is the state of an array the player's rebuild runs on,
// until its scheduled end, unless it is lost.
const ArrayRebuilding ArrayState = "rebuilding"

// The box action kinds of the player's work on a site box's array, beside
// restart and resize: a rebuild, a reinstall, and the boot that follows it.
const (
	actionRebuild   = "rebuild"
	actionReinstall = "reinstall"
	actionBoot      = "boot"
)

// workKind is the player's work in progress on a site box's array, encoded
// as a byte.
type workKind uint8

const (
	workNone workKind = iota
	workRebuild
	workReinstall
)

// hwWork is a site box's rebuild count and the player's work on its array.
type hwWork struct {
	// rebuilds is the number of rebuilds started on the box: the n of the
	// last one's stream rebuild:<box>:<n>.
	rebuilds int64
	kind     workKind
	// end is the work's scheduled end; for a reinstall booting, the boot's.
	end int64
	// hit is a rebuild's unrecoverable-read-error draw: the array is lost
	// at the rebuild's end.
	hit bool
	// playerBoot tells that the box's boot in progress is the player's:
	// started by the player's swap, whoever did it, until the boot ends or
	// a power loss cuts it.
	playerBoot bool
}

// ureProbability is the chance that an unrecoverable read error hits a
// rebuild reading gb gigabytes, k the lowest URE class among the disks
// read: 1 − exp(−bits · 10^−k), with 8 × 10⁹ bits per GB.
func ureProbability(gb, k int64) float64 {
	return -math.Expm1(-float64(gb) * 8e9 * math.Pow(10, -float64(k)))
}

// rebuildSeconds is how long a rebuild onto a disk of the capacity takes
// at the rate, rounded up to the second.
func rebuildSeconds(capacityGB, rateMBs int64) int64 {
	return (capacityGB*1000 + rateMBs - 1) / rateMBs
}

// work is site box i's work record.
func (g *Game) work(i int) *hwWork { return &g.hw.work[g.hw.array[i]] }

// booting tells whether site box i is booting after the player's reinstall:
// its record a reinstall, the box restarting and not for the player's own
// restart.
func (g *Game) booting(i int) bool {
	b := &g.fleet.boxes[i]
	return g.hw != nil && g.hw.array[i] >= 0 && g.work(i).kind == workReinstall &&
		b.state == registry.BoxRestarting && !b.own
}

// endBoot ends the boot after a reinstall or the player's swap on box i,
// about to change or complete: whatever comes next, the work is over and
// the boot no longer the player's.
func (g *Game) endBoot(i int) {
	if !g.SiteBox(i) {
		return
	}
	w := g.work(i)
	if g.booting(i) {
		w.kind, w.end = workNone, 0
	}
	w.playerBoot = false
}

// markPlayerBoot marks box i's boot as the player's when the player's swap
// started it: the box restarting, not for the player's own restart, and
// changed since gen.
func (g *Game) markPlayerBoot(i int, gen int64) {
	b := &g.fleet.boxes[i]
	if g.SiteBox(i) && b.gen != gen && b.state == registry.BoxRestarting && !b.own {
		g.work(i).playerBoot = true
	}
}

// pendingWork tells whether site box i has a rebuild or a reinstall whose
// scheduled end is still to apply: not a reinstall's boot.
func (g *Game) pendingWork(i int) bool {
	w := g.work(i)
	return w.kind == workRebuild || (w.kind == workReinstall && !g.booting(i))
}

// OwnWorkInProgress tells whether the player's own rebuild or reinstall,
// its boot included, is in progress on box i: what rebuild_array's
// precondition reads.
func (g *Game) OwnWorkInProgress(i int) bool {
	return g.hw != nil && g.hw.array[i] >= 0 && g.work(i).kind != workNone
}

// SiteBox tells whether box i stands on a site, with an array.
func (g *Game) SiteBox(i int) bool { return g.hw != nil && g.hw.array[i] >= 0 }

// ownWork is the player's work in progress on box i as a box action: a
// rebuild or a reinstall to its scheduled end, then the reinstall's boot to
// the box's return.
func (g *Game) ownWork(i int) (OwnAction, bool) {
	if !g.OwnWorkInProgress(i) {
		return OwnAction{}, false
	}
	w := g.work(i)
	a := OwnAction{Kind: actionRebuild, UpAt: w.end, Started: -1}
	switch {
	case g.booting(i):
		a.Kind, a.Started = actionBoot, g.bootStart(i)
	case w.kind == workReinstall:
		a.Kind = actionReinstall
	}
	return a, true
}

// answers tells whether site box i answers the player's restart: on its
// site by hand; from afar when reached, powered, with a working power
// supply and its array not lost.
func (g *Game) answers(i int) bool {
	if !g.SiteBox(i) || g.hw.playerAt == g.place(i) {
		return true
	}
	return g.consoleAnswers(i) && !g.hw.arrays[g.hw.array[i]].lost
}

// consoleAnswers tells whether site box i's console answers the player:
// on its site by hand; from afar when reached and powered, a working power
// supply on a powered site, whatever its array.
func (g *Game) consoleAnswers(i int) bool {
	if g.hw.playerAt == g.place(i) {
		return true
	}
	return g.PlayerReaches(i) && g.sitePowered(i) && g.powered(i)
}

// actionFailed emits action_failed for the player's action of that kind on
// box i, with the reason; its text names the action and the reason in words
// ("could not reach" is for unreachable alone, MS v0.5 §21.4).
func (g *Game) actionFailed(kind string, i int, reason string) {
	id, label := g.fleet.boxes[i].id, g.sc.Architecture.Boxes[i].Label
	var text string
	switch {
	case reason == registry.ReasonUnreachable:
		text = "Could not reach " + label + "."
	case reason == registry.ReasonEncrypted || reason == registry.ReasonRestoring:
		text = label + " is " + reason + ": the action did not start."
	case kind == actionRebuildArray && reason == registry.ReasonNoReplacement:
		text = "Rebuild of " + label + "'s array did not start: no replacement disk is in place yet."
	case kind == actionRebuildArray && reason == registry.ReasonArrayOK:
		text = "Rebuild of " + label + "'s array did not start: the array is ok."
	default:
		text = actionWords(kind) + " of " + label + " did not start: " + reasonWords(reason) + "."
	}
	g.notify(NoticeActionFailed, Warning, text, Field{"kind", kind}, Field{"target", id}, Field{"reason", reason})
}

// The actions whose failures are worded by name, as the registry names them.
const (
	actionRebuildArray = "rebuild_array"
	actionRestore      = "restore"
)

// actionWords is the action's name in a sentence.
func actionWords(kind string) string {
	switch kind {
	case actionRestore:
		return "Restore"
	case actionRebuildArray:
		return "Rebuild"
	}
	return strings.ToUpper(kind[:1]) + strings.ReplaceAll(kind[1:], "_", " ")
}

// reasonWords is a reason an accepted action changed nothing, in words.
func reasonWords(reason string) string {
	switch reason {
	case registry.ReasonNoReplacement:
		return "a failed disk has no replacement in place yet"
	case registry.ReasonArrayOK:
		return "the box is not down for a lost array or encryption"
	case registry.ReasonCopyGone:
		return "the copy is gone"
	case registry.RefusalBoxDown:
		return "the box is not up"
	case registry.RefusalNoRoom:
		return "the box has no room for it"
	case registry.RefusalRestoreRunning:
		return "a restore is already running on the box"
	case registry.RefusalHardwareWork:
		return "hardware work is running on the box"
	}
	return strings.ReplaceAll(reason, "_", " ")
}

// rebuildArray applies the player's rebuild_array on site box i, whose
// work is not in progress (the listing's precondition): from afar it needs
// the console; a lost array with no failed member is reinstalled; a
// replaced member out of sync is rebuilt; otherwise it fails with why.
func (g *Game) rebuildArray(kind string, i int) {
	if g.OwnWorkInProgress(i) {
		panic(fmt.Sprintf("sim: rebuild_array on box %s with its work in progress", g.fleet.boxes[i].id))
	}
	if !g.consoleAnswers(i) {
		g.actionFailed(kind, i, registry.ReasonUnreachable)
		return
	}
	hw := g.hw
	a := &hw.arrays[hw.array[i]]
	failed, waiting := false, false
	for k, d := range a.disks {
		switch {
		case hw.parts[d].failed:
			failed = true
		case !a.inSync[k]:
			waiting = true
		}
	}
	switch {
	case a.lost && !failed:
		g.startReinstall(i)
	case !a.lost && waiting:
		g.startRebuild(i)
	case failed:
		g.actionFailed(kind, i, registry.ReasonNoReplacement)
	default:
		g.actionFailed(kind, i, registry.ReasonArrayOK)
	}
	g.planHardware()
}

// startReinstall starts the reinstall of box i's lost array: the box down
// for its reinstall_time, then booting. Its start is announced as the
// work's, a reinstall, not the action rebuild_array, with the instant the
// box is due up, named by its label as the other hardware notices.
func (g *Game) startReinstall(i int) {
	w := g.work(i)
	w.kind, w.end, w.hit = workReinstall, g.tick+seconds(g.sc.Architecture.Boxes[i].Hardware.ReinstallTime), false
	label, upAt := g.sc.Architecture.Boxes[i].Label, registry.InstantText(g.clock.instant(w.end+seconds(g.fleet.boxes[i].spec.BootTime)))
	g.notify(NoticeActionStarted, Info, fmt.Sprintf("Reinstall of %s started; %s is due up at %s.", label, label, upAt),
		Field{"kind", actionReinstall}, Field{"target", g.fleet.boxes[i].id}, Field{"up_at", upAt})
}

// startRebuild starts a rebuild of box i's array onto its members out of
// sync: as long as the slowest of them takes, its rebuild count one more,
// and one draw on rebuild:<box>:<n> over the disks the level reads, the
// first in sync in array order.
func (g *Game) startRebuild(i int) {
	hw := g.hw
	a := &hw.arrays[hw.array[i]]
	var dur, gb int64
	k := int64(-1)
	reads := a.level.Reads(len(a.disks))
	for n, d := range a.disks {
		p := &hw.parts[d]
		disk := hw.models[p.model].Disk
		switch {
		case p.failed:
		case !a.inSync[n]:
			dur = max(dur, rebuildSeconds(disk.CapacityGB, disk.RebuildMBs))
		case reads > 0:
			reads--
			gb += disk.CapacityGB
			if k < 0 || disk.UREClass < k {
				k = disk.UREClass
			}
		}
	}
	w := g.work(i)
	w.rebuilds++
	u := rng.New(uint64(g.sc.Seed), "rebuild:"+g.fleet.boxes[i].id+":"+strconv.FormatInt(w.rebuilds, 10)).Float64()
	w.kind, w.end, w.hit = workRebuild, g.tick+dur, gb > 0 && u < ureProbability(gb, k)
	label := g.sc.Architecture.Boxes[i].Label
	ends := registry.InstantText(g.clock.instant(w.end))
	g.notify(NoticeRebuildStarted, Info, fmt.Sprintf("Rebuild of %s's array started; it ends at %s.", label, ends),
		Field{"box", g.fleet.boxes[i].id}, Field{"ends", ends})
}

// dueWork appends the site boxes' work ending at t, each with its box's
// index as its order.
func dueWork(g *Game, t int64, q []entry) []entry {
	for i := range g.fleet.boxes {
		if g.SiteBox(i) && g.pendingWork(i) && g.work(i).end == t {
			q = append(q, entry{kind: entryRebuild, seq: int64(i)})
		}
	}
	return q
}

func applyWork(g *Game, t, n int64) {
	i := int(n)
	if !g.pendingWork(i) || g.work(i).end != t {
		return
	}
	if g.work(i).kind == workRebuild {
		g.endRebuild(i)
	} else {
		g.endReinstall(i)
	}
}

func nextWork(g *Game) int64 {
	next := int64(-1)
	for i := range g.fleet.boxes {
		if g.SiteBox(i) && g.pendingWork(i) && (next < 0 || g.work(i).end < next) {
			next = g.work(i).end
		}
	}
	return next
}

// endRebuild ends box i's rebuild at its scheduled end: failed when its
// array was lost on the way, a member failing beyond its tolerance, or
// lost now to an unrecoverable read error drawn at its start; otherwise
// its working members are in sync again.
func (g *Game) endRebuild(i int) {
	hw := g.hw
	a := &hw.arrays[hw.array[i]]
	w := g.work(i)
	hit := w.hit
	w.kind, w.end, w.hit = workNone, 0, false
	label := g.sc.Architecture.Boxes[i].Label
	cause := causeMemberFailed
	switch {
	case !a.lost && !hit:
		for k, d := range a.disks {
			if !hw.parts[d].failed {
				a.inSync[k] = true
			}
		}
		g.notify(NoticeRebuildFinished, Info, fmt.Sprintf("Rebuild of %s's array finished.", label), Field{"box", g.fleet.boxes[i].id})
		return
	case !a.lost:
		a.lost, cause = true, causeUnreadableSector
		g.settleBox(i, false)
	}
	g.notify(NoticeRebuildFailed, Critical, fmt.Sprintf("Rebuild of %s's array failed: the array is lost.", label),
		Field{"box", g.fleet.boxes[i].id}, Field{"cause", cause})
}

// endReinstall ends box i's reinstall at its scheduled end: its array whole
// and in sync, unless a member failed meanwhile beyond its tolerance; the
// box boots when it can run, its boot the work's last step.
func (g *Game) endReinstall(i int) {
	w := g.work(i)
	w.kind, w.end = workNone, 0
	g.remakeArray(i)
	g.notify(NoticeReinstallFinished, Info, fmt.Sprintf("Reinstall of %s finished.", g.sc.Architecture.Boxes[i].Label),
		Field{"box", g.fleet.boxes[i].id})
	b := &g.fleet.boxes[i]
	if b.state != registry.BoxDown || !g.runs(i) {
		return
	}
	g.changeBox(i, registry.BoxChange{To: registry.BoxRestarting, For: b.spec.BootTime}, g.tick, false)
	w.kind, w.end = workReinstall, b.pending
}

// remakeArray applies a reinstall's effects to site box i's array: every
// member in sync, its loss recomputed, lost again when a member failed
// beyond its tolerance. An image restore's end applies it too.
//
// @spec-link [[specification_sim_recovery_record]]
func (g *Game) remakeArray(i int) {
	hw := g.hw
	a := &hw.arrays[hw.array[i]]
	for k := range a.inSync {
		a.inSync[k] = true
	}
	a.lost = a.outOfService(hw) > a.level.Tolerates(len(a.disks))
}

// encodeWork writes, per site box in scenario order, its rebuild count and
// its work in progress: none, rebuild or reinstall; when one is, its end
// and, for a rebuild, its draw; then whether its boot in progress is the
// player's.
func (g *Game) encodeWork(e *encoder) {
	for _, w := range g.hw.work {
		e.int(w.rebuilds)
		e.byte(uint8(w.kind))
		if w.kind != workNone {
			e.int(w.end)
		}
		if w.kind == workRebuild {
			e.bool(w.hit)
		}
		e.bool(w.playerBoot)
	}
}

// decodeWork reads what encodeWork writes, refusing a count, a kind or an
// end out of range, a reinstall on an array not lost unless booting, and
// the player's boot on a box not booting.
func (g *Game) decodeWork(d *decoder) {
	hw := g.hw
	for i := range g.fleet.boxes {
		if hw.array[i] < 0 {
			continue
		}
		w := g.work(i)
		w.rebuilds = d.int()
		w.kind = workKind(d.enum(3, "work"))
		if w.kind != workNone {
			w.end = d.int()
		}
		if w.kind == workRebuild {
			w.hit = d.bool()
		}
		w.playerBoot = d.bool()
		g.checkWork(d, i, w)
	}
}

// checkWork refuses box i's work as decoded when out of range, unless
// decoding already failed.
func (g *Game) checkWork(d *decoder, i int, w *hwWork) {
	hw := g.hw
	b := &g.fleet.boxes[i]
	switch {
	case d.err != nil:
	case w.rebuilds < 0:
		d.fail("box %s: %d rebuilds", b.id, w.rebuilds)
	case g.booting(i) && w.end != b.pending:
		d.fail("box %s: booting to %d, due at %d", b.id, w.end, b.pending)
	case w.kind != workNone && !g.booting(i) && w.end < g.tick:
		d.fail("box %s: work ending at %d", b.id, w.end)
	case w.kind == workReinstall && !g.booting(i) && !hw.arrays[hw.array[i]].lost:
		d.fail("box %s: a reinstall of an array not lost", b.id)
	case w.playerBoot && (b.state != registry.BoxRestarting || b.own):
		d.fail("box %s: the player's boot on a box not booting", b.id)
	}
}

// The player's actions on a site box, through the player's game.

func (e *entryGame) Answers(box int) bool { return e.g.answers(box) }

func (e *entryGame) ActionFailed(box int, reason string) {
	e.g.actionFailed(e.mustAct(box), box, reason)
	e.noticed = true
}

func (e *entryGame) RebuildArray(box int) {
	e.g.rebuildArray(e.mustAct(box), box)
	e.noticed = true
}

// mustAct is the kind of the player's action being applied on a site box;
// any other caller is a bug.
func (e *entryGame) mustAct(box int) string {
	if !e.player || e.kind == "" || !e.g.SiteBox(box) {
		panic(fmt.Sprintf("sim: a player's site box action on box %d, outside one", box))
	}
	return e.kind
}
