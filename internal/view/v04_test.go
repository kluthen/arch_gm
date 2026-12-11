package view

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// uiHardware is the UI's hardware fixture: an office the sensor watches
// and its remote hands attend (app in RAID 1 with a support contract, sw1,
// line1, ups1, a spare disk, remote hands, a contractor) and a shared colo
// nobody watches nor attends (db, the landlord's line2, a contractor).
const uiHardware = "../../testdata/scenarios/ui/ui-hardware/scenario.yaml"

// withoutHands is the edit pair taking the office's remote hands away.
var withoutHands = []string{"      remote_hands: {cost: \"60.00\"}\n", ""}

// loadUIHardware loads uiHardware against the game master's catalogue,
// each pair of edits replacing its first text, once, by its second.
func loadUIHardware(t *testing.T, set *registry.Set, edits ...string) *scenario.Scenario {
	t.Helper()
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(uiHardware)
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
	return sc
}

// hardwareGame is uiHardware's game without drawn failures, with the
// events given (none by default), played for an hour.
func hardwareGame(t *testing.T, events string, edits ...string) (*sim.Game, *scenario.Scenario) {
	t.Helper()
	set := registries(t)
	if events != "" {
		edits = append(edits, "events: []\n", "events:\n"+events)
	}
	sc := loadUIHardware(t, set, edits...)
	g := newGame(t, sc, set, sim.Options{WithoutFailureDraws: true})
	step(t, g, 3600)
	return g, sc
}

func ptr[T any](v T) *T { return &v }

// findPart is the inventory's part of that id.
func findPart(t *testing.T, d Document, id string) Part {
	t.Helper()
	for _, inv := range d.Inventory {
		for _, p := range inv.Parts {
			if p.ID == id {
				return p
			}
		}
	}
	t.Fatalf("no part %s in the inventory", id)
	return Part{}
}

func str(p *string) string {
	if p == nil {
		return "null"
	}
	return *p
}

// ui-hardware's player view carries the sites, the player, each site's
// inventory with its parts' model facts, the shop, the owned boxes and the
// service fees: the watched and attended office's statuses and power, none
// of the unwatched colo's; the colo's line pays no fee and has no cost row.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[req_hardware_player_view]]
// @test-link [[rule_part_shows_its_model_facts]]
// @test-link [[rule_player_view_costs_block]]
// @test-link [[rule_player_location]]
// @test-link [[rule_shop_lists_what_can_be_bought_now]]
func TestUIHardwarePlayerView(t *testing.T) {
	g, sc := hardwareGame(t, "")
	d := State(g, sc, Player)

	wantSites := []Site{
		{ID: "office", Label: "The office", Kind: "office", UTCOffset: "+01:00", LocalTime: "2027-01-04T02:00:00+01:00",
			BusinessHours: Hours{From: "09:00", To: "18:00"}, Travel: Travel{Time: 2400, Cost: "6.00"},
			RemoteHands: &Cost{Cost: "60.00"}, Contractor: &Cost{Cost: "90.00"}, Attended: true, Known: true},
		{ID: "colo", Label: "The colo", Kind: "shared", UTCOffset: "+01:00", LocalTime: "2027-01-04T02:00:00+01:00",
			BusinessHours: Hours{From: "09:00", To: "18:00"}, Travel: Travel{Time: 7200, Cost: "20.00"},
			Contractor: &Cost{Cost: "120.00"}},
	}
	if !reflect.DeepEqual(d.Sites, wantSites) {
		t.Errorf("sites %+v\nwant %+v", d.Sites, wantSites)
	}
	if want := (&PlayerPlace{Then: []Waiting{}}); !reflect.DeepEqual(d.Player, want) {
		t.Errorf("player %+v, want elsewhere from the start", d.Player)
	}

	if len(d.Inventory) != 2 || d.Inventory[0].Site != "office" || d.Inventory[1].Site != "colo" {
		t.Fatalf("inventory %+v", d.Inventory)
	}
	office, colo := d.Inventory[0], d.Inventory[1]
	var ids []string
	for _, p := range office.Parts {
		ids = append(ids, p.ID)
	}
	if strings.Join(ids, " ") != "sw1 line1 ups1 d1 d2 p1" {
		t.Errorf("office's parts %v", ids)
	}
	d1 := findPart(t, d, "d1")
	wantD1 := Part{ID: "d1", Model: "hdd-4tb-nas", ModelLabel: "4 TB NAS hard drive", Label: "Disk d1 of App server",
		Kind: "disk", KindFields: KindFields{CapacityGB: ptr(int64(4000)), Medium: "hdd"}, Price: ptr("110.00"),
		Box: ptr("app"), Installed: "2025-03-01T00:00:00Z", Retires: ptr("2030-02-28T00:00:00Z"), Status: ptr("working")}
	if !reflect.DeepEqual(d1, wantD1) {
		t.Errorf("d1 %+v\nwant %+v", d1, wantD1)
	}
	line1 := findPart(t, d, "line1")
	if line1.Monthly == nil || str(*line1.Monthly) != "70.00" || line1.Price != nil || line1.Class != "pro" ||
		line1.Provider != "Pro internet line" || line1.Repair != "within 9 business hours" || line1.Retires != nil {
		t.Errorf("line1 %+v", line1)
	}
	if ups := findPart(t, d, "ups1"); ups.Runtime == nil || *ups.Runtime != 3000 || ups.Box != nil {
		t.Errorf("ups1 %+v", ups)
	}
	line2 := findPart(t, d, "line2")
	if line2.Monthly == nil || *line2.Monthly != nil || line2.Status != nil {
		t.Errorf("colo's line2: monthly %v, status %s; want monthly null, status null", line2.Monthly, str(line2.Status))
	}
	if str(office.Power) != "on" || office.BatteryEnds != nil {
		t.Errorf("office's power %s, battery ends %s", str(office.Power), str(office.BatteryEnds))
	}
	if colo.Power != nil {
		t.Errorf("colo's power %s, want null", str(colo.Power))
	}
	wantArrays := []Array{{Box: "app", Level: "raid1", State: ptr("ok")}}
	if !reflect.DeepEqual(office.Arrays, wantArrays) || !reflect.DeepEqual(colo.Arrays, []Array{{Box: "db", Level: "single"}}) {
		t.Errorf("arrays %+v, %+v", office.Arrays, colo.Arrays)
	}
	if !reflect.DeepEqual(office.Spares, []Spare{{Model: "hdd-4tb-nas", ModelLabel: "4 TB NAS hard drive", Count: 1}}) ||
		len(colo.Spares) != 0 || len(office.Orders) != 0 {
		t.Errorf("spares %+v, %+v; orders %+v", office.Spares, colo.Spares, office.Orders)
	}

	if d.Shop == nil {
		t.Fatal("no shop")
	}
	var ssd *ShopModel
	for i, m := range d.Shop.Models {
		if m.ID == "ssd-1tb" {
			ssd = &d.Shop.Models[i]
		}
		if m.ID == "switch-8p" && !reflect.DeepEqual(m.Sites, []string{"office"}) {
			t.Errorf("switch's sites %v, want the office alone", m.Sites)
		}
		if m.ID == "support-nbd" && (m.LeadTime != nil || m.Response != "within 9 business hours") {
			t.Errorf("support contract %+v", m)
		}
	}
	if len(d.Shop.Models) != 7 || ssd == nil || ssd.Mark != "more" || ssd.Reason != "Out of stock at the supplier" {
		t.Errorf("shop's models %+v", d.Shop.Models)
	}
	wantSizes := []ShopSize{
		{Size: Size{ID: "tower-1", VCPU: 4, RAMMB: 16384, DiskGB: 4000, PricePerMonth: "0.00"}, Mark: "shown"},
		{Size: Size{ID: "rack-1", VCPU: 2, RAMMB: 8192, DiskGB: 1000, PricePerMonth: "0.00"}, Mark: "shown"},
		{Size: Size{ID: "vm-2", VCPU: 2, RAMMB: 4096, DiskGB: 80, PricePerMonth: "30.00"}, Mark: "more", Reason: "Cloud servers come later"},
	}
	if !reflect.DeepEqual(d.Shop.Sizes, wantSizes) {
		t.Errorf("shop's sizes %+v", d.Shop.Sizes)
	}

	wantBoxes := []BoxCost{{ID: "app", PricePerMonth: "0.00", Owned: true}, {ID: "db", PricePerMonth: "0.00", Owned: true}}
	wantFees := []ServiceFee{
		{Subject: "line1", Label: "Pro internet line, The office", Amount: "70.00"},
		{Subject: "app", Label: "Next-business-day hardware support, App server", Amount: "25.00"},
	}
	c := d.Costs
	if !reflect.DeepEqual(c.Boxes, wantBoxes) || c.ServiceFees == nil || !reflect.DeepEqual(*c.ServiceFees, wantFees) ||
		c.HostingPerMonth != "0.00" || c.TotalPerMonth != "135.00" {
		t.Errorf("costs %+v, fees %+v", c, c.ServiceFees)
	}
	if d.Omniscient != nil {
		t.Error("the player view has an omniscient part")
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"monthly":null`) || strings.Contains(string(b), `"cause"`) {
		t.Errorf("the player document: %s", b)
	}
}

// A scenario without a hardware block has none of v0.4's hardware keys,
// in either view.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[rule_api_grows_by_addition]]
func TestNoHardwareKeysWithoutHardware(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	g := newGame(t, sc, set, sim.Options{})
	step(t, g, 3600)
	for _, v := range []View{Player, Omniscient} {
		doc := string(document(t, g, sc, v))
		for _, key := range []string{`"sites":`, `"player":`, `"inventory":`, `"shop":`, `"service_fees":`, `"owned":`, `"hardware":`,
			`"suppliers":`, `"player_at":`} {
			if strings.Contains(doc, key) {
				t.Errorf("%s view: %s in %s", v, key, doc)
			}
		}
	}
}

// A dead box's cause is in the omniscient view, never in the player's; the
// omniscient view gives the unwatched site's part statuses, arrays and
// power from the hardware state, the player view none.
//
// @test-link [[rule_omniscient_box_cause]]
// @test-link [[rule_two_views]]
// @test-link [[specification_v04_view_documents]]
func TestOmniscientCauseAndStatuses(t *testing.T) {
	g, sc := hardwareGame(t, `  - {id: psu-dies, kind: part_failure, target: p2, timing: {at: "2027-01-04T00:30:00Z"}, expect: felt}
`)
	player, omni := State(g, sc, Player), State(g, sc, Omniscient)
	if p2 := findPart(t, player, "p2"); p2.Status != nil {
		t.Errorf("player view: p2's status %s, want null", str(p2.Status))
	}
	if p2 := findPart(t, omni, "p2"); str(p2.Status) != "failed" {
		t.Errorf("omniscient view: p2's status %s, want failed", str(p2.Status))
	}
	if colo := omni.Inventory[1]; str(colo.Power) != "on" || str(colo.Arrays[0].State) != "ok" {
		t.Errorf("omniscient view: colo's power %s, db's array %s", str(colo.Power), str(colo.Arrays[0].State))
	}
	h := omni.Omniscient.Hardware
	if h == nil || len(h.Boxes) != 2 || str(h.Boxes[0].Cause) != "null" || str(h.Boxes[1].Cause) != "part" {
		t.Fatalf("omniscient hardware %+v", h)
	}
	for _, p := range h.Parts {
		if want := map[bool]string{true: "failed", false: "working"}[p.ID == "p2"]; p.Status != want || p.NextFailure != nil {
			t.Errorf("omniscient part %+v, want %s and no failure drawn", p, want)
		}
	}
	if len(h.Rebuilds) != 0 {
		t.Errorf("rebuilds %+v, want none", h.Rebuilds)
	}
	if player.Boxes[1].Action != nil {
		t.Errorf("player view: db's action %+v", player.Boxes[1].Action)
	}
}

// With the player away and the office offline, the player view has no
// data for the app server's readings; without remote hands it knows
// nothing of the office, while its remote hands keep it known, its power
// and statuses given; the omniscient view keeps the readings and the
// office's state.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[rule_hardware_status_known_only_where_someone_looks]]
func TestOfflineSiteInBothViews(t *testing.T) {
	const outage = `  - {id: outage, kind: network_outage, target: office, timing: {at: "2027-01-04T00:10:00Z"}, params: {duration: 2h}, expect: felt}
`
	attended, sc := hardwareGame(t, outage)
	hands := State(attended, sc, Player)
	for name, m := range hands.Boxes[0].Metrics {
		if m != nil {
			t.Errorf("with remote hands: app's %s %d, want no data", name, *m)
		}
	}
	if !hands.Sites[0].Known || !hands.Sites[0].Attended || str(hands.Inventory[0].Power) != "on" ||
		str(findPart(t, hands, "d1").Status) != "working" {
		t.Errorf("with remote hands: the office known %v, attended %v, power %s, d1 %s", hands.Sites[0].Known,
			hands.Sites[0].Attended, str(hands.Inventory[0].Power), str(findPart(t, hands, "d1").Status))
	}

	g, sc := hardwareGame(t, outage, withoutHands...)
	player, omni := State(g, sc, Player), State(g, sc, Omniscient)
	for name, m := range player.Boxes[0].Metrics {
		if m != nil {
			t.Errorf("player view: app's %s %d, want no data", name, *m)
		}
	}
	if len(omni.Boxes[0].Metrics) == 0 {
		t.Fatal("no metrics")
	}
	for name, m := range omni.Boxes[0].Metrics {
		if m == nil {
			t.Errorf("omniscient view: app's %s has no data", name)
		}
	}
	if player.Sites[0].Known || player.Inventory[0].Power != nil || findPart(t, player, "d1").Status != nil {
		t.Errorf("player view: the office known %v, power %s", player.Sites[0].Known, str(player.Inventory[0].Power))
	}
	if str(omni.Inventory[0].Power) != "on" || str(findPart(t, omni, "d1").Status) != "working" {
		t.Errorf("omniscient view: the office's power %s", str(omni.Inventory[0].Power))
	}
}

// A power cut on the watched office gives its power on battery and the
// instant the UPS runs out.
//
// @test-link [[rule_battery_ends_shown]]
func TestBatteryEndsShown(t *testing.T) {
	g, sc := hardwareGame(t, `  - {id: cut, kind: power_cut, target: office, timing: {at: "2027-01-04T00:50:00Z"}, params: {duration: 2h}, expect: felt}
`)
	office := State(g, sc, Player).Inventory[0]
	if str(office.Power) != "battery" || str(office.BatteryEnds) != "2027-01-04T01:40:00Z" {
		t.Errorf("office's power %s, battery ends %s; want battery to 01:40", str(office.Power), str(office.BatteryEnds))
	}
}

// psuDies fails the app server's power supply half an hour in; psuSpare
// gives the office a spare power supply.
const psuDies = `  - {id: psu-dies, kind: part_failure, target: p1, timing: {at: "2027-01-04T00:30:00Z"}, expect: felt}
`

var psuSpare = []string{"spares: {hdd-4tb-nas: 1}", "spares: {hdd-4tb-nas: 1, psu-550w: 1}"}

// A swap asked of the player from afar shows on their trip as then, and
// on the part as pending, at the arrival; a swap by the contractor starts
// the box's boot, shown with its start and end.
//
// @test-link [[rule_pending_swap_shown]]
// @test-link [[rule_hardware_work_shown_on_box]]
// @test-link [[rule_player_location]]
func TestTripThenPendingAndBoot(t *testing.T) {
	g, sc := hardwareGame(t, psuDies, psuSpare...)
	swap := func(by string) sim.Action {
		return sim.Action{Kind: "swap_part", Target: "p1", Params: registry.Block{
			"model": {Type: registry.Identifier, Text: "psu-550w"}, "by": {Type: registry.Enum, Text: by}}}
	}
	g.Queue(swap("contractor"))
	step(t, g, 1)
	app := State(g, sc, Player).Boxes[0]
	if a := app.Action; a == nil || a.Kind != "boot" || a.StartedTick != 3600 || a.DoneTick <= 3600 {
		t.Errorf("after the contractor's swap: app's action %+v, want a boot from tick 3600", a)
	}

	g2, sc2 := hardwareGame(t, psuDies, psuSpare...)
	g2.Queue(swap("self"))
	step(t, g2, 1)
	d := State(g2, sc2, Player)
	arrival := "2027-01-04T01:40:00Z"
	want := &PlayerPlace{Travelling: ptr("office"), Arriving: ptr(arrival),
		Then: []Waiting{{Action: "swap_part", Target: "p1", At: arrival}}}
	if !reflect.DeepEqual(d.Player, want) {
		t.Errorf("player %+v, want %+v", d.Player, want)
	}
	if p1 := findPart(t, d, "p1"); p1.Pending == nil || *p1.Pending != (Pending{Action: "swap_part", At: arrival}) {
		t.Errorf("p1's pending %+v", p1.Pending)
	}
	step(t, g2, 2400)
	d = State(g2, sc2, Player)
	if str(d.Player.Site) != "office" || len(d.Player.Then) != 0 || findPart(t, d, "p1").Pending != nil || !d.Sites[0].Attended {
		t.Errorf("after the arrival: player %+v, p1 pending %+v", d.Player, findPart(t, d, "p1").Pending)
	}
}

// A size marked hidden is out of the player's catalogue and shop until it
// is in a box's resize list, in the omniscient view's.
//
// @test-link [[rule_shop_lists_what_can_be_bought_now]]
func TestHiddenSizeOutOfThePlayersShop(t *testing.T) {
	g, sc := hardwareGame(t, "", `shop: more, reason: "Cloud servers come later"`, "shop: hidden")
	has := func(d Document) (catalogue, shop bool) {
		for _, z := range d.Catalogue.Sizes {
			catalogue = catalogue || z.ID == "vm-2"
		}
		for _, z := range d.Shop.Sizes {
			shop = shop || z.ID == "vm-2"
		}
		return catalogue, shop
	}
	if c, s := has(State(g, sc, Player)); c || s {
		t.Errorf("player view: vm-2 in the catalogue %v, in the shop %v", c, s)
	}
	if c, s := has(State(g, sc, Omniscient)); !c || !s {
		t.Errorf("omniscient view: vm-2 in the catalogue %v, in the shop %v", c, s)
	}
}

// With failure_curve disclosed, each part and each shop model with a
// curve carries its preset's; without, none does.
//
// @test-link [[req_hardware_player_view]]
// @test-link [[rule_failure_curve_disclosure]]
func TestFailureCurveDisclosed(t *testing.T) {
	g, sc := hardwareGame(t, "")
	if findPart(t, State(g, sc, Player), "d1").FailureCurve != nil {
		t.Error("a curve shown undisclosed")
	}
	g, sc = hardwareGame(t, "", "hardware:\n  models:\n", "hardware:\n  disclose: [failure_curve]\n  models:\n")
	d := State(g, sc, Player)
	if c := findPart(t, d, "d1").FailureCurve; c == nil || c.Unit != "afr" || len(c.Bands) == 0 || c.Bands[0].From != 0 {
		t.Errorf("d1's curve %+v", c)
	}
	if c := findPart(t, d, "line1").FailureCurve; c == nil || c.Unit != "per_year" {
		t.Errorf("line1's curve %+v", c)
	}
}

// A clock in the server's words.
//
// @test-link [[req_supplier_interface]]
func TestClockWords(t *testing.T) {
	for _, c := range []struct {
		clock, want string
		hours       int64
		bestEffort  bool
	}{
		{"business", "within 9 business hours", 9, false},
		{"business", "best effort, 3 business days", 27, true},
		{"business", "best effort, 1 business day", 9, true},
		{"business", "within 10 business hours", 10, true},
		{"always", "within 4 hours", 4, false},
		{"always", "within 1 hour", 1, true},
	} {
		if got := ClockWords(clockOf(c.clock, c.hours), c.bestEffort); got != c.want {
			t.Errorf("%s %d: %q, want %q", c.clock, c.hours, got, c.want)
		}
	}
}

func clockOf(clock string, hours int64) hardware.Clock {
	return hardware.Clock{Clock: clock, Hours: hours}
}

// ui-hardware's suppliers are the colo's landlord, the office line's isp
// and the app server's vendor, each with what it covers, its clock in
// words and its sites' business hours; a ticket opened on line1 is listed
// with its instants and its part's label, and stays once closed.
//
// @test-link [[req_supplier_interface]]
// @test-link [[specification_v04_view_documents]]
func TestSuppliersAndTickets(t *testing.T) {
	g, sc := hardwareGame(t, "", "  actions: [restart]\n", "  actions: [restart, open_ticket]\n")
	d := State(g, sc, Player)
	hours := `"business_hours":[{"site":"%s","from":"09:00","to":"18:00"}]`
	want := `[{"id":"landlord:colo","kind":"landlord","label":"The colo's landlord","covers":{"sites":["colo"],"parts":["line2"]},` +
		`"clock":"within 9 business hours",` + fmt.Sprintf(hours, "colo") + `},` +
		`{"id":"isp:isp-pro","kind":"isp","label":"Pro internet line","covers":{"sites":["office"],"parts":["line1"]},` +
		`"clock":"within 9 business hours",` + fmt.Sprintf(hours, "office") + `},` +
		`{"id":"vendor:support-nbd","kind":"vendor","label":"Next-business-day hardware support",` +
		`"covers":{"sites":["office"],"parts":["d1","d2","p1"]},"clock":"within 9 business hours",` + fmt.Sprintf(hours, "office") + `}]`
	if b, _ := json.Marshal(d.Suppliers); string(b) != want {
		t.Errorf("suppliers\n got %s\nwant %s", b, want)
	}
	if d.Tickets == nil || len(*d.Tickets) != 0 {
		t.Fatalf("tickets %v, want none", d.Tickets)
	}
	g.Queue(sim.Action{Kind: "open_ticket", Target: "line1", Params: registry.Block{"about": {Type: registry.Enum, Text: "down"}}})
	step(t, g, 1)
	// Opened Monday 02:00 local, before the office's hours: nine business
	// hours end at 18:00 local, 17:00 UTC.
	ticket := `[{"id":"ticket-1","supplier":"isp:isp-pro","part":"line1","part_label":"Internet line line1 at The office",` +
		`"about":"down","opened":"2027-01-04T01:00:00Z","status":"%s","expected_by":"2027-01-04T17:00:00Z",` +
		`"known_incident_at":null,"closed":%s}]`
	for _, v := range []View{Player, Omniscient} {
		if b, _ := json.Marshal(State(g, sc, v).Tickets); string(b) != fmt.Sprintf(ticket, "open", "null") {
			t.Errorf("%s view's tickets %s", v, b)
		}
	}
	step(t, g, 16*3600)
	if b, _ := json.Marshal(State(g, sc, Player).Tickets); string(b) != fmt.Sprintf(ticket, "no_fault_found", `"2027-01-04T17:00:00Z"`) {
		t.Errorf("the ticket closed: %s", b)
	}
}

// An objective names what it judges without an id: a push objective
// carries its push's target segment, an account_renews objective its
// account's label from the scenario, held or not yet, in the scenarios
// listing and in both views of the state; another kind carries neither.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[rule_objective_push_prospects_lost_at_most]]
// @test-link [[rule_objective_account_renews]]
func TestObjectiveNames(t *testing.T) {
	set := registries(t)
	src := strings.Replace(v03Scenario,
		"        - {kind: add_objective, objective: {kind: mrr_at_least, params: {amount: \"1.00\", on: \"+30d\"}}}\n",
		"        - {kind: add_objective, objective: {kind: account_renews, params: {segment: firms, account: hartley}}}\n", 1)
	src = strings.Replace(src, "  - {kind: account_renews, params: {segment: firms, account: brill}}\n",
		"  - {kind: account_renews, params: {segment: firms, account: brill}}\n"+
			"  - {kind: push_prospects_lost_at_most, params: {push: launch, at_most: 30}}\n", 1)
	src += "  - {id: launch, kind: marketing_push, target: bakeries, timing: {at: \"2027-01-05T10:00:00Z\"}, " +
		"params: {prospects: 600, duration: \"2h\", announce: ahead, ahead: \"12h\"}, expect: felt}\n"
	sc, err := scenario.Load(set, []byte(src), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Names{{}, {}, {}, {}, {AccountLabel: "Brill LLP"}, {Segment: "bakeries"}}
	listed := ScenarioObjectives(sc)
	if len(listed) != len(want) {
		t.Fatalf("listed objectives %+v", listed)
	}
	for i, o := range listed {
		if o.Names != want[i] {
			t.Errorf("listed objective %d (%s): names %+v, want %+v", i, o.Kind, o.Names, want[i])
		}
	}
	b, err := json.Marshal(listed[5])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"segment":"bakeries"`) || strings.Contains(string(b), "account_label") {
		t.Errorf("listed push objective %s", b)
	}

	g := newGame(t, sc, set, sim.Options{})
	step(t, g, 3601) // the offer opens an hour in
	g.Queue(sim.Action{Kind: "accept_offer", Target: "deal"})
	step(t, g, 1)
	want = append(want, Names{AccountLabel: "Hartley Group"})
	for _, v := range []View{Player, Omniscient} {
		d := State(g, sc, v)
		if len(d.Objectives) != len(want) {
			t.Fatalf("%s: objectives %+v", v, d.Objectives)
		}
		for i, o := range d.Objectives {
			if o.Names != want[i] {
				t.Errorf("%s: objective %d (%s): names %+v, want %+v", v, i, o.Kind, o.Names, want[i])
			}
		}
	}
}
