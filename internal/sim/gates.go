package sim

// Prerequisite journeys and blocked requests (MS v0.5 §9.1): a journey's
// demand reaching the service is its demand times the previous tick's
// success of every journey it requires, through the chain; the rest is
// blocked, and fails.
//
// @spec-link [[rule_journey_requires_another]]
// @spec-link [[rule_blocked_demand_is_failed_demand]]
// @spec-link [[specification_state_gates_section]]
// @spec-link [[specification_scenario_journey_requires]]

import (
	"math"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// demand asks traffic for journey k of segment s its demand d of the
// tick: d itself without a requirement; with one, d · m_j, the rest kept
// as the journey's blocked requests β_j.
func (g *Game) demand(s *segment, k int, d float64) {
	j := &s.journeys[k]
	j.beta = g.traffic.Ask(j.tree, d)
}

// addJourneyMinute adds the tick to journey j's minute integrals from its
// output o: over the ticks it had arrivals, Σ λ_j, Σ λ_j · X_j and
// Σ λ_j · err_j; a journey that requires another adds its blocked requests
// as failed ones, e_j += λ_1 + β_j, errE_j += λ_1 · err_j + β_j, and to its
// blocked count.
func (j *journey) addJourneyMinute(o *flow.Output) {
	if j.requires < 0 {
		if o.Exposure {
			j.e += o.Arrivals
			j.xe += o.Arrivals * o.Apdex
			j.errE += o.Arrivals * o.ErrorRate
		}
		return
	}
	l, x, er := 0.0, 0.0, 0.0
	if o.Exposure {
		l, x, er = o.Arrivals, o.Apdex, o.ErrorRate
	}
	j.e += l + j.beta
	j.xe += l * x
	j.errE += l*er + j.beta
	j.blocked += j.beta
}

// gatesSection is the gates' optional state section, present only when a
// journey of the scenario requires another: the previous tick's success of
// each gate journey, per segment in scenario order, its gate journeys in
// file order (traffic's); then the running pushes' part, the market's count
// of running pushes then, per running push in the list's order, its own
// copy of each gate journey of its segment, 1 at its start (traffic's);
// then the current minute's blocked requests of each journey that requires
// another, per segment then file order (the market's).
var gatesSection = &optionalSection{
	name:    "gates",
	present: (*scenario.Scenario).Requires,
	encode: func(g *Game, e *encoder) {
		traffic.EncodeSuccesses(&g.traffic, e, g.groups.segments)
		encodePushCount(&g.market, e)
		traffic.EncodeSuccesses(&g.traffic, e, g.groups.pushes)
		encodeBlocked(&g.market, e)
	},
	decode: func(g *Game, d *decoder) {
		if traffic.DecodeSuccesses(&g.traffic, d, g.groups.segments, "a gate journey's success") && decodePushCount(&g.market, d, "gates") &&
			traffic.DecodeSuccesses(&g.traffic, d, g.groups.pushes, "a push's gate journey's success") {
			decodeBlocked(&g.market, d)
		}
	},
}

// encodePushCount writes the running pushes' part's count, which the gates
// and back_edges sections write ahead of one entry per running push, in the
// running list's order, whatever the push's origin (the marketing_pushes
// section, earlier, holds that list).
func encodePushCount(m *market, e *encoder) { e.Int(int64(len(m.pushes))) }

// decodePushCount reads what encodePushCount writes, refusing a count
// other than the running list's length; false when the save is refused.
func decodePushCount(m *market, d *decoder, section string) bool {
	n := d.Int()
	if d.Err() == nil && n != int64(len(m.pushes)) {
		d.Fail("%s: %d running pushes' copies, and %d pushes running", section, n, len(m.pushes))
	}
	return d.Err() == nil
}

// encodeBlocked writes the current minute's blocked requests of each
// journey that requires another, per segment then file order.
func encodeBlocked(m *market, e *encoder) {
	for i := range m.segments {
		for _, j := range m.segments[i].journeys {
			if j.requires >= 0 {
				e.Float(j.blocked)
			}
		}
	}
}

// decodeBlocked reads what encodeBlocked writes, refusing a count negative
// or not finite.
func decodeBlocked(m *market, d *decoder) {
	for i := range m.segments {
		js := m.segments[i].journeys
		for k := range js {
			if js[k].requires < 0 {
				continue
			}
			v := d.Float()
			if d.Err() == nil && !(v >= 0 && !math.IsInf(v, 1)) {
				d.Fail("gates: a journey's blocked requests %v out of range", v)
			}
			if d.Err() != nil {
				return
			}
			js[k].blocked = v
		}
	}
}
