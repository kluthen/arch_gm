package sim

// What the market reads of the game's events and writes for the validator:
// the coordinator's side of the market's two ports (market.EventBook,
// market.Reads), each over the game's own state.
//
// @spec-link [[specification_sim_market_api]]

import "github.com/kluthen/arch_gm/internal/sim/market"

// eventBook is the game's events as the market reads them, where they stand.
type eventBook []event

var _ market.EventBook = eventBook(nil)

func (b eventBook) Len() int { return len(b) }

func (b eventBook) Event(i int) market.Event {
	e := &b[i]
	return market.Event{
		ID: e.id, Background: e.background, Conditional: e.when != nil, Target: e.target, Tick: e.tick,
		NotFired: e.outcome == EventNotFired, FiredWithEffect: e.outcome == EventFiredWithEffect,
		Push: e.push, Offer: e.offer, Accept: e.accept, OccTicks: e.occTicks,
	}
}

func (b eventBook) OccurrenceNotFired(i, n int) bool { return b[i].occOutcome[n] == EventNotFired }

func (b eventBook) OccurrenceFiredWithEffect(i, n int) bool {
	return b[i].occOutcome[n] == EventFiredWithEffect
}

func (b eventBook) OccurrenceID(i, n int) string { return OccurrenceID(b[i].id, n) }

var _ market.Reads = (*validatorReads)(nil)

// AddRenewal records a renewal as it was decided.
func (r *validatorReads) AddRenewal(d RenewalDraw) { r.renewals = append(r.renewals, d) }

// AddPushWon adds won customers to the push event at index event.
func (r *validatorReads) AddPushWon(event, won int64) {
	if r.pushWon == nil {
		r.pushWon = map[int64]int64{}
	}
	r.pushWon[event] += won
}
