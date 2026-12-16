package sim

import "github.com/kluthen/arch_gm/internal/registry"

// The tests that force a box's or the books' state do it through these
// helpers alone: the one place a test writes what the boxes and the books
// keep private (G7: chunk 11b gives them a home in the packages).

// forceBoxState puts box i in state st, its generation unchanged.
func (g *Game) forceBoxState(i int, st registry.BoxState) { g.fleet.boxes[i].state = st }

// forceBoxPending sets box i's pending completion's tick.
func (g *Game) forceBoxPending(i int, at int64) { g.fleet.boxes[i].pending = at }

// forceBoxBacklog sets box i's backlog.
func (g *Game) forceBoxBacklog(i int, v float64) { g.fleet.boxes[i].backlog = v }

// forceBoxBilled sets the size id box i is billed at.
func (g *Game) forceBoxBilled(i int, size string) { g.fleet.boxes[i].billed = size }

// forceBoxReading sets reading k of box i.
func (g *Game) forceBoxReading(i, k int, r registry.Reading) { g.fleet.boxes[i].readings[k] = r }

// forceNextBilling sets the tick of the next billing.
func (g *Game) forceNextBilling(at int64) { g.books.nextBilling = at }
