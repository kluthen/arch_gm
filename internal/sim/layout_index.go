package sim

// The back_edges section: the coordinator's list of its four parts
// (MS v0.5.2 §11.2), traffic's and the market's in turn.
//

import (
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// backEdgesSection is the back edges' optional state section, present only
// when the scenario's calls graph has a cycle: each back-edge class's
// caller's admitted calls of the previous tick, per segment in scenario
// order, its journeys in file order, their steps in order; then the
// running pushes' part, the market's count of running pushes then, per
// running push in the list's order, its own copy of each of its segment's
// journeys' back edges, 0 at its start; then each workload's back edges,
// in scenario then step order. The values are traffic's, its groups in
// that order.
// @spec-link [[specification_state_back_edges_section]]
// @spec-link [[rule_circular_dependencies]]
var backEdgesSection = &optionalSection{
	name: "back_edges",
	present: func(s *scenario.Scenario) bool {
		l := traffic.NewLayout(s)
		return l.HasCycle(s)
	},
	encode: func(g *Game, e *encoder) {
		traffic.EncodeBacks(&g.traffic, e, g.groups.segments)
		g.market.Save().EncodePushCount(e)
		traffic.EncodeBacks(&g.traffic, e, g.groups.pushes)
		traffic.EncodeBacks(&g.traffic, e, g.groups.workloads)
	},
	decode: func(g *Game, d *decoder) {
		if traffic.DecodeBacks(&g.traffic, d, g.groups.segments) && g.market.Save().DecodePushCount(d, "back_edges") &&
			traffic.DecodeBacks(&g.traffic, d, g.groups.pushes) {
			traffic.DecodeBacks(&g.traffic, d, g.groups.workloads)
		}
	},
}
