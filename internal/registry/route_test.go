package registry_test

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
)

// TestEveryActionHasARoute checks every registered action gets the route its
// kind is meant for, in the precedence offer, policy, hardware, box.
//
// @test-link [[api_registry_entry_interfaces]]
func TestEveryActionHasARoute(t *testing.T) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	want := map[string]registry.Route{
		"restart":       registry.RouteBox,
		"resize":        registry.RouteBox,
		"rebuild_array": registry.RouteBox,
		"restore":       registry.RouteBox,
		"accept_offer":  registry.RouteOffer,
		"decline_offer": registry.RouteOffer,
		"set_policy":    registry.RoutePolicy,
		"backup":        registry.RoutePolicy,
		"go_on_site":    registry.RouteHardware,
		"order_part":    registry.RouteHardware,
		"swap_part":     registry.RouteHardware,
		"install_part":  registry.RouteHardware,
		"open_ticket":   registry.RouteHardware,
	}
	entries := set.Actions.Entries()
	for _, e := range entries {
		w, known := want[e.Name]
		if !known {
			t.Errorf("action %s has no expected route in this test: add it", e.Name)
			continue
		}
		if got := registry.RouteOf(e.Impl); got != w {
			t.Errorf("action %s: route %d, want %d", e.Name, got, w)
		}
	}
	if len(entries) < len(want) {
		t.Errorf("%d registered actions, the test expects %d", len(entries), len(want))
	}
}
