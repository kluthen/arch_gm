package view

// @spec-link [[module_view]]
// @spec-link [[rule_observables_granted_by_sensors]]
// @spec-link [[specification_observable_names]]

import "github.com/kluthen/arch_gm/internal/sim"

// Observables lists the observables view v holds, in the game's order: for
// the player view those something grants (the game or a sensor) but a
// segment's not yet active, for the omniscient view all of them. The
// stream's hello and the history read this list; the game's CheckCondition
// accepts exactly the player view's.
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
