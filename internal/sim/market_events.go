package sim

// What the market reads of the game's events and writes for the validator:
// the coordinator's side of the market's two ports (market.EventBook,
// market.Reads), each over the game's own state.
//

import "github.com/kluthen/arch_gm/internal/sim/market"

// The schedule is the market's event book: the game's events as the market
// reads them, where they stand.
var _ market.EventBook = (*schedule)(nil)

func (s *schedule) Len() int { return len(s.events) }

// @spec-link [[specification_sim_market_api]]
func (s *schedule) Event(i int) market.Event {
	e := &s.events[i]
	return market.Event{
		ID: e.id, Background: e.background, Conditional: e.when != nil, Target: e.target, Tick: e.tick,
		NotFired: e.outcome == EventNotFired, FiredWithEffect: e.outcome == EventFiredWithEffect,
		Push: e.push, Offer: e.offer, Accept: e.accept, OccTicks: e.occTicks,
	}
}

func (s *schedule) OccurrenceNotFired(i, n int) bool {
	return s.events[i].occOutcome[n] == EventNotFired
}

func (s *schedule) OccurrenceFiredWithEffect(i, n int) bool {
	return s.events[i].occOutcome[n] == EventFiredWithEffect
}

func (s *schedule) OccurrenceID(i, n int) string { return OccurrenceID(s.events[i].id, n) }

var _ market.Reads = (*validatorReads)(nil)

// AddRenewal records a renewal as it was decided.
// @spec-link [[specification_sim_market_api]]
func (r *validatorReads) AddRenewal(d RenewalDraw) { r.renewals = append(r.renewals, d) }

// AddPushWon adds won customers to the push event at index event.
// @spec-link [[specification_sim_market_api]]
func (r *validatorReads) AddPushWon(event, won int64) {
	if r.pushWon == nil {
		r.pushWon = map[int64]int64{}
	}
	r.pushWon[event] += won
}
