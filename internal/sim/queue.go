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
	classBilling    class = iota + 1 // the contract step, then the month's billing, or the daily batch, then its cash checks
	classCompletion                  // a box's own completions, then the hardware instants
	classEvent                       // scenario events, in file order
	classAction                      // player actions, in the order they were queued; then the offers' lapse
)

// entryKind is what a queue entry applies; each kind belongs to one class
// and has its rank within it (entryKinds).
type entryKind uint8

// The entry kinds, by class, then by rank within the class.
const (
	entryContract     entryKind = iota + 1 // billing: the contract step
	entryBilling                           // billing: the month's billing, or the daily batch
	entryCompletion                        // completion: a box's own, a restart or resize finished, an auto-recovery, an OOM restart finished
	entryPower                             // hardware: power returning, a battery running out, outages ending
	entryTicket                            // hardware: ticket resolutions
	entryDelivery                          // hardware: deliveries
	entryArrival                           // hardware: arrivals, a repair applied on arrival
	entryRebuild                           // hardware: rebuild and reinstall ends
	entryFailure                           // hardware: failures
	entryAnnouncement                      // event: a marketing push's announcement ahead
	entryEvent                             // event: a scenario event's firing, or an occurrence's
	entryOfferPush                         // event: a push an accepted offer starts after its delay
	entryAction                            // action: a player's action or alert action
)

// entryKinds gives each kind its class and its rank within the class. An
// announcement shares the events' rank: it applies in the events' file
// order, before a firing of the same event and occurrence (entryAnnouncement
// comes before entryEvent, the last key of compareEntries). The hardware
// instants rank after the boxes' own completions, in the order of
// specification_hardware_instants_queue.
var entryKinds = [...]struct {
	class class
	rank  uint8
}{
	entryContract:     {classBilling, 0},
	entryBilling:      {classBilling, 1},
	entryCompletion:   {classCompletion, 0},
	entryPower:        {classCompletion, 1},
	entryTicket:       {classCompletion, 2},
	entryDelivery:     {classCompletion, 3},
	entryArrival:      {classCompletion, 4},
	entryRebuild:      {classCompletion, 5},
	entryFailure:      {classCompletion, 6},
	entryAnnouncement: {classEvent, 0},
	entryEvent:        {classEvent, 0},
	entryOfferPush:    {classEvent, 1},
	entryAction:       {classAction, 0},
}

func (k entryKind) class() class { return entryKinds[k].class }

func (k entryKind) rank() uint8 { return entryKinds[k].rank }

// entry is one queue entry due at the tick being processed. Entries apply
// by class, then by their kind's rank within it, then by sequence, then by
// generation, an announcement before the firing it announces. The
// sequence: 0 for the contract step and the billing (the 1st's, or the
// daily batch, which books the 1st's inside it); for a completion, its
// box's index, its generation in gen; for a hardware instant, its order in
// the scenario's listing (site/hardware.go); for an event or an announcement,
// its index in the file, a background occurrence's index, counted from 0,
// in gen; for an offer's push, the offer's index, its effect's in gen; for
// an action, its order of queueing within the tick.
type entry struct {
	kind entryKind
	seq  int64
	gen  int64
}

func (e entry) class() class { return e.kind.class() }

func compareEntries(a, b entry) int {
	return cmp.Or(cmp.Compare(a.class(), b.class()), cmp.Compare(a.kind.rank(), b.kind.rank()),
		cmp.Compare(a.seq, b.seq), cmp.Compare(a.gen, b.gen), cmp.Compare(a.kind, b.kind))
}

// dueHardware appends the hardware instants due at t, in the site's order.
func dueHardware(g *Game, t int64, q []entry) []entry {
	if g.hardware.Next() != t {
		return q
	}
	for _, h := range g.hardware.Due(t) {
		q = append(q, entry{kind: entryOfInstant[h.Kind], seq: h.Seq})
	}
	return q
}

// due rebuilds the entries due at tick t from the state: the queue is
// derived, never stored, so its order depends only on the state and never
// on when an entry was inserted.
func (g *Game) due(t int64) []entry {
	q := g.queue[:0]
	billing := g.books.NextBilling()
	if g.books.DayCash() {
		billing = g.books.NextBatch()
	}
	if g.marketView.Accounts().ContractDueAt(t) {
		q = append(q, entry{kind: entryContract})
	}
	if billing == t {
		q = append(q, entry{kind: entryBilling})
	}
	for i := range g.fleet.Count() {
		if g.fleet.Pending(i) == t {
			q = append(q, entry{kind: entryCompletion, seq: int64(i), gen: g.fleet.Gen(i)})
		}
	}
	q = dueHardware(g, t, q)
	for i := range g.events {
		e := &g.events[i]
		if e.background {
			// one event's occurrences never share a tick: gaps are at
			// least a second
			if n, ok := slices.BinarySearch(e.occTicks, t); ok && e.occOutcome[n] == EventNotFired {
				q = append(q, entry{kind: entryEvent, seq: int64(i), gen: int64(n)})
			}
			continue
		}
		if e.tick == t && e.outcome == EventNotFired {
			q = append(q, entry{kind: entryEvent, seq: int64(i)})
		}
	}
	g.marketView.Pushes().DueAnnouncements(t, func(event, occurrence int64) {
		q = append(q, entry{kind: entryAnnouncement, seq: event, gen: occurrence})
	})
	if g.marketView.Offers().OfferCount() > 0 {
		g.marketView.Offers().DueOfferPushes(t, func(offer, effect int64) {
			q = append(q, entry{kind: entryOfferPush, seq: offer, gen: effect})
		})
	}
	for i := range g.actions {
		q = append(q, entry{kind: entryAction, seq: int64(i)})
	}
	slices.SortStableFunc(q, compareEntries)
	g.queue = q
	return q
}
