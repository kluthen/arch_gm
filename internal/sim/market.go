package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[specification_offer_state]]
// @spec-link [[specification_contract_account_state]]
// @spec-link [[specification_marketing_push_state]]
// @spec-link [[specification_sim_market_front]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// market is the customers' side: signals, segments, accounts, pushes and
// offers (specs/versions/v0.5.2/master-spec.md §9), five types each holding
// its own state and its logic, and the front that builds them, hands each
// the pointers it reads and runs the minute's stages in order
// (market_front.go). It holds no pointer to the game: what it reads of the
// coordinator and the other subsystems is handed to it once, when the game
// is built (open), and the tick being processed is passed to each method
// that needs it. An effect that spans subsystems (the flow laid out again,
// an accepted offer's effects) is the coordinator's, in today's order.
//
// The types call each other by the pointers they are handed and change
// each other's state through methods only (spec D628): the signals, the
// accounts and the pushes read the segments, the pushes read the offers,
// the offers read the segments; the segments hold none of them.
//
// The five are unexported fields: the coordinator reaches the market through
// the front's commands and the read-only views it returns (market_views.go),
// the tests through the seam (seamOf, market_seam.go). The front's own state
// is none, and what a type holds stays its own.
type market struct {
	sig  signals
	segs segments
	acc  accounts
	psh  pushes
	ofr  offers
}

// open hands each type its ports (the events excepted, built later) and
// reads from the scenario whether a push can start.
func (m *market) open(sc *scenario.Scenario, set *registry.Set, c clock, b *books.Books, out *noticeOutbox, reads *validatorReads) {
	m.segs.open(sc, set, c, out, hasPushes(sc))
	m.sig.open(&m.segs, c, b, out)
	m.acc.open(&m.segs, sc, c, b, out, reads)
	m.ofr.open(sc, set, c, out, &m.segs)
	m.psh.open(&m.segs, &m.ofr, sc, c, out, reads)
}

// handEvents hands the market the scenario's events, once built.
func (m *market) handEvents(events []event) {
	m.psh.handEvents(events)
	m.ofr.handEvents(events)
}

// beginTick forgets what the previous tick left that is not state: whether
// an offer opened, the renewals decided.
func (m *market) beginTick() {
	m.ofr.beginTick()
	m.acc.beginTick()
}

// buildSegments builds the segments, then the signals' delay lines and the
// contract segments' accounts on them.
func (m *market) buildSegments(boxIndex func(id string) (int, bool)) error {
	lines, contracts, err := m.segs.build(boxIndex)
	if err != nil {
		return err
	}
	m.sig.hand(lines, m.segs.buildReputation())
	m.acc.build(contracts)
	return nil
}

// The front's commands: what the coordinator tells the market to do, each in
// the order the tick has it run (spec D636). The reads are the views'
// (market_views.go), the save parts are Save's (market_save.go).

// Ask asks traffic, at tick t (the instant now), for the arrivals of the
// running pushes' journeys, then for each segment's demands.
func (m *market) Ask(t int64, now time.Time, tr *traffic.Traffic) {
	m.psh.arrivals(t, tr)
	m.segs.askDemands(now, tr)
}

// AddMinute adds tick t to the minute integrals read from tr: the pushes',
// then the segments'. The two read disjoint state (the pushes' own sums, the
// segments' journeys' sums) and tr's results, which neither writes.
func (m *market) AddMinute(t int64, tr *traffic.Traffic) error {
	if err := m.psh.addMinute(t, tr); err != nil {
		return err
	}
	return m.segs.addMinute(t, tr)
}

// RecordMinute keeps the minute just ended as the segments' last.
func (m *market) RecordMinute() { m.segs.recordMinute() }

// ResetMinute empties the segments' and the pushes' minute integrals.
func (m *market) ResetMinute() {
	m.segs.resetMinute()
	m.psh.resetMinute()
}

// AddTrees describes every segment's journeys to tr, in group.
func (m *market) AddTrees(tr *traffic.Traffic, group traffic.Group) { m.segs.addTrees(tr, group) }

// PlanContract plans the contract step's next tick from the accounts.
func (m *market) PlanContract() { m.acc.planContract() }

// BuildInvoices builds the open invoices the accounts' issue so far makes.
func (m *market) BuildInvoices() { m.acc.buildInvoices() }

// ContractStep runs the contract step at tick t.
func (m *market) ContractStep(t int64) { m.acc.contractStep(t) }

// AddAccount adds account a to segment seg, the effect of offer event's
// effect, at tick tick.
func (m *market) AddAccount(seg int, a registry.Account, event, effect, tick int64) {
	m.acc.addAccount(seg, a, event, effect, tick)
}

// Announce announces the push of event seq, occurrence gen, at tick t.
func (m *market) Announce(seq, gen int, t int64) { m.psh.announce(seq, gen, t) }

// BuildLost builds the counted pushes' prospects not won.
func (m *market) BuildLost() { m.psh.buildLost() }

// StartPush puts a push on the running list from tick t, its copies of its
// segment's journeys added to the flow's plan in group, and announces it
// when announced at_start.
func (m *market) StartPush(o pushOrigin, segment int, p registry.Push, t int64, tr *traffic.Traffic, group traffic.Group) {
	m.psh.addTrees(m.psh.start(o, segment, p, t), tr, group)
	m.psh.startedAtStart(t)
}

// EndPushes takes the pushes no visitor is left of at tick t off the list,
// their copies out of tr's plan.
func (m *market) EndPushes(t int64, tr *traffic.Traffic) { m.psh.finish(t, tr) }

// ReceiveOffer counts the answer of the event's offer from origin i, n at
// tick, and gives the offer to answer when it is accepted.
func (m *market) ReceiveOffer(i int, n, tick int64) (int, bool) { return m.ofr.receive(i, n, tick) }

// AnswerOffer answers open offer k at tick: accepted or declined, whether it
// goes on to its effects.
func (m *market) AnswerOffer(k int, accept bool, tick int64) bool {
	return m.ofr.answer(k, accept, tick)
}

// OfferAccepted takes the next acceptance rank for offer k's effects.
func (m *market) OfferAccepted(k int, tick int64) { m.ofr.accepted(k, tick) }

// LapseOffers closes the offers open at their deadline at tick t.
func (m *market) LapseOffers(t int64) { m.ofr.lapse(t) }
