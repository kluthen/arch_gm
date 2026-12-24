package sim

// The joins between the workloads (package workloads) and the rest of the
// game: the segments the drivers read, the observables, the saved state
// section.
//

import (
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// gameSegments is what the workload drivers read of the game's segments, by
// index: a segment not active reads 0.
type gameSegments struct{ g *Game }

var _ workloads.Segments = gameSegments{}

func (s gameSegments) segment(i int) (market.SegView, bool) {
	seg := s.g.marketView.Segments().Seg(i)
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
// @spec-link [[specification_sim_workloads_api]]
func buildWorkloads(g *Game) error {
	ids := make([]string, g.marketView.Segments().Len())
	for i := range g.marketView.Segments().Len() {
		ids[i] = g.marketView.Segments().Seg(i).ID()
	}
	return g.workloads.Build(g.sc, g.set, g.fleet.Index, ids)
}

// addWorkloadCallers adds each workload's callers to the boxes' callers.
// @spec-link [[specification_sim_workloads_api]]
func addWorkloadCallers(g *Game, callers [][]int) {
	g.workloads.EachCaller(func(box, from int) { callers[box] = appendNew(callers[box], from) })
}

// addWorkloadObservables adds, after every other observable, the
// omniscient-only workload.<id>.rate and .success per workload, then
// third_party.<id>.lost per third party, in scenario order.
// @spec-link [[rule_workloads_beyond_customers]]
func addWorkloadObservables(g *Game, b obsBuilder, src monitoring.Source) {
	for i := range g.workloads.Len() {
		id := g.workloads.Workload(i).ID()
		b.add(src, "workload."+id+".rate", UnitNumber, byNobody, obsWorkloadRate, i, 0)
		b.add(src, "workload."+id+".success", UnitNumber, byNobody, obsWorkloadSuccess, i, 0)
	}
	for i := range g.workloads.ThirdPartyLen() {
		b.add(src, "third_party."+g.workloads.ThirdParty(i).ID()+".lost", UnitNumber, byNobody, obsThirdPartyLost, i, 0)
	}
}

// workloadsSection is the workloads' optional state section, present when
// the scenario has a workload or a third party; its values are the
// workloads package's.
// @spec-link [[specification_state_workloads_section]]
var workloadsSection = &optionalSection{
	name: "workloads",
	present: func(s *scenario.Scenario) bool {
		return len(s.Architecture.Workloads) > 0 || len(s.Architecture.ThirdParties) > 0
	},
	encode: func(g *Game, e *encoder) { workloads.EncodeState(&g.workloads, e) },
	decode: func(g *Game, d *decoder) { workloads.DecodeState(&g.workloads, d) },
}
