package site

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/notice"
)

// The notice kinds of the player's rebuilds and of an action that failed
// (MS v0.4 §12), each equal to its registry entry's name.
// @spec-link [[rule_hardware_notice_kinds]]
const (
	NoticeRebuildStarted    notice.Kind = "rebuild_started"
	NoticeRebuildFinished   notice.Kind = "rebuild_finished"
	NoticeRebuildFailed     notice.Kind = "rebuild_failed"
	NoticeReinstallFinished notice.Kind = "reinstall_finished"
	NoticeActionFailed      notice.Kind = "action_failed"
	// NoticeActionStarted is the player's action started.
	NoticeActionStarted notice.Kind = "action_started"
)

// The causes of a rebuild_failed.
// @spec-link [[rule_hardware_notice_kinds]]
const (
	CauseUnreadableSector = "unreadable_sector"
	CauseMemberFailed     = "member_failed"
	// CauseReplacementFailed is a disk the rebuild copies onto failed, the
	// array still degraded; the other causes lose it.
	CauseReplacementFailed = "replacement_failed"
)

// ArrayRebuilding is the state of an array the player's rebuild runs on,
// until its scheduled end, or its halt by a disk's failure.
// @spec-link [[rule_array_levels_and_states]]
const ArrayRebuilding ArrayState = "rebuilding"

// The box action kinds of the player's work on a site box's array, beside
// restart and resize: a rebuild, a reinstall, and the boot that follows it.
const (
	ActionRebuild   = "rebuild"
	ActionReinstall = "reinstall"
	ActionBoot      = "boot"
)

// WorkKind is the player's work in progress on a site box's array, encoded
// as a byte.
type WorkKind uint8

const (
	WorkNone WorkKind = iota
	WorkRebuild
	WorkReinstall
)

// hwWork is a site box's rebuild count and the player's work on its array.
type hwWork struct {
	// rebuilds is the number of rebuilds started on the box: the n of the
	// last one's stream rebuild:<box>:<n>.
	rebuilds int64
	kind     WorkKind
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

// UREProbability is the chance that an unrecoverable read error hits a
// rebuild reading gb gigabytes, k the lowest URE class among the disks
// read: 1 − exp(−bits · 10^−k), with 8 × 10⁹ bits per GB.
// @spec-link [[rule_rebuild_window]]
func UREProbability(gb, k int64) float64 {
	return -math.Expm1(-float64(gb) * 8e9 * math.Pow(10, -float64(k)))
}

// RebuildSeconds is how long a rebuild onto a disk of the capacity takes
// at the rate, rounded up to the second.
// @spec-link [[rule_rebuild_window]]
func RebuildSeconds(capacityGB, rateMBs int64) int64 {
	return (capacityGB*1000 + rateMBs - 1) / rateMBs
}

// Work is the player's work on the site boxes' arrays: each box's rebuild
// count, the rebuild or reinstall in progress and whether the box's boot is
// the player's (specification_hardware_state_section). It reads the parts.
// @spec-link [[specification_sim_site_front]]
type Work struct {
	parts  *Parts
	arrays *Arrays
	log    *factLog
	// Handed when the game is built, read only.
	boxSpecs []scenario.Box
	clock    clock.Clock
	boxes    *boxes.Fleet
	seed     uint64

	// recs is each site box's rebuild count and the player's work on its
	// array, by its box's index.
	recs []hwWork
}

// newWork makes the work, reading the parts and the arrays and recording
// facts in log.
func newWork(parts *Parts, arrays *Arrays, log *factLog) *Work {
	return &Work{parts: parts, arrays: arrays, log: log}
}

// hand takes what the work reads of the scenario, the clock and the boxes.
// @spec-link [[specification_sim_site_front]]
func (w *Work) hand(sc *scenario.Scenario, c clock.Clock, bx *boxes.Fleet) {
	w.boxSpecs, w.clock, w.boxes, w.seed = sc.Architecture.Boxes, c, bx, uint64(sc.Seed)
}

// build makes a record for each site box's array.
func (w *Work) build() { w.recs = make([]hwWork, w.boxes.Count()) }

// rec is site box i's work record.
func (w *Work) rec(i int) *hwWork { return &w.recs[i] }

// WorkState is the player's work on a site box's array, a copy.
type WorkState struct {
	Rebuilds   int64 // the rebuilds started on the box
	End        int64 // the work's scheduled end
	Hit        bool  // the rebuild's unrecoverable-read-error draw
	PlayerBoot bool  // the box's boot in progress is the player's
	kind       WorkKind
}

// Rebuilding and Reinstalling tell the kind of the work.
func (s WorkState) Rebuilding() bool   { return s.kind == WorkRebuild }
func (s WorkState) Reinstalling() bool { return s.kind == WorkReinstall }

// State is the work on site box i's array.
func (w *Work) State(i int) WorkState {
	r := w.rec(i)
	return WorkState{Rebuilds: r.rebuilds, End: r.end, Hit: r.hit, PlayerBoot: r.playerBoot, kind: r.kind}
}

// RebuildHit tells, for site box i with a rebuild in progress, whether the
// unrecoverable-read-error draw made at its start hit; false, false when no
// rebuild is in progress.
// @spec-link [[specification_v04_view_documents]]
func (w *Work) RebuildHit(i int) (hit, rebuilding bool) {
	if !w.parts.SiteBox(i) || w.rec(i).kind != WorkRebuild {
		return false, false
	}
	return w.rec(i).hit, true
}

// ArrayState is box i's array state, empty for a box with no site:
// rebuilding while the player's rebuild runs on an array not lost.
// @spec-link [[rule_array_levels_and_states]]
func (w *Work) ArrayState(i int) ArrayState {
	st := w.arrays.state(i)
	if st != "" && st != ArrayLost && w.rec(i).kind == WorkRebuild {
		return ArrayRebuilding
	}
	return st
}

// ArrayRates is site box i's array's I/O capacity: its disk models' rates
// summed over the disks that serve reads (every disk when none does: the box
// then serves nothing), the parity write penalty ignored, halved while it
// rebuilds.
func (w *Work) ArrayRates(i int) (iops, mbs float64) {
	iops, mbs = w.arrays.rates(i, true)
	if iops == 0 || mbs == 0 {
		iops, mbs = w.arrays.rates(i, false)
	}
	if w.ArrayState(i) == ArrayRebuilding {
		iops, mbs = iops/2, mbs/2
	}
	return iops, mbs
}

// booting tells whether site box i is booting after the player's reinstall:
// its record a reinstall, the box restarting and not for the player's own
// restart.
func (w *Work) booting(i int) bool {
	return w.parts.SiteBox(i) && w.rec(i).kind == WorkReinstall &&
		w.boxes.State(i) == registry.BoxRestarting && !w.boxes.Own(i)
}

// BootStart is the tick box i began restarting: its boot's end less its
// boot time.
func (w *Work) BootStart(i int) int64 {
	return w.boxes.Pending(i) - clock.Seconds(w.boxes.BoxSpec(i).BootTime)
}

// EndBoot ends the boot after a reinstall or the player's swap on box i,
// about to change or complete: whatever comes next, the work is over and
// the boot no longer the player's.
func (w *Work) EndBoot(i int) {
	if !w.parts.SiteBox(i) {
		return
	}
	r := w.rec(i)
	if w.booting(i) {
		r.kind, r.end = WorkNone, 0
	}
	r.playerBoot = false
}

// MarkPlayerBoot marks site box i's boot as the player's: the player's swap
// started it (the fact boxlife returns).
func (w *Work) MarkPlayerBoot(i int) {
	if w.parts.SiteBox(i) {
		w.rec(i).playerBoot = true
	}
}

// AwaitBoot makes site box i's boot, to tick end, its reinstall's last step:
// boxlife booted the box at the reinstall's end.
func (w *Work) AwaitBoot(i int, end int64) {
	r := w.rec(i)
	r.kind, r.end = WorkReinstall, end
}

// pendingWork tells whether site box i has a rebuild or a reinstall whose
// scheduled end is still to apply: not a reinstall's boot.
func (w *Work) pendingWork(i int) bool {
	r := w.rec(i)
	return r.kind == WorkRebuild || (r.kind == WorkReinstall && !w.booting(i))
}

// OwnWorkInProgress tells whether the player's own rebuild or reinstall,
// its boot included, is in progress on box i: what rebuild_array's
// precondition reads.
func (w *Work) OwnWorkInProgress(i int) bool {
	return w.parts.SiteBox(i) && w.rec(i).kind != WorkNone
}

// OwnAction is the player's own restart or resize in progress on a box, or
// their work on a site box's array.
type OwnAction struct {
	Kind string // restart or resize, the action's registry name; rebuild, reinstall or boot
	Size string // the new size, for a resize
	UpAt int64  // the tick of its completion
	// Started is the tick a boot began, the box restarting; −1 for the
	// player's own action, whose start the action log holds.
	Started int64
}

// OwnAction is the player's own restart or resize in progress on box i,
// else their work on it as a box action: a rebuild or a reinstall to its
// scheduled end, then the reinstall's boot to the box's return.
// @spec-link [[specification_known_hardware_projection]]
// @spec-link [[specification_v04_view_documents]]
func (w *Work) OwnAction(i int) (OwnAction, bool) {
	if w.boxes.Own(i) {
		switch w.boxes.State(i) {
		case registry.BoxRestarting:
			return OwnAction{Kind: boxes.ActionRestart, UpAt: w.boxes.Pending(i), Started: -1}, true
		case registry.BoxResizing:
			return OwnAction{Kind: boxes.ActionResize, Size: w.boxes.BilledSize(i), UpAt: w.boxes.Pending(i), Started: -1}, true
		}
		return OwnAction{}, false
	}
	if !w.OwnWorkInProgress(i) {
		return OwnAction{}, false
	}
	r := w.rec(i)
	a := OwnAction{Kind: ActionRebuild, UpAt: r.end, Started: -1}
	switch {
	case w.booting(i):
		a.Kind, a.Started = ActionBoot, w.BootStart(i)
	case r.kind == WorkReinstall:
		a.Kind = ActionReinstall
	}
	return a, true
}

// The actions whose failures are worded by name, as the registry names them.
const (
	actionRebuildArray = "rebuild_array"
	actionRestore      = "restore"
)

// ActionFailedText is the text of action_failed for the player's action of
// that kind on a box labelled label, with the reason: it names the action and
// the reason in words ("could not reach" is for unreachable alone, MS v0.5
// §21.4).
// @spec-link [[rule_restart_on_a_site_box]]
func ActionFailedText(kind, label, reason string) string {
	switch {
	case reason == registry.ReasonUnreachable:
		return "Could not reach " + label + "."
	case reason == registry.ReasonEncrypted || reason == registry.ReasonRestoring:
		return label + " is " + reason + ": the action did not start."
	case kind == actionRebuildArray && reason == registry.ReasonNoReplacement:
		return "Rebuild of " + label + "'s array did not start: no replacement disk is in place yet."
	case kind == actionRebuildArray && reason == registry.ReasonArrayOK:
		return "Rebuild of " + label + "'s array did not start: the array is ok."
	}
	return actionWords(kind) + " of " + label + " did not start: " + reasonWords(reason) + "."
}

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

// RebuildArray applies the player's rebuild_array on site box i at tick t,
// whose work is not in progress (the listing's precondition): from afar it
// needs the console; a lost array with no failed member is reinstalled; a
// replaced member out of sync is rebuilt; otherwise it fails with why.
// @spec-link [[rule_rebuild_array_action]]
func (w *Work) RebuildArray(i int, t int64) (reason string) {
	if w.OwnWorkInProgress(i) {
		panic(fmt.Sprintf("sim: rebuild_array on box %s with its work in progress", w.boxes.ID(i)))
	}
	failed, waiting := w.arrays.scan(i)
	lost := w.arrays.ArrayLost(i)
	switch {
	case lost && !failed:
		w.startReinstall(i, t)
	case !lost && waiting:
		w.startRebuild(i, t)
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
// @spec-link [[rule_lost_array_is_an_outage_only]]
func (w *Work) startReinstall(i int, t int64) {
	r := w.rec(i)
	r.kind, r.end, r.hit = WorkReinstall, t+clock.Seconds(w.boxSpecs[i].Hardware.ReinstallTime), false
	label, upAt := w.boxSpecs[i].Label, registry.InstantText(w.clock.Instant(r.end+clock.Seconds(w.boxes.BoxSpec(i).BootTime)))
	w.log.record(noticeFactOf(NoticeActionStarted, notice.Info, fmt.Sprintf("Reinstall of %s started; %s is due up at %s.", label, label, upAt),
		notice.Field{Name: "kind", Value: ActionReinstall}, notice.Field{Name: "target", Value: w.boxes.ID(i)}, notice.Field{Name: "up_at", Value: upAt}))
}

// startRebuild starts a rebuild of box i's array at tick t onto its
// members out of sync: as long as the slowest of them takes, its rebuild
// count one more, and one draw on rebuild:<box>:<n> over the disks the
// level reads, the first in sync in array order.
// @spec-link [[rule_seeded_random_streams]]
func (w *Work) startRebuild(i int, t int64) {
	dur, gb, k := w.arrays.rebuildPlan(i)
	r := w.rec(i)
	r.rebuilds++
	u := rng.New(w.seed, "rebuild:"+w.boxes.ID(i)+":"+strconv.FormatInt(r.rebuilds, 10)).Float64()
	r.kind, r.end, r.hit = WorkRebuild, t+dur, gb > 0 && u < UREProbability(gb, k)
	label := w.boxSpecs[i].Label
	ends := registry.InstantText(w.clock.Instant(r.end))
	w.log.record(noticeFactOf(NoticeRebuildStarted, notice.Info, fmt.Sprintf("Rebuild of %s's array started; it ends at %s.", label, ends),
		notice.Field{Name: "box", Value: w.boxes.ID(i)}, notice.Field{Name: "ends", Value: ends}))
}

// due appends the site boxes' work ending at t, each with its box's
// index as its order.
func (w *Work) due(t int64, q []Instant) []Instant {
	for i := range w.boxes.Count() {
		if w.parts.SiteBox(i) && w.pendingWork(i) && w.rec(i).end == t {
			q = append(q, Instant{Kind: InstantRebuild, Seq: int64(i)})
		}
	}
	return q
}

// apply ends box n's rebuild or reinstall due at t.
func (w *Work) apply(t, n int64) {
	i := int(n)
	if !w.pendingWork(i) || w.rec(i).end != t {
		return
	}
	if w.rec(i).kind == WorkRebuild {
		w.endRebuild(i)
	} else {
		w.endReinstall(i)
	}
}

// nextInstant is the earliest scheduled end of a rebuild or reinstall, −1
// for none.
func (w *Work) nextInstant() int64 {
	next := int64(-1)
	for i := range w.boxes.Count() {
		if w.parts.SiteBox(i) && w.pendingWork(i) && (next < 0 || w.rec(i).end < next) {
			next = w.rec(i).end
		}
	}
	return next
}

// endRebuild ends box i's rebuild at its scheduled end: its array lost to an
// unrecoverable read error drawn at its start, its facts then a part's
// failure's (its box changed, then the array's data lost) and the rebuild
// said failed; otherwise its working members are in sync again. An array
// lost, or a disk copied onto failed, on the way halted the rebuild then
// (haltRebuild).
//
// @spec-link [[rule_lost_array_loses_declared_data]]
// @spec-link [[specification_sim_site_facts]]
func (w *Work) endRebuild(i int) {
	if w.rec(i).hit {
		w.arrays.loseArray(i)
		w.log.record(Fact{Kind: FactBoxChanged, At: i}, Fact{Kind: FactDataLost, At: i})
		w.failRebuild(i, CauseUnreadableSector)
		return
	}
	w.clearRebuild(i)
	w.arrays.syncWorking(i)
	w.log.record(noticeFactOf(NoticeRebuildFinished, notice.Info, fmt.Sprintf("Rebuild of %s's array finished.", w.boxSpecs[i].Label), notice.Field{Name: "box", Value: w.boxes.ID(i)}))
}

// haltRebuild halts the rebuild running on box i's array, which a disk's
// failure stops for cause, and says it failed; nothing without one.
//
// @spec-link [[rule_rebuild_window]]
func (w *Work) haltRebuild(i int, cause string) {
	if w.rec(i).kind == WorkRebuild {
		w.failRebuild(i, cause)
	}
}

// failRebuild ends box i's rebuild and says so with why: its array lost, or
// still degraded when the disk copied onto failed.
// @spec-link [[rule_hardware_notice_kinds]]
func (w *Work) failRebuild(i int, cause string) {
	w.clearRebuild(i)
	what := "the array is lost"
	if cause == CauseReplacementFailed {
		what = "the replacement disk failed, and the array is still degraded"
	}
	w.log.record(noticeFactOf(NoticeRebuildFailed, notice.Critical, fmt.Sprintf("Rebuild of %s's array failed: %s.", w.boxSpecs[i].Label, what),
		notice.Field{Name: "box", Value: w.boxes.ID(i)}, notice.Field{Name: "cause", Value: cause}))
}

// clearRebuild leaves box i with no rebuild in progress, its count kept.
func (w *Work) clearRebuild(i int) {
	r := w.rec(i)
	r.kind, r.end, r.hit = WorkNone, 0, false
}

// endReinstall ends box i's reinstall at its scheduled end: its array whole
// and in sync, unless a member failed meanwhile beyond its tolerance. Its
// facts: the notice, then the reinstall ended (boxlife boots the box when it
// can run, its boot the work's last step).
// @spec-link [[specification_sim_site_facts]]
// @spec-link [[rule_lost_array_is_an_outage_only]]
func (w *Work) endReinstall(i int) {
	r := w.rec(i)
	r.kind, r.end = WorkNone, 0
	w.arrays.RemakeArray(i)
	w.log.record(noticeFactOf(NoticeReinstallFinished, notice.Info, fmt.Sprintf("Reinstall of %s finished.", w.boxSpecs[i].Label),
		notice.Field{Name: "box", Value: w.boxes.ID(i)}),
		Fact{Kind: FactReinstallEnded, At: i})
}

// encode writes, per site box in scenario order, its rebuild count and
// its work in progress: none, rebuild or reinstall; when one is, its end
// and, for a rebuild, its draw; then whether its boot in progress is the
// player's.
// @spec-link [[specification_hardware_state_section]]
func (w *Work) encode(e *codec.Encoder) {
	for i, r := range w.recs {
		if !w.parts.SiteBox(i) {
			continue
		}
		e.Int(r.rebuilds)
		e.Byte(uint8(r.kind))
		if r.kind != WorkNone {
			e.Int(r.end)
		}
		if r.kind == WorkRebuild {
			e.Bool(r.hit)
		}
		e.Bool(r.playerBoot)
	}
}

// decode reads what encode writes at tick now, refusing a count, a kind or
// an end out of range, a reinstall on an array not lost unless booting, a
// rebuild on one lost or with no disk to copy onto, and the player's boot on a
// box not booting.
// @spec-link [[specification_hardware_state_section]]
func (w *Work) decode(d *codec.Decoder, now int64) {
	for i := range w.boxes.Count() {
		if !w.parts.SiteBox(i) {
			continue
		}
		r := w.rec(i)
		r.rebuilds = d.Int()
		r.kind = WorkKind(d.Enum(3, "work"))
		if r.kind != WorkNone {
			r.end = d.Int()
		}
		if r.kind == WorkRebuild {
			r.hit = d.Bool()
		}
		r.playerBoot = d.Bool()
		w.check(d, i, r, now)
	}
}

// check refuses box i's work as decoded at tick now when out of range,
// unless decoding already failed.
func (w *Work) check(d *codec.Decoder, i int, r *hwWork, now int64) {
	switch {
	case d.Err() != nil:
	case r.rebuilds < 0:
		d.Fail("box %s: %d rebuilds", w.boxes.ID(i), r.rebuilds)
	case w.booting(i) && r.end != w.boxes.Pending(i):
		d.Fail("box %s: booting to %d, due at %d", w.boxes.ID(i), r.end, w.boxes.Pending(i))
	case r.kind != WorkNone && !w.booting(i) && r.end < now:
		d.Fail("box %s: work ending at %d", w.boxes.ID(i), r.end)
	case r.kind == WorkReinstall && !w.booting(i) && !w.arrays.ArrayLost(i):
		d.Fail("box %s: a reinstall of an array not lost", w.boxes.ID(i))
	case r.kind == WorkRebuild && !w.arrays.rebuildable(i):
		d.Fail("box %s: a rebuild of a lost array, or with no disk to copy onto", w.boxes.ID(i))
	case r.playerBoot && (w.boxes.State(i) != registry.BoxRestarting || w.boxes.Own(i)):
		d.Fail("box %s: the player's boot on a box not booting", w.boxes.ID(i))
	}
}
