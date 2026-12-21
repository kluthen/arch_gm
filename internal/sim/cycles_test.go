package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// cycleEdits make the hotels' payments service call back into the
// gateway: the box graph gains the cycle gateway → payments → gateway.
var cycleEdits = []string{
	"{box: db-main-1, cpu_ms: 2, writes_kb: 2}]}",
	"{box: db-main-1, cpu_ms: 2, writes_kb: 2}, {box: api-gateway-1, id: gw-again, from: service-c-1, cpu_ms: 1}]}",
	"    - {from: service-c-1, to: db-main-1}\n",
	"    - {from: service-c-1, to: db-main-1}\n    - {from: service-c-1, to: api-gateway-1}\n",
}

// The hotels' journey in the flow input, and its back edge's step and
// caller's step.
const (
	hotels       = 3
	hotelsBack   = 3
	hotelsCaller = 1
)

// A cycle is laid out in one order, the gateway first as the first
// reached when every box waits on another, with the call back into the
// gateway the one back edge; the back_edges section is present.
//
// @test-link [[specification_sim_box_order]]
// @test-link [[rule_circular_dependencies]]
// @test-link [[specification_state_back_edges_section]]
func TestACycleIsLaidOutWithOneBackEdge(t *testing.T) {
	g := fixtureGame(t, sixBoxes, cycleEdits...)
	want := []string{"api-gateway-1", "service-a-1", "db-auth-1", "service-b-1", "service-c-1", "db-main-1"}
	if got := orderIDs(g); !slices.Equal(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
	if want := (traffic.BackEdge{Journey: hotels, Step: hotelsBack, Caller: hotelsCaller}); len(g.traffic.BackEdges()) != 1 || g.traffic.BackEdges()[0] != want {
		t.Errorf("back edges %+v, want the hotels' call back into the gateway", g.traffic.BackEdges())
	}
	if c := g.traffic.Input().Journeys[hotels].Path[hotelsBack]; !c.Back || c.Box != g.traffic.BoxIndex(boxIndex(t, g, "api-gateway-1")) || c.Caller != hotelsCaller+1 {
		t.Errorf("the back edge's class %+v", c)
	}
	if !slices.Contains(g.optional, backEdgesSection) {
		t.Error("no back_edges section with a cycle")
	}
	if got := g.traffic.Input().ByBox[0]; !slices.Contains(got, flow.ClassRef{J: hotels, K: 0}) || !slices.Contains(got, flow.ClassRef{J: hotels, K: hotelsBack}) {
		t.Errorf("the gateway's classes %v, want both of the hotels'", got)
	}
}

// A cycle runs in one pass a tick: the back edge carries 0 at the first
// tick, then each tick its caller's admitted calls of the tick before.
//
// @test-link [[rule_circular_dependencies]]
// @test-link [[specification_state_back_edges_section]]
func TestACycleRunsInOnePass(t *testing.T) {
	g := fixtureGame(t, sixBoxes, cycleEdits...)
	step(t, g, 1)
	if o := g.traffic.Outputs()[hotels]; !o.Exposure || o.Boxes[hotelsBack].Arrivals != 0 {
		t.Fatalf("first tick: hotels exposure %v, back edge offered %v; want traffic, 0", o.Exposure, o.Boxes[hotelsBack].Arrivals)
	}
	for range 120 {
		prev := g.traffic.Outputs()[hotels].Boxes[hotelsCaller].Admitted
		step(t, g, 1)
		if got := g.traffic.Outputs()[hotels].Boxes[hotelsBack].Arrivals; got != prev {
			t.Fatalf("tick %d: back edge offered %v, want the previous tick's %v", g.Tick()-1, got, prev)
		}
	}
	if g.traffic.Outputs()[hotels].Boxes[hotelsBack].Admitted <= 0 {
		t.Error("the back edge admits nothing")
	}
}

// A cycle's game saved and restored mid-run reaches the same state as one
// that ran through.
//
// @test-link [[specification_state_back_edges_section]]
// @test-link [[specification_state_optional_sections]]
func TestACycleResumesAcrossASave(t *testing.T) {
	g := fixtureGame(t, sixBoxes, cycleEdits...)
	step(t, g, tickAt(5, 14, 0)+17)
	r := restored(t, g)
	if r.backOf(market.SeamOf(&r.market).Seg(2).Journey(0).Tree())[hotelsBack] != g.backOf(market.SeamOf(&g.market).Seg(2).Journey(0).Tree())[hotelsBack] ||
		g.backOf(market.SeamOf(&g.market).Seg(2).Journey(0).Tree())[hotelsBack] <= 0 {
		t.Errorf("restored back edge %v, want %v", r.backOf(market.SeamOf(&r.market).Seg(2).Journey(0).Tree()), g.backOf(market.SeamOf(&g.market).Seg(2).Journey(0).Tree()))
	}
	step(t, g, 3600)
	step(t, r, 3600)
	if r.Hash() != g.Hash() {
		t.Error("the restored game runs apart")
	}
}

// pushesEdits add to the cycle's game an offer whose acceptance starts a
// two-day push to the bakeries, and a background push to the hotels, two
// days long every six hours or so, so that its occurrences overlap.
var pushesEdits = append(slices.Clone(cycleEdits),
	"  actions: [restart, resize]\n", "  actions: [restart, resize, accept_offer, decline_offer]\n",
	"events: []\n", "events:\n"+
		"  - {id: deal, kind: opportunity, timing: {at: \"2027-01-04T01:00:00Z\"}, params: {category: business, title: Deal, "+
		"offer: \"A pilot.\", answer_within: \"3d\", effects: [{kind: start_push, segment: bakeries, prospects: 600, duration: \"2d\"}]}, expect: offered}\n"+
		"  - {id: buzz, kind: marketing_push, target: hotels, timing: {background: {mean_interval: \"6h\"}}, "+
		"params: {prospects: 300, duration: \"2d\"}, expect: felt}\n")

// A game with a gate and a cycle, saved while an offer's push and two
// overlapping occurrences of a background push run, resumes to the
// uninterrupted game's state: each running push's copies of the gates and
// back edges travel in the running list's order, behind its count.
//
// @test-link [[specification_state_gates_section]]
// @test-link [[specification_state_back_edges_section]]
// @test-link [[specification_state_optional_sections]]
func TestRunningPushesResumeAcrossASave(t *testing.T) {
	g := fixtureGame(t, sixBoxes, pushesEdits...)
	if !slices.Contains(g.optional, gatesSection) || !slices.Contains(g.optional, backEdgesSection) {
		t.Fatal("want both the gates and the back_edges sections")
	}
	step(t, g, 3601)
	g.Queue(answer("accept_offer", "deal"))
	step(t, g, 1)
	running := func() (offer, background int) {
		for k := range market.SeamOf(&g.market).PushCount() {
			switch market.SeamOf(&g.market).Push(k).OriginKind() {
			case originOffer:
				offer++
			case market.OriginEvent:
				background++
			}
		}
		return offer, background
	}
	for g.Tick() < 2*86400 {
		if o, b := running(); o == 1 && b >= 2 {
			break
		}
		step(t, g, 60)
	}
	if o, b := running(); o != 1 || b < 2 {
		t.Fatalf("at tick %d: %d offer pushes and %d background pushes running, want 1 and at least 2", g.Tick(), o, b)
	}
	step(t, g, 120) // the latest push's copies off their start values
	r := restored(t, g)
	step(t, g, 6*3600)
	step(t, r, 6*3600)
	if r.Hash() != g.Hash() {
		t.Error("the restored game runs apart")
	}
}
