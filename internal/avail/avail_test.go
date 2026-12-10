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

const hardwareScenario = "../../testdata/scenarios/valid/first-server-hardware/scenario.yaml"

// handsAction stands in for a swap: an action needing hands on any part.
type handsAction struct{}

func (handsAction) Available(bool) bool { return false }
func (handsAction) Apply(registry.Game, int, registry.Block) {
	panic("a hardware action applied to a box")
}
func (handsAction) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetPart} }
func (handsAction) AvailableOn(registry.HardwareView, registry.TargetKind, int) bool {
	return true
}
func (handsAction) ApplyOn(registry.Game, registry.TargetKind, int, registry.Block) {}

// hardwareGame builds a game of the first scenario with hardware, the
// office with remote hands at 60.00 and a contractor at 90.00, go_on_site,
// handsAction (as hands) and open_ticket available.
func hardwareGame(t *testing.T) (*sim.Game, *scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	err := set.Actions.Register(registry.Entry[registry.Action]{Name: "hands", Impl: handsAction{},
		Params: registry.Spec{{Name: registry.ParamBy, Type: registry.Enum, Doc: "Who.",
			Values: []string{registry.DoerSelf, registry.DoerRemoteHands, registry.DoerContractor}}}})
	if err != nil {
		t.Fatal(err)
	}
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(hardwareScenario)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "  actions: [restart]\n", "  actions: [restart, go_on_site, hands, open_ticket]\n", 1)
	text = strings.Replace(text, "      travel: {time: 40m, cost: \"6.00\"}\n",
		"      travel: {time: 40m, cost: \"6.00\"}\n      remote_hands: {cost: \"60.00\"}\n      contractor: {cost: \"90.00\"}\n", 1)
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	g, err := sim.New(sc, set, sim.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g, sc, set
}

// The listing gives the boxes' entries, then the sites', then the parts',
// each with its target kind; an action needing hands lists its doers, the
// default first, each with its delay and cost, by being optional. While
// the player travels, go_on_site is not offered and the player is offered
// toward the trip's destination only, at 0.00.
//
// @test-link [[rule_listing_target_kind]]
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_who_acts_on_a_repair]]
// @test-link [[rule_go_on_site_action]]
func TestHardwareListing(t *testing.T) {
	g, sc, set := hardwareGame(t)
	var got []string
	for _, a := range List(g, sc, set).Actions {
		got = append(got, a.Kind+" "+a.Target+" "+a.TargetKind)
	}
	want := []string{"restart app box", "restart db box", "go_on_site office site",
		"hands line1 part", "open_ticket line1 part", "hands d1 part", "hands d2 part", "hands p1 part"}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Errorf("entries %v, want %v", got, want)
	}
	l := List(g, sc, set)
	d1, _ := l.Find("hands", "d1")
	b, _ := json.Marshal(d1.Params)
	if w := `{"by":{"type":"enum","values":[{"id":"remote_hands","delay":0,"cost":"60.00"},` +
		`{"id":"self","delay":2400,"cost":"6.00"},{"id":"contractor","delay":0,"cost":"90.00"}],"optional":true}}`; string(b) != w {
		t.Errorf("hands' params:\n got %s\nwant %s", b, w)
	}

	g.Queue(sim.Action{Kind: "go_on_site", Target: "office", Params: registry.Block{}})
	l = List(g, sc, set)
	if _, ok := l.Find("go_on_site", "office"); ok {
		t.Error("go_on_site listed while a trip is accepted")
	}
	d1, _ = l.Find("hands", "d1")
	b, _ = json.Marshal(d1.Params["by"].Values)
	if w := `[{"id":"remote_hands","delay":0,"cost":"60.00"},{"id":"self","delay":2400,"cost":"0.00"},` +
		`{"id":"contractor","delay":0,"cost":"90.00"}]`; string(b) != w {
		t.Errorf("hands' doers on the way:\n got %s\nwant %s", b, w)
	}
}

// open_ticket is listed on each part a supplier covers while no ticket is
// open on it: the line, whose isp is next business day, and not the app
// server's parts, under no support contract. Opened Friday 17:00 at the
// office (+01:00, 09:00 to 18:00), it names its supplier, expects the
// ticket on Monday 17:00 local and costs 0.00, included; about is an
// optional enum.
//
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_open_ticket_action]]
// @test-link [[req_supplier_interface]]
func TestOpenTicketListing(t *testing.T) {
	g, sc, set := hardwareGame(t)
	const fridayFive = 4*86400 + 16*3600
	if _, err := g.Step(fridayFive, false); err != nil {
		t.Fatal(err)
	}
	l := List(g, sc, set)
	for _, p := range []string{"d1", "d2", "p1"} {
		if _, ok := l.Find("open_ticket", p); ok {
			t.Errorf("open_ticket listed on %s, which no supplier covers", p)
		}
	}
	a, ok := l.Find("open_ticket", "line1")
	if !ok {
		t.Fatal("open_ticket not listed on line1")
	}
	b, _ := json.Marshal(a)
	if w := `{"kind":"open_ticket","target":"line1","target_kind":"part","label":"Open_ticket line1",` +
		`"params":{"about":{"type":"enum","values":[{"id":"down"},{"id":"slow"},{"id":"other"}],"optional":true}},` +
		`"supplier":{"id":"isp:isp-pro","kind":"isp","label":"Pro internet line"},` +
		`"expected_by":"2027-01-11T16:00:00Z","cost":"0.00","cost_note":"included"}`; string(b) != w {
		t.Errorf("open_ticket's entry:\n got %s\nwant %s", b, w)
	}
	g.Queue(sim.Action{Kind: "open_ticket", Target: "line1", Params: registry.Block{}})
	if _, err := g.Step(1, false); err != nil {
		t.Fatal(err)
	}
	if _, ok := List(g, sc, set).Find("open_ticket", "line1"); ok {
		t.Error("open_ticket listed on line1 with a ticket open")
	}
}
