package flow

// The flow over a call tree (MS §7.3): which calls are down, which are
// reached, and how long each call holds its box.
//
// @spec-link [[rule_box_used_twice_counts_twice]]

// callerOf returns the index on path of the class that calls class k, -1
// for the first.
func callerOf(path []Class, k int) int {
	switch {
	case k == 0:
		return -1
	case path[k].Caller == 0:
		return k - 1
	default:
		return path[k].Caller - 1
	}
}

// blocked reports a class whose call fails before any queue: its box does
// not serve, its call cannot reach the box, or it writes to a full disk.
// @spec-link [[rule_failure_follows_call_tree]]
// @spec-link [[rule_reach_per_call]]
func blocked(box *Box, cl *Class) bool {
	return !box.Serves || cl.Unreached || (cl.Writes && box.DiskFull)
}

// markTree starts journey j's outputs for the tick: each class's box state,
// then down (blocked, or a child down) and reach (no earlier child of its
// caller down), both from the boxes' states and reach at the start of the
// tick, never from this tick's queues.
// @spec-link [[specification_flow_call_tree]]
// @spec-link [[rule_call_children_sequential_and_hard]]
// @spec-link [[rule_failure_follows_call_tree]]
func markTree(in *Input, j int, bo []BoxOutput) {
	path := in.Journeys[j].Path
	for k := range path {
		box := &in.Boxes[path[k].Box]
		bo[k] = BoxOutput{Serves: box.Serves, RAM: box.RAM, Reached: true, Down: blocked(box, &path[k])}
	}
	// A child comes after its caller on the path: backward, a class's
	// subtree is settled before it passes its down to its caller.
	for k := len(path) - 1; k > 0; k-- {
		if bo[k].Down {
			bo[callerOf(path, k)].Down = true
		}
	}
	for k := 1; k < len(path); k++ {
		p := callerOf(path, k)
		for s := p + 1; s < k; s++ {
			if callerOf(path, s) == p && bo[s].Down {
				bo[k].Reached = false
				break
			}
		}
	}
}

// offered returns class k's offered calls: the journey's arrivals at the
// first step; after it, its caller's admitted calls times its own calls
// when it is reached, else none; a back edge's caller's admitted calls are
// the previous tick's (MS v0.5 §8.1).
// @spec-link [[rule_circular_dependencies]]
func offered(jn *Journey, bo []BoxOutput, k int) float64 {
	p := callerOf(jn.Path, k)
	switch {
	case p < 0:
		return jn.Arrivals
	case !bo[k].Reached:
		return 0
	case jn.Path[k].Back:
		return jn.Path[k].Prev * jn.Path[k].Calls
	default:
		return bo[p].Admitted * jn.Path[k].Calls
	}
}

// holdTimes sets each class's holding time, its own response time then,
// for each reached child in list order, the child's calls times its hold,
// and returns the first class's: the journey's response time.
// @spec-link [[specification_flow_call_tree]]
// @spec-link [[rule_request_holds_upstream_box]]
func holdTimes(path []Class, bo []BoxOutput) float64 {
	for k := len(path) - 1; k >= 0; k-- {
		hold := bo[k].Response
		for c := k + 1; c < len(path); c++ {
			if bo[c].Reached && callerOf(path, c) == k {
				hold = hold + path[c].Calls*bo[c].Hold
			}
		}
		bo[k].Hold = hold
	}
	return bo[0].Hold
}
