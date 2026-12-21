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
// offers (specs/versions/v0.5.2/master-spec.md §9). The signals, the
// segments and the accounts are types of their own, each holding its state
// and its logic; the pushes' and the offers' state, which is still its
// own, and the minute's order of the stages (market_front.go) are what is
// left of the type that held them all. It holds no pointer to the game:
// what it reads of the coordinator and the other subsystems is handed to it
// once, when the game is built (open), and the tick being processed is
// passed to each method that needs it. An effect that spans subsystems (the
// flow laid out again, an accepted offer's effects) is the coordinator's,
// in today's order.
type market struct {
	sig  signals
	segs segments
	acc  accounts

	// pushes are the running marketing pushes, in start order
	// (specification_marketing_push_state); pushNotices says the scenario
	// can start one, so customers_won gives its source.
	pushes      []push
	pushNotices bool
	// pushLost are the prospects not won of the pushes the objectives name
	// (specification_push_prospects_lost_count), in event order.
	pushLost []pushLost
	// offers are the offers that have opened, in opening order
	// (specification_offer_state); offerOpened says one opened in the tick
	// being processed, which is not state.
	offers      []offer
	offerOpened bool

	// Its ports, handed by the coordinator when the game is built, never
	// encoded: the scenario and the registries, read only; the clock, a
	// copy; the books, for the refunds and the contract invoices; the
	// notice outbox; the validator's reads, for the renewals drawn and the
	// customers pushes won; and the scenario's events, read only (the
	// offers' terms and ids, the pushes' parameters), handed once they are
	// built and never grown after.
	sc     *scenario.Scenario
	set    *registry.Set
	clock  clock
	books  *books.Books
	out    *noticeOutbox
	reads  *validatorReads
	events []event
}

// open hands the market its ports (the events excepted, built later) and
// reads from the scenario whether a push can start; each type is handed its
// own.
func (m *market) open(sc *scenario.Scenario, set *registry.Set, c clock, b *books.Books, out *noticeOutbox, reads *validatorReads) {
	m.sc, m.set, m.clock, m.books, m.out, m.reads = sc, set, c, b, out, reads
	m.pushNotices = hasPushes(sc)
	m.segs.open(sc, set, c, out, m.pushNotices)
	m.sig.open(&m.segs, c, b, out)
	m.acc.open(&m.segs, sc, c, b, out, reads)
}

// handEvents hands the market the scenario's events, once built.
func (m *market) handEvents(events []event) { m.events = events }

// beginTick forgets what the previous tick left that is not state: whether
// an offer opened, the renewals decided.
func (m *market) beginTick() {
	m.offerOpened = false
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
