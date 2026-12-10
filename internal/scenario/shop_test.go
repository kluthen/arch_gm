package scenario

import (
	"bytes"
	"testing"
)

// shopEvents replaces hardware-minimal's empty events with events, and lets
// it answer offers.
func shopEvents(t *testing.T, events string) []byte {
	t.Helper()
	data := editHardware(t, "events: []\n", "events:\n"+events)
	return bytes.Replace(data, []byte("  actions: [restart]\n"), []byte("  actions: [restart, accept_offer, decline_offer]\n"), 1)
}

// A model or a size given shop: shown loads with no mark, and so has the
// canonical JSON and hash of one with none; a size's more is written.
//
// @test-link [[specification_scenario_canonical_json]]
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[rule_shop_lists_what_can_be_bought_now]]
func TestModelShownIsNoMark(t *testing.T) {
	reg := realEntries(t)
	cat := testCatalogue(t, reg)
	plain := mustLoad(t, reg, readFile(t, hardwareMinimal), Input{Hardware: cat})
	shown := mustLoad(t, reg, editHardware(t, "    - {use: psu-550w}", "    - {use: psu-550w, shop: shown}"), Input{Hardware: cat})
	if m, _ := shown.Hardware.Model("psu-550w"); m.Shop != "" {
		t.Errorf("a model marked shown loads with mark %q, want none", m.Shop)
	}
	if a, b := canonical(t, reg, plain), canonical(t, reg, shown); !bytes.Equal(a, b) {
		t.Errorf("shown changes the canonical JSON:\n%s\n%s", a, b)
	}
	h1, err1 := Hash(reg, plain)
	h2, err2 := Hash(reg, shown)
	if err1 != nil || err2 != nil || h1 != h2 {
		t.Errorf("hashes %s, %s (%v, %v); want equal", h1, h2, err1, err2)
	}
	size := mustLoad(t, reg, editHardware(t, `price_per_month: "0.00"}`, `price_per_month: "0.00", shop: shown}`), Input{Hardware: cat})
	if size.Catalogue.Sizes[0].Shop != "" {
		t.Errorf("a size marked shown loads with mark %q, want none", size.Catalogue.Sizes[0].Shop)
	}
	h3, err3 := Hash(reg, size)
	if a, b := canonical(t, reg, plain), canonical(t, reg, size); !bytes.Equal(a, b) || err3 != nil || h3 != h1 {
		t.Errorf("a size's shown changes the canonical JSON or the hash (%v):\n%s\n%s", err3, a, b)
	}
	more := mustLoad(t, reg, editHardware(t, `price_per_month: "0.00"}`, `price_per_month: "0.00", shop: more, reason: "Sold out"}`), Input{Hardware: cat})
	if c := canonical(t, reg, more); !bytes.Contains(c, []byte(`"price_per_month":"0.00","shop":"more","reason":"Sold out"}`)) {
		t.Errorf("a size's more is not written:\n%s", c)
	}
}

// unlock_models and catalogue_change name models the scenario lists; a
// catalogue_change sets at least one of price, lead_time, shop and reason.
//
// @test-link [[rule_unlock_models_offer_effect]]
// @test-link [[rule_catalogue_change_event]]
// @test-link [[entity_scenario_finding]]
func TestShopReferences(t *testing.T) {
	reg := realEntries(t)
	cat := testCatalogue(t, reg)
	ok := shopEvents(t, `  - id: vendor
    kind: opportunity
    timing: {at: "2027-01-20T09:00:00Z"}
    params:
      category: tech
      title: "A vendor"
      offer: "A vendor partnership."
      answer_within: "3d"
      effects:
        - {kind: unlock_models, models: [switch-8p, isp-pro]}
    expect: offered
  - id: shortage
    kind: catalogue_change
    timing: {at: "2027-01-21T09:00:00Z"}
    params: {model: hdd-4tb-nas, price: "240.00", shop: more, reason: "None in stock"}
    expect: unnoticed
`)
	s := mustLoad(t, reg, ok, Input{Hardware: cat})
	back := mustLoad(t, reg, canonical(t, reg, s), Input{JSON: true})
	if !bytes.Equal(canonical(t, reg, back), canonical(t, reg, s)) {
		t.Error("the canonical JSON does not load back to the same bytes")
	}
	for _, c := range []struct {
		what, events string
		want         fixture
	}{
		{"unlock_models naming no model", `  - id: vendor
    kind: opportunity
    timing: {at: "2027-01-20T09:00:00Z"}
    params:
      category: tech
      title: "A vendor"
      offer: "A vendor partnership."
      answer_within: "3d"
      effects:
        - {kind: unlock_models, models: [switch-8p, nas-9000]}
    expect: offered
`, fixture{3, CodeUnknownReference, 0, "events[0].params.effects[0].models[1]"}},
		{"catalogue_change naming no model", `  - id: shortage
    kind: catalogue_change
    timing: {at: "2027-01-21T09:00:00Z"}
    params: {model: nas-9000, price: "240.00"}
    expect: unnoticed
`, fixture{3, CodeUnknownReference, 0, "events[0].params.model"}},
		{"catalogue_change setting nothing", `  - id: shortage
    kind: catalogue_change
    timing: {at: "2027-01-21T09:00:00Z"}
    params: {model: hdd-4tb-nas}
    expect: unnoticed
`, fixture{3, CodeMissingField, 0, "events[0].params"}},
		{"catalogue_change declared felt", `  - id: shortage
    kind: catalogue_change
    timing: {at: "2027-01-21T09:00:00Z"}
    params: {model: hdd-4tb-nas, lead_time: 21d}
    expect: felt
`, fixture{3, CodeExpectNotForKind, 0, "events[0].expect"}},
	} {
		_, err := Load(reg, shopEvents(t, c.events), Input{Hardware: cat})
		fs, _ := err.(Findings)
		if len(fs) != 1 || fs[0].Stage != c.want.stage || fs[0].Code != c.want.code || fs[0].Path != c.want.path {
			t.Errorf("%s: %v, want %s at %s", c.what, err, c.want.code, c.want.path)
		}
	}
}
