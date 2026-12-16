package site

// @spec-link [[specification_hardware_state_section]]
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[specification_part_failure_draw]]
// @spec-link [[specification_run_without_drawn_failures]]
// @spec-link [[api_hardware_game_surface]]
// @spec-link [[req_parts_and_failures]]
// @spec-link [[rule_part_failure_drawn_once_at_install]]
// @spec-link [[rule_hardware_instants_order_in_a_tick]]
// @spec-link [[rule_array_levels_and_states]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[specification_box_cause]]

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

// The part kinds whose failure acts on a box: a disk through its array, a
// power supply directly. Equal to their registry names.
const (
	KindDisk = "disk"
	KindPSU  = "psu"
)

// KindEnclosure is a NAS's housing (MS v0.5 §20): it fails in no way of
// its own, and is placed in its box.
const KindEnclosure = "enclosure"

// KindRemovable is a removable disk (MS v0.5 §14.3): a backup's target in
// a site box, written and carried; it fails in no way of its own.
const KindRemovable = "removable_disk"

// ArrayState is a box's array state (MS v0.4 §8.3), given back by the
// state, never encoded.
type ArrayState string

// The array states this change gives back; rebuilding is the rebuild's own.
const (
	ArrayOK       ArrayState = "ok"
	ArrayDegraded ArrayState = "degraded"
	ArrayLost     ArrayState = "lost"
)

// hwPart is one part of the game's part list.
type hwPart struct {
	id    string
	kind  string             // its slot's part kind, fixed
	place registry.PartPlace // PlaceSite, PlaceArray or PlaceBox
	at    int                // its site's index, or its box's
	// The encoded state.
	model     int   // its current model's index among the scenario's
	gen       int64 // its slot's repairs, from 0
	installed int64 // seconds from the start, negative before it
	failed    bool
	pending   int64 // its drawn failure's tick, −1 for none
	// fee is a part installed in play's monthly fee: a line's, fixed when
	// subscribed; 0 for any other part, and unused for the scenario's.
	fee money.Amount
}

// hwArray is a site box's disk array.
type hwArray struct {
	level  registry.ArrayLevel
	disks  []int // the parts, by index in the part list
	inSync []bool
	// lost is set when its members out of service exceed its tolerance,
	// and kept through swaps until a reinstall clears it.
	lost bool
}

// hardwareState is a game's hardware (specification_hardware_state_section),
// nil without a hardware block.
type hardwareState struct {
	parts []hwPart
	// fixed is the number of the scenario's parts, listed first; the rest
	// were installed during play.
	fixed    int
	partByID map[string]int // lookup only, never iterated
	// arrays are the site boxes' arrays, in scenario order; array is each
	// box's index in it, −1 for a box with no site; psus are each box's
	// power supplies, by index in the part list.
	arrays []hwArray
	array  []int
	psus   [][]int
	// The scenario's models, by index: their curve for the preset, whether
	// it counts outages a year, and their ids.
	models  []scenario.PartModel
	modelAt map[string]int // lookup only, never iterated
	curves  []hardware.Curve
	perYear []bool
	// noDraws leaves the drawn failures out (Options.WithoutFailureDraws).
	noDraws bool
	// shop is each model's price, lead time, mark and reason now, by its
	// index among the scenario's (specification_shop_state).
	shop []shopModel
	// sites are the sites' power and network state, in site order;
	// upsFeedsGear tells, per site, whether its UPS feeds its switches and
	// lines (an office's) or the player's boxes only; siteOf is each box's
	// site, −1 for a box with no site.
	sites        []sitePower
	upsFeedsGear []bool
	siteOf       []int
	// callers are each box's callers, a box's index or outside for the
	// segments; reached is each box's reach flag, set on every hardware
	// change (specification_site_reachability). Derived, not encoded.
	callers [][]int
	reached []bool
	// playerAt is the player's site, outside for elsewhere or travelling;
	// trip is the player's trip under way, nil for none; lastArrival is the
	// tick of their last arrival, −1 for none
	// (specification_player_location_state).
	playerAt    int
	trip        *trip
	lastArrival int64
	// spares are each site's spares, per model by its index; orders are
	// the orders in transit, in placing order; lines are the lines
	// subscribed in play and not yet installed, in subscribing order
	// (specification_spares_and_orders_state).
	spares [][]int64
	orders []order
	lines  []subscription
	// work is each site box's rebuild count and the player's work on its
	// array, by its array's index (rebuild.go).
	work []hwWork
	// suppliers are derived from the scenario and the part list, never
	// encoded; tickets are every repair ticket, in opening order
	// (tickets.go).
	suppliers []hwSupplier
	tickets   []hwTicket
	// known is what follows the player's knowledge of the hardware, and
	// hardware_rev (known.go).
	known knownState
}

// Build builds the hardware from the scenario's block, with what it is
// handed and kept (the scenario's boxes, its seed, the clock, the boxes and
// two of the registries): the part list, the arrays and each part's first
// draw (generation 0), at tick 0.
func (s *Hardware) Build(sc *scenario.Scenario, set *registry.Set, c clock.Clock, boxes *boxes.Fleet, noDraws bool) error {
	s.block, s.boxSpecs, s.seed, s.clock, s.boxes = sc.Hardware, sc.Architecture.Boxes, uint64(sc.Seed), c, boxes
	s.partKinds, s.actions = set.PartKinds, set.Actions
	for _, sg := range sc.Customers.Segments {
		s.segmentIDs = append(s.segmentIDs, sg.ID)
	}
	s.hwNext = -1
	addObservables(s, set)
	h := s.block
	if h == nil {
		return nil
	}
	hw := &hardwareState{
		partByID: map[string]int{}, modelAt: map[string]int{}, noDraws: noDraws,
		models: h.Models, array: make([]int, s.boxes.Count()), psus: make([][]int, s.boxes.Count()),
		lastArrival: -1,
	}
	for i, m := range h.Models {
		k, err := set.PartKinds.Lookup(m.Kind)
		if err != nil {
			return fmt.Errorf("sim: model %s: %w", m.ID, err)
		}
		hw.modelAt[m.ID] = i
		hw.curves = append(hw.curves, m.Failure.Curve(h.Preset))
		hw.perYear = append(hw.perYear, k.Impl.Terms().Curve == registry.CurvePerYear)
	}
	hw.buildShop()
	s.hw = hw
	if err := s.buildPower(set.SiteKinds); err != nil {
		return err
	}
	for k, st := range h.Sites {
		for _, p := range st.Parts {
			if _, err := s.addScenarioPart(p, registry.PlaceSite, k); err != nil {
				return err
			}
		}
	}
	for i, b := range s.boxSpecs {
		if err := s.buildBoxHardware(i, b, set.ArrayLevels); err != nil {
			return err
		}
	}
	hw.fixed = len(hw.parts)
	hw.work = make([]hwWork, len(hw.arrays))
	for _, kind := range []string{SupplierLandlord, SupplierISP, SupplierVendor} {
		if _, err := set.SupplierKinds.Lookup(kind); err != nil {
			return fmt.Errorf("sim: %w", err)
		}
	}
	s.deriveSuppliers()
	s.buildSpares()
	s.buildKnown()
	for i := range hw.parts {
		s.drawFailure(i, 0)
	}
	s.Replan()
	return nil
}

// addObservables lists the hardware sensors' observables, sensors in
// registry order. A hardware sensor grants nothing on a box: its
// observables are its targets' (the game's observables).
func addObservables(s *Hardware, set *registry.Set) {
	for _, e := range set.Sensors.Entries() {
		if hs, ok := e.Impl.(registry.HardwareSensor); ok {
			for _, o := range hs.HardwareObservables() {
				s.hwObservables = append(s.hwObservables, HwObservable{Sensor: hs, Grant: e.Name, Name: o.Name, On: o.On})
			}
		}
	}
}

// addScenarioPart adds a part the scenario lists, at place and at, and
// returns its index.
func (s *Hardware) addScenarioPart(p scenario.Part, place registry.PartPlace, at int) (int, error) {
	hw := s.hw
	m, ok := hw.modelAt[p.Model]
	if !ok {
		return 0, fmt.Errorf("sim: part %s: unknown model %q", p.ID, p.Model)
	}
	i := len(hw.parts)
	hw.parts = append(hw.parts, hwPart{
		id: p.ID, kind: hw.models[m].Kind, place: place, at: at, model: m,
		installed: p.Installed.Unix() - s.clock.Start(), pending: -1,
	})
	hw.partByID[p.ID] = i
	return i, nil
}

// buildBoxHardware builds box i's array and power supplies, if it has
// hardware; its array index is -1 when it has none.
func (s *Hardware) buildBoxHardware(i int, b scenario.Box, levels *registry.Registry[registry.ArrayLevel]) error {
	hw := s.hw
	hw.array[i] = -1
	if b.Hardware == nil {
		return nil
	}
	level, err := levels.Lookup(b.Hardware.Array.Level)
	if err != nil {
		return fmt.Errorf("sim: box %s: %w", b.ID, err)
	}
	a := hwArray{level: level.Impl}
	for _, p := range b.Hardware.Array.Disks {
		d, err := s.addScenarioPart(p, registry.PlaceArray, i)
		if err != nil {
			return err
		}
		a.disks = append(a.disks, d)
		a.inSync = append(a.inSync, true)
	}
	for _, p := range b.Hardware.PSUs {
		d, err := s.addScenarioPart(p, registry.PlaceBox, i)
		if err != nil {
			return err
		}
		hw.psus[i] = append(hw.psus[i], d)
	}
	if p := b.Hardware.Enclosure; p != nil {
		if _, err := s.addScenarioPart(*p, registry.PlaceBox, i); err != nil {
			return err
		}
	}
	for _, p := range b.Hardware.Removable {
		if _, err := s.addScenarioPart(p, registry.PlaceBox, i); err != nil {
			return err
		}
	}
	hw.array[i] = len(hw.arrays)
	hw.arrays = append(hw.arrays, a)
	return nil
}

// drawFailure draws part i's failure for its current generation, at tick t,
// from its age then (specification_part_failure_draw): none at or past the
// game's end, and none at all without drawn failures.
func (s *Hardware) drawFailure(i int, t int64) {
	hw := s.hw
	p := &hw.parts[i]
	p.pending = -1
	curve := hw.curves[p.model]
	if hw.noDraws || len(curve) == 0 {
		return
	}
	u := rng.New(s.seed, "part:"+p.id+":"+strconv.FormatInt(p.gen, 10)).Float64()
	ttf, ok := hardware.TimeToFailure(curve, hw.perYear[p.model], t-p.installed, u)
	if ok && ttf < s.clock.EndTick()-t {
		p.pending = t + ttf
	}
}

func dueFailures(s *Hardware, t int64, q []Instant) []Instant {
	for i := range s.hw.parts {
		if s.hw.parts[i].pending == t {
			q = append(q, Instant{Kind: InstantFailure, Seq: int64(i)})
		}
	}
	return q
}

func applyFailure(s *Hardware, t, n int64) {
	if s.hw.parts[n].pending == t && s.FailPart(int(n)) {
		s.facts = append(s.facts, Fact{Kind: FactFailure, At: int(n)})
	}
}

func nextFailure(s *Hardware) int64 {
	next := int64(-1)
	for i := range s.hw.parts {
		if p := s.hw.parts[i].pending; p >= 0 && (next < 0 || p < next) {
			next = p
		}
	}
	return next
}

// FailPart fails part i at the tick the game is at, its pending failure
// dropped; a part already failed is left as it is. Its facts: its box's
// equipment changed, then, for an array it loses, the array's data lost; a
// UPS failing with its site on battery turns the site off.
func (s *Hardware) FailPart(i int) bool {
	p := &s.hw.parts[i]
	if p.failed {
		return false
	}
	p.failed, p.pending = true, -1
	lost := false
	if p.kind == KindDisk {
		a := &s.hw.arrays[s.hw.array[p.at]]
		if a.outOfService(s.hw) > a.level.Tolerates(len(a.disks)) {
			lost = !a.lost // the data on it is lost, where declared
			a.lost = true
		}
	}
	switch {
	case p.place != registry.PlaceSite:
		s.facts = append(s.facts, Fact{Kind: FactBoxChanged, At: p.at})
	case p.kind == KindUPS && s.hw.sites[p.at].power == PowerBattery:
		s.PowerOff(p.at)
	}
	if lost {
		s.facts = append(s.facts, Fact{Kind: FactDataLost, At: p.at})
	}
	return true
}

// ReplacePart puts a new part of model in part i's slot: installed at tick
// t, working, its generation one more, its failure drawn from age 0; a disk
// swapped in is not in sync. Its fact: its box's equipment changed, swap
// saying the player's own swap made the change.
func (s *Hardware) ReplacePart(i int, model string, t int64, swap bool) {
	hw := s.hw
	m, ok := hw.modelAt[model]
	if !ok || hw.models[m].Kind != hw.parts[i].kind {
		panic(fmt.Sprintf("sim: ReplacePart: part %s takes no model %q", hw.parts[i].id, model))
	}
	p := &hw.parts[i]
	unpowered := s.unpowered(p)
	p.model, p.gen, p.installed, p.failed = m, p.gen+1, t, false
	if p.kind == KindDisk {
		a := &hw.arrays[hw.array[p.at]]
		for k, d := range a.disks {
			if d == i {
				a.inSync[k] = false
			}
		}
	}
	s.drawFailure(i, t)
	if p.place != registry.PlaceSite {
		s.facts = append(s.facts, Fact{Kind: FactBoxChanged, At: p.at, Unpowered: unpowered, Swap: swap})
	}
}

// RestorePart repairs part i in place at tick t: working, its generation
// one more, its install instant kept, its failure drawn from its current
// age. Its fact: its box's equipment changed.
func (s *Hardware) RestorePart(i int, t int64) {
	p := &s.hw.parts[i]
	unpowered := s.unpowered(p)
	p.gen, p.failed = p.gen+1, false
	s.drawFailure(i, t)
	if p.place != registry.PlaceSite {
		s.facts = append(s.facts, Fact{Kind: FactBoxChanged, At: p.at, Unpowered: unpowered})
	}
}

// InstallPart adds a part of model at a place, a box or a site: installed
// at tick t, generation 0, its failure drawn from age 0. Its fact, in a
// box: the box's equipment changed.
func (s *Hardware) InstallPart(id string, place registry.PartPlace, at int, model string, t int64) int {
	hw := s.hw
	m, ok := hw.modelAt[model]
	if !ok {
		panic(fmt.Sprintf("sim: InstallPart: unknown model %q", model))
	}
	if _, taken := hw.partByID[id]; taken {
		panic(fmt.Sprintf("sim: InstallPart: part %q exists", id))
	}
	i := len(hw.parts)
	hw.parts = append(hw.parts, hwPart{id: id, kind: hw.models[m].Kind, place: place, at: at, model: m, installed: t, pending: -1})
	hw.partByID[id] = i
	unpowered := place == registry.PlaceBox && hw.parts[i].kind == KindPSU && at >= 0 && at < s.boxes.Count() &&
		hw.array[at] >= 0 && !s.Powered(at)
	if err := hw.placePart(i, s.boxes.Count(), len(s.block.Sites)); err != nil {
		panic(fmt.Sprintf("sim: InstallPart: %v", err))
	}
	s.drawFailure(i, t)
	if hw.parts[i].kind == KindLine {
		s.addISP(m)
	}
	if place == registry.PlaceBox {
		s.facts = append(s.facts, Fact{Kind: FactBoxChanged, At: at, Unpowered: unpowered})
	}
	return i
}

// placePart puts installed part i where it goes: a box's power supply
// among its power supplies; a NAS's enclosure, a removable disk and a
// site's part need nothing more here.
func (hw *hardwareState) placePart(i, boxes, sites int) error {
	p := &hw.parts[i]
	switch p.place {
	case registry.PlaceBox:
		if p.at < 0 || p.at >= boxes || hw.array[p.at] < 0 || !slices.Contains([]string{KindPSU, KindEnclosure, KindRemovable}, p.kind) {
			return fmt.Errorf("part %s: a %s in box %d", p.id, p.kind, p.at)
		}
		if p.kind == KindPSU {
			hw.psus[p.at] = append(hw.psus[p.at], i)
		}
	case registry.PlaceSite:
		if p.at < 0 || p.at >= sites {
			return fmt.Errorf("part %s: on site %d", p.id, p.at)
		}
	default:
		return fmt.Errorf("part %s: installed in a %v", p.id, p.place)
	}
	return nil
}

// unpowered tells whether part p is a power supply of a box that has no
// working one.
func (s *Hardware) unpowered(p *hwPart) bool {
	return p.kind == KindPSU && !s.Powered(p.at)
}

// outOfService counts the array's members that hold no data: failed, or
// swapped in and not yet rebuilt.
func (a *hwArray) outOfService(hw *hardwareState) int {
	n := 0
	for k, d := range a.disks {
		if hw.parts[d].failed || !a.inSync[k] {
			n++
		}
	}
	return n
}

// state is the array's state, given back from the section.
func (a *hwArray) state(hw *hardwareState) ArrayState {
	switch {
	case a.lost:
		return ArrayLost
	case a.outOfService(hw) > 0:
		return ArrayDegraded
	}
	return ArrayOK
}

// Powered tells whether site box i has a working power supply.
func (s *Hardware) Powered(i int) bool {
	for _, p := range s.hw.psus[i] {
		if !s.hw.parts[p].failed {
			return true
		}
	}
	return false
}

// Runs tells whether box i's hardware lets it run: a box with no site
// always; a site box with its site powering its boxes, a working power
// supply and its array not lost.
func (s *Hardware) Runs(i int) bool {
	if s.hw == nil || s.hw.array[i] < 0 {
		return true
	}
	return s.SitePowered(i) && !s.hw.arrays[s.hw.array[i]].lost && s.Powered(i)
}

// The box causes (specification_box_cause); the hardware gives the first four, the game the others.
const (
	CauseCrash       = "crash"
	CausePart        = "part"
	CauseArrayLost   = "array_lost"
	CausePower       = "power"
	CauseUnreachable = "unreachable"
	CauseEncrypted   = "encrypted"
)

// PartStatus is one part of the game's part list, as the omniscient view
// and the tests read it.
type PartStatus struct {
	ID         string
	Kind       string
	Model      string
	Generation int64
	Installed  int64 // seconds from the start, negative before it
	Failed     bool
	// Failure is the drawn failure's tick, −1 for none.
	Failure int64
}

// Parts lists the game's parts, in the part list's order; nil without
// hardware.
func (s *Hardware) Parts() []PartStatus {
	if s.hw == nil {
		return nil
	}
	out := make([]PartStatus, len(s.hw.parts))
	for i, p := range s.hw.parts {
		out[i] = PartStatus{ID: p.id, Kind: p.kind, Model: s.hw.models[p.model].ID, Generation: p.gen,
			Installed: p.installed, Failed: p.failed, Failure: p.pending}
	}
	return out
}

// ArrayState is box i's array state, empty for a box with no site:
// rebuilding while the player's rebuild runs on an array not lost.
func (s *Hardware) ArrayState(i int) ArrayState {
	if s.hw == nil || s.hw.array[i] < 0 {
		return ""
	}
	st := s.hw.arrays[s.hw.array[i]].state(s.hw)
	if st != ArrayLost && s.work(i).kind == WorkRebuild {
		return ArrayRebuilding
	}
	return st
}
