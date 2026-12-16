package sim

// The flow's plan (MS v0.5.2 §7.2): every source of load describes each of
// its call trees once and gets a handle; traffic holds, per tree, all of
// the flow's working values (its place in the input, its gate's shared
// success, its back-edge values) and the input and outputs themselves.
//
// @spec-link [[specification_sim_traffic_plan]]
// @spec-link [[specification_sim_flow_marks]]
// @spec-link [[specification_flow_call_classes_from_journeys]]
// @spec-link [[specification_sim_class_index]]
// @spec-link [[specification_state_gates_section]]
// @spec-link [[specification_state_back_edges_section]]
// @spec-link [[rule_journey_requires_another]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
)

// handle names one call tree of the plan, from Add on.
type handle int

// group is one source's trees: sim registers the groups at build in a fixed
// order, the order of the layout, of the classes' summation and of the saved
// sections; inside a group the trees keep their source's order.
type group int

// callTree is what a source describes of one call tree: the Apdex threshold
// and the timeout the flow is given, its path, whether its classes give the
// boxes it crosses their own fields (backlog, I/O backlog, memory kill) when
// no earlier tree's does, whether its first step makes no call, its
// traffic starting in its box (an internal workload's), and whether its
// classes are never marked, its source settling itself whether its way
// holds.
type callTree struct {
	apdexT, timeout float64
	path            []pathStep
	ownsBoxes       bool
	inside          bool
	unmarked        bool
}

// treeState is one tree of the plan: its description and its values.
type treeState struct {
	callTree
	group group
	// on says the tree is laid out (a segment's while it is active);
	// removed, that Remove took it out.
	on, removed bool
	// requires is the tree whose success gates its arrivals, −1 for none;
	// gate says a tree requires it, its success then kept after each run.
	requires handle
	gate     bool
	// out is its place in the input and the outputs, −1 when not laid out.
	out int
	// success is its gate's shared success of the previous tick, 1 at Add.
	success float64
	// back is the offset of its back-edge slots in vals, one per step, −1
	// without a back edge.
	back int
}

// traffic is the flow's plan: the trees by group, their values, and the
// flow's input and outputs laid out from them.
type traffic struct {
	trees  []treeState
	groups [][]handle
	// vals are the back edges' values, a caller's admitted calls of the
	// previous tick per back-edge step; a removed tree's slots are never
	// given to another.
	vals []float64
	// layout is the scenario's layout, kept at Build: the back edges of
	// each tree added are marked on its copy of the path from it. stale
	// says a tree was added, removed or switched on or off since the last
	// layout.
	layout layoutOf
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
	gated    []handle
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
func (t *traffic) Build(l *layoutOf, n int, fleet *boxes.Fleet, life *boxlife.Boxlife, disk *disks.Disks) {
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
func (t *traffic) Group() group {
	t.groups = append(t.groups, nil)
	return group(len(t.groups) - 1)
}

// Add describes a tree at the end of group g and gives its handle (Insert).
func (t *traffic) Add(g group, c callTree) handle { return t.Insert(g, len(t.groups[g]), c) }

// Insert describes a tree at place at of group g, the group's trees from
// there on after it, and gives its handle: on, not laid out, its gate's
// success 1, its back-edge values 0. The tree keeps a copy of c's path,
// each step's back edge marked on it from the layout kept at Build: the
// source's path is never written.
func (t *traffic) Insert(g group, at int, c callTree) handle {
	h := handle(len(t.trees))
	path := make([]pathStep, len(c.path))
	copy(path, c.path)
	for n := range path {
		path[n].back = t.layout.backEdge(path, n)
	}
	c.path = path
	ts := treeState{callTree: c, group: g, on: true, requires: -1, out: -1, success: 1, back: -1}
	for _, st := range c.path {
		if st.back {
			ts.back = len(t.vals)
			t.vals = append(t.vals, make([]float64, len(c.path))...)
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
func (t *traffic) Require(h, of handle) {
	t.trees[h].requires = of
	t.trees[of].gate = true
}

// Remove takes tree h out of its group, the others keeping their order; a
// handle already removed is a bug. Its back-edge slots are not reused.
func (t *traffic) Remove(h handle) {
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
func (t *traffic) SetOn(h handle, on bool) {
	if ts := &t.trees[h]; ts.on != on {
		ts.on, t.stale = on, true
	}
}

// NeedsLayout tells whether a tree was added, removed or switched on or off
// since the last layout.
func (t *traffic) NeedsLayout() bool { return t.stale }

// Ask gives tree h's demand d for the tick, straight into the input at its
// place: without a requirement d itself; with one, d times the share its
// required trees succeeded with the previous tick, through the chain. It
// returns the demand blocked, 0 without a requirement.
func (t *traffic) Ask(h handle, d float64) (blocked float64) {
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
func (t *traffic) share(r handle) float64 {
	m := 1.0
	for ; r >= 0; r = t.trees[r].requires {
		m *= t.trees[r].success
	}
	return m
}

// Result is tree h's output of the last run, nil when it is not laid out.
func (t *traffic) Result(h handle) *flow.Output {
	if out := t.trees[h].out; out >= 0 {
		return &t.outs[out]
	}
	return nil
}

// Outputs are the last run's outputs, in the input's order.
func (t *traffic) Outputs() []flow.Output { return t.outs }

// Classes are tree h's classes in the input, nil when it is not laid out.
func (t *traffic) Classes(h handle) []flow.Class {
	if out := t.trees[h].out; out >= 0 {
		return t.in.Journeys[out].Path
	}
	return nil
}

// BoxIndex is box b's index among the input's boxes, −1 when no class
// reaches it.
func (t *traffic) BoxIndex(b int) int { return t.inBox[b] }

// BoxInput is box b's input to the last run, a value, and whether a class
// reaches it.
func (t *traffic) BoxInput(b int) (flow.Box, bool) {
	if k := t.inBox[b]; k >= 0 {
		return t.in.Boxes[k], true
	}
	return flow.Box{}, false
}

// BoxOut is box b's own fields in the last run's outputs, read from the
// first output whose path crosses it; nil when it carries no class.
func (t *traffic) BoxOut(b int) *flow.BoxOutput {
	if ref := t.boxAt[b]; ref.out >= 0 {
		return &t.outs[ref.out].Boxes[ref.step]
	}
	return nil
}

// Reach marks the boxes the trees laid out reach.
func (t *traffic) Reach(reached []bool) {
	for _, g := range t.groups {
		for _, h := range g {
			if ts := &t.trees[h]; ts.on {
				for _, st := range ts.path {
					reached[st.box] = true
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
func (t *traffic) Layout(reached []bool) {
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
				ts.out = t.appendPath(ts.apdexT, ts.timeout, ts.path)
			}
		}
	}
	for b := range t.boxAt {
		t.boxAt[b] = boxRef{out: -1}
	}
	for _, g := range t.groups {
		for _, h := range g {
			if ts := &t.trees[h]; ts.out >= 0 && ts.ownsBoxes {
				for n, st := range ts.path {
					if t.boxAt[st.box].out < 0 {
						t.boxAt[st.box] = boxRef{out: ts.out, step: n}
					}
				}
			}
		}
	}
}

// appendPath appends a path's flow journey, of that Apdex threshold and
// timeout, and its output to the input, each step a class with its costs,
// the writing classes listed; it gives the journey's place.
func (t *traffic) appendPath(apdexT, timeout float64, path []pathStep) int {
	out := len(t.in.Journeys)
	fj := flow.Journey{ApdexT: apdexT, Timeout: timeout, Path: make([]flow.Class, len(path))}
	for n, st := range path {
		fj.Path[n] = t.class(st, n)
		if st.writesKB > 0 {
			t.writes = append(t.writes, writeRef{j: out, k: n, box: st.box, kb: st.writesKB})
			t.writeBox[st.box] = true
		}
	}
	t.in.Journeys = append(t.in.Journeys, fj)
	t.outs = append(t.outs, flow.Output{Boxes: make([]flow.BoxOutput, len(path))})
	return out
}

// class is a path step's flow class at its place n on the path.
func (t *traffic) class(st pathStep, n int) flow.Class {
	c := flow.Class{Box: t.inBox[st.box], CPU: st.cpu, Calls: st.calls, Back: st.back,
		IOOps: st.ioOps, IOKB: st.ioKB, Writes: st.writesKB > 0}
	if st.ownMem {
		c.MemMB = st.memMB
	}
	if st.caller >= 0 && st.caller != n-1 {
		c.Caller = st.caller + 1
	}
	return c
}

// Index lays out, once the input is whole, the class index, the back-edge
// classes and the gate trees.
func (t *traffic) Index() {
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
			for k, st := range ts.path {
				if st.back {
					t.backs = append(t.backs, backRef{j: ts.out, k: k, caller: st.caller, slot: ts.back + k})
				}
			}
		}
	}
}

// indexClasses lays out the class index: per box of the input, its
// classes in the input's journey then step order, so every sum over a
// box's classes adds as the flow's scan did.
func (t *traffic) indexClasses() {
	by := make([][]flow.ClassRef, len(t.in.Boxes))
	for j := range t.in.Journeys {
		for k, c := range t.in.Journeys[j].Path {
			by[c.Box] = append(by[c.Box], flow.ClassRef{J: j, K: k})
		}
	}
	t.in.ByBox = by
}

// SetTick sets the tick the next run is for.
func (t *traffic) SetTick(tick int64) { t.in.Tick = tick }

// SetActivity sets the activity the flow copies into its outputs.
func (t *traffic) SetActivity(a float64) { t.in.Activity = a }

// Run fills each box's input, marks the trees' classes when an input of the
// marks moved, then runs the flow over the input, each back-edge class
// given its caller's admitted calls of the previous tick, then keeps this
// tick's for the next, and each gate tree's success.
func (t *traffic) Run() error {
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
// processors and RAM, its spec's memory and queue, the backlog carried from
// the previous tick, and its disk's figures, set by disks in that entry.
func (t *traffic) fill() {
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
			BaseMem:        float64(spec.BaseMemMB),
			MemPerInFlight: float64(spec.MemPerInflightMB),
			MaxQueue:       float64(spec.MaxQueue),
			Backlog:        t.fleet.Backlog(b),
		}
		t.disk.Input(b, t.writeBox[b], fb)
	}
}

// Written hands the last run's writes to the disks, in the input's order:
// the KB each writing class's admitted calls wrote at its box.
func (t *traffic) Written() {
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

// The marks (MS v0.5.2 §7.1): which calls cannot reach their box and which
// classes read lost data, computed once, just before the run, when one of
// their inputs moved, and by traffic alone.

// siteMarks is what the marks ask of the site: whether a call from a place
// (outside for a tree's first step) reaches a box, and the revision of
// what that answer reads.
type siteMarks interface {
	Rev() uint64
	CallReaches(from, to int) bool
}

// lifeMarks is what the marks ask of the boxes' life: whether a box is
// restoring, and the revision of what that answer reads.
type lifeMarks interface {
	Rev() uint64
	Restoring(i int) bool
}

// marks is what the trees' classes are marked from: the site, nil when no
// call is checked for reach; the boxes' life, nil when no restoring box
// fails a call; each box's share of its data lost, as durability tells it;
// the revisions last marked at, and whether a layout or a lost share moved
// since.
type marks struct {
	site             siteMarks
	life             lifeMarks
	lost             []float64
	siteRev, lifeRev uint64
	stale            bool
}

// MarkFrom sets what the marks read: the site s, nil when no call is
// checked for reach (a game without hardware); the boxes' life l, nil when
// no box can be restoring for the marks (neither hardware nor backups).
func (t *traffic) MarkFrom(s siteMarks, l lifeMarks) {
	t.marks.site, t.marks.life, t.marks.stale = s, l, true
}

// SetLost is durability telling the share of box b's data that is lost; the
// next run marks again when it moved.
func (t *traffic) SetLost(b int, share float64) {
	if t.marks.lost[b] != share {
		t.marks.lost[b], t.marks.stale = share, true
	}
}

// mark marks every laid-out tree's classes, when the classes are new, a
// lost share moved, or the site's or the boxes' life's revision moved
// since the last marking: a call unreached when its box is restoring or
// its caller cannot reach it, a class's lost share its box's.
func (t *traffic) mark() {
	m := &t.marks
	var siteRev, lifeRev uint64
	if m.site != nil {
		siteRev = m.site.Rev()
	}
	if m.life != nil {
		lifeRev = m.life.Rev()
	}
	if !m.stale && siteRev == m.siteRev && lifeRev == m.lifeRev {
		return
	}
	m.stale, m.siteRev, m.lifeRev = false, siteRev, lifeRev
	for _, g := range t.groups {
		for _, h := range g {
			if ts := &t.trees[h]; ts.out >= 0 && !ts.unmarked {
				m.tree(ts, t.in.Journeys[ts.out].Path)
			}
		}
	}
}

// tree marks tree ts's classes cls.
func (m *marks) tree(ts *treeState, cls []flow.Class) {
	for k, st := range ts.path {
		cls[k].Unreached = m.unreached(ts, st)
		cls[k].Lost = m.lost[st.box]
	}
}

// unreached tells whether step st of tree ts fails before its box: the box
// is restoring, serving only the restore's classes; or its call, if it
// makes one, cannot reach the box.
func (m *marks) unreached(ts *treeState, st pathStep) bool {
	if m.life != nil && m.life.Restoring(st.box) {
		return true
	}
	if m.site == nil || (st.caller < 0 && ts.inside) {
		return false
	}
	return !m.site.CallReaches(callerBox(ts.path, st), st.box)
}
