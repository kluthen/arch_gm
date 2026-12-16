package sim

// @spec-link [[specification_sim_traffic_transfers]]

import (
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
)

// boxInputs is what traffic fills each box's input from (boxSource), the
// coordinator's adapter handed at build: the boxes' sizes, specs and
// backlogs, their life, and their disks.
type boxInputs struct {
	fleet *boxes.Fleet
	life  *boxlife.Boxlife
	disk  *disks.Disks
}

// Input is box b's input to the tick's flow: whether it serves the flow,
// its current size's processors and RAM, its spec's memory and queue, the
// backlog carried from the previous tick, and its disk's figures, writes
// telling that a writing class is at it.
func (s *boxInputs) Input(b int, writes bool) flow.Box {
	z, spec := s.fleet.CurrentSize(b), s.fleet.BoxSpec(b)
	fb := flow.Box{
		Serves:         s.life.FlowServes(b),
		VCPUs:          int(z.VCPU),
		RAM:            float64(z.RAMMB),
		BaseMem:        float64(spec.BaseMemMB),
		MemPerInFlight: float64(spec.MemPerInflightMB),
		MaxQueue:       float64(spec.MaxQueue),
		Backlog:        s.fleet.Backlog(b),
	}
	s.disk.Input(b, writes, &fb)
	return fb
}
