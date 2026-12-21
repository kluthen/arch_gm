package sim

// The coordinator's layout of the flow: the plan's trees from the segments'
// journeys, the pushes' copies and the workloads', and the tick's one layout.
//
// @spec-link [[specification_flow_call_classes_from_journeys]]
// @spec-link [[specification_segment_minute_integrals]]

import (
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// buildOrder fixes the boxes' order the flow indexes them in, whose back
// edges traffic marks on each tree it is given, and what it fills the
// boxes' inputs from, then registers traffic's groups (the segments', the
// pushes', the workloads', the transfers') and describes the
// segments' journeys, active or not, each segment saying whether its trees
// are on, and the workloads in them, in scenario then file order: their
// values exist from then on.
func (g *Game) buildOrder() {
	l := traffic.NewLayout(g.sc)
	g.traffic.Build(&l, g.fleet.Count(), &g.fleet, &g.boxlife, &g.disk)
	g.groups = flowGroups{segments: g.traffic.Group(), pushes: g.traffic.Group(), workloads: g.traffic.Group(),
		transfers: g.traffic.Group()}
	g.market.segs.addTrees(&g.traffic, g.groups.segments)
	g.workloads.AddTrees(&g.traffic, g.groups.workloads)
}

// layoutStep is the tick's one layout, once the run phase has run: the
// flow's input laid out again when a tree was added, removed or switched on
// or off, or a transfer started or ended (takeRelayout, which a transfer
// without a tree asks for too), since the last.
func (g *Game) layoutStep() {
	if g.traffic.NeedsLayout() || g.front.TakeRelayout() {
		g.layoutFlow()
	}
}

// layoutFlow lays out the flow's input from traffic's trees: the active
// segments' journeys in scenario then file order, each step a call class
// at its box's index among the boxes some class reaches, in the boxes'
// order (the server before the database), then the running marketing
// pushes' journeys, then the workloads, then the transfers' trees in
// their visiting order; then the class index and the back edges; the next
// run marks the classes. Each box's own fields are read once, from the
// first output whose path crosses it, among the segments', the workloads'
// and the transfers' trees. It runs at the tick's layout step, and outside
// a tick once when the game is built and once when a save is loaded,
// before its outputs are read.
func (g *Game) layoutFlow() {
	reached := make([]bool, g.fleet.Count())
	g.traffic.Reach(reached)
	g.traffic.Layout(reached)
	g.traffic.Index()
	g.front.TakeRelayout()
}

// buildMeterOrder fixes the order the boxes' minute sums are kept and
// encoded in: the boxes as the segments' journeys first reach them, in
// scenario then file then step order (the server before the database),
// then any other box in scenario order.
func (g *Game) buildMeterOrder() {
	g.meterOrder = append(g.meterOrder, g.market.segs.meterOrder(g.fleet.Count())...)
}

// addPushTrees adds push p's copies of its segment's journeys to the end of
// the pushes' group, each on its journey's tree and gated as its journey
// is, by p's own copies.
func (g *Game) addPushTrees(p *push) {
	js := p.journeys(&g.market.segs)
	p.trees, p.beta = make([]handle, len(js)), make([]float64, len(js))
	for k := range js {
		p.trees[k] = g.traffic.Add(g.groups.pushes, callTree{ApdexT: js[k].ApdexT(), Timeout: js[k].Timeout(), Path: js[k].Path()})
	}
	for k := range js {
		if r := js[k].Requires(); r >= 0 {
			g.traffic.Require(p.trees[k], p.trees[r])
		}
	}
}

// removePushTrees takes push p's copies out of the flow's plan.
func (g *Game) removePushTrees(p *push) {
	for _, h := range p.trees {
		g.traffic.Remove(h)
	}
	p.trees = nil
}
