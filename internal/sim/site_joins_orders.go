package sim

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The shop's orders, spares and the hardware actions' entry.
//
// @spec-link [[specification_sim_site_api]]
// @spec-link [[module_simulation]]

// Models are the scenario's hardware models, in the block's order, as the
// shop marks them now.
func (g *Game) Models() []registry.ModelFacts { return g.hardware.Shop().ModelFacts() }

// Holds tells whether site k may hold a part of the model: never network
// gear on a site whose network is the landlord's; a box's housing (an
// enclosure) only on a site with a box it may house that has none (spec
// D495).
//
// @spec-link [[specification_part_kind_enclosure]]
func (g *Game) Holds(k int, model string) bool { return g.hardware.Orders().Holds(k, model) }

// PartModel is the id of part i's current model.
func (g *Game) PartModel(i int) string {
	return g.hardware.Inventory().Model(i)
}

// Spares is site k's spares of the model less those the actions accepted
// for this tick, or waiting for the player's arrival, will take.
func (g *Game) Spares(k int, model string) int64 {
	s := &g.hardware
	m, _ := s.Shop().ModelIndex(model)
	n := s.Orders().SpareCount(k, m)
	take := func(impl registry.Action, tk registry.TargetKind, target int, p registry.Block) {
		if id, ok := g.takesSpare(impl, p); ok && id == model && s.Power().TargetSite(tk, target) == k {
			n--
		}
	}
	for i := range g.actions {
		if a := &g.actions[i]; a.route == routeHardware {
			take(a.impl, a.targetKind, a.target, a.Params)
		}
	}
	for _, a := range s.Player().Waiting() {
		take(g.actionImpl(a.Kind), a.TargetKind, a.Target, a.Params)
	}
	return n
}

// Stock is site k's spares of the model plus its orders in transit.
func (g *Game) Stock(k int, model string) int64 { return g.hardware.Orders().Stock(k, model) }

// Free is how many more parts of the part kind fit at a box or a site.
func (g *Game) Free(kind registry.TargetKind, target int, partKind string) int {
	return g.hardware.Orders().Free(kind, target, partKind)
}

// Awaiting tells whether an action on the target waits for the player's
// arrival.
func (g *Game) Awaiting(kind registry.TargetKind, target int) bool {
	for _, a := range g.hardware.Player().Waiting() {
		if a.TargetKind == kind && a.Target == target {
			return true
		}
	}
	return false
}

// handsBy is the doer of a hardware action with its parameters, and
// whether it needs one: it takes ParamBy, and its model does not make it
// hands-free (a line).
func (g *Game) handsBy(impl registry.Action, p registry.Block) (string, bool) {
	by, ok := p[registry.ParamBy]
	if !ok {
		return "", false
	}
	if ma, model := impl.(registry.ModelAction); model && ma.HandsFree(g, p) {
		return "", false
	}
	return by.Text, true
}

// takesSpare tells whether a hardware action with its parameters takes a
// spare from its target's site, and of which model: one needing hands
// with a model.
func (g *Game) takesSpare(impl registry.Action, p registry.Block) (string, bool) {
	if _, hands := g.handsBy(impl, p); !hands {
		return "", false
	}
	m, ok := p[registry.ParamModel]
	return m.Text, ok
}

// actionImpl is the registered action of that kind.
func (g *Game) actionImpl(kind string) registry.Action {
	e, err := g.set.Actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Impl
}

// OrderPart places an order of count parts of the model for site k.
func (e *entryGame) OrderPart(k int, model string, count int64) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().OrderPart(k, model, count, e.g.tick, &e.g.books)
	e.g.afterSite(n)
}

// SwapPart replaces part i by a spare of the model from its site's shelf.
func (e *entryGame) SwapPart(i int, model, by string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().SwapPart(i, model, by, e.g.tick)
	e.g.afterSite(n)
}

// InstallSpare installs a spare of the model from the shelf of the site
// of the place, a site box or a site, under a new id.
func (e *entryGame) InstallSpare(place registry.PartPlace, at int, model, by string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().InstallSpare(place, at, model, by, e.g.tick)
	e.g.afterSite(n)
}

// SubscribeLine subscribes a line of the model at site k: its fee the
// shop's price now, installed by its provider after the shop's lead time.
func (e *entryGame) SubscribeLine(k int, model string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().SubscribeLine(k, model, e.g.tick)
	e.g.afterSite(n)
}
