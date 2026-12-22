package traffic

// The simulation's layout of any map (MS v0.5 §7.4, §8.1): the boxes'
// order, the back edges, and each box's list of its classes.
//
// @spec-link [[specification_sim_class_index]]
// @spec-link [[rule_box_used_twice_counts_twice]]
// @spec-link [[rule_one_queue_per_box]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// Layout is the scenario's layout, decided from the scenario alone: the
// boxes' order by scenario index, each box's place in it, and its call
// trees (scenario.CallTrees).
type Layout struct {
	order []int
	pos   []int
	trees [][]registry.JourneyStep
}

// NewLayout lays out the scenario's boxes: callers before callees, the
// calls graph's topological order; ties, and the choice inside a cycle, by
// first reach (the trees' boxes in tree then step order); the boxes no
// tree reaches last, in scenario order.
// @spec-link [[specification_sim_box_order]]
func NewLayout(s *scenario.Scenario) Layout {
	n := len(s.Architecture.Boxes)
	index := make(map[string]int, n) // lookup only, never iterated
	for i, b := range s.Architecture.Boxes {
		index[b.ID] = i
	}
	l := Layout{trees: s.CallTrees(), pos: make([]int, n)}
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
// @spec-link [[specification_sim_box_order]]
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

// backEdge reports whether step n of path is a back edge: a call whose
// box is placed at or before its caller's.
// @spec-link [[rule_circular_dependencies]]
func (l *Layout) backEdge(path []PathStep, n int) bool {
	return n > 0 && l.pos[path[n].Box] <= l.pos[path[path[n].Caller].Box]
}

// HasCycle reports whether the scenario's calls graph has a cycle: some
// call of a tree is a back edge, its box placed at or before its caller's.
// @spec-link [[specification_state_back_edges_section]]
// @spec-link [[rule_circular_dependencies]]
func (l *Layout) HasCycle(s *scenario.Scenario) bool {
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
