package market

// @spec-link [[module_simulation]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// Market is the customers' side: signals, segments, accounts, pushes and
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
// the tests through the seam (SeamOf, market_seam.go). The front's own state
// is none, and what a type holds stays its own.
// @spec-link [[specification_sim_market_front]]
type Market struct {
	sig  signals
	segs segments
	acc  accounts
	psh  pushes
	ofr  offers
}

// Open hands each type its ports (the events excepted, built later) and
// reads from the scenario whether a push can start.
// @spec-link [[specification_sim_market_front]]
func (m *Market) Open(sc *scenario.Scenario, set *registry.Set, c clock, b *books.Books, out *noticeOutbox, reads Reads) {
	m.segs.open(sc, set, c, out, HasPushes(sc))
	m.sig.open(&m.segs, c, b, out)
	m.acc.open(&m.segs, sc, c, b, out, reads)
	m.ofr.open(sc, set, c, out, &m.segs)
	m.psh.open(&m.segs, &m.ofr, sc, c, out, reads)
}

// HandEvents hands the market the scenario's events, once built.
func (m *Market) HandEvents(events EventBook) {
	m.psh.handEvents(events)
	m.ofr.handEvents(events)
}

// BeginTick forgets what the previous tick left that is not state: whether
// an offer opened, the renewals decided.
func (m *Market) BeginTick() {
	m.ofr.beginTick()
	m.acc.beginTick()
}

// BuildSegments builds the segments, then the signals' delay lines and the
// contract segments' accounts on them.
func (m *Market) BuildSegments(boxIndex func(id string) (int, bool)) error {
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
func (m *Market) Ask(t int64, now time.Time, tr *traffic.Traffic) {
	m.psh.arrivals(t, tr)
	m.segs.askDemands(now, tr)
}

// AddMinute adds tick t to the minute integrals read from tr: the pushes',
// then the segments'. The two read disjoint state (the pushes' own sums, the
// segments' journeys' sums) and tr's results, which neither writes.
func (m *Market) AddMinute(t int64, tr *traffic.Traffic) error {
	if err := m.psh.addMinute(t, tr); err != nil {
		return err
	}
	return m.segs.addMinute(t, tr)
}

// RecordMinute keeps the minute just ended as the segments' last.
func (m *Market) RecordMinute() { m.segs.recordMinute() }

// ResetMinute empties the segments' and the pushes' minute integrals.
// @spec-link [[specification_segment_minute_pipeline]]
func (m *Market) ResetMinute() {
	m.segs.resetMinute()
	m.psh.resetMinute()
}

// AddTrees describes every segment's journeys to tr, in group.
func (m *Market) AddTrees(tr *traffic.Traffic, group traffic.Group) { m.segs.addTrees(tr, group) }

// PlanContract plans the contract step's next tick from the accounts.
func (m *Market) PlanContract() { m.acc.planContract() }

// BuildInvoices builds the open invoices the accounts' issue so far makes.
func (m *Market) BuildInvoices() { m.acc.buildInvoices() }

// ContractStep runs the contract step at tick t.
// @spec-link [[specification_contract_account_state]]
func (m *Market) ContractStep(t int64) { m.acc.contractStep(t) }

// AddAccount adds account a to segment seg, the effect of offer event's
// effect, at tick tick.
// @spec-link [[specification_contract_account_state]]
func (m *Market) AddAccount(seg int, a registry.Account, event, effect, tick int64) {
	m.acc.addAccount(seg, a, event, effect, tick)
}

// Announce announces the push of event seq, occurrence gen, at tick t.
// @spec-link [[specification_marketing_push_state]]
func (m *Market) Announce(seq, gen int, t int64) { m.psh.announce(seq, gen, t) }

// BuildLost builds the counted pushes' prospects not won.
func (m *Market) BuildLost() { m.psh.buildLost() }

// StartPush puts a push on the running list from tick t, its copies of its
// segment's journeys added to the flow's plan in group, and announces it
// when announced at_start.
// @spec-link [[specification_marketing_push_state]]
func (m *Market) StartPush(o PushOrigin, segment int, p registry.Push, t int64, tr *traffic.Traffic, group traffic.Group) {
	m.psh.addTrees(m.psh.start(o, segment, p, t), tr, group)
	m.psh.startedAtStart(t)
}

// EndPushes takes the pushes no visitor is left of at tick t off the list,
// their copies out of tr's plan.
// @spec-link [[specification_marketing_push_state]]
func (m *Market) EndPushes(t int64, tr *traffic.Traffic) { m.psh.finish(t, tr) }

// ReceiveOffer counts the answer of the event's offer from origin i, n at
// tick, and gives the offer to answer when it is accepted.
func (m *Market) ReceiveOffer(i int, n, tick int64) (int, bool) { return m.ofr.receive(i, n, tick) }

// AnswerOffer answers open offer k at tick: accepted or declined, whether it
// goes on to its effects.
// @spec-link [[specification_offer_state]]
func (m *Market) AnswerOffer(k int, accept bool, tick int64) bool {
	return m.ofr.answer(k, accept, tick)
}

// OfferAccepted takes the next acceptance rank for offer k's effects.
// @spec-link [[specification_offer_state]]
func (m *Market) OfferAccepted(k int, tick int64) { m.ofr.accepted(k, tick) }

// LapseOffers closes the offers open at their deadline at tick t.
// @spec-link [[specification_offer_state]]
func (m *Market) LapseOffers(t int64) { m.ofr.lapse(t) }
