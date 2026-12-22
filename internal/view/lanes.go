package view

// The lanes (MS v0.5 §21.1, §21.5): each traffic source's traffic along
// its call tree. The player view names each lane, its source and its
// route, and no number; the omniscient stream adds, per call, the calls
// offered and admitted each minute, a display feed and not an observable.
//

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The kinds of a lane's source.
const (
	SourceSegment    = "segment"     // a customer segment's journey
	SourceInternal   = "internal"    // a workload with no source
	SourceThirdParty = "third_party" // a workload its third party sends
)

// Lane is one traffic source's traffic along its call tree, as the player
// sees it without monitoring: its source, its name and its route, and no
// number. A segment has a lane per journey; a workload, its own.
// @spec-link [[rule_lanes_exist_without_monitoring]]
// @spec-link [[rule_dots_decorative_until_monitored]]
type Lane struct {
	Source LaneSource `json:"source"`
	// Journey is a segment's journey's id, left out for a segment's
	// single journey; Workload a workload's id, left out for a segment.
	Journey  string `json:"journey,omitempty"`
	Workload string `json:"workload,omitempty"`
	// Label is the journey's or the workload's label, left out for a
	// segment's single journey, which its segment's label names.
	Label string `json:"label,omitempty"`
	// Route is each call of the tree, in call order.
	Route []RouteCall `json:"route"`
	// Monitored is whether a sensor gives the lane's figures: false, its
	// dots decorative.
	Monitored bool `json:"monitored"`
}

// LaneSource is a lane's source: its kind, its id (the segment's, the
// workload's for internal traffic, the third party's) and its label.
type LaneSource struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

// RouteCall is one call of a lane's route: its step's id in the tree, the
// box it calls, the other end of the line it crosses (the calling box, or
// for the tree's first call the segment or third party it comes from; left
// out for internal traffic's first step, which makes no call) and its
// depth in the tree, 0 for the first.
type RouteCall struct {
	Step  string `json:"step"`
	Box   string `json:"box"`
	From  string `json:"from,omitempty"`
	Depth int    `json:"depth"`
}

// ThirdParty is a third party outside the service, as the player sees it:
// its id and label, none of its lost events.
type ThirdParty struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// LaneCall is one entry of the omniscient lanes block: one call (one lane
// on one line), keyed by its source's kind and id, its journey (the
// workload's id for a workload; left out for a segment's single journey),
// its step's id and the line's two ends, with the calls per second offered
// to its box and admitted there, as the last minute's means; null before
// the stream's first minute ends.
type LaneCall struct {
	SourceKind string   `json:"source_kind"`
	Source     string   `json:"source"`
	Journey    string   `json:"journey,omitempty"`
	Step       string   `json:"step"`
	From       string   `json:"from,omitempty"`
	To         string   `json:"to"`
	Offered    *float64 `json:"offered"`
	Admitted   *float64 `json:"admitted"`
}

// lanes are the lanes view v shows of game g, played from scenario sc:
// each segment's journeys in scenario then file order (the player view
// leaves out a segment not active), then the workloads in file order.
// @spec-link [[specification_v05_view_documents]]
// @spec-link [[rule_lanes_exist_without_monitoring]]
func lanes(g *sim.Game, sc *scenario.Scenario, v View) []Lane {
	var out []Lane
	segments := g.Segments()
	for i, s := range sc.Customers.Segments {
		if v == Player && !segments[i].Active {
			continue
		}
		src := LaneSource{Kind: SourceSegment, ID: s.ID, Label: s.Label}
		for _, j := range sc.SegmentJourneys(i) {
			out = append(out, Lane{Source: src, Journey: j.ID, Label: j.Label, Route: route(j.Steps, s.ID)})
		}
	}
	for _, w := range sc.Architecture.Workloads {
		src, from := workloadSource(sc, w)
		out = append(out, Lane{Source: src, Workload: w.ID, Label: w.Label, Route: route(registry.ReadSteps(w.Steps), from)})
	}
	return out
}

// workloadSource is workload w's lane source, and the node its first call
// comes from: its third party, or for internal traffic the workload
// itself and none.
// @spec-link [[rule_workloads_beyond_customers]]
func workloadSource(sc *scenario.Scenario, w scenario.Workload) (LaneSource, string) {
	for _, tp := range sc.Architecture.ThirdParties {
		if tp.ID == w.Source {
			return LaneSource{Kind: SourceThirdParty, ID: tp.ID, Label: tp.Label}, tp.ID
		}
	}
	return LaneSource{Kind: SourceInternal, ID: w.ID, Label: w.Label}, ""
}

// route is a call tree's calls in call order, the first coming from the
// node from (none for internal traffic).
func route(steps []registry.JourneyStep, from string) []RouteCall {
	out := make([]RouteCall, len(steps))
	for n, st := range steps {
		out[n] = RouteCall{Step: st.ID, Box: st.Box, From: from}
		if st.Caller >= 0 {
			out[n].From, out[n].Depth = steps[st.Caller].Box, out[st.Caller].Depth+1
		}
	}
	return out
}

// thirdParties are the scenario's third parties, in file order.
// @spec-link [[specification_v05_view_documents]]
func thirdParties(sc *scenario.Scenario) []ThirdParty {
	var out []ThirdParty
	for _, tp := range sc.Architecture.ThirdParties {
		out = append(out, ThirdParty{ID: tp.ID, Label: tp.Label})
	}
	return out
}

// LaneCalls are the omniscient lanes block's entries of game g, played
// from scenario sc, without their figures: one per call of the scenario's
// call trees, in sim.Game.CallCount's order (every segment's journeys, a
// segment not active included, then the workloads). Nil for a scenario
// without more boxes, whose stream carries no lanes block.
// @spec-link [[specification_omniscient_lanes_block]]
func LaneCalls(g *sim.Game, sc *scenario.Scenario) []LaneCall {
	if !moreBoxes(g, sc) {
		return nil
	}
	var out []LaneCall
	for i, s := range sc.Customers.Segments {
		for _, j := range sc.SegmentJourneys(i) {
			out = appendCalls(out, SourceSegment, s.ID, j.ID, route(j.Steps, s.ID))
		}
	}
	for _, w := range sc.Architecture.Workloads {
		src, from := workloadSource(sc, w)
		out = appendCalls(out, src.Kind, src.ID, w.ID, route(registry.ReadSteps(w.Steps), from))
	}
	if len(out) != g.CallCount() {
		panic(fmt.Sprintf("view: %d calls in the scenario's trees, %d in the game's", len(out), g.CallCount()))
	}
	return out
}

func appendCalls(out []LaneCall, kind, source, journey string, r []RouteCall) []LaneCall {
	for _, c := range r {
		out = append(out, LaneCall{SourceKind: kind, Source: source, Journey: journey, Step: c.Step, From: c.From, To: c.Box})
	}
	return out
}

// moreBoxes tells whether scenario sc uses part one of v0.5's map (MS v0.5
// §6 to §11): third parties or workloads, a box holding data or object
// storage, a journey requiring another, or a call tree no v0.4 map could
// write (a step named, calling from an earlier step than the one before
// it, or with a cost beyond CPU). A map using none keeps its stream as it
// was.
// @spec-link [[specification_omniscient_lanes_block]]
func moreBoxes(g *sim.Game, sc *scenario.Scenario) bool {
	a := sc.Architecture
	if len(a.ThirdParties) > 0 || len(a.Workloads) > 0 || sc.Requires() {
		return true
	}
	for i, b := range a.Boxes {
		if b.Data != nil || !g.BoxProfile(i).CPU { // object storage has no processor
			return true
		}
	}
	for _, tree := range sc.CallTrees() {
		for n, st := range tree {
			if st.ID != st.Box || st.Caller != n-1 || st.IOOps > 0 || st.WritesKB > 0 || st.OwnMem {
				return true
			}
		}
	}
	return false
}

// diskOf adds to box, box i of game g and data the data its scenario
// declares on it (nil for none), what v0.5 shows of its disk: its disk
// gauge as read, with its capacity, on a box that has one; the data it
// holds, by name.
//
// @spec-link [[rule_disk_gauge_host_metric]]
// @spec-link [[rule_data_named_apart_from_box]]
// @spec-link [[specification_v05_view_documents]]
func diskOf(box *Box, g *sim.Game, i int, data *scenario.Data, read func(int) sim.Value) {
	if k, ok := g.Lookup(box.ID + "." + sim.DiskMetric); ok {
		box.Metrics[sim.DiskMetric] = nil
		if val := read(k); val.Data {
			n := val.Int
			box.Metrics[sim.DiskMetric] = &n
		}
		if c, bounded := g.DiskCapacityGB(i); bounded {
			gb := int64(c)
			box.CapacityGB = &gb
		}
	}
	if data != nil {
		label := data.Label
		if label == "" {
			label = data.ID
		}
		box.Data = []BoxData{{ID: data.ID, Name: "data." + data.ID, Label: label, Targets: targetsOf(data)}}
	}
}
