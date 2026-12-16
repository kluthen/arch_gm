// @spec-link [[module_simulation]]
package sim

import (
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
)

// The subsystems of the game (specs/versions/v0.5.1/master-spec.md §7.1):
// each one's fields in its own struct, embedded in Game until it is
// extracted (the boxes: fleet.go; the site hardware: sim/site; the
// books: books.go; the market: market.go; monitoring: monitoring.go). Pointer receivers only; none
// holds a pointer to the game.

// durability is the disks' state, the backups' state and the boxes' life.
type durability struct {
	// disk is the boxes' disks: their I/O queues' backlogs, the data they
	// hold and cloud object storage's month (disk.go).
	disk disks.Disks
	// dur is the backups: policies, copies and the transfer sequence
	// number (durability.go).
	dur durabilityState
	// boxlife decides each box's state; it owns the recovery records and
	// the cloud region's outage, two parts of the durability section
	// (boxlife.go).
	boxlife boxlife.Boxlife
}

// flowPlan is the flow's input and outputs, the boxes' orders and indexes,
// the back edges, the gates, the workloads and the third parties.
type flowPlan struct {
	// lostMarked tells that some class of the flow's input carries a lost
	// share, which marking resets once nothing is lost.
	lostMarked bool
	// The flow's input, laid out from the active segments' journeys
	// (layoutFlow), and its outputs, one per journey of in. meterOrder is
	// the boxes' order for their minute sums: the server before the
	// database; order is the boxes' order the flow indexes them in, callers
	// before callees (layout_index.go); inBox is each box's index in
	// in.Boxes, −1 when no journey reaches it; boxAt is where its own
	// fields are in outs; backs are the input's back-edge classes.
	in         flow.Input
	outs       []flow.Output
	meterOrder []int
	order      []int
	inBox      []int
	boxAt      []boxRef
	backs      []backRef
	// gates says a journey of the scenario requires another (gates.go).
	gates bool
	// workloads are the scenario's workloads, in file order, and
	// thirdParties its third parties (workloads.go).
	workloads    []workload
	thirdParties []thirdParty
	// segByID is each segment's index by id, for the workload drivers;
	// nil without a workload.
	segByID map[string]int
}
