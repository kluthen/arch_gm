package sim

// @spec-link [[module_simulation]]
// @spec-link [[rule_tick_processing_order]]

import (
	"cmp"
	"slices"
)

// class is a queue entry's class: entries due on one tick apply in class
// order (MS §6.3, step 1).
type class uint8

// The classes, in the order they apply.
const (
	classBilling    class = iota + 1 // the month's billing, then its cash checks
	classCompletion                  // a restart or resize finished, an auto-recovery, an OOM restart finished
	classEvent                       // scenario events, in file order
	classAction                      // player actions, in the order they were queued
)

// entry is one queue entry due at the tick being processed. Within a class,
// entries apply by sequence: 0 for the billing; for a completion, its box's
// index then its generation; for an event, its index in the file; for an
// action, its order of queueing within the tick.
type entry struct {
	class class
	seq   int64
	gen   int64 // a completion's generation
}

func compareEntries(a, b entry) int {
	return cmp.Or(cmp.Compare(a.class, b.class), cmp.Compare(a.seq, b.seq), cmp.Compare(a.gen, b.gen))
}

// due rebuilds the entries due at tick t from the state: the queue is
// derived, never stored, so its order depends only on the state and never
// on when an entry was inserted.
func (g *Game) due(t int64) []entry {
	q := g.queue[:0]
	if g.nextBilling == t {
		q = append(q, entry{class: classBilling})
	}
	slices.SortStableFunc(q, compareEntries)
	g.queue = q
	return q
}
