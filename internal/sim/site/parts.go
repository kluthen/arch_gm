package site

// @spec-link [[req_parts_and_failures]]
// @spec-link [[rule_array_levels_and_states]]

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

// Parts is the game's part list and the site boxes' arrays and power
// supplies (specification_hardware_state_section): each part's model,
// generation, failure and fee. It reads the shop's models.
// @spec-link [[specification_sim_site_front]]
type Parts struct {
	shop *Shop
	log  *factLog
	on   bool
	// Handed when the game is built, read only.
	block    *scenario.Hardware
	boxSpecs []scenario.Box
	clock    clock.Clock
	boxes    *boxes.Fleet
	seed     uint64
	// noDraws leaves the drawn failures out (Options.WithoutFailureDraws).
	noDraws bool

	list []hwPart
	// fixed is the number of the scenario's parts, listed first; the rest
	// were installed during play.
	fixed int
	byID  map[string]int // lookup only, never iterated
	// psus are each box's power supplies and disks (a site box's array's
	// members), by index in the part list.
	psus  [][]int
	disks [][]int
}

// newParts makes the parts, reading the shop and recording facts in log.
func newParts(shop *Shop, log *factLog) *Parts { return &Parts{shop: shop, log: log} }

// hand takes what the parts read of the scenario, the clock and the boxes.
func (p *Parts) hand(sc *scenario.Scenario, c clock.Clock, bx *boxes.Fleet, noDraws bool) {
	p.on, p.block, p.boxSpecs, p.seed, p.clock, p.boxes, p.noDraws = sc.Hardware != nil, sc.Hardware, sc.Architecture.Boxes, uint64(sc.Seed), c, bx, noDraws
}

// build lists the scenario's parts: each site's, then each box's with its
// array and power supplies, in scenario order.
// @spec-link [[specification_hardware_state_section]]
func (p *Parts) build() error {
	p.byID = map[string]int{}
	p.psus, p.disks = make([][]int, p.boxes.Count()), make([][]int, p.boxes.Count())
	for k, st := range p.block.Sites {
		for _, pt := range st.Parts {
			if _, err := p.addScenarioPart(pt, registry.PlaceSite, k); err != nil {
				return err
			}
		}
	}
	for i, b := range p.boxSpecs {
		if err := p.buildBoxHardware(i, b); err != nil {
			return err
		}
	}
	p.fixed = len(p.list)
	return nil
}

// drawAll draws every part's first failure (generation 0), at tick 0.
func (p *Parts) drawAll() {
	for i := range p.list {
		p.drawFailure(i, 0)
	}
}

// addScenarioPart adds a part the scenario lists, at place and at, and
// returns its index.
func (p *Parts) addScenarioPart(pt scenario.Part, place registry.PartPlace, at int) (int, error) {
	m, ok := p.shop.ModelIndex(pt.Model)
	if !ok {
		return 0, fmt.Errorf("sim: part %s: unknown model %q", pt.ID, pt.Model)
	}
	i := len(p.list)
	p.list = append(p.list, hwPart{
		id: pt.ID, kind: p.shop.model(m).Kind, place: place, at: at, model: m,
		installed: pt.Installed.Unix() - p.clock.Start(), pending: -1,
	})
	p.byID[pt.ID] = i
	return i, nil
}

// buildBoxHardware builds box i's array's disks and power supplies, if it
// has hardware.
func (p *Parts) buildBoxHardware(i int, b scenario.Box) error {
	if b.Hardware == nil {
		return nil
	}
	for _, pt := range b.Hardware.Array.Disks {
		d, err := p.addScenarioPart(pt, registry.PlaceArray, i)
		if err != nil {
			return err
		}
		p.disks[i] = append(p.disks[i], d)
	}
	for _, pt := range b.Hardware.PSUs {
		d, err := p.addScenarioPart(pt, registry.PlaceBox, i)
		if err != nil {
			return err
		}
		p.psus[i] = append(p.psus[i], d)
	}
	if pt := b.Hardware.Enclosure; pt != nil {
		if _, err := p.addScenarioPart(*pt, registry.PlaceBox, i); err != nil {
			return err
		}
	}
	for _, pt := range b.Hardware.Removable {
		if _, err := p.addScenarioPart(pt, registry.PlaceBox, i); err != nil {
			return err
		}
	}
	return nil
}

// drawFailure draws part i's failure for its current generation, at tick t,
// from its age then (specification_part_failure_draw): none at or past the
// game's end, and none at all without drawn failures.
// @spec-link [[specification_part_failure_draw]]
// @spec-link [[specification_run_without_drawn_failures]]
// @spec-link [[rule_part_failure_drawn_once_at_install]]
// @spec-link [[rule_seeded_random_streams]]
func (p *Parts) drawFailure(i int, t int64) {
	pt := &p.list[i]
	pt.pending = -1
	curve := p.shop.ModelCurve(pt.model)
	if p.noDraws || len(curve) == 0 {
		return
	}
	u := rng.New(p.seed, "part:"+pt.id+":"+strconv.FormatInt(pt.gen, 10)).Float64()
	ttf, ok := hardware.TimeToFailure(curve, p.shop.perYearOf(pt.model), t-pt.installed, u)
	if ok && ttf < p.clock.EndTick()-t {
		pt.pending = t + ttf
	}
}

// due appends the parts whose failure falls at t, in the part list's order.
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[rule_hardware_instants_order_in_a_tick]]
func (p *Parts) due(t int64, q []Instant) []Instant {
	for i := range p.list {
		if p.list[i].pending == t {
			q = append(q, Instant{Kind: InstantFailure, Seq: int64(i)})
		}
	}
	return q
}

// nextInstant is the earliest pending failure, −1 for none.
// @spec-link [[specification_hardware_instants_queue]]
func (p *Parts) nextInstant() int64 {
	next := int64(-1)
	for i := range p.list {
		if at := p.list[i].pending; at >= 0 && (next < 0 || at < next) {
			next = at
		}
	}
	return next
}

// fail fails part i, its pending failure dropped; a part already failed is
// left as it is. It reports whether it failed. Its fact: its box's equipment
// changed.
// @spec-link [[api_hardware_game_surface]]
func (p *Parts) fail(i int) bool {
	pt := &p.list[i]
	if pt.failed {
		return false
	}
	pt.failed, pt.pending = true, -1
	if pt.place != registry.PlaceSite {
		p.log.record(Fact{Kind: FactBoxChanged, At: pt.at})
	}
	return true
}

// replace puts a new part of model in part i's slot: installed at tick t,
// working, its generation one more, its failure drawn from age 0. Its fact:
// its box's equipment changed, swap saying the player's own swap made the
// change. Arrays.ReplacePart is what the game calls: a disk swapped in is
// not in sync.
// @spec-link [[api_hardware_game_surface]]
func (p *Parts) replace(i int, model string, t int64, swap bool) {
	m, ok := p.shop.ModelIndex(model)
	if !ok || p.shop.model(m).Kind != p.list[i].kind {
		panic(fmt.Sprintf("sim: ReplacePart: part %s takes no model %q", p.list[i].id, model))
	}
	pt := &p.list[i]
	unpowered := pt.kind == KindPSU && !p.Powered(pt.at)
	pt.model, pt.gen, pt.installed, pt.failed = m, pt.gen+1, t, false
	p.drawFailure(i, t)
	if pt.place != registry.PlaceSite {
		p.log.record(Fact{Kind: FactBoxChanged, At: pt.at, Unpowered: unpowered, Swap: swap})
	}
}

// RestorePart repairs part i in place at tick t: working, its generation
// one more, its install instant kept, its failure drawn from its current
// age. Its fact: its box's equipment changed.
// @spec-link [[api_hardware_game_surface]]
func (p *Parts) RestorePart(i int, t int64) {
	pt := &p.list[i]
	unpowered := pt.kind == KindPSU && !p.Powered(pt.at)
	pt.gen, pt.failed = pt.gen+1, false
	p.drawFailure(i, t)
	if pt.place != registry.PlaceSite {
		p.log.record(Fact{Kind: FactBoxChanged, At: pt.at, Unpowered: unpowered})
	}
}

// install adds a part of model at a place, a box or a site: installed at
// tick t, generation 0, its failure drawn from age 0. Its fact, in a box:
// the box's equipment changed. Orders.InstallPart is what the game calls: it
// adds a line's supplier too.
// @spec-link [[api_hardware_game_surface]]
func (p *Parts) install(id string, place registry.PartPlace, at int, model string, t int64) int {
	m, ok := p.shop.ModelIndex(model)
	if !ok {
		panic(fmt.Sprintf("sim: InstallPart: unknown model %q", model))
	}
	if _, taken := p.byID[id]; taken {
		panic(fmt.Sprintf("sim: InstallPart: part %q exists", id))
	}
	i := len(p.list)
	p.list = append(p.list, hwPart{id: id, kind: p.shop.model(m).Kind, place: place, at: at, model: m, installed: t, pending: -1})
	p.byID[id] = i
	unpowered := place == registry.PlaceBox && p.list[i].kind == KindPSU && at >= 0 && at < p.boxes.Count() &&
		p.SiteBox(at) && !p.Powered(at)
	if err := p.placePart(i, p.boxes.Count(), len(p.block.Sites)); err != nil {
		panic(fmt.Sprintf("sim: InstallPart: %v", err))
	}
	p.drawFailure(i, t)
	if place == registry.PlaceBox {
		p.log.record(Fact{Kind: FactBoxChanged, At: at, Unpowered: unpowered})
	}
	return i
}

// setFee sets part i's monthly fee: a line's, fixed when subscribed.
func (p *Parts) setFee(i int, fee money.Amount) { p.list[i].fee = fee }

// placePart puts installed part i where it goes: a box's power supply
// among its power supplies; a NAS's enclosure, a removable disk and a
// site's part need nothing more here.
func (p *Parts) placePart(i, boxes, sites int) error {
	pt := &p.list[i]
	switch pt.place {
	case registry.PlaceBox:
		if pt.at < 0 || pt.at >= boxes || !p.SiteBox(pt.at) || !slices.Contains([]string{KindPSU, KindEnclosure, KindRemovable}, pt.kind) {
			return fmt.Errorf("part %s: a %s in box %d", pt.id, pt.kind, pt.at)
		}
		if pt.kind == KindPSU {
			p.psus[pt.at] = append(p.psus[pt.at], i)
		}
	case registry.PlaceSite:
		if pt.at < 0 || pt.at >= sites {
			return fmt.Errorf("part %s: on site %d", pt.id, pt.at)
		}
	default:
		return fmt.Errorf("part %s: installed in a %v", pt.id, pt.place)
	}
	return nil
}

// Powered tells whether site box i has a working power supply.
func (p *Parts) Powered(i int) bool {
	for _, pt := range p.psus[i] {
		if !p.list[pt].failed {
			return true
		}
	}
	return false
}

// SiteBox tells whether box i stands on a site, with an array.
func (p *Parts) SiteBox(i int) bool { return p.on && p.boxSpecs[i].Hardware != nil }

// Status lists the game's parts, in the part list's order; nil without
// hardware.
func (p *Parts) Status() []PartStatus {
	if !p.on {
		return nil
	}
	out := make([]PartStatus, len(p.list))
	for i, pt := range p.list {
		out[i] = PartStatus{ID: pt.id, Kind: pt.kind, Model: p.shop.model(pt.model).ID, Generation: pt.gen,
			Installed: pt.installed, Failed: pt.failed, Failure: pt.pending}
	}
	return out
}

// Count is the number of parts in the part list, 0 without hardware.
func (p *Parts) Count() int { return len(p.list) }

// Index is the part id's index in the part list.
func (p *Parts) Index(id string) (int, bool) {
	i, ok := p.byID[id]
	return i, ok
}

// ID, Failed and Pending are part i's id, whether it has failed, and its
// drawn failure's tick, −1 for none.
func (p *Parts) ID(i int) string     { return p.list[i].id }
func (p *Parts) Failed(i int) bool   { return p.list[i].failed }
func (p *Parts) Pending(i int) int64 { return p.list[i].pending }

// Kind is part i's part kind, and At its site's index (a site part) or its
// box's.
func (p *Parts) Kind(i int) string { return p.list[i].kind }
func (p *Parts) At(i int) int      { return p.list[i].at }

// Fixed is the number of the scenario's parts, listed first.
func (p *Parts) Fixed() int { return p.fixed }

// ModelOf is the index of part i's current model among the scenario's;
// Installed is its install instant, in seconds from the start.
func (p *Parts) ModelOf(i int) int     { return p.list[i].model }
func (p *Parts) Installed(i int) int64 { return p.list[i].installed }

// fee is part i's monthly fee fixed when it was installed in play.
func (p *Parts) fee(i int) money.Amount { return p.list[i].fee }

// disksOf is the parts that are the members of box i's array.
func (p *Parts) disksOf(i int) []int { return p.disks[i] }

// placeOf is where part i is installed: its place kind and its site's or
// box's index.
func (p *Parts) placeOf(i int) (registry.PartPlace, int) { return p.list[i].place, p.list[i].at }

// partNouns name a part by its kind in a part's label.
var partNouns = map[string]string{
	KindDisk: "Disk", KindPSU: "Power supply", KindSwitch: "Switch", KindLine: "Internet line", KindUPS: "UPS",
}

// Label names part i for the player: its kind's noun and its id, then its
// site after " at " or its box after " of ": "Internet line line1 at The
// office", "Disk d1 of App server".
func (p *Parts) Label(i int) string {
	pt := &p.list[i]
	noun, ok := partNouns[pt.kind]
	if !ok {
		noun = pt.kind
	}
	if pt.place == registry.PlaceSite {
		return noun + " " + pt.id + " at " + p.block.Sites[pt.at].Label
	}
	return noun + " " + pt.id + " of " + p.boxSpecs[pt.at].Label
}
