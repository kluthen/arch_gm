package traffic

import "github.com/kluthen/arch_gm/internal/flow"

// The read methods of traffic: what the tests and, once traffic is its own
// package, every other reader ask of the plan and of the flow's input,
// never its fields.

// BackEdge is a back-edge class of the input: its journey's index, its
// step's, and its caller's step.
type BackEdge struct {
	Journey, Step, Caller int
}

// Input is the flow's input of the last layout and run. Read only.
// @spec-link [[specification_sim_traffic_api]]
func (t *Traffic) Input() *flow.Input { return &t.in }

// Order is the boxes' order the flow indexes them in, callers before
// callees. Read only.
func (t *Traffic) Order() []int { return t.order }

// BackEdges are the input's back-edge classes, in the input's order.
// @spec-link [[specification_sim_traffic_api]]
func (t *Traffic) BackEdges() []BackEdge {
	out := make([]BackEdge, len(t.backs))
	for i, b := range t.backs {
		out[i] = BackEdge{Journey: b.j, Step: b.k, Caller: b.caller}
	}
	return out
}

// Place is tree h's place in the input and the outputs, −1 when it is not
// laid out.
func (t *Traffic) Place(h Handle) int { return t.trees[h].out }

// Success is tree h's gate's shared success of the previous tick.
func (t *Traffic) Success(h Handle) float64 { return t.trees[h].success }

// IsGate says a tree requires tree h, its success then kept after each run.
func (t *Traffic) IsGate(h Handle) bool { return t.trees[h].gate }

// BackStep says step k of tree h's path is a back edge, on traffic's copy
// of the path.
func (t *Traffic) BackStep(h Handle, k int) bool { return t.trees[h].Path[k].Back }

// BackValues are tree h's back-edge values, one per step of its path; nil
// without a back edge.
func (t *Traffic) BackValues(h Handle) []float64 {
	ts := &t.trees[h]
	if ts.back < 0 {
		return nil
	}
	return t.vals[ts.back : ts.back+len(ts.Path)]
}

// GroupTrees are group g's trees, in its order.
func (t *Traffic) GroupTrees(g Group) []Handle { return t.groups[g] }
