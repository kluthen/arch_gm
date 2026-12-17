package sim

// What the view, the listing and the result read of the durability state
// (MS v0.5 §21): reads only, nothing here changes the game.
//
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_restore_button]]
// @spec-link [[rule_policy_estimate]]

import (
	"fmt"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// Encrypted tells whether box i is encrypted by ransomware, from the tick
// the ransom note is given until an image restore or a reinstall clears it.
func (g *Game) Encrypted(i int) bool { return g.boxlife.Encrypted(i) }

// NextRun is the instant policy id's next scheduled run starts, ok false
// for a continuous policy, which has none, and for an unknown id.
func (g *Game) NextRun(id string) (time.Time, bool) {
	k := g.dur.policies.index(id)
	if k < 0 {
		return time.Time{}, false
	}
	set := g.dur.policies[k].Set()
	every := clk.Seconds(set.Every)
	if set.Kind == registry.PolicyContinuous || every <= 0 {
		return time.Time{}, false
	}
	wait := ((set.At-(g.clock.Start()+g.tick))%every + every) % every
	if wait == 0 {
		wait = every // a run due now has started at this tick
	}
	return g.clock.Instant(g.tick + wait), true
}

// CheckEstimate is the refusal of the checked settings b of an unsaved
// policy under id (the policy it would replace, "" for none), the way
// set_policy refuses them (invalid_params), nil when the estimate can be
// given.
func (g *Game) CheckEstimate(id string, b registry.Block) *PolicyRefusal {
	return g.front.policies.checkSettings(id, b)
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
func (g *Game) CopyPlaces() []CopyPlace {
	out := make([]CopyPlace, len(g.dur.copies))
	if !g.hardware.Reads().HasHardware() {
		return out
	}
	disks := g.Disks()
	for k, c := range g.dur.copies {
		p := g.front.choices.copyDisk(c)
		if p < 0 {
			continue
		}
		id := g.hardware.Reads().PartID(p)
		if n := slices.IndexFunc(disks, func(d DiskInfo) bool { return d.Part == id }); n >= 0 {
			out[k] = CopyPlace{Disk: id, At: disks[n].At, CarriedTo: disks[n].CarriedTo, Carried: disks[n].Carried}
		}
	}
	return out
}

// CopyUsable tells, for each copy in Copies' order, whether it is usable:
// the omniscient view's figure, never the player's.
func (g *Game) CopyUsable() []bool {
	out := make([]bool, len(g.dur.copies))
	for k, c := range g.dur.copies {
		out[k] = c.Usable()
	}
	return out
}

// EgressUsed is the free egress this month has used, in GB.
func (g *Game) EgressUsed() float64 { return g.dur.book.EgressUsed() }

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

// Transfers are the transfers in progress, in the order they are visited.
func (g *Game) Transfers() []TransferInfo {
	crossing := map[lineKey]int{} // lookup only, never iterated
	for _, x := range g.dur.transfers {
		for _, l := range g.front.transfers.lines(x.From(), g.front.estimates.targetBox(x.To())) {
			crossing[l]++
		}
	}
	out := make([]TransferInfo, 0, len(g.dur.transfers))
	for k, x := range g.dur.transfers {
		asked, moved := g.dur.book.rates(k)
		t := TransferInfo{Kind: transferKinds[x.Phase()], Policy: x.Policy(), From: g.fleet.ID(x.From()), To: x.To(),
			AskedMBs: asked, MovedMBs: moved}
		for _, l := range g.front.transfers.lines(x.From(), g.front.estimates.targetBox(x.To())) {
			t.Lines = append(t.Lines, LineShare{Line: g.lineName(l), Share: 1 / float64(crossing[l])})
		}
		out = append(out, t)
	}
	return out
}

// lineName is a line's name: switch:<site>, internet:<site> or
// cloud:<box>:<box>.
func (g *Game) lineName(l lineKey) string {
	switch l.kind {
	case lineSwitch:
		return "switch:" + g.sc.Hardware.Sites[l.a].ID
	case lineInternet:
		return "internet:" + g.sc.Hardware.Sites[l.a].ID
	}
	return fmt.Sprintf("cloud:%s:%s", g.fleet.ID(l.a), g.fleet.ID(l.b))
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
func (g *Game) RestoreChoices(i int) RestoreChoices {
	var c RestoreChoices
	if k := g.disk.DataOn(i); k >= 0 {
		w := RestoreWhat{What: registry.WhatData + g.disk.DataID(k), Modes: []string{registry.ModeFull}}
		w.Copies = g.offeredCopies(w.What, false)
		w.Windows = g.offeredWindows(w.What)
		if _, _, ok := g.front.choices.toldLoss(k, minTick); ok {
			w.Modes = append(w.Modes, registry.ModePartial)
		}
		if len(w.Windows) > 0 {
			w.Modes = append(w.Modes, registry.ModePointInTime)
		}
		w.Tests = g.testBoxes(i, g.disk.DataGB(k))
		c.Whats = append(c.Whats, w)
	}
	if g.Recoverable(i) {
		c.Reinstall, c.ReinstallSeconds = true, g.reinstallSeconds(i)
		what := registry.WhatImage + g.fleet.ID(i)
		if copies := g.offeredCopies(what, true); len(copies) > 0 {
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
func (g *Game) offeredCopies(what string, image bool) []RestoreCopy {
	places := g.CopyPlaces()
	var out []RestoreCopy
	for n, c := range g.dur.copies {
		if c.What() != what || g.dur.policies.index(c.Policy()) < 0 || image && c.Test() == copyFailed {
			continue
		}
		oc := RestoreCopy{Policy: c.Policy(), From: c.Target(), At: g.clock.Instant(c.Point()), GB: c.GB(),
			Proved: c.Test() == copyProved, Failed: c.Test() == copyFailed, Place: places[n]}
		if c.LockEnd() >= 0 {
			oc.LockedUntil = g.clock.Instant(c.LockEnd())
		}
		out = append(out, oc)
	}
	return out
}

// offeredWindows are the restorable windows of the continuous policies of
// what, in the policies' order.
func (g *Game) offeredWindows(what string) []RestoreWindow {
	var out []RestoreWindow
	for _, p := range g.dur.policies {
		if p.Set().Kind != registry.PolicyContinuous || p.Set().What != what {
			continue
		}
		from, to, ok := g.Window(p.ID())
		if !ok {
			continue
		}
		w := RestoreWindow{Policy: p.ID(), From: from, To: to}
		since := g.dur.ships[g.dur.ships.index(p.ID())].Since()
		for _, c := range g.dur.copies {
			if c.What() == what && c.Point() >= since && g.front.choices.fullCopy(c) && !slices.Contains(w.Targets, c.Target()) {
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
func (g *Game) testBoxes(i int, gb float64) []string {
	var out []string
	for k := range g.fleet.Count() {
		if k == i || g.sc.Architecture.Boxes[k].Kind != g.sc.Architecture.Boxes[i].Kind ||
			g.fleet.State(k) != registry.BoxUp || g.restoreRunning(k) || g.OwnWorkInProgress(k) {
			continue
		}
		if c, bounded := g.capacityGB(k); bounded && g.usedGB(k)+gb > c {
			continue
		}
		out = append(out, g.fleet.ID(k))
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

// Data are the game's data, in the boxes' order.
func (g *Game) Data() []DataInfo {
	out := make([]DataInfo, g.disk.DataCount())
	for k := range out {
		out[k] = DataInfo{ID: g.disk.DataID(k), Box: g.fleet.ID(g.disk.DataBox(k)), GB: g.disk.DataGB(k), Lost: g.lostShare(k)}
	}
	return out
}

// PolicyChoices are what set_policy accepts now (MS v0.5 §21.3, D542): per
// what the player may protect, its kinds, methods, targets and test boxes,
// from the scenario's own checks and the policies the game holds.
func (g *Game) PolicyChoices() []scenario.PolicyChoice {
	refs := make([]scenario.PolicyRef, len(g.dur.policies))
	for k, p := range g.dur.policies {
		refs[k] = scenario.PolicyRef{ID: p.ID(), What: p.Set().What, Kind: p.Set().Kind}
	}
	return g.sc.PolicyChoices(g.set, refs)
}

// PolicySourceMBs is the source disk's rate of a policy on what, the figure
// the estimate shows as its source_mb_s; false for no source.
func (g *Game) PolicySourceMBs(what string) (float64, bool) {
	src := g.front.estimates.sourceBox(what, 0)
	if src < 0 {
		return 0, false
	}
	return g.front.estimates.boxMBs(src), true
}

// The disks' reads, as the game's (specification_sim_disks).

// usedGB is the disk box i uses: its data, and the copies kept there.
func (g *Game) usedGB(i int) float64 { return g.disk.UsedGB(i) }

// capacityGB is box i's disk space in GB, and whether it is bounded.
func (g *Game) capacityGB(i int) (float64, bool) { return g.disk.CapacityGB(i) }

// ioRates is box i's I/O capacity for the tick.
func (g *Game) ioRates(i int) (iops, mbs float64) { return g.disk.IoRates(i) }

// diskObservable tells whether box i has a disk gauge.
func (g *Game) diskObservable(i int) bool { return g.disk.Observable(i) }

// DataGB is the disk box i's data and the copies kept there use, in GB.
func (g *Game) DataGB(i int) float64 { return g.disk.UsedGB(i) }
