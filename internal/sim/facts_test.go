package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// The coordinator's table (MS v0.5.2 §6.1) hands each fact to its receiver,
// chosen by the fact alone: a box's change, power back and a reinstall's end
// to boxlife; an array's data lost and a restoring box's change to
// durability; a restoring box's change and the swap's boot, returned by boxlife, to durability and the site; a notice to the outbox; the
// player's arrival and a failure to record to the coordinator. What each
// receiver does with it is pinned by the order tests (order_hardware_test.go).
//
// @test-link [[specification_sim_fact_routing]]
func TestFactRoutes(t *testing.T) {
	for _, c := range []struct {
		kind site.FactKind
		to   receiver
	}{
		{site.FactBoxChanged, toBoxlife},
		{site.FactPowerBack, toBoxlife},
		{site.FactDataLost, toDurability},
		{site.FactReinstallEnded, toBoxlife},
		{site.FactNotice, toOutbox},
		{site.FactArrived, toCoordinator},
		{site.FactFailure, toCoordinator},
	} {
		r := routeFact(site.Fact{Kind: c.kind})
		if r.to != c.to || r.hand == nil {
			t.Errorf("fact kind %d: to %d, hand set %v; want to %d, hand set", c.kind, r.to, r.hand != nil, c.to)
		}
	}
}

// What boxlife returns is handed on by a table of its own (spec D610): "a
// restoring box changed" to durability, "the swap booted the box" to the
// site.
//
// @test-link [[specification_sim_fact_routing]]
func TestBoxlifeReturnsRoutes(t *testing.T) {
	for _, c := range []struct {
		result settled
		to     receiver
	}{
		{settledRestoringChanged, toDurability},
		{settledSwapBooted, toSite},
	} {
		if r := returns[c.result]; r.to != c.to || r.hand == nil {
			t.Errorf("result %d: to %d, hand set %v; want to %d, hand set", c.result, r.to, r.hand != nil, c.to)
		}
	}
}

// A fact of no kind has no route: a receiver's "nothing" is never handed on.
//
// @test-link [[specification_sim_fact_routing]]
func TestFactOfNoKindHasNoRoute(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a fact of no kind was routed")
		}
	}()
	routeFact(site.Fact{})
}

// A part failing on a box whose array it loses gives its facts in the order
// they have always happened: the box's equipment changed, then the array's
// data lost; the coordinator then hands them on, and none is left.
//
// @test-link [[specification_sim_site_facts]]
func TestAPartFailingRecordsItsFactsInOrder(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true})
	if !g.hardware.FailPart(partD1) || !g.hardware.FailPart(partD2) {
		t.Fatal("a disk already failed")
	}
	var got []site.FactKind
	for _, f := range g.hardware.Facts() {
		got = append(got, f.Kind)
	}
	want := []site.FactKind{site.FactBoxChanged, site.FactBoxChanged, site.FactDataLost}
	if !slices.Equal(got, want) {
		t.Fatalf("facts %v; want %v", got, want)
	}
	g.afterSite(0)
	if n := len(g.hardware.Facts()); n != 0 || g.BoxState(0) != registry.BoxDown {
		t.Errorf("after handing on: %d facts left, box %v; want none, down", n, g.BoxState(0))
	}
}
