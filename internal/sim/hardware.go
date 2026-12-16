package sim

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
)

// The part kinds whose failure acts on a box: a disk through its array, a
// power supply directly. Equal to their registry names.
const (
	kindDisk = "disk"
	kindPSU  = "psu"
)

// kindEnclosure is a NAS's housing (MS v0.5 §20): it fails in no way of
// its own, and is placed in its box.
const kindEnclosure = "enclosure"

// kindRemovable is a removable disk (MS v0.5 §14.3): a backup's target in
// a site box, written and carried; it fails in no way of its own.
const kindRemovable = "removable_disk"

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

// build builds the hardware from the scenario's block, with what it is
// handed and kept (the scenario's boxes, its seed, the clock, the boxes and
// two of the registries): the part list, the arrays and each part's first
// draw (generation 0), at tick 0.
func (s *siteHardware) build(sc *scenario.Scenario, set *registry.Set, c clock, boxes *fleet, noDraws bool, co hwPorts) error {
	s.block, s.boxSpecs, s.seed, s.clock, s.boxes = sc.Hardware, sc.Architecture.Boxes, uint64(sc.Seed), c, boxes
	s.partKinds, s.actions = set.PartKinds, set.Actions
	s.hwNext = -1
	h := s.block
	if h == nil {
		return nil
	}
	hw := &hardwareState{
		partByID: map[string]int{}, modelAt: map[string]int{}, noDraws: noDraws,
		models: h.Models, array: make([]int, len(s.boxes.boxes)), psus: make([][]int, len(s.boxes.boxes)),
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
	s.plan(co)
	return nil
}

// addScenarioPart adds a part the scenario lists, at place and at, and
// returns its index.
func (s *siteHardware) addScenarioPart(p scenario.Part, place registry.PartPlace, at int) (int, error) {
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
func (s *siteHardware) buildBoxHardware(i int, b scenario.Box, levels *registry.Registry[registry.ArrayLevel]) error {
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
func (s *siteHardware) drawFailure(i int, t int64) {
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

func dueFailures(s *siteHardware, t int64, q []entry) []entry {
	for i := range s.hw.parts {
		if s.hw.parts[i].pending == t {
			q = append(q, entry{kind: entryFailure, seq: int64(i)})
		}
	}
	return q
}

func applyFailure(s *siteHardware, co hwPorts, t, n int64) {
	if s.hw.parts[n].pending == t && s.failPart(int(n), co) {
		co.recordFailure(int(n))
	}
}

func nextFailure(s *siteHardware) int64 {
	next := int64(-1)
	for i := range s.hw.parts {
		if p := s.hw.parts[i].pending; p >= 0 && (next < 0 || p < next) {
			next = p
		}
	}
	return next
}

// failPart fails part i at the tick the game is at, its pending failure
// dropped, and its box follows; a part already failed is left as it is.
// Its caller sets the earliest pending instant again.
func (s *siteHardware) failPart(i int, co hwPorts) bool {
	p := &s.hw.parts[i]
	if p.failed {
		return false
	}
	p.failed, p.pending = true, -1
	if p.kind == kindDisk {
		a := &s.hw.arrays[s.hw.array[p.at]]
		if a.outOfService(s.hw) > a.level.Tolerates(len(a.disks)) {
			if !a.lost {
				defer co.arrayLostData(p.at) // the data on it is lost, where declared
			}
			a.lost = true
		}
	}
	switch {
	case p.place != registry.PlaceSite:
		co.settleBox(p.at, false)
	case p.kind == kindUPS:
		s.upsFailed(p.at, co)
	}
	return true
}

// replacePart puts a new part of model in part i's slot at tick t, then
// sets the earliest pending instant again.
func (s *siteHardware) replacePart(i int, model string, t int64, co hwPorts) {
	s.replaceInSlot(i, model, t, co)
	s.plan(co)
}

// replaceInSlot puts a new part of model in part i's slot: installed at
// tick t, working, its generation one more, its failure drawn from age 0;
// a disk swapped in is not in sync. Its caller sets the earliest pending
// instant again.
func (s *siteHardware) replaceInSlot(i int, model string, t int64, co hwPorts) {
	hw := s.hw
	m, ok := hw.modelAt[model]
	if !ok || hw.models[m].Kind != hw.parts[i].kind {
		panic(fmt.Sprintf("sim: ReplacePart: part %s takes no model %q", hw.parts[i].id, model))
	}
	p := &hw.parts[i]
	unpowered := s.unpowered(p)
	p.model, p.gen, p.installed, p.failed = m, p.gen+1, t, false
	if p.kind == kindDisk {
		a := &hw.arrays[hw.array[p.at]]
		for k, d := range a.disks {
			if d == i {
				a.inSync[k] = false
			}
		}
	}
	s.drawFailure(i, t)
	if p.place != registry.PlaceSite {
		co.settleBox(p.at, unpowered)
	}
}

// restorePart repairs part i in place at tick t, then sets the earliest
// pending instant again.
func (s *siteHardware) restorePart(i int, t int64, co hwPorts) {
	s.repairInPlace(i, t, co)
	s.plan(co)
}

// repairInPlace repairs part i in place at tick t: working, its generation
// one more, its install instant kept, its failure drawn from its current
// age. Its caller sets the earliest pending instant again.
func (s *siteHardware) repairInPlace(i int, t int64, co hwPorts) {
	p := &s.hw.parts[i]
	unpowered := s.unpowered(p)
	p.gen, p.failed = p.gen+1, false
	s.drawFailure(i, t)
	if p.place != registry.PlaceSite {
		co.settleBox(p.at, unpowered)
	}
}

// installPart adds a part of model at a place, a box or a site: installed
// at tick t, generation 0, its failure drawn from age 0.
func (s *siteHardware) installPart(id string, place registry.PartPlace, at int, model string, t int64, co hwPorts) int {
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
	unpowered := place == registry.PlaceBox && hw.parts[i].kind == kindPSU && at >= 0 && at < len(s.boxes.boxes) &&
		hw.array[at] >= 0 && !s.powered(at)
	if err := hw.placePart(i, len(s.boxes.boxes), len(s.block.Sites)); err != nil {
		panic(fmt.Sprintf("sim: InstallPart: %v", err))
	}
	s.drawFailure(i, t)
	if hw.parts[i].kind == kindLine {
		s.addISP(m)
	}
	if place == registry.PlaceBox {
		co.settleBox(at, unpowered)
	}
	s.plan(co)
	return i
}

// placePart puts installed part i where it goes: a box's power supply
// among its power supplies; a NAS's enclosure, a removable disk and a
// site's part need nothing more here.
func (hw *hardwareState) placePart(i, boxes, sites int) error {
	p := &hw.parts[i]
	switch p.place {
	case registry.PlaceBox:
		if p.at < 0 || p.at >= boxes || hw.array[p.at] < 0 || !slices.Contains([]string{kindPSU, kindEnclosure, kindRemovable}, p.kind) {
			return fmt.Errorf("part %s: a %s in box %d", p.id, p.kind, p.at)
		}
		if p.kind == kindPSU {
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
func (s *siteHardware) unpowered(p *hwPart) bool {
	return p.kind == kindPSU && !s.powered(p.at)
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

// powered tells whether site box i has a working power supply.
func (s *siteHardware) powered(i int) bool {
	for _, p := range s.hw.psus[i] {
		if !s.hw.parts[p].failed {
			return true
		}
	}
	return false
}

// runs tells whether box i can run: an encrypted box never can, tested
// before the rest (durability's); then the hardware's say (siteHardware.runs).
func (g *Game) runs(i int) bool {
	if g.encrypted(i) {
		return false
	}
	return g.hardware.runs(i)
}

// runs tells whether box i's hardware lets it run: a box with no site
// always; a site box with its site powering its boxes, a working power
// supply and its array not lost.
func (s *siteHardware) runs(i int) bool {
	if s.hw == nil || s.hw.array[i] < 0 {
		return true
	}
	return s.sitePowered(i) && !s.hw.arrays[s.hw.array[i]].lost && s.powered(i)
}

// settleBox brings site box i in line with its hardware: a restoring box
// judged by its power only (MS v0.5 §15.5); else down, with no
// return, when it can no longer run and is not down already; booting
// (restarting for its boot time) when it was down for want of a power
// supply, wasUnpowered, and now can run.
func (g *Game) settleBox(i int, wasUnpowered bool) {
	b := &g.fleet.boxes[i]
	switch {
	case b.state == registry.BoxRestoring:
		g.settleRestoring(i)
	case !g.runs(i):
		if b.state != registry.BoxDown {
			g.changeBox(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
		}
	case wasUnpowered && b.state == registry.BoxDown:
		g.changeBox(i, registry.BoxChange{To: registry.BoxRestarting, For: b.spec.BootTime}, g.tick, false)
	}
}

// The box causes (specification_box_cause) this change gives.
const (
	causeCrash       = "crash"
	causePart        = "part"
	causeArrayLost   = "array_lost"
	causePower       = "power"
	causeUnreachable = "unreachable"
	causeEncrypted   = "encrypted"
)

// BoxCause is why box i is down or does not serve, read by the omniscient
// view: array_lost when its array is lost, else part when every one of its
// power supplies has failed, else power when its site is off, else crash;
// unreachable for an up site box a caller cannot reach; empty otherwise.
func (g *Game) BoxCause(i int) string {
	s := &g.hardware
	if g.fleet.boxes[i].state == registry.BoxUp && s.place(i) != outside && !g.serves(i) {
		return causeUnreachable
	}
	if g.fleet.boxes[i].state != registry.BoxDown {
		return ""
	}
	if g.encrypted(i) {
		return causeEncrypted
	}
	if s.hw == nil || s.hw.array[i] < 0 {
		return causeCrash
	}
	switch {
	case s.hw.arrays[s.hw.array[i]].lost:
		return causeArrayLost
	case !s.powered(i):
		return causePart
	case !s.sitePowered(i):
		return causePower
	}
	return causeCrash
}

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
func (g *Game) Parts() []PartStatus { return g.hardware.parts() }

func (s *siteHardware) parts() []PartStatus {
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
func (g *Game) ArrayState(i int) ArrayState { return g.hardware.arrayState(i) }

func (s *siteHardware) arrayState(i int) ArrayState {
	if s.hw == nil || s.hw.array[i] < 0 {
		return ""
	}
	st := s.hw.arrays[s.hw.array[i]].state(s.hw)
	if st != ArrayLost && s.work(i).kind == workRebuild {
		return ArrayRebuilding
	}
	return st
}

// hardwareSection is the hardware's optional state section
// (specification_hardware_state_section): per part of the scenario, in
// list order, its model's index, its generation, its install instant,
// whether it failed and its pending failure tick; the parts installed
// during play, length-prefixed, each with its id, place and where, then
// the same, then its fee; then per site box, in scenario order, whether
// its array is lost and per disk whether it is in sync; then the sites'
// power state (encodePower); then the shop's models; then the player's
// location and trip (encodeLocation); then the shelves, the orders in
// transit and the lines subscribed (encodeOrders); then per site box its
// rebuild count and its work in progress (encodeWork); then the tickets
// (encodeTickets); then hardware_rev, last (known.go).
var hardwareSection = &optionalSection{
	name:    "hardware",
	present: func(s *scenario.Scenario) bool { return s.Hardware != nil },
	encode:  func(g *Game, e *encoder) { g.hardware.encode(e) },
	decode:  func(g *Game, d *decoder) { g.decodeHardware(d) },
}

// encode writes the hardware section.
func (s *siteHardware) encode(e *encoder) {
	hw := s.hw
	encodePart := func(p *hwPart) {
		e.Int(int64(p.model))
		e.Int(p.gen)
		e.Int(p.installed)
		e.Bool(p.failed)
		e.Int(p.pending)
	}
	for i := range hw.fixed {
		encodePart(&hw.parts[i])
	}
	e.Int(int64(len(hw.parts) - hw.fixed))
	for i := hw.fixed; i < len(hw.parts); i++ {
		p := &hw.parts[i]
		e.String(p.id)
		e.Byte(uint8(p.place))
		e.Int(int64(p.at))
		encodePart(p)
		e.Int(int64(p.fee))
	}
	for k := range hw.arrays {
		a := &hw.arrays[k]
		e.Bool(a.lost)
		for _, in := range a.inSync {
			e.Bool(in)
		}
	}
	s.encodePower(e)
	hw.encodeShop(e)
	s.encodeLocation(e)
	s.encodeOrders(e)
	s.encodeWork(e)
	s.encodeTickets(e)
	e.Int(hw.known.rev)
}

// decodeHardware reads the hardware section, refusing a value out of its
// range, then checks it against the boxes, sets the earliest pending
// instant and derives the projection kept for hardware_rev.
func (g *Game) decodeHardware(d *decoder) {
	if !g.hardware.decode(d, g.tick) {
		return
	}
	for i := range g.fleet.boxes {
		if d.Err() == nil && g.fleet.boxes[i].state == registry.BoxUp && !g.runs(i) {
			d.Fail("box %s up and unable to run", g.fleet.boxes[i].id)
		}
	}
	g.hardware.plan(g)
	if d.Err() == nil {
		g.hardware.keepKnown(g)
	}
}

// decode reads the hardware section at tick now, refusing a value out of
// its range. It reports false when decoding stopped before the installed
// parts' end, the rest of the section left unread.
func (s *siteHardware) decode(d *decoder, now int64) bool {
	hw := s.hw
	for i := range hw.fixed {
		s.decodePart(d, &hw.parts[i], d.Int(), now)
	}
	if !s.decodeInstalledParts(d, now) {
		return false
	}
	s.decodeArrays(d)
	s.decodePower(d, now)
	hw.decodeShop(d)
	s.decodeLocation(d, now)
	s.decodeOrders(d, now)
	s.decodeWork(d, now)
	s.decodeTickets(d, now)
	hw.known.rev = d.Int()
	if d.Err() == nil && hw.known.rev < 0 {
		d.Fail("hardware_rev %d", hw.known.rev)
	}
	return true
}

// decodePart reads a part's fields after its model's index, m.
func (s *siteHardware) decodePart(d *decoder, p *hwPart, m, now int64) {
	hw := s.hw
	p.model = int(m)
	p.gen = d.Int()
	p.installed = d.Int()
	p.failed = d.Bool()
	p.pending = d.Int()
	switch {
	case d.Err() != nil:
	case p.model < 0 || p.model >= len(hw.models) || hw.models[p.model].Kind != p.kind:
		d.Fail("part %s: model %d", p.id, p.model)
	case p.gen < 0 || p.installed > now:
		d.Fail("part %s: generation %d installed at %d", p.id, p.gen, p.installed)
	case p.pending != -1 && (p.failed || p.pending < now || p.pending >= s.clock.EndTick()):
		d.Fail("part %s: failure pending at %d", p.id, p.pending)
	}
}

// decodeInstalledParts reads the parts installed since the game began,
// each placed as it is read. It reports false when decoding stopped
// before the list's end, the rest of the section left unread.
func (s *siteHardware) decodeInstalledParts(d *decoder, now int64) bool {
	hw := s.hw
	n := d.Count(1)
	for range n {
		if d.Err() != nil {
			return false
		}
		p := hwPart{id: d.String(), place: registry.PartPlace(d.Byte()), at: int(d.Int())}
		if _, taken := hw.partByID[p.id]; d.Err() == nil && (p.id == "" || taken) {
			d.Fail("installed part %q", p.id)
			return false
		}
		if !s.decodeInstalledPart(d, &p, now) {
			return false
		}
		i := len(hw.parts)
		hw.parts = append(hw.parts, p)
		hw.partByID[p.id] = i
		if err := hw.placePart(i, len(s.boxes.boxes), len(s.block.Sites)); err != nil && d.Err() == nil {
			d.Fail("%v", err)
		}
	}
	return true
}

// decodeInstalledPart reads an installed part's model, which gives its
// kind, its state and its fee, only a line's above zero. It reports false
// when the model is out of range or decoding failed before it.
func (s *siteHardware) decodeInstalledPart(d *decoder, p *hwPart, now int64) bool {
	hw := s.hw
	m := d.Int()
	if d.Err() == nil && (m < 0 || m >= int64(len(hw.models))) {
		d.Fail("part %s: model %d", p.id, m)
	}
	if d.Err() != nil {
		return false
	}
	p.kind = hw.models[m].Kind
	s.decodePart(d, p, m, now)
	p.fee = money.Amount(d.Int())
	if d.Err() == nil && (p.fee < 0 || (p.fee > 0 && p.kind != kindLine)) {
		d.Fail("part %s: a fee of %d", p.id, p.fee)
	}
	return true
}

// decodeArrays reads each array's lost flag and its disks' sync flags,
// refusing an array beyond its tolerance that is not lost.
func (s *siteHardware) decodeArrays(d *decoder) {
	hw := s.hw
	for k := range hw.arrays {
		a := &hw.arrays[k]
		a.lost = d.Bool()
		for j := range a.inSync {
			a.inSync[j] = d.Bool()
		}
		if d.Err() == nil && !a.lost && a.outOfService(hw) > a.level.Tolerates(len(a.disks)) {
			d.Fail("an array beyond its tolerance and not lost")
		}
	}
}
