package boxes

import "github.com/kluthen/arch_gm/internal/registry"

// The forces below are a test seam (specification_sim_boxes_state_route,
// spec D611): each is a plain assignment that only test files call, held by
// a guard test that fails on any other caller. SetState stays the one state
// assignment the game makes.

// ForceState puts box i in state st, its generation unchanged.
func (f *Fleet) ForceState(i int, st registry.BoxState) { f.boxes[i].state = st }

// ForcePending sets box i's pending completion's tick.
func (f *Fleet) ForcePending(i int, at int64) { f.boxes[i].pending = at }

// ForceBacklog sets box i's backlog.
func (f *Fleet) ForceBacklog(i int, v float64) { f.boxes[i].backlog = v }

// ForceBilled sets the size id box i is billed at.
func (f *Fleet) ForceBilled(i int, size string) { f.boxes[i].billed = size }

// ForceReading sets reading k of box i.
func (f *Fleet) ForceReading(i, k int, r registry.Reading) { f.boxes[i].readings[k] = r }
