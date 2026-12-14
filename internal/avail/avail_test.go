package avail

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// anyTicket stands in for a ticket action available on any part, whether
// a supplier covers it or not.
type anyTicket struct{ handsAction }

func (anyTicket) OpensTicket() {}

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
// each with its target kind, a part's labelled with its part label; an action needing hands lists its doers, the
// default first, each with its delay and cost, by being optional. While
// the player travels, go_on_site is not offered and the player is offered
// toward the trip's destination only, at 0.00.
//
// @test-link [[rule_listing_target_kind]]
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_who_acts_on_a_repair]]
// @test-link [[rule_go_on_site_action]]
// @test-link [[specification_v04_view_documents]]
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
	if d1.Label != "Hands Disk d1 of App server" {
		t.Errorf("d1's entry labelled %q, want its part label", d1.Label)
	}
	for _, c := range []struct{ kind, target, label string }{
		{"restart", "app", "Restart App server"},
		{"go_on_site", "office", "Go to The office"},
		{"open_ticket", "line1", "Open a repair ticket on " + g.PartLabel(0)},
	} {
		if a, _ := l.Find(c.kind, c.target); a.Label != c.label {
			t.Errorf("%s on %s labelled %q, want %q", c.kind, c.target, a.Label, c.label)
		}
	}
	for _, a := range l.Actions {
		if strings.Contains(a.Label, "_") {
			t.Errorf("%s on %s labelled %q: an underscore", a.Kind, a.Target, a.Label)
		}
	}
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
	if w := `{"kind":"open_ticket","target":"line1","target_kind":"part","label":"Open a repair ticket on Internet line line1 at The office",` +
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

// modelGame builds a game of the first scenario with hardware, order_part,
// swap_part, install_part, rebuild_array, handsAction (as hands) and
// anyTicket (as ticket) available, the office's shelf holding the
// spares given (a flow mapping's body), no remote hands nor contractor,
// and the annex, a second office an hour away.
func modelGame(t *testing.T, spares string) (*sim.Game, *scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	err := set.Actions.Register(registry.Entry[registry.Action]{Name: "hands", Impl: handsAction{},
		Params: registry.Spec{{Name: registry.ParamBy, Type: registry.Enum, Doc: "Who.",
			Values: []string{registry.DoerSelf, registry.DoerRemoteHands, registry.DoerContractor}}}})
	if err == nil {
		err = set.Actions.Register(registry.Entry[registry.Action]{Name: "ticket", Impl: anyTicket{}})
	}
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
	text := string(data)
	for _, e := range [][2]string{
		{"  actions: [restart]\n", "  actions: [restart, rebuild_array, go_on_site, order_part, swap_part, install_part, hands, ticket]\n"},
		{"        - {id: line1, model: isp-pro}\n", "        - {id: line1, model: isp-pro}\n      spares: {" + spares + "}\n" +
			"    - id: annex\n      kind: office\n      label: \"The annex\"\n      utc_offset: \"+01:00\"\n" +
			"      travel: {time: 1h, cost: \"8.00\"}\n      parts:\n        - {id: line2, model: isp-pro}\n"},
	} {
		if strings.Count(text, e[0]) != 1 {
			t.Fatalf("%q is not in the fixture once", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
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

// paramsJSON is the entry's parameters as JSON, or "" when it is not
// listed.
func paramsJSON(t *testing.T, l Listing, kind, target string) string {
	t.Helper()
	a, ok := l.Find(kind, target)
	if !ok {
		return ""
	}
	b, err := json.Marshal(a.Params)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A model enum lists the models the action may use at its target, each
// with the shop's label, price and lead time: order_part's with max_count,
// the room left under 20 (2 for a disk with 18 on the shelf); install_part
// of a line, which its provider installs, without by; swap_part, and
// install_part of a power supply on the app server (a box entry), with the
// spare and by. rebuild_array is listed on the site box. With no doer at
// the site (the player on the way to the annex), an action needing hands
// (a swap, an install, hands) is not listed and the line's install still
// is.
//
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_who_acts_on_a_repair]]
func TestModelEntries(t *testing.T) {
	g, sc, set := modelGame(t, "hdd-4tb-nas: 18, psu-550w: 1")
	const (
		disk  = `{"id":"hdd-4tb-nas","label":"4 TB NAS hard drive","price":"110.00","lead_time":259200`
		line  = `{"model":{"type":"enum","values":[{"id":"isp-pro","label":"Pro internet line","price":"70.00","lead_time":864000}]}}`
		order = `{"count":{"type":"integer"},"model":{"type":"enum","values":[` + disk + `,"max_count":2},` +
			`{"id":"psu-550w","label":"550 W power supply","price":"80.00","lead_time":259200,"max_count":10}]}}`
		self = `{"by":{"type":"enum","values":[{"id":"self","delay":2400,"cost":"6.00"}],"optional":true},`
		swap = self + `"model":{"type":"enum","values":[` + disk + `}]}}`
		psu  = self + `"model":{"type":"enum","values":[{"id":"psu-550w","label":"550 W power supply","price":"80.00","lead_time":259200}]}}`
	)
	l := List(g, sc, set)
	want := map[[2]string]string{
		{"order_part", "office"}:   order,
		{"install_part", "office"}: line,
		{"swap_part", "d1"}:        swap,
		{"install_part", "app"}:    psu,
		{"rebuild_array", "app"}:   `{}`,
	}
	for k, w := range want {
		if got := paramsJSON(t, l, k[0], k[1]); got != w {
			t.Errorf("%s %s's params:\n got %s\nwant %s", k[0], k[1], got, w)
		}
	}
	if got := paramsJSON(t, l, "hands", "d1"); got == "" {
		t.Error("hands not listed on d1 with a doer at the office")
	}
	if a, ok := l.Find("ticket", "line1"); !ok || a.Supplier == nil {
		t.Errorf("a ticket action on the line: %+v %v, want listed with its supplier", a, ok)
	}
	if _, ok := l.Find("ticket", "d1"); ok {
		t.Error("a ticket action listed on d1, which no supplier covers")
	}

	g.Queue(sim.Action{Kind: "go_on_site", Target: "annex", Params: registry.Block{}})
	if _, err := g.Step(600, false); err != nil {
		t.Fatal(err)
	}
	l = List(g, sc, set)
	for _, k := range [][2]string{{"swap_part", "d1"}, {"install_part", "app"}, {"hands", "d1"}} {
		if got := paramsJSON(t, l, k[0], k[1]); got != "" {
			t.Errorf("%s listed on %s with no doer at the office: %s", k[0], k[1], got)
		}
	}
	if got := paramsJSON(t, l, "install_part", "office"); got != line {
		t.Errorf("install_part on the office while away:\n got %s\nwant %s", got, line)
	}
}

// Every UI scenario's and golden case's listing at the start names its
// actions in words: no label holds an underscore.
//
// @test-link [[entity_actions_listing]]
// @test-link [[api_hardware_listing_options]]
func TestStartLabelsInWords(t *testing.T) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	var files []string
	for _, pattern := range []string{"../../testdata/scenarios/ui/*/scenario.yaml", "../../testdata/golden/*/scenario.yaml"} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	if len(files) == 0 {
		t.Fatal("no scenario found")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		sc, err := scenario.Load(set, data, scenario.Input{Hardware: cat})
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		g, err := sim.New(sc, set, sim.Options{})
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, a := range List(g, sc, set).Actions {
			if strings.Contains(a.Label, "_") {
				t.Errorf("%s: %s on %s labelled %q", f, a.Kind, a.Target, a.Label)
			}
		}
	}
}

// A database's resize shows its disk in use from its gauge's last reading,
// no data before the first minute ends, and marks a size whose disk
// cannot hold it; the server's resize shows none.
//
// @test-link [[rule_resize_offer_shows_disk_usage]]
func TestResizeShowsTheDiskInUse(t *testing.T) {
	g, sc, set := game(t,
		`    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}`,
		`    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}
    - {id: db-0, for: database, vcpu: 1, ram_mb: 1024, disk_gb: 10, price_per_month: "15.00"}
    - {id: db-2, for: database, vcpu: 2, ram_mb: 4096, disk_gb: 40, price_per_month: "50.00"}`,
		`size: db-1}`, `size: db-1, data: {id: main, gb: 12}}`,
		`db: [db-1]`, `db: [db-0, db-1, db-2]`)
	resize := func() ListedAction {
		a, ok := List(g, sc, set).Find("resize", "db")
		if !ok {
			t.Fatal("no resize of db")
		}
		return a
	}
	a := resize()
	if d := a.DiskInUse; d == nil || d.Percent != nil || d.UsedGB != nil || d.DiskGB != 20 {
		t.Fatalf("db's disk in use at the start %+v; want no data of 20 GB", d)
	}
	if _, err := g.Step(60, false); err != nil {
		t.Fatal(err)
	}
	a = resize()
	if d := a.DiskInUse; d == nil || d.Percent == nil || *d.Percent != 60 || *d.UsedGB != 12 {
		t.Fatalf("db's disk in use %+v; want 60%%, 12 GB of 20", d)
	}
	if v := a.Params["size"].Values; len(v) != 2 || v[0].ID != "db-0" || !v[0].TooSmall || v[1].TooSmall {
		t.Errorf("the sizes %+v; want db-0 too small, db-2 not", v)
	}
	if s, ok := List(g, sc, set).Find("resize", "app"); !ok || s.DiskInUse != nil {
		t.Errorf("the server's resize %+v", s)
	}
}

// set_policy is listed once, after the boxes' actions, its target empty
// and found on any policy id, each parameter optional, an enum with its
// values; it is never listed on a box. In a game without backups it does
// not count as locked; in one with them, absent, it does.
//
// @test-link [[rule_set_policy_action]]
// @test-link [[module_availability]]
func TestSetPolicyListedOnce(t *testing.T) {
	g, sc, set := game(t, "actions: [restart, resize]", "actions: [restart, resize, backup, set_policy, restore]")
	l := List(g, sc, set)
	last := l.Actions[len(l.Actions)-1]
	if last.Kind != "set_policy" || last.Target != "" || last.TargetKind != TargetPolicy || last.Label != "Set backup policy" {
		t.Fatalf("the last listed action %+v", last)
	}
	if c := last.Params["method"]; !c.Optional || c.Type != "enum" || len(c.Values) != 2 || c.Values[0].ID != "image" {
		t.Errorf("method %+v", c)
	}
	if c := last.Params["delete"]; !c.Optional || c.Type != "boolean" {
		t.Errorf("delete %+v", c)
	}
	n := 0
	for _, a := range l.Actions {
		if a.Kind == "set_policy" {
			n++
		}
	}
	if a, ok := l.Find("set_policy", "nightly"); !ok || a.Kind != "set_policy" || n != 1 {
		t.Errorf("set_policy listed %d times, found on nightly: %v", n, ok)
	}
	if l.MoreLocked {
		t.Error("more_locked with every action available")
	}
	if g, sc, set := game(t); List(g, sc, set).MoreLocked {
		t.Error("the first scenario counts set_policy as locked")
	}
	g, sc, set = game(t, `{id: app, kind: server,   label: "App server", size: vm-1}`,
		`{id: app, kind: server,   label: "App server", size: vm-1, params: {image_gb: 30}}`)
	if !List(g, sc, set).MoreLocked {
		t.Error("a game with backups and no set_policy says no action is locked")
	}
}

// A restoring box lists neither restart nor resize: they are not offered on
// an encrypted or restoring box (MS v0.5 §15.5).
//
// @test-link [[rule_encrypted_box_cannot_run]]
// @test-link [[rule_restoring_box_state]]
func TestRestartAndResizeAreNotOfferedOnARestoringBox(t *testing.T) {
	g, sc, set := game(t,
		`    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}`,
		`    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}
    - {id: s3, for: object_storage, price_gb_month: "0.023"}`,
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`,
		`    - {id: db,  kind: database, label: "Database",   size: db-1, data: {id: main, gb: 5}}
    - {id: backups, kind: object_storage, label: "Backups", size: s3}`,
		"actions: [restart, resize]", "actions: [restart, resize, restore]",
		"sizes: {app: [vm-1, vm-2], db: [db-1]}", "sizes: {app: [vm-1, vm-2], db: [db-1], backups: [s3]}",
		"\ncustomers:\n", "\npolicies:\n  - {id: main-full, what: data.main, kind: full, every: 1d, at: \"23:00\", where: [backups], retention: 14d,\n"+
			"      copies: [{at: \"2027-01-03T00:00:00Z\", target: backups}]}\n\ncustomers:\n")
	if _, ok := List(g, sc, set).Find("restart", "db"); !ok {
		t.Fatal("restart is not offered on a box that is up")
	}
	at := time.Date(2027, 1, 3, 0, 0, 0, 0, time.UTC)
	g.Queue(sim.Action{Kind: "restore", Target: "db", Params: registry.Block{
		"what": {Text: "data.main"}, "policy": {Text: "main-full"}, "from": {Text: "backups"}, "at": {Instant: at}}})
	if _, err := g.Step(1, false); err != nil {
		t.Fatal(err)
	}
	if g.BoxState(1) != registry.BoxRestoring {
		t.Fatalf("box %v; want restoring", g.BoxState(1))
	}
	l := List(g, sc, set)
	for _, kind := range []string{"restart", "resize"} {
		if _, ok := l.Find(kind, "db"); ok {
			t.Errorf("%s is offered on a restoring box", kind)
		}
		if _, ok := l.Find(kind, "app"); !ok {
			t.Errorf("%s is no longer offered on the app server", kind)
		}
	}
}
