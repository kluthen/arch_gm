// Package traffic is the flow's plan: the call trees every source of load
// describes, their values, and the flow's input and outputs laid out from them.
// Package traffic is the flow's plan: the call trees every source of load
// describes, their values, and the flow's input and outputs laid out from them.
package traffic

// The flow's plan (MS v0.5.2 §7.2): every source of load describes each of
// its call trees once and gets a Handle; traffic holds, per tree, all of
// the flow's working values (its place in the input, its gate's shared
// success, its back-edge values) and the input and outputs themselves.
//

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// Handle names one call tree of the plan, from Add on.
type Handle int

// Group is one source's trees: sim registers the groups at build in a fixed
// order, the order of the layout, of the classes' summation and of the saved
// sections; inside a group the trees keep their source's order.
type Group int

// CallTree is what a source describes of one call tree: the Apdex threshold
// and the timeout the flow is given, its path, whether its classes give the
// boxes it crosses their own fields (backlog, I/O backlog, memory kill) when
// no earlier tree's does, whether its first step makes no call, its
// traffic starting in its box (an internal workload's), and whether its
// classes are never marked, its source settling itself whether its way
// holds.
type CallTree struct {
	ApdexT, Timeout float64
	Path            []PathStep
	OwnsBoxes       bool
	Inside          bool
	Unmarked        bool
}

// WorkloadThreshold is the Apdex threshold and the timeout the flow is given
// for a tree that has neither (a workload's, a transfer's): the flow needs
// them positive, and nothing reads what it computes from them.
const WorkloadThreshold = 1

// PathStep is one step of a call tree: a box by its scenario index, and the
// step that calls it.
type PathStep struct {
	Box   int
	CPU   float64 // seconds per call
	Calls float64
	// Caller is the index on the path of the step that calls it, −1 for
	// the first; Back marks a back edge, its box placed at or before its
	// caller's in the boxes' order (layout.go), set by traffic.
	Caller int
	Back   bool
	// The step's costs beyond CPU (MS v0.5 §11.2): its disk operations and
	// their size, the memory a call holds when the step gives it (OwnMem),
	// and the data a call admitted adds, in KB.
	IOOps, IOKB float64
	MemMB       float64
	OwnMem      bool
	WritesKB    float64
}

// StepCosts is p with its step's costs beyond CPU (MS v0.5 §11.2), for a
// journey's step and a workload's alike.
func StepCosts(p PathStep, st registry.JourneyStep) PathStep {
	p.IOOps, p.IOKB, p.MemMB, p.OwnMem, p.WritesKB = st.IOOps, st.IOKB, st.MemMB, st.OwnMem, st.WritesKB
	return p
}

// CallerBox is the box that makes step st's call on path, site.Outside for a
// tree's first step.
func CallerBox(path []PathStep, st PathStep) int {
	if st.Caller < 0 {
		return site.Outside
	}
	return path[st.Caller].Box
}

// treeState is one tree of the plan: its description and its values.
type treeState struct {
	CallTree
	group Group
	// on says the tree is laid out (a segment's while it is active);
	// removed, that Remove took it out.
	on, removed bool
	// requires is the tree whose success gates its arrivals, −1 for none;
	// gate says a tree requires it, its success then kept after each run.
	requires Handle
	gate     bool
	// out is its place in the input and the outputs, −1 when not laid out.
	out int
	// success is its gate's shared success of the previous tick, 1 at Add.
	success float64
	// back is the offset of its back-edge slots in vals, one per step, −1
	// without a back edge.
	back int
}

// Traffic is the flow's plan: the trees by group, their values, and the
// flow's input and outputs laid out from them.
// @spec-link [[specification_sim_traffic_plan]]
type Traffic struct {
	trees  []treeState
	groups [][]Handle
	// vals are the back edges' values, a caller's admitted calls of the
	// previous tick per back-edge step; a removed tree's slots are never
	// given to another.
	vals []float64
	// layout is the scenario's layout, kept at Build: the back edges of
	// each tree added are marked on its copy of the path from it. stale
	// says a tree was added, removed or switched on or off since the last
	// layout.
	layout Layout
	stale  bool
	// marks are what the classes' marks are computed from.
	marks marks
	// fleet, life and disk are what each box's input is filled from at
	// each run (its size, spec and backlog, whether it serves, its disk's
	// figures), disk also what the run's writes are handed to.
	fleet *boxes.Fleet
	life  *boxlife.Boxlife
	disk  *disks.Disks

	// in and outs are the flow's input and its outputs, one per laid-out
	// tree. order is the boxes' order the flow indexes them in, callers
	// before callees (layout_index.go); inBox is each box's index in
	// in.Boxes, −1 when no class reaches it; boxAt is where its own fields
	// are in outs; backs are the input's back-edge classes, gated its gate
	// trees and writes its writing classes, laid out with it; writeBox
	// tells, per box, that a writing class is at it.
	in       flow.Input
	outs     []flow.Output
	order    []int
	inBox    []int
	boxAt    []boxRef
	backs    []backRef
	gated    []Handle
	writes   []writeRef
	writeBox []bool
}

// boxRef is where a box's own fields are in the tick's outputs.
type boxRef struct {
	out, step int // out −1: the box carries no class
}

// backRef is a back-edge class of the input: its journey and step, its
// caller's step, and the index of the slot in vals its caller's admitted
// calls are kept in.
type backRef struct {
	j, k, caller int
	slot         int
}

// writeRef is a class of the input that writes: its journey's and step's
// index, its box and the KB each admitted call writes.
type writeRef struct {
	j, k, box int
	kb        float64
}

// Build keeps the layout l, whose boxes' order the flow indexes them in and
// whose back edges the trees added are marked with, over n boxes, whose
// inputs are filled from fleet, life and disk, the run's writes handed to
// disk.
func (t *Traffic) Build(l *Layout, n int, fleet *boxes.Fleet, life *boxlife.Boxlife, disk *disks.Disks) {
	t.layout = *l
	t.order = l.order
	t.fleet, t.life, t.disk = fleet, life, disk
	t.inBox = make([]int, n)
	t.boxAt = make([]boxRef, n)
	t.writeBox = make([]bool, n)
	for b := range t.inBox {
		t.inBox[b], t.boxAt[b] = -1, boxRef{out: -1}
	}
	t.marks.lost = make([]float64, n)
}

// Group registers the next group, after the groups registered before it.
func (t *Traffic) Group() Group {
	t.groups = append(t.groups, nil)
	return Group(len(t.groups) - 1)
}

// Add describes a tree at the end of group g and gives its Handle (Insert).
func (t *Traffic) Add(g Group, c CallTree) Handle { return t.Insert(g, len(t.groups[g]), c) }

// Insert describes a tree at place at of group g, the group's trees from
// there on after it, and gives its Handle: on, not laid out, its gate's
// success 1, its back-edge values 0. The tree keeps a copy of c's path,
// each step's back edge marked on it from the layout kept at Build: the
// source's path is never written.
// @spec-link [[specification_sim_traffic_plan]]
// @spec-link [[specification_state_back_edges_section]]
func (t *Traffic) Insert(g Group, at int, c CallTree) Handle {
	h := Handle(len(t.trees))
	path := make([]PathStep, len(c.Path))
	copy(path, c.Path)
	for n := range path {
		path[n].Back = t.layout.backEdge(path, n)
	}
	c.Path = path
	ts := treeState{CallTree: c, group: g, on: true, requires: -1, out: -1, success: 1, back: -1}
	for _, st := range c.Path {
		if st.Back {
			ts.back = len(t.vals)
			t.vals = append(t.vals, make([]float64, len(c.Path))...)
			break
		}
	}
	t.trees = append(t.trees, ts)
	t.groups[g] = slices.Insert(t.groups[g], at, h)
	t.stale = true
	return h
}

// Require gates tree h's arrivals by tree of's success of the previous
// tick, through of's own requirement.
func (t *Traffic) Require(h, of Handle) {
	t.trees[h].requires = of
	t.trees[of].gate = true
}

// Remove takes tree h out of its group, the others keeping their order; a
// Handle already removed is a bug. Its back-edge slots are not reused.
// @spec-link [[specification_sim_traffic_plan]]
func (t *Traffic) Remove(h Handle) {
	ts := &t.trees[h]
	if ts.removed {
		panic(fmt.Sprintf("sim: traffic: tree %d removed twice", h))
	}
	ts.removed, ts.out = true, -1
	t.stale = true
	g := t.groups[ts.group]
	for i, x := range g {
		if x == h {
			t.groups[ts.group] = append(g[:i], g[i+1:]...)
			return
		}
	}
}

// SetOn says whether tree h is laid out from the next layout.
func (t *Traffic) SetOn(h Handle, on bool) {
	if ts := &t.trees[h]; ts.on != on {
		ts.on, t.stale = on, true
	}
}

// NeedsLayout tells whether a tree was added, removed or switched on or off
// since the last layout.
func (t *Traffic) NeedsLayout() bool { return t.stale }

// Ask gives tree h's demand d for the tick, straight into the input at its
// place: without a requirement d itself; with one, d times the share its
// required trees succeeded with the previous tick, through the chain. It
// returns the demand blocked, 0 without a requirement.
// @spec-link [[rule_journey_requires_another]]
func (t *Traffic) Ask(h Handle, d float64) (blocked float64) {
	ts := &t.trees[h]
	if ts.requires < 0 {
		t.in.Journeys[ts.out].Arrivals = d
		return 0
	}
	l := d * t.share(ts.requires)
	t.in.Journeys[ts.out].Arrivals = l
	return d - l
}

// share is m_j for a tree requiring tree r: the product of the previous
// tick's success of r and of every tree r requires, through the chain.
// @spec-link [[rule_journey_requires_another]]
func (t *Traffic) share(r Handle) float64 {
	m := 1.0
	for ; r >= 0; r = t.trees[r].requires {
		m *= t.trees[r].success
	}
	return m
}

// Result is tree h's output of the last run, nil when it is not laid out.
func (t *Traffic) Result(h Handle) *flow.Output {
	if out := t.trees[h].out; out >= 0 {
		return &t.outs[out]
	}
	return nil
}

// Outputs are the last run's outputs, in the input's order.
func (t *Traffic) Outputs() []flow.Output { return t.outs }

// Classes are tree h's classes in the input, nil when it is not laid out.
func (t *Traffic) Classes(h Handle) []flow.Class {
	if out := t.trees[h].out; out >= 0 {
		return t.in.Journeys[out].Path
	}
	return nil
}

// BoxIndex is box b's index among the input's boxes, −1 when no class
// reaches it.
func (t *Traffic) BoxIndex(b int) int { return t.inBox[b] }

// BoxInput is box b's input to the last run, a value, and whether a class
// reaches it.
func (t *Traffic) BoxInput(b int) (flow.Box, bool) {
	if k := t.inBox[b]; k >= 0 {
		return t.in.Boxes[k], true
	}
	return flow.Box{}, false
}

// BoxOut is box b's own fields in the last run's outputs, read from the
// first output whose path crosses it; nil when it carries no class.
func (t *Traffic) BoxOut(b int) *flow.BoxOutput {
	if ref := t.boxAt[b]; ref.out >= 0 {
		return &t.outs[ref.out].Boxes[ref.step]
	}
	return nil
}

// Reach marks the boxes the trees laid out reach.
func (t *Traffic) Reach(reached []bool) {
	for _, g := range t.groups {
		for _, h := range g {
			if ts := &t.trees[h]; ts.on {
				for _, st := range ts.Path {
					reached[st.Box] = true
				}
			}
		}
	}
}

// Layout lays the input out: the reached boxes in the boxes' order, then
// the trees that are on, group by group, each in its group's order, the
// writing classes listed for the data's growth; each box's own fields are
// read from the first tree crossing it that owns them. The classes are
// new, so the next run marks them.
// @spec-link [[specification_sim_flow_marks]]
func (t *Traffic) Layout(reached []bool) {
	t.stale, t.marks.stale = false, true
	t.in.Boxes = t.in.Boxes[:0]
	for b := range t.inBox {
		t.inBox[b] = -1
	}
	for _, b := range t.order {
		if reached[b] {
			t.inBox[b] = len(t.in.Boxes)
			t.in.Boxes = append(t.in.Boxes, flow.Box{})
		}
	}
	t.in.Journeys = t.in.Journeys[:0]
	t.outs = t.outs[:0]
	t.writes = t.writes[:0]
	clear(t.writeBox)
	for _, g := range t.groups {
		for _, h := range g {
			ts := &t.trees[h]
			ts.out = -1
			if ts.on {
				ts.out = t.appendPath(ts.ApdexT, ts.Timeout, ts.Path)
			}
		}
	}
	for b := range t.boxAt {
		t.boxAt[b] = boxRef{out: -1}
	}
	for _, g := range t.groups {
		for _, h := range g {
			if ts := &t.trees[h]; ts.out >= 0 && ts.OwnsBoxes {
				for n, st := range ts.Path {
					if t.boxAt[st.Box].out < 0 {
						t.boxAt[st.Box] = boxRef{out: ts.out, step: n}
					}
				}
			}
		}
	}
}

// appendPath appends a path's flow journey, of that Apdex threshold and
// timeout, and its output to the input, each step a class with its costs,
// the writing classes listed; it gives the journey's place.
// @spec-link [[specification_flow_call_classes_from_journeys]]
func (t *Traffic) appendPath(apdexT, timeout float64, path []PathStep) int {
	out := len(t.in.Journeys)
	fj := flow.Journey{ApdexT: apdexT, Timeout: timeout, Path: make([]flow.Class, len(path))}
	for n, st := range path {
		fj.Path[n] = t.class(st, n)
		if st.WritesKB > 0 {
			t.writes = append(t.writes, writeRef{j: out, k: n, box: st.Box, kb: st.WritesKB})
			t.writeBox[st.Box] = true
		}
	}
	t.in.Journeys = append(t.in.Journeys, fj)
	t.outs = append(t.outs, flow.Output{Boxes: make([]flow.BoxOutput, len(path))})
	return out
}

// class is a path step's flow class at its place n on the path.
// @spec-link [[specification_flow_call_classes_from_journeys]]
func (t *Traffic) class(st PathStep, n int) flow.Class {
	c := flow.Class{Box: t.inBox[st.Box], CPU: st.CPU, Calls: st.Calls, Back: st.Back,
		IOOps: st.IOOps, IOKB: st.IOKB, Writes: st.WritesKB > 0}
	if st.OwnMem {
		c.MemMB = st.MemMB
	}
	if st.Caller >= 0 && st.Caller != n-1 {
		c.Caller = st.Caller + 1
	}
	return c
}

// Index lays out, once the input is whole, the class index, the back-edge
// classes and the gate trees.
func (t *Traffic) Index() {
	t.indexClasses()
	t.backs, t.gated = t.backs[:0], t.gated[:0]
	for _, g := range t.groups {
		for _, h := range g {
			ts := &t.trees[h]
			if ts.out < 0 {
				continue
			}
			if ts.gate {
				t.gated = append(t.gated, h)
			}
			if ts.back < 0 {
				continue
			}
			for k, st := range ts.Path {
				if st.Back {
					t.backs = append(t.backs, backRef{j: ts.out, k: k, caller: st.Caller, slot: ts.back + k})
				}
			}
		}
	}
}

// indexClasses lays out the class index: per box of the input, its
// classes in the input's journey then step order, so every sum over a
// box's classes adds as the flow's scan did.
// @spec-link [[specification_sim_class_index]]
func (t *Traffic) indexClasses() {
	by := make([][]flow.ClassRef, len(t.in.Boxes))
	for j := range t.in.Journeys {
		for k, c := range t.in.Journeys[j].Path {
			by[c.Box] = append(by[c.Box], flow.ClassRef{J: j, K: k})
		}
	}
	t.in.ByBox = by
}

// SetTick sets the tick the next run is for.
func (t *Traffic) SetTick(tick int64) { t.in.Tick = tick }

// SetActivity sets the activity the flow copies into its outputs.
func (t *Traffic) SetActivity(a float64) { t.in.Activity = a }

// Run fills each box's input, marks the trees' classes when an input of the
// marks moved, then runs the flow over the input, each back-edge class
// given its caller's admitted calls of the previous tick, then keeps this
// tick's for the next, and each gate tree's success.
// @spec-link [[specification_sim_flow_marks]]
// @spec-link [[specification_state_gates_section]]
// @spec-link [[specification_state_back_edges_section]]
func (t *Traffic) Run() error {
	t.fill()
	t.mark()
	if len(t.in.Journeys) == 0 {
		return nil
	}
	for _, r := range t.backs {
		t.in.Journeys[r.j].Path[r.k].Prev = t.vals[r.slot]
	}
	if err := flow.Run(&t.in, t.outs); err != nil {
		return err
	}
	for _, r := range t.backs {
		t.vals[r.slot] = t.outs[r.j].Boxes[r.caller].Admitted
	}
	for _, h := range t.gated {
		ts := &t.trees[h]
		o := &t.outs[ts.out]
		ts.success = success(o.Exposure, o.ErrorRate)
	}
	return nil
}

// fill fills, in place, the entry of each box a class reaches with its
// figures for the run: whether it serves the flow, its current size's
// processors and RAM, its resident memory (BoxReads), its spec's memory per
// call and queue, the backlog carried from the previous tick, and its disk's
// figures, set by disks in that entry.
func (t *Traffic) fill() {
	reads := BoxReadsOf(t)
	for b, k := range t.inBox {
		if k < 0 {
			continue
		}
		serves := t.life.FlowServes(b)
		z, spec := t.fleet.CurrentSize(b), t.fleet.BoxSpec(b)
		fb := &t.in.Boxes[k]
		*fb = flow.Box{
			Serves:         serves,
			VCPUs:          int(z.VCPU),
			RAM:            float64(z.RAMMB),
			BaseMem:        reads.Resident(b),
			MemPerInFlight: float64(spec.MemPerInflightMB),
			MaxQueue:       float64(spec.MaxQueue),
			Backlog:        t.fleet.Backlog(b),
		}
		t.disk.Input(b, t.writeBox[b], fb)
	}
}

// Written hands the last run's writes to the disks, in the input's order:
// the KB each writing class's admitted calls wrote at its box.
func (t *Traffic) Written() {
	for _, r := range t.writes {
		t.disk.AddWritten(r.box, t.outs[r.j].Boxes[r.k].Admitted*r.kb)
	}
}

// success is s_g(t): 1 − err when the journey had arrivals, else 1.
func success(exposure bool, errorRate float64) float64 {
	if exposure {
		return 1 - errorRate
	}
	return 1
}

// unit01 reports v within [0, 1].
func unit01(v float64) bool { return v >= 0 && v <= 1 }
