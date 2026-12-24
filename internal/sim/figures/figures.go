// Package figures adds up, over the minute, what happened to the game's boxes.
// It knows neither who reads a figure nor how it reaches the player.
package figures

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// Figures adds each tick to the minute's sums. The boxes' free sums stay the
// fleet's, which it feeds. It holds no pointer to the game.
// @spec-link [[module_sim_figures]]
type Figures struct {
	fleet   *boxes.Fleet
	life    *boxlife.Boxlife
	traffic *traffic.Traffic
}

// Build hands the figures what they read and the fleet they feed.
func (f *Figures) Build(fleet *boxes.Fleet, life *boxlife.Boxlife, tr *traffic.Traffic) {
	f.fleet, f.life, f.traffic = fleet, life, tr
}

// AddMinute adds tick t, its flow run, to the boxes' minute sums, the boxes in
// the order given. A NaN or an infinity is an error naming the tick.
//
// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]
func (f *Figures) AddMinute(t int64, order []int) error {
	for _, b := range order {
		f.addBox(b)
	}
	return f.fleet.CheckMinute(t, order)
}

// addBox adds the tick to box b's sums while it was up, serving or not: with
// its shares of the flow's run when it serves; else idle (busy 0, its resident
// memory), a box no journey reaches or none of its callers does. A box running
// its restore of data is up; one under an image restore or a reinstall, which
// remake its system (MS v0.5 §21.1), is down.
// @spec-link [[module_sim_figures]]
// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[specification_sim_traffic_box_read]]
func (f *Figures) addBox(b int) {
	if f.life.Recovery(b) != boxlife.RecoveryNone {
		return
	}
	if o := f.traffic.BoxOut(b); o != nil && o.Serves {
		mem := 0.0
		if o.RAM > 0 { // object storage has no memory model
			mem = o.Mem / o.RAM
		}
		f.fleet.AddTick(b, o.Busy, mem)
		return
	}
	if st := f.fleet.State(b); st != registry.BoxUp && st != registry.BoxRestoring {
		return
	}
	mem := 0.0
	if f.fleet.Profile(b).Memory {
		mem = traffic.BoxReadsOf(f.traffic).Resident(b) / float64(f.fleet.CurrentSize(b).RAMMB)
	}
	f.fleet.AddTick(b, 0, mem)
}
