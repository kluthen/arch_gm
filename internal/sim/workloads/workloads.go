// Package workloads holds the load no customer journey produces: the
// scenario's workloads and third parties, their drivers, call trees, minute
// sums and the events a third party sends that are rejected and lost.
package workloads

// Workloads and third parties (MS v0.5 §10): traffic that is not a
// customer journey, its classes sharing the boxes' queues, and the events
// a third party sends that are rejected and lost.
//
// @spec-link [[rule_workload_drivers]]
// @spec-link [[rule_call_tree_start_points]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// Workload is one of the scenario's workloads: its driver, its call tree
// and the third party it comes from.
type Workload struct {
	id     string
	driver registry.ArrivalRate
	path   []traffic.PathStep
	source int // its third party's index, −1 for internal traffic

	// tree is its call tree's handle in the flow's plan (traffic), which
	// holds its place in the input and its back edges' values.
	tree traffic.Handle

	// arr and succ are the current minute's sums of its arrivals, Σ λ_1,
	// and of its successful arrivals, Σ λ_1 · p_admit. State.
	arr, succ float64
	// lastArr and lastSucc are what the last minute's end left of them,
	// behind the rate and the success. An output, not state.
	lastArr, lastSucc float64
}

// ThirdParty is one of the scenario's third parties: its events lost, the
// current minute's sum, Σ λ_1 · (1 − p_admit) over its workloads (state),
// and the last minute's, behind Last (an output).
type ThirdParty struct {
	id         string
	lost, last float64
}

// Segments is what the workload drivers read of the game's segments, by the
// segment's index in the scenario: a segment not active reads 0. Defined
// here, its consumer; the coordinator implements it.
// @spec-link [[specification_sim_workloads_api]]
type Segments interface {
	Activity(i int) float64
	ActiveCustomers(i int) float64
}

// Workloads are the scenario's workloads, in file order, and its third
// parties.
type Workloads struct {
	ws  []Workload
	tps []ThirdParty
	// segByID is each segment's index by id, for the drivers, which ask by
	// id; nil without a workload. reads is what they are handed.
	segByID map[string]int
	reads   *segmentReads
}

// segmentReads answers the drivers' reads (registry.SegmentReads) through
// the segments' index by id.
type segmentReads struct {
	byID map[string]int
	segs Segments
}

func (r *segmentReads) Activity(id string) float64 {
	if i, ok := r.byID[id]; ok {
		return r.segs.Activity(i)
	}
	return 0
}

func (r *segmentReads) ActiveCustomers(id string) float64 {
	if i, ok := r.byID[id]; ok {
		return r.segs.ActiveCustomers(i)
	}
	return 0
}

// Len is the number of workloads.
func (w *Workloads) Len() int { return len(w.ws) }

// Workload is workload i, in file order.
func (w *Workloads) Workload(i int) *Workload { return &w.ws[i] }

// ThirdPartyLen is the number of third parties.
func (w *Workloads) ThirdPartyLen() int { return len(w.tps) }

// ThirdParty is third party i, in scenario order.
func (w *Workloads) ThirdParty(i int) *ThirdParty { return &w.tps[i] }

// Build builds the scenario's third parties, then its workloads in file
// order, each with its driver built from its parameters and its tree read as
// a journey's, a step's box found by boxIndex. segIDs are the segments' ids
// in scenario order.
func (w *Workloads) Build(sc *scenario.Scenario, set *registry.Set, boxIndex func(id string) (int, bool), segIDs []string) error {
	tps := map[string]int{} // lookup only, never iterated
	for i, tp := range sc.Architecture.ThirdParties {
		tps[tp.ID] = i
		w.tps = append(w.tps, ThirdParty{id: tp.ID})
	}
	if len(sc.Architecture.Workloads) == 0 {
		return nil
	}
	w.segByID = make(map[string]int, len(segIDs))
	for i, id := range segIDs {
		w.segByID[id] = i
	}
	w.reads = &segmentReads{byID: w.segByID}
	for _, sw := range sc.Architecture.Workloads {
		e, err := set.WorkloadDrivers.Lookup(sw.Driver.Kind)
		if err != nil {
			return fmt.Errorf("sim: workload %s: %w", sw.ID, err)
		}
		wl := Workload{id: sw.ID, driver: e.Impl.Arrivals(sw.Driver.Params), source: -1}
		if sw.Source != "" {
			k, ok := tps[sw.Source]
			if !ok {
				return fmt.Errorf("sim: workload %s: unknown third party %q", sw.ID, sw.Source)
			}
			wl.source = k
		}
		if wl.path, err = readPath(registry.ReadSteps(sw.Steps), boxIndex); err != nil {
			return fmt.Errorf("sim: workload %s: %w", sw.ID, err)
		}
		w.ws = append(w.ws, wl)
	}
	return nil
}

// readPath reads a workload's call tree as a journey's is read: each step's
// box one of the scenario's, its caller an earlier step, the first step
// called once per arrival.
func readPath(steps []registry.JourneyStep, boxIndex func(id string) (int, bool)) ([]traffic.PathStep, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("no step")
	}
	path := make([]traffic.PathStep, 0, len(steps))
	for n, st := range steps {
		b, ok := boxIndex(st.Box)
		if !ok {
			return nil, fmt.Errorf("step %d: unknown box %q", n+1, st.Box)
		}
		if st.Caller >= n || (n > 0 && st.Caller < 0) {
			return nil, fmt.Errorf("step %d: caller %d is not an earlier step", n+1, st.Caller+1)
		}
		calls := float64(st.Calls)
		if n == 0 {
			calls = 1
		}
		path = append(path, traffic.StepCosts(traffic.PathStep{Box: b, CPU: st.CPUms / 1000, Calls: calls, Caller: st.Caller}, st))
	}
	return path, nil
}

// AddTrees describes each workload's tree in group g of tr, in file order:
// an internal workload's first step makes no call.
// @spec-link [[rule_workloads_beyond_customers]]
// @spec-link [[specification_sim_class_index]]
func (w *Workloads) AddTrees(tr *traffic.Traffic, g traffic.Group) {
	for i := range w.ws {
		wl := &w.ws[i]
		wl.tree = tr.Add(g, traffic.CallTree{ApdexT: traffic.WorkloadThreshold, Timeout: traffic.WorkloadThreshold, Path: wl.path,
			OwnsBoxes: true, Inside: wl.source < 0})
	}
}

// caller is the place that makes a workload's step's call: the box of the
// step calling it; outside for a third party's first step; for an internal
// workload's first step none, ok false: its traffic starts in its box.
func (w *Workload) caller(st traffic.PathStep) (from int, ok bool) {
	if st.Caller < 0 && w.source < 0 {
		return 0, false
	}
	return traffic.CallerBox(w.path, st), true
}

// EachCaller calls add(box, from) for each step of each workload that is
// called from a place: the boxes' callers the site's reach is planned from.
func (w *Workloads) EachCaller(add func(box, from int)) {
	for i := range w.ws {
		wl := &w.ws[i]
		for _, st := range wl.path {
			if c, ok := wl.caller(st); ok {
				add(st.Box, c)
			}
		}
	}
}

// Arrivals gives each workload its arrivals of the tick starting at now,
// asked of tr, from its driver, once the segments' activities are read.
// @spec-link [[specification_sim_workloads_api]]
func (w *Workloads) Arrivals(now time.Time, tr *traffic.Traffic, segs Segments) {
	if len(w.ws) == 0 {
		return
	}
	w.reads.segs = segs
	for i := range w.ws {
		wl := &w.ws[i]
		tr.Ask(wl.tree, wl.driver.At(now, w.reads))
	}
	w.reads.segs = nil
}

// AddMinute adds the tick t to the workloads' and third parties' minute
// sums from tr's results: each workload's arrivals and its successful
// arrivals, the admitted share end to end; each third party's events not
// admitted, λ_1 · (1 − p_admit), over its workloads in file order.
// @spec-link [[rule_third_party_events_lost_when_rejected]]
func (w *Workloads) AddMinute(t int64, tr *traffic.Traffic) error {
	for i := range w.ws {
		wl := &w.ws[i]
		o := tr.Result(wl.tree)
		wl.arr += o.Arrivals
		wl.succ += o.Arrivals * o.PAdmit
		if !detmath.IsFinite(wl.arr) || !detmath.IsFinite(wl.succ) {
			return detmath.CheckFinite(t, flow.Layer, "workload "+wl.id+" minute arrivals", wl.arr+wl.succ)
		}
		if wl.source >= 0 {
			tp := &w.tps[wl.source]
			tp.lost += o.Arrivals * (1 - o.PAdmit)
			if !detmath.IsFinite(tp.lost) {
				return detmath.CheckFinite(t, flow.Layer, "third party "+tp.id+" minute lost events", tp.lost)
			}
		}
	}
	return nil
}

// Minute keeps the minute's sums as the last minute's, then empties them for
// the next.
func (w *Workloads) Minute() {
	for i := range w.ws {
		wl := &w.ws[i]
		wl.lastArr, wl.lastSucc = wl.arr, wl.succ
		wl.arr, wl.succ = 0, 0
	}
	for i := range w.tps {
		tp := &w.tps[i]
		tp.last, tp.lost = tp.lost, 0
	}
}

// Path is the workload's call tree's path, read only.
func (w *Workload) Path() []traffic.PathStep { return w.path }

// Rate is the last minute's mean arrivals per second.
func (w *Workload) Rate() float64 { return w.lastArr / calendar.SecondsPerMinute }

// Success is the last minute's successful share of its arrivals; false
// without traffic enough in it (no data).
// @spec-link [[rule_workloads_beyond_customers]]
func (w *Workload) Success() (float64, bool) {
	if w.lastArr < customers.MinTraffic {
		return 0, false
	}
	return w.lastSucc / w.lastArr, true
}

// Last is the last minute's events lost.
// @spec-link [[rule_third_party_events_lost_when_rejected]]
func (p *ThirdParty) Last() float64 { return p.last }
