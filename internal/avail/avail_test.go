package avail

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

const firstScenario = "../../testdata/scenarios/valid/first-server/scenario.yaml"

// game builds a game of the first scenario, each pair of edits replacing
// one text that must be there exactly once.
func game(t *testing.T, edits ...string) (*sim.Game, *scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(firstScenario)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for i := 0; i < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	g, err := sim.New(sc, set, sim.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g, sc, set
}

func listingJSON(t *testing.T, l Listing) string {
	t.Helper()
	b, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// @test-link [[entity_actions_listing]]
// @test-link [[module_availability]]
// @test-link [[rule_availability_three_layers]]
// @test-link [[rule_resize_action]]
func TestFirstScenarioListingAtTickZero(t *testing.T) {
	g, sc, set := game(t)
	want := `{"api":1,"tick":0,"actions":[` +
		`{"kind":"restart","target":"app","target_kind":"box","label":"Restart App server","params":{}},` +
		`{"kind":"resize","target":"app","target_kind":"box","label":"Resize App server","params":{"size":{"type":"enum","values":[` +
		`{"id":"vm-2","vcpu":2,"ram_mb":4096,"disk_gb":80,"price_per_month":"30.00"}]}}},` +
		`{"kind":"restart","target":"db","target_kind":"box","label":"Restart Database","params":{}}` +
		`],"more_locked":false}`
	if got := listingJSON(t, List(g, sc, set)); got != want {
		t.Errorf("listing:\n got %s\nwant %s", got, want)
	}
}

// @test-link [[module_availability]]
// @test-link [[rule_preconditions_depend_on_visible_state]]
// @test-link [[rule_unavailable_actions_absent]]
func TestOwnActionLeavesTheListing(t *testing.T) {
	for _, a := range []sim.Action{
		{Kind: "restart", Target: "app"},
		{Kind: "resize", Target: "app", Params: registry.Block{"size": {Type: registry.Identifier, Text: "vm-2"}}},
	} {
		g, sc, set := game(t)
		if _, err := g.Step(10, false); err != nil {
			t.Fatal(err)
		}
		g.Queue(a)
		if _, err := g.Step(1, false); err != nil {
			t.Fatal(err)
		}
		l := List(g, sc, set)
		if _, ok := l.Find("restart", "app"); ok {
			t.Errorf("%s: restart listed on app", a.Kind)
		}
		if _, ok := l.Find("resize", "app"); ok {
			t.Errorf("%s: resize listed on app", a.Kind)
		}
		if _, ok := l.Find("restart", "db"); !ok || len(l.Actions) != 1 || l.Tick != 11 {
			t.Errorf("%s: listing %+v", a.Kind, l)
		}
	}
}

// @test-link [[module_availability]]
// @test-link [[rule_resize_action]]
func TestResizeEnumLacksTheCurrentSize(t *testing.T) {
	g, sc, set := game(t, "app: [vm-1, vm-2]", "app: [vm-2, vm-1]", "size: vm-1}", "size: vm-2}")
	a, ok := List(g, sc, set).Find("resize", "app")
	if !ok {
		t.Fatal("resize not listed on app")
	}
	if v := a.Params["size"].Values; len(v) != 1 || v[0].ID != "vm-1" || v[0].PricePerMonth != "15.00" {
		t.Errorf("size enum %+v", v)
	}
}

// @test-link [[module_availability]]
// @test-link [[rule_unavailable_actions_absent]]
// @test-link [[rule_availability_three_layers]]
func TestActionAbsentFromTheScenario(t *testing.T) {
	g, sc, set := game(t, "actions: [restart, resize]", "actions: [restart]")
	l := List(g, sc, set)
	if !l.MoreLocked {
		t.Error("more_locked false while the engine has resize")
	}
	for _, a := range l.Actions {
		if a.Kind != "restart" {
			t.Errorf("listed %s on %s", a.Kind, a.Target)
		}
	}
	if _, ok := l.Find("resize", "app"); ok || len(l.Actions) != 2 {
		t.Errorf("listing %+v", l)
	}
}

// @test-link [[module_availability]]
func TestFind(t *testing.T) {
	g, sc, set := game(t)
	l := List(g, sc, set)
	a, ok := l.Find("resize", "app")
	if !ok || a.Label != "Resize App server" || a.Params["size"].Type != "enum" {
		t.Errorf("Find(resize, app) = %+v, %v", a, ok)
	}
	for _, c := range [][2]string{{"resize", "db"}, {"restart", "web"}, {"alert_set", "app"}} {
		if _, ok := l.Find(c[0], c[1]); ok {
			t.Errorf("Find(%s, %s) found", c[0], c[1])
		}
	}
}

// An accepted offer's unlock_sizes widens the resize list: vm-2, absent
// from the resize enum before the acceptance, is offered after it; and its
// unlock_actions brings resize itself into a listing that lacked it.
//
// @test-link [[rule_availability_widened_by_offers]]
// @test-link [[specification_availability_state]]
func TestUnlockedSizeOfferedByResize(t *testing.T) {
	g, sc, set := game(t, "actions: [restart, resize]", "actions: [restart, accept_offer, decline_offer]",
		"app: [vm-1, vm-2]", "app: [vm-1]",
		"events:\n", "events:\n  - {id: deal, kind: opportunity, timing: {at: \"2027-01-04T01:00:00Z\"}, params: {category: tech, "+
			"title: \"A bigger server\", offer: \"vm-2 at a discount.\", answer_within: \"1d\", effects: ["+
			"{kind: unlock_actions, actions: [resize]}, {kind: unlock_sizes, box: app, sizes: [vm-2]}]}, expect: offered}\n")
	if _, err := g.Step(3601, false); err != nil {
		t.Fatal(err)
	}
	if _, ok := List(g, sc, set).Find("resize", "app"); ok {
		t.Fatal("resize listed before the acceptance")
	}
	g.Queue(sim.Action{Kind: "accept_offer", Target: "deal"})
	if _, err := g.Step(1, false); err != nil {
		t.Fatal(err)
	}
	a, ok := List(g, sc, set).Find("resize", "app")
	if !ok {
		t.Fatal("resize not listed after the acceptance")
	}
	if v := a.Params["size"].Values; len(v) != 1 || v[0].ID != "vm-2" {
		t.Errorf("size enum %+v", v)
	}
}

// A size marked more is never in the resize listing, even named by an
// accepted unlock_sizes; one marked hidden, though availability.sizes lists
// it, appears only once an accepted unlock_sizes names it for the box.
//
// @test-link [[rule_shop_lists_what_can_be_bought_now]]
// @test-link [[specification_availability_state]]
// @test-link [[rule_resize_action]]
func TestMarkedSizesInTheResizeListing(t *testing.T) {
	g, sc, set := game(t,
		`    - {id: vm-2, for: server,   vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: "30.00"}`,
		`    - {id: vm-2, for: server,   vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: "30.00", shop: more, reason: "Sold out"}
    - {id: vm-3, for: server, vcpu: 4, ram_mb: 8192, disk_gb: 160, price_per_month: "60.00", shop: hidden}`,
		"actions: [restart, resize]", "actions: [restart, resize, accept_offer, decline_offer]",
		"app: [vm-1, vm-2]", "app: [vm-1, vm-2, vm-3]",
		"events:\n", "events:\n  - {id: deal, kind: opportunity, timing: {at: \"2027-01-04T01:00:00Z\"}, params: {category: tech, "+
			"title: \"Bigger servers\", offer: \"vm-2 and vm-3.\", answer_within: \"1d\", effects: ["+
			"{kind: unlock_sizes, box: app, sizes: [vm-2, vm-3]}]}, expect: offered}\n")
	if _, err := g.Step(3601, false); err != nil {
		t.Fatal(err)
	}
	if a, ok := List(g, sc, set).Find("resize", "app"); ok {
		t.Fatalf("resize listed before the acceptance, to %+v", a.Params["size"].Values)
	}
	g.Queue(sim.Action{Kind: "accept_offer", Target: "deal"})
	if _, err := g.Step(1, false); err != nil {
		t.Fatal(err)
	}
	a, ok := List(g, sc, set).Find("resize", "app")
	if !ok {
		t.Fatal("resize not listed after the acceptance")
	}
	if v := a.Params["size"].Values; len(v) != 1 || v[0].ID != "vm-3" {
		t.Errorf("size enum %+v, want vm-3 alone", v)
	}
}
