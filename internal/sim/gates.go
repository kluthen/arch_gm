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
)

// gateShare is m_j for journey k of js: the product of the previous
// tick's success of every journey it requires, through the chain, read
// from own when given (a push's copies), else from the journeys.
func gateShare(js []journey, own []float64, k int) float64 {
	m := 1.0
	for r := js[k].requires; r >= 0; r = js[r].requires {
		if own != nil {
			m *= own[r]
		} else {
			m *= js[r].success
		}
	}
	return m
}

// success is s_g(t): 1 − err when the journey had arrivals, else 1.
func success(exposure bool, errorRate float64) float64 {
	if exposure {
		return 1 - errorRate
	}
	return 1
}

// demand sets journey j's arrivals for the tick from its demand d: d
// itself without a requirement; with one, d · m_j, the rest blocked.
func (g *Game) demand(s *segment, k int, d float64) {
	j := &s.journeys[k]
	if j.requires < 0 {
		g.in.Journeys[j.out].Arrivals = d
		return
	}
	l := d * gateShare(s.journeys, nil, k)
	j.beta = d - l
	g.in.Journeys[j.out].Arrivals = l
}

// keepGates keeps, after the flow ran, each gate journey's success of the
// tick for the next: the active segments' journeys', then each running
// push's own copies'.
func (g *Game) keepGates() {
	if !g.gates {
		return
	}
	for i := range g.market.segments {
		s := &g.market.segments[i]
		if !s.active {
			continue
		}
		for k := range s.journeys {
			if j := &s.journeys[k]; j.gate {
				o := &g.outs[j.out]
				j.success = success(o.Exposure, o.ErrorRate)
			}
		}
	}
	for i := range g.market.pushes {
		p := &g.market.pushes[i]
		for k, j := range g.market.segments[p.segment].journeys {
			if j.gate {
				o := &g.outs[p.out+k]
				p.success[k] = success(o.Exposure, o.ErrorRate)
			}
		}
	}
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

// unit01 reports v within [0, 1].
func unit01(v float64) bool { return v >= 0 && v <= 1 }

// gatesSection is the gates' optional state section, present only when a
// journey of the scenario requires another: the previous tick's success of
// each gate journey, per segment in scenario order, its gate journeys in
// file order; then the running pushes' part (pushCount): per running push
// in the list's order, its own copy of each gate journey of its segment,
// 1 at its start; then the current minute's blocked requests of each
// journey that requires another, per segment then file order.
var gatesSection = &optionalSection{
	name:    "gates",
	present: (*scenario.Scenario).Requires,
	encode: func(g *Game, e *encoder) {
		for i := range g.market.segments {
			for _, j := range g.market.segments[i].journeys {
				if j.gate {
					e.float(j.success)
				}
			}
		}
		e.int(int64(len(g.market.pushes)))
		for i := range g.market.pushes {
			p := &g.market.pushes[i]
			for k, j := range g.market.segments[p.segment].journeys {
				if j.gate {
					e.float(p.success[k])
				}
			}
		}
		for i := range g.market.segments {
			for _, j := range g.market.segments[i].journeys {
				if j.requires >= 0 {
					e.float(j.blocked)
				}
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		read := func(ok func(float64) bool, what string) (float64, bool) {
			v := d.float()
			if d.err == nil && !ok(v) {
				d.fail("gates: %s %v out of range", what, v)
			}
			return v, d.err == nil
		}
		for i := range g.market.segments {
			js := g.market.segments[i].journeys
			for k := range js {
				if !js[k].gate {
					continue
				}
				v, ok := read(unit01, "a gate journey's success")
				if !ok {
					return
				}
				js[k].success = v
			}
		}
		if !pushCount(g, d, "gates") {
			return
		}
		for i := range g.market.pushes {
			p := &g.market.pushes[i]
			for k, j := range g.market.segments[p.segment].journeys {
				if !j.gate {
					continue
				}
				v, ok := read(unit01, "a push's gate journey's success")
				if !ok {
					return
				}
				p.success[k] = v
			}
		}
		for i := range g.market.segments {
			js := g.market.segments[i].journeys
			for k := range js {
				if js[k].requires < 0 {
					continue
				}
				v, ok := read(func(v float64) bool { return v >= 0 && !math.IsInf(v, 1) }, "a journey's blocked requests")
				if !ok {
					return
				}
				js[k].blocked = v
			}
		}
	},
}
