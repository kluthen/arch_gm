package view

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// uiMoreBoxes is the UI chunks' fixture for more boxes: six boxes behind a
// gateway, cloud object storage, a NAS in the office, the bakeries' log in
// gating their checkout, two internal workloads and a third party's.
const uiMoreBoxes = "../../testdata/scenarios/ui/ui-more-boxes/scenario.yaml"

// moreBoxesGame is uiMoreBoxes's game without drawn failures, played for
// ticks seconds, each pair of edits replacing its first text, once, by its
// second.
func moreBoxesGame(t *testing.T, ticks int64, edits ...string) (*sim.Game, *scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registries(t)
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(uiMoreBoxes)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for k := 0; k+1 < len(edits); k += 2 {
		if strings.Count(text, edits[k]) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", edits[k])
		}
		text = strings.Replace(text, edits[k], edits[k+1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	g := newGame(t, sc, set, sim.Options{WithoutFailureDraws: true})
	step(t, g, ticks)
	return g, sc, set
}

// boxOf is the document's box of that id.
func boxOf(t *testing.T, d Document, id string) Box {
	t.Helper()
	for _, b := range d.Boxes {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("no box %s", id)
	return Box{}
}

// numbersOutside lists the paths of the numbers in JSON value v under any
// key but those allowed.
func numbersOutside(v any, path string, allowed map[string]bool) []string {
	var out []string
	switch x := v.(type) {
	case float64:
		return []string{path}
	case map[string]any:
		for k, y := range x { // collecting paths: the order is irrelevant
			if !allowed[k] {
				out = append(out, numbersOutside(y, path+"."+k, allowed)...)
			}
		}
	case []any:
		for _, y := range x {
			out = append(out, numbersOutside(y, path+"[]", allowed)...)
		}
	}
	return out
}

// The player view of ui-more-boxes shows each lane with its source, its
// name and its route and no number, the third party with its label, each
// data by name and never its size, and the disk gauge, with its capacity,
// on the databases and the NAS only.
//
// @test-link [[specification_v05_view_documents]]
// @test-link [[rule_lanes_exist_without_monitoring]]
// @test-link [[rule_dots_decorative_until_monitored]]
// @test-link [[rule_data_named_apart_from_box]]
// @test-link [[rule_disk_gauge_host_metric]]
// @test-link [[req_player_view]]
func TestMoreBoxesPlayerView(t *testing.T) {
	g, sc, _ := moreBoxesGame(t, 3600)
	d := State(g, sc, Player)

	var kinds []string
	for _, l := range d.Lanes {
		kinds = append(kinds, l.Source.Kind+":"+l.Source.ID+":"+l.Journey+l.Workload)
		if l.Monitored {
			t.Errorf("lane %s%s is monitored", l.Journey, l.Workload)
		}
	}
	want := []string{
		"segment:bakeries:login", "segment:bakeries:checkout", "segment:bakeries:images",
		"segment:firms:login", "segment:firms:reports",
		"internal:nightly-batch:nightly-batch", "internal:nightly-export:nightly-export",
		"third_party:payment-provider:webhooks",
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("the lanes %v; want %v", kinds, want)
	}
	checkout := d.Lanes[1]
	if checkout.Label != "Checkout" || checkout.Source.Label != "Bakeries" {
		t.Errorf("the checkout lane is named %q of %q", checkout.Label, checkout.Source.Label)
	}
	wantRoute := []RouteCall{
		{Step: "api-gateway-1", Box: "api-gateway-1", From: "bakeries", Depth: 0},
		{Step: "service-a-1", Box: "service-a-1", From: "api-gateway-1", Depth: 1},
		{Step: "db-auth-1", Box: "db-auth-1", From: "service-a-1", Depth: 2},
		{Step: "service-b-1", Box: "service-b-1", From: "api-gateway-1", Depth: 1},
		{Step: "db-main-1", Box: "db-main-1", From: "service-b-1", Depth: 2},
	}
	if !reflect.DeepEqual(checkout.Route, wantRoute) {
		t.Errorf("the checkout route %+v; want %+v", checkout.Route, wantRoute)
	}
	if r := d.Lanes[6].Route; r[0].From != "" || r[1].From != "service-b-1" {
		t.Errorf("the nightly export's route %+v: its first step called by no one, then from service-b-1", r)
	}
	webhooks := d.Lanes[7]
	if webhooks.Source.Label != "Payment provider" || webhooks.Label != "Inbound events" || webhooks.Route[0].From != "payment-provider" {
		t.Errorf("the webhooks lane %+v", webhooks)
	}
	if !reflect.DeepEqual(d.ThirdParties, []ThirdParty{{ID: "payment-provider", Label: "Payment provider"}}) {
		t.Errorf("the third parties %+v", d.ThirdParties)
	}

	raw, err := json.Marshal(map[string]any{"lanes": d.Lanes, "third_parties": d.ThirdParties})
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if nums := numbersOutside(doc, "", map[string]bool{"depth": true}); len(nums) > 0 {
		t.Errorf("the lanes carry numbers at %v", nums)
	}

	main := boxOf(t, d, "db-main-1")
	if !reflect.DeepEqual(main.Data, []BoxData{{ID: "orders", Name: "data.orders", Label: "orders"}}) {
		t.Errorf("db-main-1's data %+v; want data.orders by name", main.Data)
	}
	b, err := json.Marshal(main.Data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(string(b), "0123456789") {
		t.Errorf("a data's size reaches the player: %s", b)
	}
	for _, c := range []struct {
		box      string
		disk     int64 // the gauge's reading, -1 for no gauge
		capacity int64
	}{
		{"db-main-1", 50, 100}, {"db-auth-1", 2, 100}, {"nas-1", 0, 4000},
		{"api-gateway-1", -1, 0}, {"assets-1", -1, 0},
	} {
		bx := boxOf(t, d, c.box)
		m, ok := bx.Metrics["disk"]
		switch {
		case c.disk < 0:
			if ok || bx.CapacityGB != nil {
				t.Errorf("%s has a disk gauge", c.box)
			}
		case !ok || m == nil || *m != c.disk:
			t.Errorf("%s's disk %v; want %d", c.box, m, c.disk)
		case bx.CapacityGB == nil || *bx.CapacityGB != c.capacity:
			t.Errorf("%s's capacity %v; want %d GB", c.box, bx.CapacityGB, c.capacity)
		}
	}
	if boxOf(t, d, "nas-1").Data != nil || boxOf(t, d, "assets-1").Data != nil {
		t.Error("object storage holds data of its own")
	}
	// Object storage has no CPU queue and no memory model (MS 11.5, 21.1).
	for _, id := range []string{"nas-1", "assets-1"} {
		for _, name := range []string{"cpu", "mem"} {
			if _, ok := boxOf(t, d, id).Metrics[name]; ok {
				t.Errorf("%s carries a %s metric", id, name)
			}
		}
	}
	if _, ok := boxOf(t, d, "db-main-1").Metrics["cpu"]; !ok {
		t.Error("a database lost its cpu metric")
	}
}

// The player view leaves out a lane of a segment not active; the
// omniscient view keeps it.
//
// @test-link [[specification_v05_view_documents]]
// @test-link [[rule_two_views]]
func TestLanesOfASegmentNotActive(t *testing.T) {
	g, sc, _ := moreBoxesGame(t, 0, "      label: \"Accounting firms\"\n", "      label: \"Accounting firms\"\n      active: false\n")
	for _, l := range State(g, sc, Player).Lanes {
		if l.Source.ID == "firms" {
			t.Errorf("the player view shows the lane %s of a segment not active", l.Journey)
		}
	}
	if got := State(g, sc, Omniscient).Lanes; len(got) != 8 {
		t.Errorf("the omniscient view shows %d lanes; want 8, the firms' 2 included", len(got))
	}
}

// Cloud object storage's costs block row carries its price per GB-month
// and, once a day of the month is counted, its charge so far, marked as an
// estimate; a NAS is owned.
//
// @test-link [[rule_cloud_storage_billing]]
// @test-link [[rule_player_view_costs_block]]
func TestObjectStorageCostsSoFar(t *testing.T) {
	g, sc, _ := moreBoxesGame(t, 3600)
	cost := func(d Document, id string) BoxCost {
		for _, c := range d.Costs.Boxes {
			if c.ID == id {
				return c
			}
		}
		t.Fatalf("no cost for %s", id)
		return BoxCost{}
	}
	d := State(g, sc, Player)
	if c := cost(d, "assets-1"); c.PricePerMonth != "0.00" || c.PriceGBMonth != "0.023" || c.MonthToDate != "" || c.Estimate {
		t.Errorf("object storage's row before a day is counted %+v", c)
	}
	if c := cost(d, "nas-1"); !c.Owned || c.PriceGBMonth != "" {
		t.Errorf("the NAS's row %+v; want owned, no price per GB-month", c)
	}
	step(t, g, 86400)
	if c := cost(State(g, sc, Player), "assets-1"); c.MonthToDate != "0.00" || !c.Estimate {
		t.Errorf("object storage's row after a day %+v; want 0.00 so far, an estimate", c)
	}
}

// The resize offer of a database shows its disk in use from its gauge's
// last reading, and marks the sizes whose disk cannot hold it; at the
// start, the gauge no data, it marks none. CPU and memory are not
// annotated.
//
// @test-link [[rule_resize_offer_shows_disk_usage]]
// @test-link [[specification_v05_view_documents]]
func TestResizeOfferMarksSizesTooSmall(t *testing.T) {
	resize := func(g *sim.Game, sc *scenario.Scenario, set *registry.Set, box string) avail.ListedAction {
		t.Helper()
		a, ok := avail.List(g, sc, set).Find("resize", box)
		if !ok {
			t.Fatalf("no resize of %s", box)
		}
		return a
	}
	g, sc, set := moreBoxesGame(t, 0)
	a := resize(g, sc, set, "db-main-1")
	if a.DiskInUse == nil || a.DiskInUse.Percent != nil || a.DiskInUse.UsedGB != nil || a.DiskInUse.DiskGB != 100 {
		t.Fatalf("db-main-1's disk in use at the start %+v; want no data of 100 GB", a.DiskInUse)
	}
	for _, z := range a.Params["size"].Values {
		if z.TooSmall {
			t.Errorf("size %s marked with the gauge at no data", z.ID)
		}
	}

	step(t, g, 3600)
	a = resize(g, sc, set, "db-main-1")
	if d := a.DiskInUse; d == nil || d.Percent == nil || *d.Percent != 50 || *d.UsedGB != 50 || d.DiskGB != 100 {
		t.Fatalf("db-main-1's disk in use %+v; want 50%% of 100 GB, 50 GB", a.DiskInUse)
	}
	marks := map[string]bool{}
	for _, z := range a.Params["size"].Values {
		marks[z.ID] = z.TooSmall
	}
	if !reflect.DeepEqual(marks, map[string]bool{"db-1": true, "db-3": false}) {
		t.Errorf("the sizes' marks %v; want db-1 too small for 50 GB, db-3 not", marks)
	}
	if a := resize(g, sc, set, "api-gateway-1"); a.DiskInUse != nil {
		t.Errorf("a server's resize shows a disk in use %+v", a.DiskInUse)
	}
}

// The omniscient lanes block has an entry per call of every tree, keyed
// by its source, journey, step and line; a scenario without more boxes
// has none.
//
// @test-link [[specification_omniscient_lanes_block]]
func TestLaneCallsKeys(t *testing.T) {
	g, sc, _ := moreBoxesGame(t, 0)
	calls := LaneCalls(g, sc)
	if len(calls) != g.CallCount() || len(calls) != 19 {
		t.Fatalf("%d lane calls, the game %d; want 19", len(calls), g.CallCount())
	}
	want := LaneCall{SourceKind: SourceThirdParty, Source: "payment-provider", Journey: "webhooks",
		Step: "api-gateway-1", From: "payment-provider", To: "api-gateway-1"}
	if calls[16] != want {
		t.Errorf("the webhooks' first call %+v; want %+v", calls[16], want)
	}
	set := registries(t)
	first := load(t, set)
	if got := LaneCalls(newGame(t, first, set, sim.Options{}), first); got != nil {
		t.Errorf("first-server has a lanes block: %+v", got)
	}
}
