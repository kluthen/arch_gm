package boxes

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The view reads the fleet it is bound to, and what it gives of the boxes'
// readings is the caller's own.
//
// @test-link [[specification_sim_package_views]]
func TestTheViewReadsTheFleet(t *testing.T) {
	z := &scenario.Size{ID: "s", DiskGB: 20}
	f := &Fleet{
		boxes: []box{{id: "a", state: registry.BoxUp, size: z, billed: "s", pending: -1, readings: []registry.Reading{{Value: 3, Data: true}}},
			{id: "b", size: z}},
		boxByID: map[string]int{"a": 0, "b": 1},
		sizes:   map[string]*scenario.Size{"s": z},
	}
	v := ViewOf(f)
	if got := v.Boxes(); len(got) != f.Count() || got[0] != v.BoxID(0) {
		t.Fatalf("boxes %q", got)
	}
	if i, ok := v.BoxIndex(v.BoxID(1)); !ok || i != 1 {
		t.Errorf("index %d %v", i, ok)
	}
	f.SetState(0, registry.BoxDown)
	s := v.BoxStatus(0)
	want := BoxStatus{State: registry.BoxDown, Size: v.BoxSize(0), BilledSize: f.BilledSize(0),
		Own: v.OwnActionInProgress(0), Pending: f.Pending(0)}
	if s != want || v.BoxState(0) != registry.BoxDown {
		t.Errorf("status %+v, want %+v", s, want)
	}
	if v.SizeDiskGB(v.BoxSize(0)) != f.SizeOf(f.Size(0)).DiskGB || v.BoxProfile(0).CPU != f.Profile(0).CPU {
		t.Error("the size's disk or the profile is not the fleet's")
	}
	v.Readings(0)[0].Value = 9
	if f.Readings(0)[0].Value != 3 || len(v.SensorObservables()) != 0 {
		t.Error("the readings are not the caller's own")
	}
}
