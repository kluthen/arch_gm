package sim

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The shop's orders, spares and the hardware actions' entry.
//
// @spec-link [[specification_sim_site_api]]
// @spec-link [[module_simulation]]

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
