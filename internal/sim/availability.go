package sim

// @spec-link [[specification_availability_state]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[specification_offer_effects_registry]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// effectUnlockSizes is the effect kind, beside unlock_actions, whose
// presence in a scenario adds the availability to the state.
const effectUnlockSizes = "unlock_sizes"

// availabilityReads are the availability's reads from outside sim, embedded
// with the packages' views.
type availabilityReads struct{ a *availability }

// availability is the scenario layer of availability as game state
// (specification_availability_state): the action kinds, in
// availability.actions' order, and per box in scenario order its resize
// sizes, in availability.sizes' order. It starts as the scenario's block
// and only grows.
type availability struct {
	sc    *scenario.Scenario
	set   *registry.Set
	fleet *boxes.Fleet

	actions []string
	sizes   [][]string
}

// build sets the availability from the scenario's block, a size
// marked more or hidden left out of every box's list (MS v0.4 §11).
func (a *availability) build() {
	a.actions = slices.Clone(a.sc.Availability.Actions)
	a.sizes = make([][]string, a.fleet.Count())
	for i := range a.fleet.Count() {
		for _, bs := range a.sc.Availability.Sizes {
			if bs.Box == a.fleet.ID(i) {
				a.sizes[i] = slices.DeleteFunc(slices.Clone(bs.Sizes), func(z string) bool { return !a.startsListed(z) })
			}
		}
	}
}

// AvailableActions are the action kinds the business can use now, in
// availability.actions' order then the order they were unlocked in. The
// caller must not change the slice.
func (v availabilityReads) AvailableActions() []string { return v.a.actions }

// AvailableSizes are the sizes box i may be resized to now, in
// availability.sizes' order then the order they were unlocked in. The
// caller must not change the slice.
func (v availabilityReads) AvailableSizes(i int) []string { return v.a.sizes[i] }

// unlockActions adds each action kind not already listed.
func (a *availability) unlockActions(kinds []string) {
	for _, k := range kinds {
		if !slices.Contains(a.actions, k) {
			a.actions = append(a.actions, k)
		}
	}
}

// unlockSizes adds to box boxID's resize list each size not already listed,
// but never one marked more; decoding rebuilds the same lists, which the
// availability section is checked against.
func (a *availability) unlockSizes(boxID string, sizes []string) {
	i := slices.Index(a.fleet.IDs(), boxID)
	if i < 0 {
		panic(fmt.Sprintf("sim: unlock_sizes on no box %q", boxID))
	}
	for _, z := range sizes {
		if a.unlockable(z) && !slices.Contains(a.sizes[i], z) {
			a.sizes[i] = append(a.sizes[i], z)
		}
	}
}

// sizeMark is the size's shop mark, empty when the scenario gives none. A
// size's mark is the scenario's, never state.
func (a *availability) sizeMark(id string) string {
	for _, z := range a.sc.Catalogue.Sizes {
		if z.ID == id {
			return z.Shop
		}
	}
	return ""
}

// startsListed tells whether a size starts in a box's resize list: not when
// marked more or hidden.
func (a *availability) startsListed(id string) bool {
	m := a.sizeMark(id)
	return m != scenario.ShopMore && m != scenario.ShopHidden
}

// unlockable tells whether an accepted unlock_sizes adds the size to a
// box's resize list: never when marked more.
func (a *availability) unlockable(id string) bool { return a.sizeMark(id) != scenario.ShopMore }

// availabilitySection is the availability as game state
// (specification_availability_state), present when an offer may widen it:
// the actions' count and each one's name, so a registry gaining an action
// encodes a game as before, then per box its sizes' count and each size's
// index in the scenario's catalogue. Decoding refuses a name the action
// registry lacks, and checks the whole equals the scenario's block widened
// by the accepted offers, which the offers section, read before it,
// derived.
var availabilitySection = &optionalSection{
	name: "availability",
	present: func(s *scenario.Scenario) bool {
		return market.HasEffect(s, scenario.EffectUnlockActions, effectUnlockSizes)
	},
	encode: func(g *Game, e *encoder) { g.availability.encode(e) },
	decode: func(g *Game, d *decoder) { g.availability.decode(d) },
}

// encode writes the availability's section.
func (a *availability) encode(e *encoder) {
	e.Int(int64(len(a.actions)))
	for _, name := range a.actions {
		e.String(name)
	}
	for i := range a.fleet.Count() {
		e.Int(int64(len(a.sizes[i])))
		for _, z := range a.sizes[i] {
			e.Int(int64(slices.IndexFunc(a.sc.Catalogue.Sizes, func(c scenario.Size) bool { return c.ID == z })))
		}
	}
}

// decode reads what encode writes, checking it against what the accepted
// offers rebuilt.
func (a *availability) decode(d *decoder) {
	n := d.Count(0)
	var actions []string
	for range n {
		name := d.String()
		if d.Err() != nil {
			return
		}
		if _, err := a.set.Actions.Lookup(name); err != nil {
			d.Fail("action %q: %v", name, err)
			return
		}
		actions = append(actions, name)
	}
	if !slices.Equal(actions, a.actions) {
		d.Fail("the actions available %v are not the scenario's widened by the accepted offers, %v", actions, a.actions)
		return
	}
	for i := range a.fleet.Count() {
		m := d.Count(0)
		var sizes []string
		for range m {
			x := d.Int()
			if d.Err() != nil {
				return
			}
			if x < 0 || x >= int64(len(a.sc.Catalogue.Sizes)) {
				d.Fail("size %d of %d", x, len(a.sc.Catalogue.Sizes))
				return
			}
			sizes = append(sizes, a.sc.Catalogue.Sizes[x].ID)
		}
		if !slices.Equal(sizes, a.sizes[i]) {
			d.Fail("box %s: the sizes available %v are not the scenario's widened by the accepted offers, %v", a.fleet.ID(i), sizes, a.sizes[i])
			return
		}
	}
}
