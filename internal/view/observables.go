package view

import "github.com/kluthen/arch_gm/internal/sim"

// Observables lists the observables view v holds, in the game's order: for
// the player view those something monitors now (the game or a sensor), a
// segment's not yet active left out, for the omniscient view all of them. The
// stream's hello and the history read this list; the game's CheckCondition
// accepts exactly the player view's.
// @spec-link [[module_view]]
// @spec-link [[specification_observable_names]]
func Observables(g *sim.Game, v View) []sim.ObservableInfo {
	all := g.Observables()
	if v == Omniscient {
		return all
	}
	out := make([]sim.ObservableInfo, 0, len(all))
	for i, o := range all {
		if g.InPlayerView(i) {
			out = append(out, o)
		}
	}
	return out
}

// Streamed lists the observables a stream in view v names in its hello,
// in the game's order: every name the view holds or may hold, for the
// player view those something grants, a segment's not yet active included
// (spec D246), for the omniscient view all of them.
// @spec-link [[module_view]]
// @spec-link [[rule_observables_granted_by_sensors]]
// @spec-link [[specification_observable_names]]
func Streamed(g *sim.Game, v View) []sim.ObservableInfo {
	all := g.Observables()
	if v == Omniscient {
		return all
	}
	out := make([]sim.ObservableInfo, 0, len(all))
	for _, o := range all {
		if o.Grant != "" {
			out = append(out, o)
		}
	}
	return out
}
