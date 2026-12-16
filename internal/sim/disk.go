package sim

// The disks' parts in the coordinator: the two optional state sections,
// which the disks encode and decode themselves (disks.go in package disks),
// and the names sim keeps for them.
//
// @spec-link [[specification_sim_disks]]
// @spec-link [[specification_state_io_backlog_section]]
// @spec-link [[specification_state_data_section]]

import (
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/disks"
)

// kbPerGB converts the writes, in KB, to the data's size, in GB.
const kbPerGB = disks.KBPerGB

// ioBacklogSection is the I/O queues' optional state section
// (specification_state_io_backlog_section): each I/O box's backlog, in
// the boxes' order, present when a step of the scenario has io_ops or a
// backup can run.
var ioBacklogSection = &optionalSection{
	name:      "io_backlog",
	presentIn: func(g *Game) bool { return g.disk.BackupsCanRun() },
	present: func(s *scenario.Scenario) bool {
		for _, tree := range s.CallTrees() {
			for _, st := range tree {
				if st.IOOps > 0 {
					return true
				}
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { disks.EncodeIO(&g.disk, e) },
	decode: func(g *Game, d *decoder) { disks.DecodeIO(&g.disk, d) },
}

// dataSection is the data's optional state section
// (specification_state_data_section): each data's size and its writes of
// the minute under way, then each cloud object storage box's GB-days of
// the month, present when a box declares data or object storage exists.
var dataSection = &optionalSection{
	name:      "data",
	present:   func(*scenario.Scenario) bool { return false },
	presentIn: func(g *Game) bool { return disks.AnyData(&g.disk) },
	encode:    func(g *Game, e *encoder) { disks.EncodeData(&g.disk, e) },
	decode:    func(g *Game, d *decoder) { disks.DecodeData(&g.disk, d) },
}

// diskValue is box i's disk gauge: no data when its basic metrics have none
// for that minute.
func (g *Game) diskValue(i int) Value {
	if p, ok := g.disk.Gauge(i); ok {
		return intValue(p)
	}
	return Value{}
}
