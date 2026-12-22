package sim

// Prerequisite journeys and blocked requests (MS v0.5 §9.1): a journey's
// demand reaching the service is its demand times the previous tick's
// success of every journey it requires, through the chain; the rest is
// blocked, and fails.
//

import (
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// gatesSection is the gates' optional state section, present only when a
// journey of the scenario requires another: the previous tick's success of
// each gate journey, per segment in scenario order, its gate journeys in
// file order (traffic's); then the running pushes' part, the market's count
// of running pushes then, per running push in the list's order, its own
// copy of each gate journey of its segment, 1 at its start (traffic's);
// then the current minute's blocked requests of each journey that requires
// another, per segment then file order (the market's).
// @spec-link [[rule_journey_requires_another]]
// @spec-link [[rule_blocked_demand_is_failed_demand]]
// @spec-link [[specification_state_gates_section]]
// @spec-link [[specification_scenario_journey_requires]]
var gatesSection = &optionalSection{
	name:    "gates",
	present: (*scenario.Scenario).Requires,
	encode: func(g *Game, e *encoder) {
		traffic.EncodeSuccesses(&g.traffic, e, g.groups.segments)
		g.market.Save().EncodePushCount(e)
		traffic.EncodeSuccesses(&g.traffic, e, g.groups.pushes)
		g.market.Save().EncodeBlocked(e)
	},
	decode: func(g *Game, d *decoder) {
		if traffic.DecodeSuccesses(&g.traffic, d, g.groups.segments, "a gate journey's success") && g.market.Save().DecodePushCount(d, "gates") &&
			traffic.DecodeSuccesses(&g.traffic, d, g.groups.pushes, "a push's gate journey's success") {
			g.market.Save().DecodeBlocked(d)
		}
	},
}
