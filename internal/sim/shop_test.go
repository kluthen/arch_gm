package sim

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// shopModels marks the fixture's disk hidden and its power supply more,
// with a reason, and adds a shared site with no parts.
var shopModels = []string{
	"    - {use: hdd-4tb-nas}", "    - {use: hdd-4tb-nas, shop: hidden}",
	"    - {use: psu-550w}", "    - {use: psu-550w, shop: more, reason: \"None in stock\"}",
	"      parts:\n        - {id: line1, model: isp-pro}\n",
	"      parts:\n        - {id: line1, model: isp-pro}\n" +
		"    - {id: colo, kind: shared, label: \"The colo\", utc_offset: \"+01:00\", travel: {time: 1h, cost: \"20.00\"}}\n",
}

// shopEvents replaces the fixture's events and lets it answer offers.
func shopEvents(events string) []string {
	return []string{fixtureEvents, "events:\n" + events, "  actions: [restart]\n", "  actions: [restart, accept_offer, decline_offer]\n"}
}

func micros(units int64) money.Amount { return money.Amount(units * money.MicrosPerUnit) }

// findModel is the shop's model of that id.
func findModel(t *testing.T, g *Game, id string) ShopModel {
	t.Helper()
	for _, m := range g.Shop() {
		if m.ID == id {
			return m
		}
	}
	t.Fatalf("no model %s in the shop", id)
	return ShopModel{}
}

// The shop starts as the scenario's resolved models, in their order: an
// unmarked model shown, the others with their mark and reason; each may be
// ordered on every site, but network gear never on shared premises.
//
// @test-link [[specification_shop_state]]
// @test-link [[rule_shop_lists_what_can_be_bought_now]]
func TestShopStartsAsTheScenario(t *testing.T) {
	g := newHardwareGame(t, Options{}, shopModels...)
	want := []ShopModel{
		{ID: "hdd-4tb-nas", Kind: "disk", Label: "4 TB NAS hard drive", LeadTime: 3 * 24 * time.Hour,
			Mark: "hidden", Sites: []string{"office", "colo"}},
		{ID: "psu-550w", Kind: "psu", Label: "550 W power supply", LeadTime: 3 * 24 * time.Hour,
			Mark: "more", Reason: "None in stock", Sites: []string{"office", "colo"}},
		{ID: "isp-pro", Kind: "isp_line", Label: "Pro internet line", LeadTime: 10 * 24 * time.Hour,
			Mark: "shown", Sites: []string{"office"}},
	}
	got := g.Shop()
	if len(got) != len(want) {
		t.Fatalf("shop %+v", got)
	}
	for i := range want {
		w := want[i]
		m, _ := g.sc.Hardware.Model(w.ID)
		w.Price = m.Price // the scenario's, resolved from the catalogue
		if !shopModelEqual(got[i], w) {
			t.Errorf("model %d: %+v, want %+v", i, got[i], w)
		}
	}
	if newHardwareGame(t, Options{}).Shop()[0].Mark != "shown" {
		t.Error("an unmarked model is not shown")
	}
}

// A hidden model named by an accepted offer's unlock_models is shown from
// the accepting tick; until then it stays hidden.
//
// @test-link [[rule_unlock_models_offer_effect]]
// @test-link [[specification_shop_state]]
// @test-link [[req_offer_effects]]
func TestUnlockModelsShowsAHiddenModel(t *testing.T) {
	edits := append(slices.Clone(shopModels), shopEvents(`  - id: vendor
    kind: opportunity
    timing: {at: "2027-01-05T09:00:00Z"}
    params:
      category: tech
      title: "A vendor"
      offer: "A partnership with a disk vendor."
      answer_within: "3d"
      effects:
        - {kind: unlock_models, models: [hdd-4tb-nas]}
    expect: offered
`)...)
	idle := newHardwareGame(t, Options{}, edits...)
	g := newHardwareGame(t, Options{Accept: []int{0}}, edits...)
	open := g.clock.ticksTo(time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC))
	stepTo(t, g, open)
	if m := findModel(t, g, "hdd-4tb-nas"); m.Mark != "hidden" {
		t.Fatalf("before the offer: %s", m.Mark)
	}
	stepTo(t, g, open+1)
	stepTo(t, idle, open+1)
	if m := findModel(t, g, "hdd-4tb-nas"); m.Mark != "shown" {
		t.Errorf("after the acceptance: %s, want shown", m.Mark)
	}
	if m := findModel(t, idle, "hdd-4tb-nas"); m.Mark != "hidden" {
		t.Errorf("offer not accepted: %s, want hidden", m.Mark)
	}
	if m := findModel(t, g, "psu-550w"); m.Mark != "more" {
		t.Errorf("a model the offer does not name: %s", m.Mark)
	}
	r := roundTrip(t, g)
	if !slices.EqualFunc(r.Shop(), g.Shop(), shopModelEqual) {
		t.Errorf("restored shop %+v, want %+v", r.Shop(), g.Shop())
	}
}

// A catalogue_change sets its fields at its tick: a shortage raises the
// disk's price and lead time and marks it more with its reason, a later one
// ends it; one setting a field to its current value fires with effect too.
//
// @test-link [[rule_catalogue_change_event]]
// @test-link [[specification_shop_state]]
// @test-link [[rule_event_declares_felt_or_unnoticed]]
func TestCatalogueChangeShortage(t *testing.T) {
	g := newHardwareGame(t, Options{}, fixtureEvents, `events:
  - id: shortage
    kind: catalogue_change
    timing: {at: "2027-01-05T00:00:00Z"}
    params: {model: hdd-4tb-nas, price: "240.00", lead_time: 21d, shop: more, reason: "None in stock"}
    expect: unnoticed
  - id: restock
    kind: catalogue_change
    timing: {at: "2027-01-20T00:00:00Z"}
    params: {model: hdd-4tb-nas, price: "120.00", lead_time: 3d, shop: shown, reason: ""}
    expect: unnoticed
  - id: same
    kind: catalogue_change
    timing: {at: "2027-01-21T00:00:00Z"}
    params: {model: psu-550w, lead_time: 3d}
    expect: unnoticed
`)
	before := findModel(t, g, "hdd-4tb-nas")
	shortage := g.clock.ticksTo(time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC))
	stepTo(t, g, shortage)
	if m := findModel(t, g, "hdd-4tb-nas"); !shopModelEqual(m, before) {
		t.Fatalf("before its tick: %+v", m)
	}
	stepTo(t, g, shortage+1)
	m := findModel(t, g, "hdd-4tb-nas")
	if m.Price != micros(240) || m.LeadTime != 21*24*time.Hour || m.Mark != "more" || m.Reason != "None in stock" {
		t.Errorf("the shortage: %+v", m)
	}
	r := roundTrip(t, g)
	if !slices.EqualFunc(r.Shop(), g.Shop(), shopModelEqual) {
		t.Errorf("restored shop %+v, want %+v", r.Shop(), g.Shop())
	}
	stepTo(t, g, g.clock.ticksTo(time.Date(2027, 1, 22, 0, 0, 0, 0, time.UTC)))
	m = findModel(t, g, "hdd-4tb-nas")
	if m.Price != micros(120) || m.LeadTime != 3*24*time.Hour || m.Mark != "shown" || m.Reason != "" {
		t.Errorf("the shortage ended: %+v", m)
	}
	for i, ev := range g.Events() {
		if ev.Outcome != EventFiredWithEffect {
			t.Errorf("event %d %s: %s, want fired with effect", i, ev.ID, ev.Outcome)
		}
	}
	// A mark byte out of range is refused: the last model's mark is
	// followed by its empty reason's length, then by the player's location
	// (their site, no trip, the last arrival: 17 bytes), then by the one
	// site box's rebuild count and its work's kind, none.
	state, outputs := g.Encode(), g.EncodeOutputs()
	bad := slices.Clone(state)
	bad[len(bad)-35] = 3
	if _, err := Restore(g.sc, g.set, bad, outputs); err == nil {
		t.Error("a shop mark out of range was restored")
	}
}

// A size marked more or hidden starts out of every box's resize list,
// whatever availability.sizes gives; an accepted unlock_sizes adds a hidden
// one for its box, never a more one; an unmarked size behaves as before.
//
// @test-link [[rule_shop_lists_what_can_be_bought_now]]
// @test-link [[specification_availability_state]]
// @test-link [[rule_resize_action]]
func TestMarkedSizesAndResize(t *testing.T) {
	edits := []string{
		`    - {id: db-1,    for: database, vcpu: 1, ram_mb: 2048,  disk_gb: 20,   price_per_month: "25.00"}`,
		`    - {id: db-1,    for: database, vcpu: 1, ram_mb: 2048,  disk_gb: 20,   price_per_month: "25.00"}
    - {id: db-2, for: database, vcpu: 2, ram_mb: 4096, disk_gb: 40, price_per_month: "50.00", shop: more, reason: "Sold out"}
    - {id: db-3, for: database, vcpu: 4, ram_mb: 8192, disk_gb: 80, price_per_month: "90.00", shop: hidden}
    - {id: db-4, for: database, vcpu: 8, ram_mb: 16384, disk_gb: 160, price_per_month: "170.00"}`,
		"  sizes: {app: [tower-1], db: [db-1]}", "  sizes: {app: [tower-1], db: [db-1, db-2, db-3]}",
	}
	edits = append(edits, shopEvents(`  - id: discount
    kind: opportunity
    timing: {at: "2027-01-05T09:00:00Z"}
    params:
      category: tech
      title: "Bigger databases"
      offer: "Bigger databases."
      answer_within: "3d"
      effects:
        - {kind: unlock_sizes, box: db, sizes: [db-2, db-3, db-4]}
    expect: offered
`)...)
	g := newHardwareGame(t, Options{Accept: []int{0}}, edits...)
	if got := g.AvailableSizes(1); !slices.Equal(got, []string{"db-1"}) {
		t.Errorf("at the start: %v, want [db-1]", got)
	}
	open := g.clock.ticksTo(time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC))
	stepTo(t, g, open+1)
	if got := g.AvailableSizes(1); !slices.Equal(got, []string{"db-1", "db-3", "db-4"}) {
		t.Errorf("after the acceptance: %v, want [db-1 db-3 db-4]", got)
	}
	r := roundTrip(t, g)
	if !slices.Equal(r.AvailableSizes(1), g.AvailableSizes(1)) {
		t.Errorf("restored %v, want %v", r.AvailableSizes(1), g.AvailableSizes(1))
	}
}

// A ChangeModel through the game sets only the fields given.
//
// @test-link [[specification_shop_state]]
func TestChangeModelSetsWhatItGives(t *testing.T) {
	g := newHardwareGame(t, Options{}, shopModels...)
	before := findModel(t, g, "psu-550w")
	d := 7 * 24 * time.Hour
	eventGame(g).ChangeModel("psu-550w", registry.ModelChange{LeadTime: &d})
	m := findModel(t, g, "psu-550w")
	if m.LeadTime != d || m.Price != before.Price || m.Mark != before.Mark || m.Reason != before.Reason {
		t.Errorf("lead time only: %+v, was %+v", m, before)
	}
}

func shopModelEqual(a, b ShopModel) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.Label == b.Label && a.Price == b.Price && a.LeadTime == b.LeadTime &&
		a.Mark == b.Mark && a.Reason == b.Reason && slices.Equal(a.Sites, b.Sites)
}

// roundTrip restores g from its encoding and checks it encodes back to the
// same bytes.
func roundTrip(t *testing.T, g *Game) *Game {
	t.Helper()
	state, outputs := g.Encode(), g.EncodeOutputs()
	r, err := Restore(g.sc, g.set, state, outputs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) {
		t.Fatal("the restored game encodes to other bytes")
	}
	return r
}
