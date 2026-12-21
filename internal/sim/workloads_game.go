package sim

// The joins between the workloads (package workloads) and the rest of the
// game: the segments the drivers read, the observables, the saved state
// section.
//
// @spec-link [[specification_sim_workloads_api]]
// @spec-link [[specification_state_workloads_section]]
// @spec-link [[rule_workloads_beyond_customers]]

import (
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// gameSegments is what the workload drivers read of the game's segments, by
// index: a segment not active reads 0.
type gameSegments struct{ g *Game }

var _ workloads.Segments = gameSegments{}

func (s gameSegments) segment(i int) (market.SegView, bool) {
	seg := s.g.market.Segments().Seg(i)
	return seg, seg.Active()
}

func (s gameSegments) Activity(i int) float64 {
	if seg, ok := s.segment(i); ok {
		return seg.Activity()
	}
	return 0
}

func (s gameSegments) ActiveCustomers(i int) float64 {
	if seg, ok := s.segment(i); ok {
		return float64(seg.People()) * seg.Activity()
	}
	return 0
}

// buildWorkloads builds the scenario's third parties and workloads.
func (g *Game) buildWorkloads() error {
	ids := make([]string, g.market.Segments().Len())
	for i := range g.market.Segments().Len() {
		ids[i] = g.market.Segments().Seg(i).ID()
	}
	return g.workloads.Build(g.sc, g.set, g.fleet.Index, ids)
}

// addWorkloadCallers adds each workload's callers to the boxes' callers.
func (g *Game) addWorkloadCallers(callers [][]int) {
	g.workloads.EachCaller(func(box, from int) { callers[box] = appendNew(callers[box], from) })
}

// addWorkloadObservables adds, after every other observable, the
// omniscient-only workload.<id>.rate and .success per workload, then
// third_party.<id>.lost per third party, in scenario order.
func (g *Game) addWorkloadObservables(add func(name string, unit Unit, grant string, kind obsKind, idx, at int)) {
	for i := range g.workloads.Len() {
		id := g.workloads.Workload(i).ID()
		add("workload."+id+".rate", UnitNumber, "", obsWorkloadRate, i, 0)
		add("workload."+id+".success", UnitNumber, "", obsWorkloadSuccess, i, 0)
	}
	for i := range g.workloads.ThirdPartyLen() {
		add("third_party."+g.workloads.ThirdParty(i).ID()+".lost", UnitNumber, "", obsThirdPartyLost, i, 0)
	}
}

// workloadValue is a workload or third-party observable's value: the last
// minute's mean arrivals per second, its successful share of them (no
// data without arrivals), or the events lost; no data before a minute
// has ended.
func (g *Game) workloadValue(o *observable) Value {
	if !g.monitoring.minuteRan {
		return Value{}
	}
	switch o.kind {
	case obsWorkloadRate:
		return floatValue(g.workloads.Workload(o.idx).Rate())
	case obsWorkloadSuccess:
		if v, ok := g.workloads.Workload(o.idx).Success(); ok {
			return floatValue(v)
		}
		return Value{}
	}
	return floatValue(g.workloads.ThirdParty(o.idx).Last())
}

// workloadsSection is the workloads' optional state section, present when
// the scenario has a workload or a third party; its values are the
// workloads package's.
var workloadsSection = &optionalSection{
	name: "workloads",
	present: func(s *scenario.Scenario) bool {
		return len(s.Architecture.Workloads) > 0 || len(s.Architecture.ThirdParties) > 0
	},
	encode: func(g *Game, e *encoder) { workloads.EncodeState(&g.workloads, e) },
	decode: func(g *Game, d *decoder) { workloads.DecodeState(&g.workloads, d) },
}
