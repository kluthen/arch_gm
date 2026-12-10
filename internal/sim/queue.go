package sim

// @spec-link [[module_simulation]]
// @spec-link [[rule_tick_processing_order]]
// @spec-link [[specification_daily_batch_queue_entry]]
// @spec-link [[specification_background_occurrences]]
// @spec-link [[specification_contract_renewal_step]]
// @spec-link [[specification_hardware_instants_queue]]

import (
	"cmp"
	"slices"
)

// class is a queue entry's class: entries due on one tick apply in class
// order (MS §6.3, step 1).
type class uint8

// The classes, in the order they apply.
const (
	classBilling    class = iota + 1 // the month's billing, or the daily batch, then its cash checks
	classCompletion                  // a restart or resize finished, an auto-recovery, an OOM restart finished
	classEvent                       // scenario events, in file order
	classAction                      // player actions, in the order they were queued; then the offers' lapse
)

// entry is one queue entry due at the tick being processed. Within a class,
// entries apply by sequence: −1 for the contract step, then 0 for the
// billing (the 1st's, or the daily batch, which books the 1st's inside
// it); for a completion, its box's
// index then its generation, and for a hardware instant, the number of
// boxes plus its kind's rank, then its order in the scenario's listing
// (hardware.go); for an event, its index in the file, and for
// a background occurrence its event's index then the occurrence's, counted
// from 0, in gen; for an action, its order of queueing within the tick.
type entry struct {
	class class
	seq   int64
	gen   int64 // a completion's generation; a background occurrence's index
	// announce marks an event's announcement ahead (a marketing push's),
	// applied before its occurrence fires when both fall on one tick.
	announce bool
	// offerPush marks a push an accepted offer starts after its delay: seq
	// is past the events', the offer's index added; gen the effect's.
	offerPush bool
}

func compareEntries(a, b entry) int {
	return cmp.Or(cmp.Compare(a.class, b.class), cmp.Compare(a.seq, b.seq), cmp.Compare(a.gen, b.gen),
		-compareBools(a.announce, b.announce))
}

func compareBools(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// due rebuilds the entries due at tick t from the state: the queue is
// derived, never stored, so its order depends only on the state and never
// on when an entry was inserted.
func (g *Game) due(t int64) []entry {
	q := g.queue[:0]
	billing := g.nextBilling
	if g.dayCash {
		billing = g.nextBatch
	}
	if g.nextContract == t {
		q = append(q, entry{class: classBilling, seq: seqContract})
	}
	if billing == t {
		q = append(q, entry{class: classBilling})
	}
	for i := range g.boxes {
		if g.boxes[i].pending == t {
			q = append(q, entry{class: classCompletion, seq: int64(i), gen: g.boxes[i].gen})
		}
	}
	if g.hwNext == t {
		q = g.dueHardware(t, q)
	}
	for i := range g.events {
		e := &g.events[i]
		if e.background {
			// one event's occurrences never share a tick: gaps are at
			// least a second
			if n, ok := slices.BinarySearch(e.occTicks, t); ok && e.occOutcome[n] == EventNotFired {
				q = append(q, entry{class: classEvent, seq: int64(i), gen: int64(n)})
			}
			continue
		}
		if e.tick == t && e.outcome == EventNotFired {
			q = append(q, entry{class: classEvent, seq: int64(i)})
		}
	}
	q = g.dueAnnouncements(t, q)
	if len(g.offers) > 0 {
		q = g.dueOfferPushes(t, q)
	}
	for i := range g.actions {
		q = append(q, entry{class: classAction, seq: int64(i)})
	}
	slices.SortStableFunc(q, compareEntries)
	g.queue = q
	return q
}
