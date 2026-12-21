package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[specification_offer_state]]
// @spec-link [[specification_contract_account_state]]
// @spec-link [[specification_marketing_push_state]]
// @spec-link [[specification_sim_market_front]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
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
// The five are fields the coordinator reaches by name (Sig, Segs, Acc, Psh,
// Ofr): the front's own state is none, and what a type holds stays its own.
type market struct {
	Sig  signals
	Segs segments
	Acc  accounts
	Psh  pushes
	Ofr  offers
}

// open hands each type its ports (the events excepted, built later) and
// reads from the scenario whether a push can start.
func (m *market) open(sc *scenario.Scenario, set *registry.Set, c clock, b *books.Books, out *noticeOutbox, reads *validatorReads) {
	m.Segs.open(sc, set, c, out, hasPushes(sc))
	m.Sig.open(&m.Segs, c, b, out)
	m.Acc.open(&m.Segs, sc, c, b, out, reads)
	m.Ofr.open(sc, set, c, out, &m.Segs)
	m.Psh.open(&m.Segs, &m.Ofr, sc, c, out, reads)
}

// handEvents hands the market the scenario's events, once built.
func (m *market) handEvents(events []event) {
	m.Psh.handEvents(events)
	m.Ofr.handEvents(events)
}

// beginTick forgets what the previous tick left that is not state: whether
// an offer opened, the renewals decided.
func (m *market) beginTick() {
	m.Ofr.beginTick()
	m.Acc.beginTick()
}

// buildSegments builds the segments, then the signals' delay lines and the
// contract segments' accounts on them.
func (m *market) buildSegments(boxIndex func(id string) (int, bool)) error {
	lines, contracts, err := m.Segs.build(boxIndex)
	if err != nil {
		return err
	}
	m.Sig.hand(lines, m.Segs.buildReputation())
	m.Acc.build(contracts)
	return nil
}
