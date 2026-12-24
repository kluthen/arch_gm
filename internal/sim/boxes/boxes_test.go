package boxes

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// @test-link [[specification_sim_boxes_api]]
func TestStateCodeAndDecodeStateAreInverse(t *testing.T) {
	want := map[registry.BoxState]uint8{
		registry.BoxUp: 0, registry.BoxDown: 1, registry.BoxRestarting: 2, registry.BoxResizing: 3, registry.BoxRestoring: 4,
	}
	for st, code := range want {
		if got := StateCode(st); got != code {
			t.Errorf("StateCode(%v) = %d, want %d", st, got, code)
		}
		var e codec.Encoder
		e.Byte(StateCode(st))
		d := codec.NewDecoder(e.Bytes())
		if got := DecodeState(d); got != st || d.Err() != nil {
			t.Errorf("DecodeState of %d = %v, %v; want %v", code, got, d.Err(), st)
		}
	}
	d := codec.NewDecoder([]byte{5})
	DecodeState(d)
	if d.Err() == nil {
		t.Error("a state code past restoring was accepted")
	}
}

// @test-link [[specification_sim_boxes_state_route]]
func TestSetStateBumpsTheGenerationAndAForceDoesNot(t *testing.T) {
	f := &Fleet{boxes: []box{{id: "a", state: registry.BoxUp, pending: -1}}}
	f.SetState(0, registry.BoxDown)
	if f.State(0) != registry.BoxDown || f.Gen(0) != 1 {
		t.Fatalf("after SetState: %v, generation %d", f.State(0), f.Gen(0))
	}
	f.ForceState(0, registry.BoxUp)
	if f.State(0) != registry.BoxUp || f.Gen(0) != 1 {
		t.Errorf("after ForceState: %v, generation %d; want up, 1", f.State(0), f.Gen(0))
	}
}

// @test-link [[specification_sim_boxes_api]]
// @test-link [[entity_flow_minute_integrals]]
func TestAddTickAddsAnUpTickToTheBoxAlone(t *testing.T) {
	f := &Fleet{boxes: []box{{id: "a"}, {id: "b"}}}
	f.make(2)
	f.AddTick(1, 0.5, 0.25)
	f.AddTick(1, 0.25, 0.25)
	if got, want := f.BoxMinute(1), (flow.BoxMinute{Up: 2, BusySum: 0.75, MemShareSum: 0.5}); got != want {
		t.Errorf("after two ticks: %+v, want %+v", got, want)
	}
	if got := f.BoxMinute(0); got != (flow.BoxMinute{}) {
		t.Errorf("the other box: %+v, want nothing", got)
	}
	f.ClearMinutes()
	if got := f.BoxMinute(1); got != (flow.BoxMinute{}) {
		t.Errorf("after the minute: %+v, want nothing", got)
	}
}
