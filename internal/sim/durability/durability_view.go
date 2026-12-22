package durability

// What the view, the listing and the result read of the durability state
// (MS v0.5 §21): reads only, nothing here changes the game.
//

import (
	"fmt"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// View is durability's reads, a type with no state of its own:
// it reads the front's records, types and lower things.
type View struct{ f *Front }

// ViewOf gives the front's view.
func ViewOf(f *Front) View { return View{f} }

// NextRun is the instant policy id's next scheduled run starts, ok false
// for a continuous policy, which has none, and for an unknown id.
func (v View) NextRun(id string) (time.Time, bool) {
	f := v.f
	k := f.records.policies.index(id)
	if k < 0 {
		return time.Time{}, false
	}
	set := f.records.policies[k].Set()
	every := clk.Seconds(set.Every)
	if set.Kind == registry.PolicyContinuous || every <= 0 {
		return time.Time{}, false
	}
	tick := *f.lo.Tick
	wait := ((set.At-(f.lo.Clock.Start()+tick))%every + every) % every
	if wait == 0 {
		wait = every // a run due now has started at this tick
	}
	return f.lo.Clock.Instant(tick + wait), true
}

// CheckEstimate is the refusal of the checked settings b of an unsaved
// policy under id (the policy it would replace, "" for none), the way
// set_policy refuses them (invalid_params), nil when the estimate can be
// given.
func (v View) CheckEstimate(id string, b registry.Block) *PolicyRefusal {
	return v.f.policies.checkSettings(id, b)
}

// CopyPlace is where a copy on a removable disk rests: the disk's part id
// ("" for a copy not on a removable disk), the site it rests at ("" in its
// box), the site a courier carries it to ("" for none) and whether it is on
// a courier's way.
type CopyPlace struct {
	Disk      string
	At        string
	CarriedTo string
	Carried   bool
}

// CopyPlaces are the copies' places, in Copies' order.
func (v View) CopyPlaces() []CopyPlace {
	f := v.f
	out := make([]CopyPlace, len(f.records.copies))
	if !f.lo.Hardware.View().HasHardware() {
		return out
	}
	disks := f.media.infos()
	for k, c := range f.records.copies {
		p := f.choices.copyDisk(c)
		if p < 0 {
			continue
		}
		id := f.lo.Hardware.View().PartID(p)
		if n := slices.IndexFunc(disks, func(d DiskInfo) bool { return d.Part == id }); n >= 0 {
			out[k] = CopyPlace{Disk: id, At: disks[n].At, CarriedTo: disks[n].CarriedTo, Carried: disks[n].Carried}
		}
	}
	return out
}

// CopyUsable tells, for each copy in Copies' order, whether it is usable:
// the omniscient view's figure, never the player's.
func (v View) CopyUsable() []bool {
	out := make([]bool, len(v.f.records.copies))
	for k, c := range v.f.records.copies {
		out[k] = c.Usable()
	}
	return out
}

// EgressUsed is the free egress this month has used, in GB.
func (v View) EgressUsed() float64 { return v.f.book.EgressUsed() }

// EgressFreeGB is the free egress a calendar month gives, in GB.
func EgressFreeGB() float64 { return ledger.EgressFreeGB }

// TransferInfo is a transfer in progress as the omniscient view reads it:
// its kind (run, shipping, restore or replay), its policy ("" for a
// restore's), its source and target, the rate it asked this tick and the
// rate it moved, in MB/s, and the lines it crosses, each with the share of
// its rate the transfer has.
type TransferInfo struct {
	Kind, Policy, From, To string
	AskedMBs, MovedMBs     float64
	Lines                  []LineShare
}

// LineShare is a line and the share of its rate one transfer has: the line's
// rate split equally among the transfers crossing it.
type LineShare struct {
	Line  string
	Share float64
}

var transferKinds = [...]string{transferMoving: "run", transferShipping: "shipping", transferRestoring: "restore", transferReplaying: "replay"}

// Transfers are the Transfers in progress, in the order they are visited.
func (v View) Transfers() []TransferInfo {
	f := v.f
	crossing := map[lineKey]int{} // lookup only, never iterated
	for _, x := range f.records.transfers {
		for _, l := range f.transfers.lines(x.From(), f.estimates.targetBox(x.To())) {
			crossing[l]++
		}
	}
	out := make([]TransferInfo, 0, len(f.records.transfers))
	for k, x := range f.records.transfers {
		asked, moved := f.book.rates(k)
		t := TransferInfo{Kind: transferKinds[x.Phase()], Policy: x.Policy(), From: f.lo.Fleet.ID(x.From()), To: x.To(),
			AskedMBs: asked, MovedMBs: moved}
		for _, l := range f.transfers.lines(x.From(), f.estimates.targetBox(x.To())) {
			t.Lines = append(t.Lines, LineShare{Line: v.lineName(l), Share: 1 / float64(crossing[l])})
		}
		out = append(out, t)
	}
	return out
}

// lineName is a line's name: switch:<site>, internet:<site> or
// cloud:<box>:<box>.
func (v View) lineName(l lineKey) string {
	lo := v.f.lo
	switch l.kind {
	case lineSwitch:
		return "switch:" + lo.Scenario.Hardware.Sites[l.a].ID
	case lineInternet:
		return "internet:" + lo.Scenario.Hardware.Sites[l.a].ID
	}
	return fmt.Sprintf("cloud:%s:%s", lo.Fleet.ID(l.a), lo.Fleet.ID(l.b))
}

// RestoreCopy is a copy a restore may read, as the offer lists it: its
// policy, target and point in time, its size, its lock's end (zero for
// none), its test outcome (never whether it is usable) and, on a removable
// disk, the disk and its place.
type RestoreCopy struct {
	Policy, From   string
	At             time.Time
	GB             float64
	LockedUntil    time.Time
	Proved, Failed bool
	Place          CopyPlace
}

// RestoreWindow is a continuous policy's restorable window and the targets
// holding a full copy a point in time within it reads first.
type RestoreWindow struct {
	Policy   string
	From, To time.Time
	Targets  []string
}

// RestoreWhat is what a box's restore may restore: a data it holds or its
// image, with its copies, its windows, the modes that apply and the boxes
// that can take a test.
type RestoreWhat struct {
	What    string
	Modes   []string
	Copies  []RestoreCopy
	Windows []RestoreWindow
	Tests   []string
}

// RestoreChoices are the choices of box i's restore offer (MS v0.5 §21.3,
// D484, D531): per what, its copies and windows; on a box down for a lost
// array or encryption, its image copies when one looks usable, and the
// reinstall.
type RestoreChoices struct {
	Whats     []RestoreWhat
	Reinstall bool
	// ReinstallSeconds is the reinstall's duration, the box's reinstall_time;
	// 0 when Reinstall is false.
	ReinstallSeconds int64
}

// RestoreChoices are box i's restore choices, empty for a box with neither
// data nor recovery to offer.
// @spec-link [[specification_v05_durability_view]]
func (v View) RestoreChoices(i int) RestoreChoices {
	f := v.f
	var c RestoreChoices
	if k := f.lo.Disk.DataOn(i); k >= 0 {
		w := RestoreWhat{What: registry.WhatData + f.lo.Disk.DataID(k), Modes: []string{registry.ModeFull}}
		w.Copies = v.offeredCopies(w.What, false)
		w.Windows = v.offeredWindows(w.What)
		if _, _, ok := f.choices.toldLoss(k, minTick); ok {
			w.Modes = append(w.Modes, registry.ModePartial)
		}
		if len(w.Windows) > 0 {
			w.Modes = append(w.Modes, registry.ModePointInTime)
		}
		w.Tests = v.testBoxes(i, f.lo.Disk.DataGB(k))
		c.Whats = append(c.Whats, w)
	}
	if f.recovery.recoverable(i) {
		c.Reinstall, c.ReinstallSeconds = true, f.recovery.reinstallSeconds(i)
		what := registry.WhatImage + f.lo.Fleet.ID(i)
		if copies := v.offeredCopies(what, true); len(copies) > 0 {
			c.Whats = append(c.Whats, RestoreWhat{What: what, Modes: []string{registry.ModeFull}, Copies: copies})
		}
	}
	return c
}

// minTick is the earliest tick a loss is looked for from.
const minTick = -1 << 62

// offeredCopies are the copies of what whose policy still exists, in the
// order they were made; an image offer leaves out a copy whose test failed,
// the copies that look usable.
func (v View) offeredCopies(what string, image bool) []RestoreCopy {
	f := v.f
	places := v.CopyPlaces()
	var out []RestoreCopy
	for n, c := range f.records.copies {
		if c.What() != what || f.records.policies.index(c.Policy()) < 0 || image && c.Test() == copyFailed {
			continue
		}
		oc := RestoreCopy{Policy: c.Policy(), From: c.Target(), At: f.lo.Clock.Instant(c.Point()), GB: c.GB(),
			Proved: c.Test() == copyProved, Failed: c.Test() == copyFailed, Place: places[n]}
		if c.LockEnd() >= 0 {
			oc.LockedUntil = f.lo.Clock.Instant(c.LockEnd())
		}
		out = append(out, oc)
	}
	return out
}

// offeredWindows are the restorable windows of the continuous policies of
// what, in the policies' order.
func (v View) offeredWindows(what string) []RestoreWindow {
	f := v.f
	var out []RestoreWindow
	for _, p := range f.records.policies {
		if p.Set().Kind != registry.PolicyContinuous || p.Set().What != what {
			continue
		}
		from, to, ok := f.shipping.window(p.ID())
		if !ok {
			continue
		}
		w := RestoreWindow{Policy: p.ID(), From: from, To: to}
		since := f.ships[f.ships.index(p.ID())].Since()
		for _, c := range f.records.copies {
			if c.What() == what && c.Point() >= since && f.choices.fullCopy(c) && !slices.Contains(w.Targets, c.Target()) {
				w.Targets = append(w.Targets, c.Target())
			}
		}
		out = append(out, w)
	}
	return out
}

// testBoxes are the boxes that can take a test of data of gb GB held by box
// i: of its kind, up, with nothing restoring on them and the room, never
// the source.
// @spec-link [[rule_restore_button]]
func (v View) testBoxes(i int, gb float64) []string {
	lo := v.f.lo
	var out []string
	for k := range lo.Fleet.Count() {
		if k == i || lo.Scenario.Architecture.Boxes[k].Kind != lo.Scenario.Architecture.Boxes[i].Kind ||
			lo.Fleet.State(k) != registry.BoxUp || v.f.restores.running(k) || lo.Hardware.View().OwnWorkInProgress(k) {
			continue
		}
		if c, bounded := lo.Disk.CapacityGB(k); bounded && lo.Disk.UsedGB(k)+gb > c {
			continue
		}
		out = append(out, lo.Fleet.ID(k))
	}
	return out
}

// DataInfo is a data as the omniscient view reads it: its id, its box, its
// size now in GB and its lost share.
type DataInfo struct {
	ID, Box string
	GB      float64
	Lost    float64
}

// Data are the game's Data, in the boxes' order.
func (v View) Data() []DataInfo {
	lo := v.f.lo
	out := make([]DataInfo, lo.Disk.DataCount())
	for k := range out {
		out[k] = DataInfo{ID: lo.Disk.DataID(k), Box: lo.Fleet.ID(lo.Disk.DataBox(k)), GB: lo.Disk.DataGB(k), Lost: v.f.losses.lostShare(k)}
	}
	return out
}

// PolicyChoices are what set_policy accepts now (MS v0.5 §21.3, D542): per
// what the player may protect, its kinds, methods, targets and test boxes,
// from the scenario's own checks and the policies the game holds.
// @spec-link [[specification_v05_durability_view]]
func (v View) PolicyChoices() []scenario.PolicyChoice {
	f := v.f
	refs := make([]scenario.PolicyRef, len(f.records.policies))
	for k, p := range f.records.policies {
		refs[k] = scenario.PolicyRef{ID: p.ID(), What: p.Set().What, Kind: p.Set().Kind}
	}
	return f.lo.Scenario.PolicyChoices(f.lo.Set, refs)
}

// PolicySourceMBs is the source disk's rate of a policy on what, the figure
// the estimate shows as its source_mb_s; false for no source.
// @spec-link [[rule_policy_estimate]]
func (v View) PolicySourceMBs(what string) (float64, bool) {
	src := v.f.estimates.sourceBox(what, 0)
	if src < 0 {
		return 0, false
	}
	return v.f.estimates.boxMBs(src), true
}
