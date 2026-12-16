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
func (s *siteHardware) work(i int) *hwWork { return &s.hw.work[s.hw.array[i]] }

// booting tells whether site box i is booting after the player's reinstall:
// its record a reinstall, the box restarting and not for the player's own
// restart.
func (s *siteHardware) booting(i int) bool {
	return s.hw != nil && s.hw.array[i] >= 0 && s.work(i).kind == workReinstall &&
		s.boxes.State(i) == registry.BoxRestarting && !s.boxes.Own(i)
}

// endBoot ends the boot after a reinstall or the player's swap on box i,
// about to change or complete: whatever comes next, the work is over and
// the boot no longer the player's.
func (s *siteHardware) endBoot(i int) {
	if !s.siteBox(i) {
		return
	}
	w := s.work(i)
	if s.booting(i) {
		w.kind, w.end = workNone, 0
	}
	w.playerBoot = false
}

// markPlayerBoot marks site box i's boot as the player's: the player's swap
// started it (the fact boxlife returns).
func (s *siteHardware) markPlayerBoot(i int) {
	if s.siteBox(i) {
		s.work(i).playerBoot = true
	}
}

// awaitBoot makes site box i's boot, to tick end, its reinstall's last step:
// boxlife booted the box at the reinstall's end.
func (s *siteHardware) awaitBoot(i int, end int64) {
	w := s.work(i)
	w.kind, w.end = workReinstall, end
}

// pendingWork tells whether site box i has a rebuild or a reinstall whose
// scheduled end is still to apply: not a reinstall's boot.
func (s *siteHardware) pendingWork(i int) bool {
	w := s.work(i)
	return w.kind == workRebuild || (w.kind == workReinstall && !s.booting(i))
}

// OwnWorkInProgress tells whether the player's own rebuild or reinstall,
// its boot included, is in progress on box i: what rebuild_array's
// precondition reads.
func (g *Game) OwnWorkInProgress(i int) bool { return g.hardware.ownWorkInProgress(i) }

func (s *siteHardware) ownWorkInProgress(i int) bool {
	return s.hw != nil && s.hw.array[i] >= 0 && s.work(i).kind != workNone
}

// SiteBox tells whether box i stands on a site, with an array.
func (g *Game) SiteBox(i int) bool { return g.hardware.siteBox(i) }

func (s *siteHardware) siteBox(i int) bool { return s.hw != nil && s.hw.array[i] >= 0 }

// ownAction is the player's own restart or resize in progress on box i,
// else their work on it as a box action: a rebuild or a reinstall to its
// scheduled end, then the reinstall's boot to the box's return.
func (s *siteHardware) ownAction(i int) (OwnAction, bool) {
	if s.boxes.Own(i) {
		switch s.boxes.State(i) {
		case registry.BoxRestarting:
			return OwnAction{Kind: actionRestart, UpAt: s.boxes.Pending(i), Started: -1}, true
		case registry.BoxResizing:
			return OwnAction{Kind: actionResize, Size: s.boxes.BilledSize(i), UpAt: s.boxes.Pending(i), Started: -1}, true
		}
		return OwnAction{}, false
	}
	if !s.ownWorkInProgress(i) {
		return OwnAction{}, false
	}
	w := s.work(i)
	a := OwnAction{Kind: actionRebuild, UpAt: w.end, Started: -1}
	switch {
	case s.booting(i):
		a.Kind, a.Started = actionBoot, s.bootStart(i)
	case w.kind == workReinstall:
		a.Kind = actionReinstall
	}
	return a, true
}

// answers tells whether site box i answers the player's restart: on its
// site by hand; from afar when reached, powered, with a working power
// supply and its array not lost.
func (g *Game) answers(i int) bool {
	s := &g.hardware
	if !s.siteBox(i) || s.hw.playerAt == s.Place(i) {
		return true
	}
	return g.consoleAnswers(i) && !s.hw.arrays[s.hw.array[i]].lost
}

// consoleAnswers tells whether site box i's console answers the player:
// on its site by hand; from afar when reached and powered, a working power
// supply on a powered site, whatever its array.
func (g *Game) consoleAnswers(i int) bool {
	s := &g.hardware
	if s.hw.playerAt == s.Place(i) {
		return true
	}
	return g.PlayerReaches(i) && s.sitePowered(i) && s.powered(i)
}

// actionFailed emits action_failed for the player's action of that kind on
// box i, with the reason; its text names the action and the reason in words
// ("could not reach" is for unreachable alone, MS v0.5 §21.4).
func (g *Game) actionFailed(kind string, i int, reason string) {
	id, label := g.fleet.ID(i), g.sc.Architecture.Boxes[i].Label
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
	g.notify(NoticeActionFailed, Warning, text, Field{Name: "kind", Value: kind}, Field{Name: "target", Value: id}, Field{Name: "reason", Value: reason})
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

// rebuildArray applies the player's rebuild_array on site box i at tick t,
// whose work is not in progress (the listing's precondition): from afar it
// needs the console; a lost array with no failed member is reinstalled; a
// replaced member out of sync is rebuilt; otherwise it fails with why.
func (s *siteHardware) rebuildArray(i int, t int64) (reason string) {
	if s.ownWorkInProgress(i) {
		panic(fmt.Sprintf("sim: rebuild_array on box %s with its work in progress", s.boxes.ID(i)))
	}
	hw := s.hw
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
		s.startReinstall(i, t)
	case !a.lost && waiting:
		s.startRebuild(i, t)
	case failed:
		return registry.ReasonNoReplacement
	default:
		return registry.ReasonArrayOK
	}
	return ""
}

// startReinstall starts the reinstall of box i's lost array at tick t: the
// box down for its reinstall_time, then booting. Its start is announced as
// the work's, a reinstall, not the action rebuild_array, with the instant
// the box is due up, named by its label as the other hardware notices.
func (s *siteHardware) startReinstall(i int, t int64) {
	w := s.work(i)
	w.kind, w.end, w.hit = workReinstall, t+seconds(s.boxSpecs[i].Hardware.ReinstallTime), false
	label, upAt := s.boxSpecs[i].Label, registry.InstantText(s.clock.Instant(w.end+seconds(s.boxes.BoxSpec(i).BootTime)))
	s.facts = append(s.facts, noticeFactOf(NoticeActionStarted, Info, fmt.Sprintf("Reinstall of %s started; %s is due up at %s.", label, label, upAt),
		Field{Name: "kind", Value: actionReinstall}, Field{Name: "target", Value: s.boxes.ID(i)}, Field{Name: "up_at", Value: upAt}))
}

// startRebuild starts a rebuild of box i's array at tick t onto its
// members out of sync: as long as the slowest of them takes, its rebuild
// count one more, and one draw on rebuild:<box>:<n> over the disks the
// level reads, the first in sync in array order.
func (s *siteHardware) startRebuild(i int, t int64) {
	hw := s.hw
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
	w := s.work(i)
	w.rebuilds++
	u := rng.New(s.seed, "rebuild:"+s.boxes.ID(i)+":"+strconv.FormatInt(w.rebuilds, 10)).Float64()
	w.kind, w.end, w.hit = workRebuild, t+dur, gb > 0 && u < ureProbability(gb, k)
	label := s.boxSpecs[i].Label
	ends := registry.InstantText(s.clock.Instant(w.end))
	s.facts = append(s.facts, noticeFactOf(NoticeRebuildStarted, Info, fmt.Sprintf("Rebuild of %s's array started; it ends at %s.", label, ends),
		Field{Name: "box", Value: s.boxes.ID(i)}, Field{Name: "ends", Value: ends}))
}

// dueWork appends the site boxes' work ending at t, each with its box's
// index as its order.
func dueWork(s *siteHardware, t int64, q []entry) []entry {
	for i := range s.boxes.Count() {
		if s.siteBox(i) && s.pendingWork(i) && s.work(i).end == t {
			q = append(q, entry{kind: entryRebuild, seq: int64(i)})
		}
	}
	return q
}

func applyWork(s *siteHardware, t, n int64) {
	i := int(n)
	if !s.pendingWork(i) || s.work(i).end != t {
		return
	}
	if s.work(i).kind == workRebuild {
		s.endRebuild(i)
	} else {
		s.endReinstall(i)
	}
}

func nextWork(s *siteHardware) int64 {
	next := int64(-1)
	for i := range s.boxes.Count() {
		if s.siteBox(i) && s.pendingWork(i) && (next < 0 || s.work(i).end < next) {
			next = s.work(i).end
		}
	}
	return next
}

// endRebuild ends box i's rebuild at its scheduled end: failed when its
// array was lost on the way, a member failing beyond its tolerance, or
// lost now to an unrecoverable read error drawn at its start; otherwise
// its working members are in sync again.
func (s *siteHardware) endRebuild(i int) {
	hw := s.hw
	a := &hw.arrays[hw.array[i]]
	w := s.work(i)
	hit := w.hit
	w.kind, w.end, w.hit = workNone, 0, false
	label := s.boxSpecs[i].Label
	cause := causeMemberFailed
	switch {
	case !a.lost && !hit:
		for k, d := range a.disks {
			if !hw.parts[d].failed {
				a.inSync[k] = true
			}
		}
		s.facts = append(s.facts, noticeFactOf(NoticeRebuildFinished, Info, fmt.Sprintf("Rebuild of %s's array finished.", label), Field{Name: "box", Value: s.boxes.ID(i)}))
		return
	case !a.lost:
		a.lost, cause = true, causeUnreadableSector
		s.facts = append(s.facts, fact{kind: factBoxChanged, at: i})
	}
	s.facts = append(s.facts, noticeFactOf(NoticeRebuildFailed, Critical, fmt.Sprintf("Rebuild of %s's array failed: the array is lost.", label),
		Field{Name: "box", Value: s.boxes.ID(i)}, Field{Name: "cause", Value: cause}))
}

// endReinstall ends box i's reinstall at its scheduled end: its array whole
// and in sync, unless a member failed meanwhile beyond its tolerance. Its
// facts: the notice, then the reinstall ended (boxlife boots the box when it
// can run, its boot the work's last step).
func (s *siteHardware) endReinstall(i int) {
	w := s.work(i)
	w.kind, w.end = workNone, 0
	s.remakeArray(i)
	s.facts = append(s.facts, noticeFactOf(NoticeReinstallFinished, Info, fmt.Sprintf("Reinstall of %s finished.", s.boxSpecs[i].Label),
		Field{Name: "box", Value: s.boxes.ID(i)}),
		fact{kind: factReinstallEnded, at: i})
}

// remakeArray applies a reinstall's effects to site box i's array: every
// member in sync, its loss recomputed, lost again when a member failed
// beyond its tolerance. An image restore's end applies it too.
//
// @spec-link [[specification_sim_recovery_record]]
func (s *siteHardware) remakeArray(i int) {
	hw := s.hw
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
func (s *siteHardware) encodeWork(e *encoder) {
	for _, w := range s.hw.work {
		e.Int(w.rebuilds)
		e.Byte(uint8(w.kind))
		if w.kind != workNone {
			e.Int(w.end)
		}
		if w.kind == workRebuild {
			e.Bool(w.hit)
		}
		e.Bool(w.playerBoot)
	}
}

// decodeWork reads what encodeWork writes at tick now, refusing a count, a
// kind or an end out of range, a reinstall on an array not lost unless
// booting, and the player's boot on a box not booting.
func (s *siteHardware) decodeWork(d *decoder, now int64) {
	hw := s.hw
	for i := range s.boxes.Count() {
		if hw.array[i] < 0 {
			continue
		}
		w := s.work(i)
		w.rebuilds = d.Int()
		w.kind = workKind(d.Enum(3, "work"))
		if w.kind != workNone {
			w.end = d.Int()
		}
		if w.kind == workRebuild {
			w.hit = d.Bool()
		}
		w.playerBoot = d.Bool()
		s.checkWork(d, i, w, now)
	}
}

// checkWork refuses box i's work as decoded at tick now when out of range,
// unless decoding already failed.
func (s *siteHardware) checkWork(d *decoder, i int, w *hwWork, now int64) {
	hw := s.hw
	switch {
	case d.Err() != nil:
	case w.rebuilds < 0:
		d.Fail("box %s: %d rebuilds", s.boxes.ID(i), w.rebuilds)
	case s.booting(i) && w.end != s.boxes.Pending(i):
		d.Fail("box %s: booting to %d, due at %d", s.boxes.ID(i), w.end, s.boxes.Pending(i))
	case w.kind != workNone && !s.booting(i) && w.end < now:
		d.Fail("box %s: work ending at %d", s.boxes.ID(i), w.end)
	case w.kind == workReinstall && !s.booting(i) && !hw.arrays[hw.array[i]].lost:
		d.Fail("box %s: a reinstall of an array not lost", s.boxes.ID(i))
	case w.playerBoot && (s.boxes.State(i) != registry.BoxRestarting || s.boxes.Own(i)):
		d.Fail("box %s: the player's boot on a box not booting", s.boxes.ID(i))
	}
}

// The player's actions on a site box, through the player's game.

func (e *entryGame) Answers(box int) bool { return e.g.answers(box) }

func (e *entryGame) ActionFailed(box int, reason string) {
	e.g.actionFailed(e.mustAct(box), box, reason)
	e.noticed = true
}

// RebuildArray applies the player's rebuild_array on the box: from afar it
// needs the console, checked before the site hardware is called; a reason
// the site hardware returns fails the action.
func (e *entryGame) RebuildArray(box int) {
	kind := e.mustAct(box)
	e.noticed = true
	if !e.g.consoleAnswers(box) {
		e.g.actionFailed(kind, box, registry.ReasonUnreachable)
		return
	}
	n := len(e.g.hardware.Facts())
	if reason := e.g.hardware.rebuildArray(box, e.g.tick); reason != "" {
		e.g.actionFailed(kind, box, reason)
	}
	e.g.afterSite(n)
}

// mustAct is the kind of the player's action being applied on a site box;
// any other caller is a bug.
func (e *entryGame) mustAct(box int) string {
	if !e.player || e.kind == "" || !e.g.SiteBox(box) {
		panic(fmt.Sprintf("sim: a player's site box action on box %d, outside one", box))
	}
	return e.kind
}

// arrayRates is site box i's array's I/O capacity: its disk models' rates
// summed over the disks that serve reads (every disk when none does: the box
// then serves nothing), the parity write penalty ignored, halved while it
// rebuilds.
func arrayRates(s *siteHardware, i int) (iops, mbs float64) {
	hw := s.hw
	a := &hw.arrays[hw.array[i]]
	sum := func(serving bool) {
		for k, d := range a.disks {
			p := &hw.parts[d]
			disk := hw.models[p.model].Disk
			if disk == nil || (serving && (p.failed || !a.inSync[k])) {
				continue
			}
			iops += float64(disk.IOPS)
			mbs += float64(disk.MBs)
		}
	}
	if sum(true); iops == 0 || mbs == 0 {
		iops, mbs = 0, 0
		sum(false)
	}
	if s.arrayState(i) == ArrayRebuilding {
		iops, mbs = iops/2, mbs/2
	}
	return iops, mbs
}

// arrayCapacityGB is site box i's array's usable capacity: its disks that
// hold data, at its smallest disk's capacity.
func arrayCapacityGB(s *siteHardware, i int) float64 {
	hw := s.hw
	a := &hw.arrays[hw.array[i]]
	n := len(a.disks)
	smallest := int64(-1)
	for _, d := range a.disks {
		if disk := hw.models[hw.parts[d].model].Disk; disk != nil && (smallest < 0 || disk.CapacityGB < smallest) {
			smallest = disk.CapacityGB
		}
	}
	return float64(int64(n-a.level.Tolerates(n)) * max(smallest, 0))
}
