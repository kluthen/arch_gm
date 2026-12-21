package sim

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// sixBoxes is the owner's worked example (MS v0.5 §6): three segments
// enter at an API gateway, which calls three services and the auth
// database; the services share the main database; the bakeries' browse
// requires their login.
const sixBoxes = "../../testdata/scenarios/valid/gateway-six-boxes/scenario.yaml"

// fixtureGame builds the game of a fixture, its text first changed by the
// old → new pairs, each old text there exactly once.
func fixtureGame(t testing.TB, path string, edits ...string) *Game {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for i := 0; i+1 < len(edits); i += 2 {
		if strings.Count(text, edits[i]) != 1 {
			t.Fatalf("the fixture has %q %d times, not once", edits[i], strings.Count(text, edits[i]))
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	set := registries(t)
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	g, err := New(sc, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// orderIDs is the boxes' order, by id.
func orderIDs(g *Game) []string {
	var out []string
	for _, b := range g.traffic.Order() {
		out = append(out, g.fleet.ID(b))
	}
	return out
}

// boxIndex is the scenario index of the box of that id.
func boxIndex(t testing.TB, g *Game, id string) int {
	t.Helper()
	b, ok := g.fleet.Index(id)
	if !ok {
		t.Fatalf("no box %s", id)
	}
	return b
}

// A map of the server and the database lays out as before: the server,
// then the database, the order the boxes are metered in, a chain with no
// back edge.
//
// @test-link [[specification_sim_box_order]]
// @test-link [[rule_more_boxes_changes_nothing_for_old_games]]
func TestOrderOfAChain(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	if got := orderIDs(g); !slices.Equal(got, []string{"app", "db"}) || !slices.Equal(g.traffic.Order(), g.meterOrder) {
		t.Errorf("order %v (metering %v), want app, db", got, g.meterOrder)
	}
	for _, c := range g.traffic.Input().Journeys[0].Path {
		if c.Back || c.Caller != 0 {
			t.Errorf("a chain's class %+v: want no back edge, the caller just before", c)
		}
	}
	if len(g.traffic.BackEdges()) != 0 || slices.Contains(g.optional, backEdgesSection) || slices.Contains(g.optional, gatesSection) {
		t.Error("a chain has back edges, or the back_edges or gates section")
	}
}

// The six boxes lay out callers before callees, ties by first reach: the
// gateway; then the auth service, the first reached the gateway alone
// calls; the auth database once both its callers are placed; invoices,
// payments; the main database after its three callers. Each class names
// its caller in the tree.
//
// @test-link [[specification_sim_box_order]]
// @test-link [[specification_flow_call_tree]]
func TestOrderOfSixBoxes(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	want := []string{"api-gateway-1", "service-a-1", "db-auth-1", "service-b-1", "service-c-1", "db-main-1"}
	if got := orderIDs(g); !slices.Equal(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
	// browse: gateway, auth service, auth database (called by the auth
	// service), invoices (called by the gateway), main database.
	browse := g.traffic.Input().Journeys[g.place(market.SeamOf(&g.market).Seg(0).Journey(1).Tree())].Path
	var callers []int
	for _, c := range browse {
		callers = append(callers, c.Caller)
	}
	if !slices.Equal(callers, []int{0, 0, 0, 1, 0}) {
		t.Errorf("browse's callers %v, want [0 0 0 1 0]", callers)
	}
	if len(g.traffic.BackEdges()) != 0 || slices.Contains(g.optional, backEdgesSection) {
		t.Error("an acyclic map has a back edge or the back_edges section")
	}
}

// The boxes no tree reaches come last, in scenario order; the order is the
// same on every build.
//
// @test-link [[specification_sim_box_order]]
func TestUnreachedBoxesComeLast(t *testing.T) {
	spare := "  boxes:\n    - {id: spare-1, kind: server, label: \"Spare\", size: vm-1}\n" +
		"    - {id: spare-2, kind: server, label: \"Spare too\", size: vm-1}\n"
	sizes := "    db-auth-1: [db-1]\n"
	spareSizes := sizes + "    spare-1: [vm-1]\n    spare-2: [vm-1]\n"
	g := fixtureGame(t, sixBoxes, "  boxes:\n", spare, sizes, spareSizes)
	got := orderIDs(g)
	if !slices.Equal(got[len(got)-2:], []string{"spare-1", "spare-2"}) {
		t.Errorf("order %v, want the spares last in scenario order", got)
	}
	if again := orderIDs(fixtureGame(t, sixBoxes, "  boxes:\n", spare, sizes, spareSizes)); !slices.Equal(again, got) {
		t.Errorf("a second build's order %v, want %v", again, got)
	}
}

// Each box's list holds its classes in journey then step order: the main
// database's are browse's, the cafes', the hotels', then the workloads',
// the nightly batch's and the webhooks'; a box a tree calls twice lists
// both classes; and the flow's results with the index equal its scan's,
// bit for bit, at a busy tick.
//
// @test-link [[specification_sim_class_index]]
// @test-link [[rule_box_used_twice_counts_twice]]
// @test-link [[rule_one_queue_per_box]]
func TestClassIndex(t *testing.T) {
	twice := "{box: db-main-1, cpu_ms: 2, writes_kb: 2}]}"
	g := fixtureGame(t, sixBoxes, twice,
		"{box: db-main-1, cpu_ms: 2, writes_kb: 2}, {box: db-main-1, id: db-again, from: service-c-1, cpu_ms: 1}]}")
	main := g.traffic.BoxIndex(boxIndex(t, g, "db-main-1"))
	want := []flow.ClassRef{{J: 1, K: 4}, {J: 2, K: 2}, {J: 3, K: 2}, {J: 3, K: 3}, {J: 4, K: 0}, {J: 5, K: 2}}
	if got := g.traffic.Input().ByBox[main]; !slices.Equal(got, want) {
		t.Errorf("the main database's classes %v, want %v", got, want)
	}
	step(t, g, tickAt(5, 14, 0))
	scan := *g.traffic.Input()
	scan.ByBox = nil
	outs := make([]flow.Output, len(g.traffic.Outputs()))
	if err := flow.Run(&scan, outs); err != nil {
		t.Fatal(err)
	}
	indexed := make([]flow.Output, len(g.traffic.Outputs()))
	if err := flow.Run(g.traffic.Input(), indexed); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(outs, indexed) {
		t.Error("the flow's results with the class index differ from its scan's")
	}
	if outs[3].Boxes[3].Arrivals <= 0 || outs[3].Boxes[2].Mem != outs[3].Boxes[3].Mem {
		t.Errorf("the hotels' second call at the main database: offered %v, memory %v against %v",
			outs[3].Boxes[3].Arrivals, outs[3].Boxes[3].Mem, outs[3].Boxes[2].Mem)
	}
}

// pushEvent is a marketing push to the bakeries on Tue 5 at 10:00 UTC, an
// hour of arrivals.
const pushEvent = `events:
  - id: push
    kind: marketing_push
    target: bakeries
    timing: {at: "2027-01-05T10:00:00Z"}
    params: {prospects: 600, duration: "1h"}
    expect: felt
`

// A push starting adds its copies of the bakeries' journeys to the lists,
// after every segment's and before the workloads'; ending removes them.
//
// @test-link [[specification_sim_class_index]]
// @test-link [[specification_flow_call_classes_from_journeys]]
func TestClassIndexFollowsAPush(t *testing.T) {
	g := fixtureGame(t, sixBoxes, "events: []\n", pushEvent)
	gw := g.traffic.BoxIndex(boxIndex(t, g, "api-gateway-1"))
	before := slices.Clone(g.traffic.Input().ByBox[gw])
	want := []flow.ClassRef{{J: 0, K: 0}, {J: 1, K: 0}, {J: 2, K: 0}, {J: 3, K: 0}, {J: 5, K: 0}, {J: 6, K: 0}}
	if !slices.Equal(before, want) {
		t.Fatalf("the gateway's classes %v, want the four journeys' then the webhooks' and the health checks' %v", before, want)
	}
	step(t, g, tickAt(5, 10, 0)+1)
	if market.SeamOf(&g.market).PushCount() != 1 {
		t.Fatalf("%d pushes running, want 1", market.SeamOf(&g.market).PushCount())
	}
	want = []flow.ClassRef{{J: 0, K: 0}, {J: 1, K: 0}, {J: 2, K: 0}, {J: 3, K: 0}, {J: 4, K: 0}, {J: 5, K: 0}, {J: 7, K: 0}, {J: 8, K: 0}}
	if got := g.traffic.Input().ByBox[gw]; !slices.Equal(got, want) {
		t.Errorf("the gateway's classes with the push %v, want the push's two copies after the journeys' %v", got, want)
	}
	step(t, g, 3*3600)
	if market.SeamOf(&g.market).PushCount() != 0 || !slices.Equal(g.traffic.Input().ByBox[gw], before) {
		t.Errorf("after the push: %d running, the gateway's classes %v", market.SeamOf(&g.market).PushCount(), g.traffic.Input().ByBox[gw])
	}
}

// The six-box map runs; with the gateway down every journey fails while
// the boxes behind it stay up.
//
// @test-link [[specification_flow_call_tree]]
// @test-link [[rule_failure_follows_call_tree]]
// @test-link [[rule_down_box_fails_every_request]]
func TestSixBoxesRunAndTheGatewayDownFailsEveryJourney(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	step(t, g, tickAt(5, 14, 0))
	journeys := g.place(g.workloads.Workload(0).Tree())
	for k, o := range g.traffic.Outputs()[:journeys] {
		if !o.Exposure || o.ErrorRate >= 1 {
			t.Errorf("journey %d before: exposure %v, error rate %v; want served", k+1, o.Exposure, o.ErrorRate)
		}
	}
	g.forceBoxState(boxIndex(t, g, "api-gateway-1"), registry.BoxDown)
	step(t, g, 1)
	for k, o := range g.traffic.Outputs()[:journeys] {
		if o.Exposure && (o.ErrorRate != 1 || o.Apdex != 0) {
			t.Errorf("journey %d, gateway down: error rate %v, Apdex %v; want 1, 0", k+1, o.ErrorRate, o.Apdex)
		}
	}
	for _, id := range []string{"service-a-1", "service-b-1", "service-c-1", "db-main-1", "db-auth-1"} {
		if b := boxIndex(t, g, id); g.fleet.State(b) != registry.BoxUp || !g.traffic.Input().Boxes[g.traffic.BoxIndex(b)].Serves {
			t.Errorf("%s, behind the gateway: %v, serves %v; want up, serving", id, g.fleet.State(b), g.traffic.Input().Boxes[g.traffic.BoxIndex(b)].Serves)
		}
	}
}
