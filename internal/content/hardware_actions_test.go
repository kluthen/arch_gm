package content

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The models of the hardware actions' tests: two disks of different
// capacities, a power supply, a switch, a UPS, a line shown and one not,
// and a support contract.
var testModels = []registry.ModelFacts{
	{ID: "hdd-4tb", Kind: "disk", Place: registry.PlaceArray, Spare: true, Shown: true, CapacityGB: 4000},
	{ID: "ssd-1tb", Kind: "disk", Place: registry.PlaceArray, Spare: true, Shown: true, CapacityGB: 1000},
	{ID: "psu", Kind: "psu", Place: registry.PlaceBox, Spare: true, Shown: true},
	{ID: "switch", Kind: "switch", Place: registry.PlaceSite, Spare: true, Shown: true},
	{ID: "ups", Kind: "ups", Place: registry.PlaceSite, Spare: true, Shown: false},
	{ID: "line", Kind: "isp_line", Place: registry.PlaceSite, Monthly: true, Shown: true},
	{ID: "line-more", Kind: "isp_line", Place: registry.PlaceSite, Monthly: true, Shown: false},
	{ID: "support", Kind: "support_contract", Place: registry.PlaceNone, Monthly: true, Shown: true},
}

func modelAction(t *testing.T, name string) (registry.Entry[registry.Action], registry.ModelAction) {
	t.Helper()
	e, err := set(t).Actions.Lookup(name)
	if err != nil {
		t.Fatal(err)
	}
	h, ok := e.Impl.(registry.ModelAction)
	if !ok {
		t.Fatalf("%s is no model action", name)
	}
	return e, h
}

// order_part targets a site; it offers the shown models of a part kind
// kept as spares that the site holds, each with the room left under 20,
// at most 10, and a model at the limit not at all; never a line or a
// contract. Its effect is the order.
//
// @test-link [[rule_order_part_action]]
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_listing_target_kind]]
func TestOrderPart(t *testing.T) {
	e, h := modelAction(t, "order_part")
	if !slices.Equal(h.Targets(), []registry.TargetKind{registry.TargetSite}) {
		t.Errorf("targets %v", h.Targets())
	}
	v := fakeView{models: testModels, stock: map[string]int64{"hdd-4tb": 18, "ssd-1tb": 20, "psu": 3}}
	want := []registry.ModelChoice{{Model: "hdd-4tb", MaxCount: 2}, {Model: "psu", MaxCount: 10}, {Model: "switch", MaxCount: 10}}
	if got := h.ModelChoices(v, registry.TargetSite, 0); !slices.Equal(got, want) {
		t.Errorf("choices %+v, want %+v", got, want)
	}
	v.shared = true
	if got := h.ModelChoices(v, registry.TargetSite, 0); len(got) != 2 {
		t.Errorf("on shared premises: %+v, want no switch", got)
	}
	if !h.AvailableOn(v, registry.TargetSite, 0) || h.AvailableOn(fakeView{models: testModels[4:]}, registry.TargetSite, 0) {
		t.Error("available with a model to order, and only then")
	}
	g := &fakeGame{}
	h.ApplyOn(g, registry.TargetSite, 1, check(t, e.Params, block(map[string]registry.Raw{"model": str("psu"), "count": num("3")})))
	if !slices.Equal(g.hw, []string{"order 1 psu 3"}) {
		t.Errorf("effect %v", g.hw)
	}
}

// swap_part targets a part; it offers the spares of its kind at its site,
// a disk at least as large, and is not offered while a swap of it waits
// for the player's arrival. Its effect is the swap by the doer.
//
// @test-link [[rule_swap_part_action]]
// @test-link [[rule_listing_target_kind]]
func TestSwapPart(t *testing.T) {
	e, h := modelAction(t, "swap_part")
	if !slices.Equal(h.Targets(), []registry.TargetKind{registry.TargetPart}) || h.HandsFree(fakeView{}, nil) {
		t.Errorf("targets %v; a swap needs hands", h.Targets())
	}
	v := fakeView{models: testModels, partModel: "hdd-4tb", spares: map[string]int64{"hdd-4tb": 1, "ssd-1tb": 2, "psu": 1}}
	if got := h.ModelChoices(v, registry.TargetPart, 0); !slices.Equal(got, []registry.ModelChoice{{Model: "hdd-4tb"}}) {
		t.Errorf("for a 4 TB disk: %+v", got)
	}
	v.partModel = "ssd-1tb"
	if got := h.ModelChoices(v, registry.TargetPart, 0); len(got) != 2 {
		t.Errorf("for a 1 TB disk: %+v, want both disks", got)
	}
	if !h.AvailableOn(v, registry.TargetPart, 0) {
		t.Error("not available with a spare")
	}
	v.awaiting = true
	if h.AvailableOn(v, registry.TargetPart, 0) {
		t.Error("available while a swap awaits the player's arrival")
	}
	v = fakeView{models: testModels, partModel: "line", spares: map[string]int64{}}
	if h.AvailableOn(v, registry.TargetPart, 0) {
		t.Error("a line swapped")
	}
	g := &fakeGame{}
	h.ApplyOn(g, registry.TargetPart, 2, check(t, e.Params, block(map[string]registry.Raw{"model": str("ssd-1tb"), "by": str("contractor")})))
	if !slices.Equal(g.hw, []string{"swap 2 ssd-1tb contractor"}) {
		t.Errorf("effect %v", g.hw)
	}
}

// install_part targets a box, for a power supply, or a site, for a switch,
// a UPS or a line; it offers a spare with a free place for it, or a line
// shown in the shop with a free place; never a disk. A line needs no
// hands, and the simulation hands it over without by: its effect is the
// subscription.
//
// @test-link [[rule_install_part_action]]
// @test-link [[rule_listing_target_kind]]
func TestInstallPart(t *testing.T) {
	e, h := modelAction(t, "install_part")
	if !slices.Equal(h.Targets(), []registry.TargetKind{registry.TargetBox, registry.TargetSite}) {
		t.Errorf("targets %v", h.Targets())
	}
	v := fakeView{models: testModels, spares: map[string]int64{"hdd-4tb": 3, "psu": 1, "switch": 1, "ups": 1},
		free: map[string]int{"psu": 1, "switch": 1, "ups": 1, "isp_line": 1, "disk": 2}}
	if got := h.ModelChoices(v, registry.TargetBox, 0); !slices.Equal(got, []registry.ModelChoice{{Model: "psu"}}) {
		t.Errorf("on a box: %+v", got)
	}
	want := []registry.ModelChoice{{Model: "switch"}, {Model: "ups"}, {Model: "line"}}
	if got := h.ModelChoices(v, registry.TargetSite, 0); !slices.Equal(got, want) {
		t.Errorf("on a site: %+v, want %+v", got, want)
	}
	v.free = map[string]int{"switch": 1}
	if got := h.ModelChoices(v, registry.TargetSite, 0); !slices.Equal(got, []registry.ModelChoice{{Model: "switch"}}) {
		t.Errorf("with a free place for a switch only: %+v", got)
	}
	v.shared = true
	if h.AvailableOn(v, registry.TargetSite, 0) {
		t.Error("a switch installed on shared premises")
	}
	line := block(map[string]registry.Raw{"model": str("line")})
	if !h.HandsFree(v, check(t, e.Params, line)) || h.HandsFree(v, check(t, e.Params, block(map[string]registry.Raw{"model": str("psu")}))) {
		t.Error("a line needs no hands, a power supply does")
	}
	g := &fakeGame{}
	h.ApplyOn(g, registry.TargetBox, 0, check(t, e.Params, block(map[string]registry.Raw{"model": str("psu"), "by": str("self")})))
	h.ApplyOn(g, registry.TargetSite, 1, check(t, e.Params, block(map[string]registry.Raw{"model": str("switch"), "by": str("remote_hands")})))
	h.ApplyOn(g, registry.TargetSite, 1, check(t, e.Params, line))
	want2 := []string{"install box 0 psu self", "install site 1 switch remote_hands", "subscribe 1 line"}
	if !slices.Equal(g.hw, want2) {
		t.Errorf("effects %v, want %v", g.hw, want2)
	}
}
