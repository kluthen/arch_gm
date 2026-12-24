// @spec-link [[module_simulation]]
package sim

import (
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/figures"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// The subsystems of the game (specs/versions/v0.5.1/master-spec.md §7.1):
// each one's fields in its own struct, embedded in Game until it is
// extracted (the boxes: sim/boxes; the site hardware: sim/site; the
// books: sim/books; the market: sim/market; monitoring: sim/monitoring).
// Pointer receivers only; none holds a pointer to the game.

// durabilityState is the disks' state, the backups' state and the boxes' life.
type durabilityState struct {
	// disk is the boxes' disks: their I/O queues' backlogs, the data they
	// hold and cloud object storage's month (disk.go).
	disk disks.Disks
	// front is durability's front: its records, its types bound to them
	// and to the lower things they read, its view and its phases
	// (durability.go).
	front durability.Front
	// boxlife decides each box's state; it owns the recovery records and
	// the cloud region's outage, two parts of the durability section
	// (boxlife.go).
	boxlife boxlife.Boxlife
}

// flowPlan is the flow's plan (traffic) and its groups, the boxes' metering
// order and what adds up their minute, the workloads and the third parties.
type flowPlan struct {
	// traffic holds the call trees, their values and the flow's input and
	// outputs (package traffic); groups are its groups, registered at build
	// in the layout's order.
	traffic traffic.Traffic
	groups  flowGroups
	// meterOrder is the boxes' order for their minute sums: the server
	// before the database.
	meterOrder []int
	// figures adds the boxes' tick to the minute, in that order (package
	// figures).
	figures figures.Figures
	// workloads are the scenario's workloads, in file order, and its third
	// parties (package workloads).
	workloads workloads.Workloads
}

// flowGroups are traffic's groups, in the order sim registers them: the
// segments' journeys, the running pushes' copies, the workloads, the
// transfers' classes.
type flowGroups struct {
	segments, pushes, workloads, transfers traffic.Group
}
