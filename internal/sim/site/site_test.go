package site

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/notice"
)

// newFront is a hardware front with its inner types made and no hardware
// block: nothing stands on a site, nothing is pending.
func newFront() *Hardware {
	var h Hardware
	h.init()
	h.next = -1
	return &h
}

// A hardware with no hardware block is a working hardware: nothing stands on
// a site, nothing is pending, nothing replans, and its facts are empty.
//
// @test-link [[specification_sim_site_api]]
func TestAHardwareWithoutABlockIsQuiet(t *testing.T) {
	h := newFront()
	if h.HasHardware() || h.Power().Place(0) != Outside || h.Power().Place(-1) != Outside {
		t.Errorf("without a block: hardware %v, place %d; want none, outside", h.HasHardware(), h.Power().Place(0))
	}
	h.Replan()
	if h.Reach().Rev() != 0 || h.Next() != -1 || len(h.Facts()) != 0 {
		t.Errorf("without a block: reach revision %d, next %d, %d facts; want none", h.Reach().Rev(), h.Next(), len(h.Facts()))
	}
}

// The facts a command records stay in order until the coordinator forgets
// them from the count it took before the command.
//
// @test-link [[specification_sim_site_facts]]
// @test-link [[specification_sim_site_front]]
func TestFactsKeepTheirOrderAndAreForgotten(t *testing.T) {
	h := newFront()
	h.log.record(Fact{Kind: FactBoxChanged, At: 1},
		noticeFactOf("k", notice.Info, "text"), Fact{Kind: FactDataLost, At: 1})
	if f := h.Facts(); len(f) != 3 || f[0].Kind != FactBoxChanged || f[1].Kind != FactNotice || f[1].Notice.Text != "text" || f[2].Kind != FactDataLost {
		t.Fatalf("facts %+v; want a change, a notice, a loss", f)
	}
	h.Forget(1)
	if f := h.Facts(); len(f) != 1 || f[0].Kind != FactBoxChanged {
		t.Errorf("after forgetting from 1: %+v; want the change alone", f)
	}
}

// Each hardware instant kind has a row of the kinds table, in rank order:
// the coordinator's queue ranks the kinds by it.
//
// @test-link [[specification_hardware_instants_queue]]
// @test-link [[specification_sim_site_front]]
func TestEveryInstantKindHasARowInRankOrder(t *testing.T) {
	want := []InstantKind{InstantPower, InstantTicket, InstantDelivery, InstantArrival, InstantRebuild, InstantFailure}
	if len(hardwareKinds) != len(want) {
		t.Fatalf("%d rows; want %d", len(hardwareKinds), len(want))
	}
	for i, k := range hardwareKinds {
		if k.kind != want[i] || k.due == nil || k.apply == nil || k.next == nil {
			t.Errorf("row %d: kind %d; want %d with its three functions", i, k.kind, want[i])
		}
	}
}
