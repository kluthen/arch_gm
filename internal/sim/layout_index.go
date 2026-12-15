package sim

// The simulation's layout of any map (MS v0.5 §7.4, §8.1): the boxes'
// order, the back edges, and each box's list of its classes.
//
// @spec-link [[specification_sim_box_order]]
// @spec-link [[specification_sim_class_index]]
// @spec-link [[specification_state_back_edges_section]]
// @spec-link [[rule_circular_dependencies]]
// @spec-link [[rule_box_used_twice_counts_twice]]
// @spec-link [[rule_one_queue_per_box]]

import (
	"math"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// layoutOf is the scenario's layout, decided from the scenario alone: the
// boxes' order by scenario index, each box's place in it, and its call
// trees (scenario.CallTrees).
type layoutOf struct {
	order []int
	pos   []int
	trees [][]registry.JourneyStep
}

// newLayout lays out the scenario's boxes: callers before callees, the
// calls graph's topological order; ties, and the choice inside a cycle, by
// first reach (the trees' boxes in tree then step order); the boxes no
// tree reaches last, in scenario order.
func newLayout(s *scenario.Scenario) layoutOf {
	n := len(s.Architecture.Boxes)
	index := make(map[string]int, n) // lookup only, never iterated
	for i, b := range s.Architecture.Boxes {
		index[b.ID] = i
	}
	l := layoutOf{trees: s.CallTrees(), pos: make([]int, n)}
	cg := readCalls(n, index, l.trees)
	placed := make([]bool, n)
	for len(l.order) < cg.reached {
		next := cg.next(placed)
		placed[next] = true
		l.order = append(l.order, next)
		for _, c := range cg.calls[next] {
			cg.waits[c]--
		}
	}
	for b := range n {
		if cg.rank[b] < 0 {
			l.order = append(l.order, b)
		}
	}
	for i, b := range l.order {
		l.pos[b] = i
	}
	return l
}

// callGraph is the scenario's calls graph as the layout reads it: each
// box's first-reach rank (−1 for a box no tree reaches) and the number of
// boxes reached; waits[b], b's distinct callers not placed yet; calls[b],
// b's distinct callees.
type callGraph struct {
	rank    []int
	reached int
	waits   []int
	calls   [][]int
}

// readCalls reads the calls graph of the trees over n boxes.
func readCalls(n int, index map[string]int, trees [][]registry.JourneyStep) callGraph {
	cg := callGraph{rank: make([]int, n), waits: make([]int, n), calls: make([][]int, n)}
	for i := range cg.rank {
		cg.rank[i] = -1
	}
	for _, t := range trees {
		for k, st := range t {
			b, ok := index[st.Box]
			if !ok {
				continue
			}
			if cg.rank[b] < 0 {
				cg.rank[b] = cg.reached
				cg.reached++
			}
			if k == 0 || st.Caller < 0 {
				continue
			}
			if c, ok := index[t[st.Caller].Box]; ok && !contains(cg.calls[c], b) {
				cg.calls[c] = append(cg.calls[c], b)
				cg.waits[b]++
			}
		}
	}
	return cg
}

// next is the box placed next: the first-reached remaining box waiting on
// none; when every remaining box waits on another, the first-reached one.
func (cg *callGraph) next(placed []bool) int {
	next, waiting := -1, -1
	for b, r := range cg.rank {
		switch {
		case r < 0 || placed[b]:
		case cg.waits[b] == 0 && (next < 0 || r < cg.rank[next]):
			next = b
		case waiting < 0 || r < cg.rank[waiting]:
			waiting = b
		}
	}
	if next < 0 {
		return waiting
	}
	return next
}

// contains reports whether s holds v.
func contains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// hasCycle reports whether the scenario's calls graph has a cycle: some
// call of a tree is a back edge, its box placed at or before its caller's.
func (l *layoutOf) hasCycle(s *scenario.Scenario) bool {
	index := make(map[string]int, len(s.Architecture.Boxes)) // lookup only
	for i, b := range s.Architecture.Boxes {
		index[b.ID] = i
	}
	for _, t := range l.trees {
		for k, st := range t {
			if k > 0 && st.Caller >= 0 && l.pos[index[st.Box]] <= l.pos[index[t[st.Caller].Box]] {
				return true
			}
		}
	}
	return false
}

// buildOrder fixes the boxes' order the flow indexes them in and marks
// each journey's back edges, giving a journey with one its slots.
func (g *Game) buildOrder() {
	l := newLayout(g.sc)
	g.order = l.order
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			j := &g.market.segments[i].journeys[k]
			for n := range j.path {
				st := &j.path[n]
				st.back = n > 0 && l.pos[st.box] <= l.pos[j.path[st.caller].box]
				if st.back && j.back == nil {
					j.back = make([]float64, len(j.path))
				}
			}
		}
	}
	g.markWorkloadBackEdges(l.pos)
	g.gates = g.sc.Requires()
}

// hasBackEdge reports whether one of the journeys has a back edge.
func hasBackEdge(js []journey) bool {
	for k := range js {
		if js[k].back != nil {
			return true
		}
	}
	return false
}

// indexClasses lays out the class index: per box of the input, its
// classes in the input's journey then step order, so every sum over a
// box's classes adds as the flow's scan did.
func (g *Game) indexClasses() {
	by := make([][]flow.ClassRef, len(g.in.Boxes))
	for j := range g.in.Journeys {
		for k, c := range g.in.Journeys[j].Path {
			by[c.Box] = append(by[c.Box], flow.ClassRef{J: j, K: k})
		}
	}
	g.in.ByBox = by
}

// backRef is a back-edge class of the input: its journey and step, its
// caller's step, and the slot its caller's admitted calls are kept in.
type backRef struct {
	j, k, caller int
	val          *float64
}

// layoutBackEdges lists the input's back-edge classes, the active
// segments' journeys' then the running pushes' copies'.
func (g *Game) layoutBackEdges() {
	g.backs = g.backs[:0]
	add := func(out int, path []pathStep, slots []float64) {
		for k, st := range path {
			if st.back {
				g.backs = append(g.backs, backRef{j: out, k: k, caller: st.caller, val: &slots[k]})
			}
		}
	}
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			if j := &g.market.segments[i].journeys[k]; j.out >= 0 && j.back != nil {
				add(j.out, j.path, j.back)
			}
		}
	}
	for i := range g.market.pushes {
		p := &g.market.pushes[i]
		for k, j := range g.market.segments[p.segment].journeys {
			if j.back != nil {
				add(p.out+k, j.path, p.back[k])
			}
		}
	}
	g.layoutWorkloadBackEdges()
}

// feedBackEdges gives each back-edge class its caller's admitted calls of
// the previous tick, before the flow runs.
func (g *Game) feedBackEdges() {
	for _, r := range g.backs {
		g.in.Journeys[r.j].Path[r.k].Prev = *r.val
	}
}

// keepBackEdges keeps each back-edge class's caller's admitted calls of
// the tick, after the flow ran, for the next.
func (g *Game) keepBackEdges() {
	for _, r := range g.backs {
		*r.val = g.outs[r.j].Boxes[r.caller].Admitted
	}
}

// pushCount reads the running pushes' part's count, which the gates and
// back_edges sections write ahead of one entry per running push, in the
// running list's order, whatever the push's origin (the marketing_pushes
// section, earlier, holds that list); false when the save is refused.
func pushCount(g *Game, d *decoder, section string) bool {
	n := d.int()
	if d.err == nil && n != int64(len(g.market.pushes)) {
		d.fail("%s: %d running pushes' copies, and %d pushes running", section, n, len(g.market.pushes))
	}
	return d.err == nil
}

// backEdgesSection is the back edges' optional state section, present only
// when the scenario's calls graph has a cycle: each back-edge class's
// caller's admitted calls of the previous tick, per segment in scenario
// order, its journeys in file order, their steps in order; then the
// running pushes' part (pushCount): per running push in the list's order,
// its own copy of each of its segment's journeys' back edges, 0 at its
// start; then each workload's back edges, in scenario then step order.
var backEdgesSection = &optionalSection{
	name: "back_edges",
	present: func(s *scenario.Scenario) bool {
		l := newLayout(s)
		return l.hasCycle(s)
	},
	encode: func(g *Game, e *encoder) {
		write := func(js []journey, slots func(k int) []float64) {
			for k := range js {
				for n, st := range js[k].path {
					if !st.back {
						continue
					}
					v := 0.0
					if s := slots(k); s != nil {
						v = s[n]
					}
					e.float(v)
				}
			}
		}
		for i := range g.market.segments {
			js := g.market.segments[i].journeys
			write(js, func(k int) []float64 { return js[k].back })
		}
		e.int(int64(len(g.market.pushes)))
		for i := range g.market.pushes {
			p := &g.market.pushes[i]
			write(g.market.segments[p.segment].journeys, func(k int) []float64 { return p.back[k] })
		}
		for i := range g.workloads {
			w := &g.workloads[i]
			write([]journey{{path: w.path}}, func(int) []float64 { return w.back })
		}
	},
	decode: func(g *Game, d *decoder) {
		read := func(js []journey, set func(k, n int, v float64)) {
			for k := range js {
				for n, st := range js[k].path {
					if !st.back {
						continue
					}
					v := d.float()
					if d.err != nil {
						return
					}
					if !(v >= 0) || math.IsInf(v, 1) {
						d.fail("a back edge's previous admitted calls %v: must be finite and non-negative", v)
						return
					}
					set(k, n, v)
				}
			}
		}
		for i := range g.market.segments {
			js := g.market.segments[i].journeys
			read(js, func(k, n int, v float64) { js[k].back[n] = v })
		}
		if !pushCount(g, d, "back_edges") {
			return
		}
		for i := range g.market.pushes {
			p := &g.market.pushes[i]
			read(g.market.segments[p.segment].journeys, func(k, n int, v float64) { p.back[k][n] = v })
		}
		for i := range g.workloads {
			w := &g.workloads[i]
			read([]journey{{path: w.path}}, func(_, n int, v float64) { w.back[n] = v })
		}
	},
}
