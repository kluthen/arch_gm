package sim

// Workloads and third parties (MS v0.5 §10): traffic that is not a
// customer journey, its classes sharing the boxes' queues, and the events
// a third party sends that are rejected and lost.
//
// @spec-link [[rule_workloads_beyond_customers]]
// @spec-link [[rule_workload_drivers]]
// @spec-link [[rule_third_party_events_lost_when_rejected]]
// @spec-link [[rule_call_tree_start_points]]
// @spec-link [[specification_sim_class_index]]
// @spec-link [[specification_state_workloads_section]]

import (
	"fmt"
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// workloadThreshold is the Apdex threshold and the timeout the flow is
// given for a workload, which has neither: the flow needs them positive,
// and nothing reads what it computes from them.
const workloadThreshold = 1

// workload is one of the scenario's workloads: its driver, its call tree
// and the third party it comes from.
type workload struct {
	id     string
	driver registry.ArrivalRate
	path   []pathStep
	source int // its third party's index, −1 for internal traffic

	// out is its index in the tick's flow input and outputs. An output,
	// not state.
	out int
	// back is, per step, a back edge's caller's admitted calls of the
	// previous tick, state; nil without a back edge.
	back []float64

	// arr and succ are the current minute's sums of its arrivals, Σ λ_1,
	// and of its successful arrivals, Σ λ_1 · p_admit. State.
	arr, succ float64
	// lastArr and lastSucc are what the last minute's end left of them,
	// behind .rate and .success. An output, not state.
	lastArr, lastSucc float64
}

// thirdParty is one of the scenario's third parties: its events lost, the
// current minute's sum, Σ λ_1 · (1 − p_admit) over its workloads (state),
// and the last minute's, behind .lost (an output).
type thirdParty struct {
	id         string
	lost, last float64
}

// buildWorkloads builds the scenario's third parties, then its workloads
// in file order, each with its driver built from its parameters and its
// tree read as a journey's.
func (g *Game) buildWorkloads() error {
	tps := map[string]int{} // lookup only, never iterated
	for i, tp := range g.sc.Architecture.ThirdParties {
		tps[tp.ID] = i
		g.thirdParties = append(g.thirdParties, thirdParty{id: tp.ID})
	}
	if len(g.sc.Architecture.Workloads) == 0 {
		return nil
	}
	g.segByID = make(map[string]int, len(g.market.segments))
	for i := range g.market.segments {
		g.segByID[g.market.segments[i].ID] = i
	}
	for _, sw := range g.sc.Architecture.Workloads {
		e, err := g.set.WorkloadDrivers.Lookup(sw.Driver.Kind)
		if err != nil {
			return fmt.Errorf("sim: workload %s: %w", sw.ID, err)
		}
		w := workload{id: sw.ID, driver: e.Impl.Arrivals(sw.Driver.Params), source: -1, out: -1}
		if sw.Source != "" {
			k, ok := tps[sw.Source]
			if !ok {
				return fmt.Errorf("sim: workload %s: unknown third party %q", sw.ID, sw.Source)
			}
			w.source = k
		}
		if w.path, err = g.readPath(registry.ReadSteps(sw.Steps)); err != nil {
			return fmt.Errorf("sim: workload %s: %w", sw.ID, err)
		}
		g.workloads = append(g.workloads, w)
	}
	return nil
}

// readPath reads a workload's call tree as buildJourneys reads a
// journey's: each step's box one of the scenario's, its caller an earlier
// step, the first step called once per arrival.
func (g *Game) readPath(steps []registry.JourneyStep) ([]pathStep, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("no step")
	}
	path := make([]pathStep, 0, len(steps))
	for n, st := range steps {
		b, ok := g.fleet.boxByID[st.Box]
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
		path = append(path, stepCosts(pathStep{box: b, cpu: st.CPUms / 1000, calls: calls, caller: st.Caller}, st))
	}
	return path, nil
}

// markWorkloadBackEdges marks each workload's back edges in the boxes'
// order pos, giving a workload with one its slots.
func (g *Game) markWorkloadBackEdges(pos []int) {
	for i := range g.workloads {
		w := &g.workloads[i]
		for n := range w.path {
			st := &w.path[n]
			st.back = n > 0 && pos[st.box] <= pos[w.path[st.caller].box]
			if st.back && w.back == nil {
				w.back = make([]float64, len(w.path))
			}
		}
	}
}

// workloadCaller is the place that makes a workload's step's call: the
// box of the step calling it; outside for a third party's first step;
// for an internal workload's first step none, ok false: its traffic
// starts in its box.
func (w *workload) caller(st pathStep) (from int, ok bool) {
	if st.caller < 0 && w.source < 0 {
		return 0, false
	}
	return callerBox(w.path, st), true
}

// addWorkloadCallers adds each workload's callers to the boxes' callers.
func (g *Game) addWorkloadCallers(callers [][]int) {
	for i := range g.workloads {
		w := &g.workloads[i]
		for _, st := range w.path {
			if c, ok := w.caller(st); ok {
				callers[st.box] = appendNew(callers[st.box], c)
			}
		}
	}
}

// reachWorkloads marks the boxes the workloads' trees reach.
func (g *Game) reachWorkloads(reached []bool) {
	for i := range g.workloads {
		for _, st := range g.workloads[i].path {
			reached[st.box] = true
		}
	}
}

// layoutWorkloads appends each workload's flow journey to the input,
// after the running pushes' copies, in file order.
func (g *Game) layoutWorkloads() {
	for i := range g.workloads {
		w := &g.workloads[i]
		w.out = len(g.in.Journeys)
		g.layoutPath(workloadThreshold, workloadThreshold, w.path)
	}
}

// workloadBoxAt reads a box's own fields from the first workload whose tree
// crosses it, for each box no journey crosses.
func (g *Game) workloadBoxAt() {
	for i := range g.workloads {
		w := &g.workloads[i]
		for n, st := range w.path {
			if g.boxAt[st.box].out < 0 {
				g.boxAt[st.box] = boxRef{out: w.out, step: n}
			}
		}
	}
}

// markWorkloadReach marks each workload class whose call cannot reach its
// box; an internal workload's first step makes no call and is reached. A
// workload not laid out yet (the hardware's first reach, built before the
// layout) has no class to mark.
func (g *Game) markWorkloadReach() {
	for i := range g.workloads {
		w := &g.workloads[i]
		if w.out < 0 {
			continue
		}
		cls := g.in.Journeys[w.out].Path
		for k, st := range w.path {
			from, ok := w.caller(st)
			cls[k].Unreached = ok && !g.hardware.callReaches(from, st.box)
		}
	}
}

// layoutWorkloadBackEdges lists the workloads' back-edge classes, after
// the journeys' and the pushes'.
func (g *Game) layoutWorkloadBackEdges() {
	for i := range g.workloads {
		w := &g.workloads[i]
		if w.back == nil {
			continue
		}
		for k, st := range w.path {
			if st.back {
				g.backs = append(g.backs, backRef{j: w.out, k: k, caller: st.caller, val: &w.back[k]})
			}
		}
	}
}

// gameSegments is what the workload drivers read of the game's segments:
// a segment not active reads 0.
type gameSegments struct{ g *Game }

func (s gameSegments) segment(id string) *segment {
	if i, ok := s.g.segByID[id]; ok && s.g.market.segments[i].active {
		return &s.g.market.segments[i]
	}
	return nil
}

func (s gameSegments) Activity(id string) float64 {
	if seg := s.segment(id); seg != nil {
		return seg.activity
	}
	return 0
}

func (s gameSegments) ActiveCustomers(id string) float64 {
	if seg := s.segment(id); seg != nil {
		return float64(seg.people()) * seg.activity
	}
	return 0
}

// workloadArrivals gives each workload its arrivals of the tick starting
// at now, from its driver, once the segments' activities are read.
func (g *Game) workloadArrivals(now time.Time) {
	segs := gameSegments{g}
	for i := range g.workloads {
		w := &g.workloads[i]
		g.in.Journeys[w.out].Arrivals = w.driver.At(now, segs)
	}
}

// addWorkloadMinute adds the tick to the workloads' and third parties'
// minute sums: each workload's arrivals and its successful arrivals, the
// admitted share end to end; each third party's events not admitted,
// λ_1 · (1 − p_admit), over its workloads in file order.
func (g *Game) addWorkloadMinute(t int64) error {
	for i := range g.workloads {
		w := &g.workloads[i]
		o := &g.outs[w.out]
		w.arr += o.Arrivals
		w.succ += o.Arrivals * o.PAdmit
		if !detmath.IsFinite(w.arr) || !detmath.IsFinite(w.succ) {
			return detmath.CheckFinite(t, flow.Layer, "workload "+w.id+" minute arrivals", w.arr+w.succ)
		}
		if w.source >= 0 {
			tp := &g.thirdParties[w.source]
			tp.lost += o.Arrivals * (1 - o.PAdmit)
			if !detmath.IsFinite(tp.lost) {
				return detmath.CheckFinite(t, flow.Layer, "third party "+tp.id+" minute lost events", tp.lost)
			}
		}
	}
	return nil
}

// workloadsMinute keeps the minute's sums as the last minute's, then
// empties them for the next.
func (g *Game) workloadsMinute() {
	for i := range g.workloads {
		w := &g.workloads[i]
		w.lastArr, w.lastSucc = w.arr, w.succ
		w.arr, w.succ = 0, 0
	}
	for i := range g.thirdParties {
		tp := &g.thirdParties[i]
		tp.last, tp.lost = tp.lost, 0
	}
}

// addWorkloadObservables adds, after every other observable, the
// omniscient-only workload.<id>.rate and .success per workload, then
// third_party.<id>.lost per third party, in scenario order.
func (g *Game) addWorkloadObservables(add func(name string, unit Unit, grant string, kind obsKind, idx, at int)) {
	for i := range g.workloads {
		add("workload."+g.workloads[i].id+".rate", UnitNumber, "", obsWorkloadRate, i, 0)
		add("workload."+g.workloads[i].id+".success", UnitNumber, "", obsWorkloadSuccess, i, 0)
	}
	for i := range g.thirdParties {
		add("third_party."+g.thirdParties[i].id+".lost", UnitNumber, "", obsThirdPartyLost, i, 0)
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
		return floatValue(g.workloads[o.idx].lastArr / secondsPerMinute)
	case obsWorkloadSuccess:
		w := &g.workloads[o.idx]
		if w.lastArr < customers.MinTraffic {
			return Value{}
		}
		return floatValue(w.lastSucc / w.lastArr)
	}
	return floatValue(g.thirdParties[o.idx].last)
}

// encodeWorkloadOutputs writes the last minute's workload and third-party
// sums for EncodeOutputs: nothing in a scenario without either.
func (g *Game) encodeWorkloadOutputs(e *encoder) {
	for i := range g.workloads {
		e.Float(g.workloads[i].lastArr)
		e.Float(g.workloads[i].lastSucc)
	}
	for i := range g.thirdParties {
		e.Float(g.thirdParties[i].last)
	}
}

// decodeWorkloadOutputs reads what encodeWorkloadOutputs writes.
func (g *Game) decodeWorkloadOutputs(d *decoder) {
	for i := range g.workloads {
		g.workloads[i].lastArr = d.Float()
		g.workloads[i].lastSucc = d.Float()
	}
	for i := range g.thirdParties {
		g.thirdParties[i].last = d.Float()
	}
}

// workloadsSection is the workloads' optional state section, present when
// the scenario has a workload or a third party: per workload in scenario
// order its current minute's arrivals and successful arrivals, then per
// third party its current minute's lost events. The scenario fixes the
// counts, so nothing is prefixed.
var workloadsSection = &optionalSection{
	name: "workloads",
	present: func(s *scenario.Scenario) bool {
		return len(s.Architecture.Workloads) > 0 || len(s.Architecture.ThirdParties) > 0
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.workloads {
			e.Float(g.workloads[i].arr)
			e.Float(g.workloads[i].succ)
		}
		for i := range g.thirdParties {
			e.Float(g.thirdParties[i].lost)
		}
	},
	decode: func(g *Game, d *decoder) {
		read := func(what string) float64 {
			v := d.Float()
			if d.Err() == nil && (!(v >= 0) || math.IsInf(v, 1)) {
				d.Fail("%s %v: must be finite and non-negative", what, v)
			}
			return v
		}
		for i := range g.workloads {
			w := &g.workloads[i]
			w.arr = read("workload " + w.id + "'s minute arrivals")
			w.succ = read("workload " + w.id + "'s minute successful arrivals")
		}
		for i := range g.thirdParties {
			tp := &g.thirdParties[i]
			tp.lost = read("third party " + tp.id + "'s minute lost events")
		}
	},
}
