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

// The hardware instants' kinds, by rank: the order they apply in within a
// tick, after the boxes' own completions (MS v0.4 §8.2).
const (
	rankPower    int64 = iota + 1 // power returning, a battery running out, outages ending
	rankTicket                    // ticket resolutions
	rankDelivery                  // deliveries
	rankArrival                   // arrivals, a repair applied on arrival
	rankRebuild                   // rebuild and reinstall ends
	rankFailure                   // failures
)

// hardwareKind is a kind of hardware instant.
type hardwareKind struct {
	rank int64
	// due appends the kind's entries due at t, each with its order among
	// the kind's (its gen) in the scenario's listing order.
	due func(g *Game, t int64, q []entry) []entry
	// apply applies the kind's entry of order n due at t: an entry no
	// longer due is dropped unapplied.
	apply func(g *Game, t, n int64)
	// next is the kind's earliest pending instant, −1 for none.
	next func(g *Game) int64
}

// hardwareKinds is the kinds table, in rank order: each change adds its
// kind's row at its rank.
var hardwareKinds = []hardwareKind{
	{rank: rankPower, due: duePower, apply: applyPower, next: nextPower},
	{rank: rankTicket, due: dueTickets, apply: applyTicket, next: nextTickets},
	{rank: rankDelivery, due: dueDeliveries, apply: applyDeliveries, next: nextDelivery},
	{rank: rankArrival, due: dueArrival, apply: applyArrival, next: nextArrival},
	{rank: rankRebuild, due: dueWork, apply: applyWork, next: nextWork},
	{rank: rankFailure, due: dueFailures, apply: applyFailure, next: nextFailure},
}

// buildHardware builds the hardware from the scenario's block: the part
// list, the arrays and each part's first draw (generation 0).
func (g *Game) buildHardware(noDraws bool) error {
	g.hwNext = -1
	h := g.sc.Hardware
	if h == nil {
		return nil
	}
	hw := &hardwareState{
		partByID: map[string]int{}, modelAt: map[string]int{}, noDraws: noDraws,
		models: h.Models, array: make([]int, len(g.boxes)), psus: make([][]int, len(g.boxes)),
		lastArrival: -1,
	}
	for i, m := range h.Models {
		k, err := g.set.PartKinds.Lookup(m.Kind)
		if err != nil {
			return fmt.Errorf("sim: model %s: %w", m.ID, err)
		}
		hw.modelAt[m.ID] = i
		hw.curves = append(hw.curves, m.Failure.Curve(h.Preset))
		hw.perYear = append(hw.perYear, k.Impl.Terms().Curve == registry.CurvePerYear)
	}
	hw.buildShop()
	g.hw = hw
	if err := g.buildPower(); err != nil {
		return err
	}
	for k, st := range h.Sites {
		for _, p := range st.Parts {
			if _, err := g.addScenarioPart(p, registry.PlaceSite, k); err != nil {
				return err
			}
		}
	}
	for i, b := range g.sc.Architecture.Boxes {
		if err := g.buildBoxHardware(i, b); err != nil {
			return err
		}
	}
	hw.fixed = len(hw.parts)
	hw.work = make([]hwWork, len(hw.arrays))
	for _, kind := range []string{SupplierLandlord, SupplierISP, SupplierVendor} {
		if _, err := g.set.SupplierKinds.Lookup(kind); err != nil {
			return fmt.Errorf("sim: %w", err)
		}
	}
	g.deriveSuppliers()
	g.buildSpares()
	g.buildKnown()
	for i := range hw.parts {
		g.drawFailure(i)
	}
	g.planHardware()
	return nil
}

// addScenarioPart adds a part the scenario lists, at place and at, and
// returns its index.
func (g *Game) addScenarioPart(p scenario.Part, place registry.PartPlace, at int) (int, error) {
	hw := g.hw
	m, ok := hw.modelAt[p.Model]
	if !ok {
		return 0, fmt.Errorf("sim: part %s: unknown model %q", p.ID, p.Model)
	}
	i := len(hw.parts)
	hw.parts = append(hw.parts, hwPart{
		id: p.ID, kind: hw.models[m].Kind, place: place, at: at, model: m,
		installed: p.Installed.Unix() - g.clock.start, pending: -1,
	})
	hw.partByID[p.ID] = i
	return i, nil
}

// buildBoxHardware builds box i's array and power supplies, if it has
// hardware; its array index is -1 when it has none.
func (g *Game) buildBoxHardware(i int, b scenario.Box) error {
	hw := g.hw
	hw.array[i] = -1
	if b.Hardware == nil {
		return nil
	}
	level, err := g.set.ArrayLevels.Lookup(b.Hardware.Array.Level)
	if err != nil {
		return fmt.Errorf("sim: box %s: %w", b.ID, err)
	}
	a := hwArray{level: level.Impl}
	for _, p := range b.Hardware.Array.Disks {
		d, err := g.addScenarioPart(p, registry.PlaceArray, i)
		if err != nil {
			return err
		}
		a.disks = append(a.disks, d)
		a.inSync = append(a.inSync, true)
	}
	for _, p := range b.Hardware.PSUs {
		d, err := g.addScenarioPart(p, registry.PlaceBox, i)
		if err != nil {
			return err
		}
		hw.psus[i] = append(hw.psus[i], d)
	}
	if p := b.Hardware.Enclosure; p != nil {
		if _, err := g.addScenarioPart(*p, registry.PlaceBox, i); err != nil {
			return err
		}
	}
	for _, p := range b.Hardware.Removable {
		if _, err := g.addScenarioPart(p, registry.PlaceBox, i); err != nil {
			return err
		}
	}
	hw.array[i] = len(hw.arrays)
	hw.arrays = append(hw.arrays, a)
	return nil
}

// drawFailure draws part i's failure for its current generation, at the
// tick the game is at, from its age then (specification_part_failure_draw):
// none at or past the game's end, and none at all without drawn failures.
func (g *Game) drawFailure(i int) {
	hw := g.hw
	p := &hw.parts[i]
	p.pending = -1
	curve := hw.curves[p.model]
	if hw.noDraws || len(curve) == 0 {
		return
	}
	u := rng.New(uint64(g.sc.Seed), "part:"+p.id+":"+strconv.FormatInt(p.gen, 10)).Float64()
	ttf, ok := hardware.TimeToFailure(curve, hw.perYear[p.model], g.tick-p.installed, u)
	if ok && ttf < g.clock.endTick-g.tick {
		p.pending = g.tick + ttf
	}
}

// planHardware follows a hardware change: the boxes' reach flags, then the
// earliest pending hardware instant from every kind's.
func (g *Game) planHardware() {
	g.hwNext = -1
	if g.hw == nil {
		return
	}
	g.updateReach()
	for _, k := range hardwareKinds {
		if n := k.next(g); n >= 0 && (g.hwNext < 0 || n < g.hwNext) {
			g.hwNext = n
		}
	}
}

// dueHardware appends the hardware entries due at t, in the completion
// class after the boxes' own: their sequence is past every box's index,
// by kind rank.
func (g *Game) dueHardware(t int64, q []entry) []entry {
	for _, k := range hardwareKinds {
		q = k.due(g, t, q)
	}
	return q
}

// hardwareSeq is the completion sequence of a hardware kind's entries.
func (g *Game) hardwareSeq(rank int64) int64 { return int64(len(g.boxes)) + rank }

// isHardware tells a hardware entry from a box's completion.
func (g *Game) isHardware(e entry) bool { return e.seq >= int64(len(g.boxes)) }

// applyHardware applies a hardware entry, then sets the earliest pending
// instant again.
func (g *Game) applyHardware(e entry) {
	rank := e.seq - int64(len(g.boxes))
	for _, k := range hardwareKinds {
		if k.rank == rank {
			k.apply(g, g.tick, e.gen)
		}
	}
	g.planHardware()
}

func dueFailures(g *Game, t int64, q []entry) []entry {
	for i := range g.hw.parts {
		if g.hw.parts[i].pending == t {
			q = append(q, entry{class: classCompletion, seq: g.hardwareSeq(rankFailure), gen: int64(i)})
		}
	}
	return q
}

func applyFailure(g *Game, t, n int64) {
	if g.hw.parts[n].pending == t && g.failPart(int(n)) {
		g.recordFailure(int(n))
	}
}

func nextFailure(g *Game) int64 {
	next := int64(-1)
	for i := range g.hw.parts {
		if p := g.hw.parts[i].pending; p >= 0 && (next < 0 || p < next) {
			next = p
		}
	}
	return next
}

// failPart fails part i at the tick the game is at, its pending failure
// dropped, and its box follows; a part already failed is left as it is.
// Its caller sets the earliest pending instant again.
func (g *Game) failPart(i int) bool {
	p := &g.hw.parts[i]
	if p.failed {
		return false
	}
	p.failed, p.pending = true, -1
	if p.kind == kindDisk {
		a := &g.hw.arrays[g.hw.array[p.at]]
		if a.outOfService(g.hw) > a.level.Tolerates(len(a.disks)) {
			if !a.lost {
				defer g.arrayLostData(p.at) // the data on it is lost, where declared
			}
			a.lost = true
		}
	}
	switch {
	case p.place != registry.PlaceSite:
		g.settleBox(p.at, false)
	case p.kind == kindUPS:
		g.upsFailed(p.at)
	}
	return true
}

// replacePart puts a new part of model in part i's slot, then sets the
// earliest pending instant again.
func (g *Game) replacePart(i int, model string) {
	g.replaceInSlot(i, model)
	g.planHardware()
}

// replaceInSlot puts a new part of model in part i's slot: installed now,
// working, its generation one more, its failure drawn from age 0; a disk
// swapped in is not in sync. Its caller sets the earliest pending instant
// again.
func (g *Game) replaceInSlot(i int, model string) {
	hw := g.hw
	m, ok := hw.modelAt[model]
	if !ok || hw.models[m].Kind != hw.parts[i].kind {
		panic(fmt.Sprintf("sim: ReplacePart: part %s takes no model %q", hw.parts[i].id, model))
	}
	p := &hw.parts[i]
	unpowered := g.unpowered(p)
	p.model, p.gen, p.installed, p.failed = m, p.gen+1, g.tick, false
	if p.kind == kindDisk {
		a := &hw.arrays[hw.array[p.at]]
		for k, d := range a.disks {
			if d == i {
				a.inSync[k] = false
			}
		}
	}
	g.drawFailure(i)
	if p.place != registry.PlaceSite {
		g.settleBox(p.at, unpowered)
	}
}

// restorePart repairs part i in place, then sets the earliest pending
// instant again.
func (g *Game) restorePart(i int) {
	g.repairInPlace(i)
	g.planHardware()
}

// repairInPlace repairs part i in place: working, its generation one more,
// its install instant kept, its failure drawn from its current age. Its
// caller sets the earliest pending instant again.
func (g *Game) repairInPlace(i int) {
	p := &g.hw.parts[i]
	unpowered := g.unpowered(p)
	p.gen, p.failed = p.gen+1, false
	g.drawFailure(i)
	if p.place != registry.PlaceSite {
		g.settleBox(p.at, unpowered)
	}
}

// installPart adds a part of model at a place, a box or a site: installed
// now, generation 0, its failure drawn from age 0.
func (g *Game) installPart(id string, place registry.PartPlace, at int, model string) int {
	hw := g.hw
	m, ok := hw.modelAt[model]
	if !ok {
		panic(fmt.Sprintf("sim: InstallPart: unknown model %q", model))
	}
	if _, taken := hw.partByID[id]; taken {
		panic(fmt.Sprintf("sim: InstallPart: part %q exists", id))
	}
	i := len(hw.parts)
	hw.parts = append(hw.parts, hwPart{id: id, kind: hw.models[m].Kind, place: place, at: at, model: m, installed: g.tick, pending: -1})
	hw.partByID[id] = i
	unpowered := place == registry.PlaceBox && hw.parts[i].kind == kindPSU && at >= 0 && at < len(g.boxes) &&
		hw.array[at] >= 0 && !g.powered(at)
	if err := hw.placePart(i, len(g.boxes), len(g.sc.Hardware.Sites)); err != nil {
		panic(fmt.Sprintf("sim: InstallPart: %v", err))
	}
	g.drawFailure(i)
	if hw.parts[i].kind == kindLine {
		g.addISP(m)
	}
	if place == registry.PlaceBox {
		g.settleBox(at, unpowered)
	}
	g.planHardware()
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
func (g *Game) unpowered(p *hwPart) bool {
	return p.kind == kindPSU && !g.powered(p.at)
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
func (g *Game) powered(i int) bool {
	for _, p := range g.hw.psus[i] {
		if !g.hw.parts[p].failed {
			return true
		}
	}
	return false
}

// runs tells whether box i can run: an encrypted box never can, tested
// before the rest; a box with no site always can; a site box with its site
// powering its boxes, a working power supply and its array not lost.
func (g *Game) runs(i int) bool {
	if g.encrypted(i) {
		return false
	}
	if g.hw == nil || g.hw.array[i] < 0 {
		return true
	}
	return g.sitePowered(i) && !g.hw.arrays[g.hw.array[i]].lost && g.powered(i)
}

// settleBox brings site box i in line with its hardware: a restoring box
// judged by its power only (MS v0.5 §15.5); else down, with no
// return, when it can no longer run and is not down already; booting
// (restarting for its boot time) when it was down for want of a power
// supply, wasUnpowered, and now can run.
func (g *Game) settleBox(i int, wasUnpowered bool) {
	b := &g.boxes[i]
	switch {
	case b.state == registry.BoxRestoring:
		g.settleRestoring(i)
	case !g.runs(i):
		if b.state != registry.BoxDown {
			g.change(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
		}
	case wasUnpowered && b.state == registry.BoxDown:
		g.change(i, registry.BoxChange{To: registry.BoxRestarting, For: b.spec.BootTime}, g.tick, false)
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
	if g.boxes[i].state == registry.BoxUp && g.hw != nil && g.hw.siteOf[i] != outside && !g.serves(i) {
		return causeUnreachable
	}
	if g.boxes[i].state != registry.BoxDown {
		return ""
	}
	if g.encrypted(i) {
		return causeEncrypted
	}
	if g.hw == nil || g.hw.array[i] < 0 {
		return causeCrash
	}
	switch {
	case g.hw.arrays[g.hw.array[i]].lost:
		return causeArrayLost
	case !g.powered(i):
		return causePart
	case !g.sitePowered(i):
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
func (g *Game) Parts() []PartStatus {
	if g.hw == nil {
		return nil
	}
	out := make([]PartStatus, len(g.hw.parts))
	for i, p := range g.hw.parts {
		out[i] = PartStatus{ID: p.id, Kind: p.kind, Model: g.hw.models[p.model].ID, Generation: p.gen,
			Installed: p.installed, Failed: p.failed, Failure: p.pending}
	}
	return out
}

// ArrayState is box i's array state, empty for a box with no site:
// rebuilding while the player's rebuild runs on an array not lost.
func (g *Game) ArrayState(i int) ArrayState {
	if g.hw == nil || g.hw.array[i] < 0 {
		return ""
	}
	s := g.hw.arrays[g.hw.array[i]].state(g.hw)
	if s != ArrayLost && g.work(i).kind == workRebuild {
		return ArrayRebuilding
	}
	return s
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
	encode: func(g *Game, e *encoder) {
		hw := g.hw
		encodePart := func(p *hwPart) {
			e.int(int64(p.model))
			e.int(p.gen)
			e.int(p.installed)
			e.bool(p.failed)
			e.int(p.pending)
		}
		for i := range hw.fixed {
			encodePart(&hw.parts[i])
		}
		e.int(int64(len(hw.parts) - hw.fixed))
		for i := hw.fixed; i < len(hw.parts); i++ {
			p := &hw.parts[i]
			e.string(p.id)
			e.byte(uint8(p.place))
			e.int(int64(p.at))
			encodePart(p)
			e.int(int64(p.fee))
		}
		for k := range hw.arrays {
			a := &hw.arrays[k]
			e.bool(a.lost)
			for _, s := range a.inSync {
				e.bool(s)
			}
		}
		g.encodePower(e)
		hw.encodeShop(e)
		g.encodeLocation(e)
		g.encodeOrders(e)
		g.encodeWork(e)
		g.encodeTickets(e)
		e.int(hw.known.rev)
	},
	decode: func(g *Game, d *decoder) { g.decodeHardware(d) },
}

// decodeHardware reads the hardware section, refusing a value out of its
// range, then checks it against the boxes, sets the earliest pending
// instant and derives the projection kept for hardware_rev.
func (g *Game) decodeHardware(d *decoder) {
	hw := g.hw
	for i := range hw.fixed {
		g.decodePart(d, &hw.parts[i], d.int())
	}
	if !g.decodeInstalledParts(d) {
		return
	}
	g.decodeArrays(d)
	g.decodePower(d)
	hw.decodeShop(d)
	g.decodeLocation(d)
	g.decodeOrders(d)
	g.decodeWork(d)
	g.decodeTickets(d)
	hw.known.rev = d.int()
	if d.err == nil && hw.known.rev < 0 {
		d.fail("hardware_rev %d", hw.known.rev)
	}
	for i := range g.boxes {
		if d.err == nil && g.boxes[i].state == registry.BoxUp && !g.runs(i) {
			d.fail("box %s up and unable to run", g.boxes[i].id)
		}
	}
	g.planHardware()
	if d.err == nil {
		g.keepKnown()
	}
}

// decodePart reads a part's fields after its model's index, m.
func (g *Game) decodePart(d *decoder, p *hwPart, m int64) {
	hw := g.hw
	p.model = int(m)
	p.gen = d.int()
	p.installed = d.int()
	p.failed = d.bool()
	p.pending = d.int()
	switch {
	case d.err != nil:
	case p.model < 0 || p.model >= len(hw.models) || hw.models[p.model].Kind != p.kind:
		d.fail("part %s: model %d", p.id, p.model)
	case p.gen < 0 || p.installed > g.tick:
		d.fail("part %s: generation %d installed at %d", p.id, p.gen, p.installed)
	case p.pending != -1 && (p.failed || p.pending < g.tick || p.pending >= g.clock.endTick):
		d.fail("part %s: failure pending at %d", p.id, p.pending)
	}
}

// decodeInstalledParts reads the parts installed since the game began,
// each placed as it is read. It reports false when decoding stopped
// before the list's end, the rest of the section left unread.
func (g *Game) decodeInstalledParts(d *decoder) bool {
	hw := g.hw
	n := d.count(1)
	for range n {
		if d.err != nil {
			return false
		}
		p := hwPart{id: d.string(), place: registry.PartPlace(d.byte()), at: int(d.int())}
		if _, taken := hw.partByID[p.id]; d.err == nil && (p.id == "" || taken) {
			d.fail("installed part %q", p.id)
			return false
		}
		if !g.decodeInstalledPart(d, &p) {
			return false
		}
		i := len(hw.parts)
		hw.parts = append(hw.parts, p)
		hw.partByID[p.id] = i
		if err := hw.placePart(i, len(g.boxes), len(g.sc.Hardware.Sites)); err != nil && d.err == nil {
			d.fail("%v", err)
		}
	}
	return true
}

// decodeInstalledPart reads an installed part's model, which gives its
// kind, its state and its fee, only a line's above zero. It reports false
// when the model is out of range or decoding failed before it.
func (g *Game) decodeInstalledPart(d *decoder, p *hwPart) bool {
	hw := g.hw
	m := d.int()
	if d.err == nil && (m < 0 || m >= int64(len(hw.models))) {
		d.fail("part %s: model %d", p.id, m)
	}
	if d.err != nil {
		return false
	}
	p.kind = hw.models[m].Kind
	g.decodePart(d, p, m)
	p.fee = money.Amount(d.int())
	if d.err == nil && (p.fee < 0 || (p.fee > 0 && p.kind != kindLine)) {
		d.fail("part %s: a fee of %d", p.id, p.fee)
	}
	return true
}

// decodeArrays reads each array's lost flag and its disks' sync flags,
// refusing an array beyond its tolerance that is not lost.
func (g *Game) decodeArrays(d *decoder) {
	hw := g.hw
	for k := range hw.arrays {
		a := &hw.arrays[k]
		a.lost = d.bool()
		for j := range a.inSync {
			a.inSync[j] = d.bool()
		}
		if d.err == nil && !a.lost && a.outOfService(hw) > a.level.Tolerates(len(a.disks)) {
			d.fail("an array beyond its tolerance and not lost")
		}
	}
}
