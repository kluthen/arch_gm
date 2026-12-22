package sim

// The coordinator's calls across the market's types: what a push's start or
// end does to the flow's plan, and what answering an offer does to the game.
// A type of the market never reaches the game: it is told to do its part and
// the coordinator does the rest, in today's order.
//
// @spec-link [[specification_sim_market_front]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// startPush puts a push on the running list from the current tick, adds
// its copies of its segment's journeys to the flow's plan, laid out from
// the tick's layout step, and, announced at_start, emits
// marketing_push_started.
// @spec-link [[specification_marketing_push_state]]
func (g *Game) startPush(o market.PushOrigin, segment int, p registry.Push) {
	g.market.StartPush(o, segment, p, g.tick, &g.traffic, g.groups.pushes)
}

// endPushes runs at the end of the run phase of tick t, before its layout:
// the pushes no visitor is left of leave the list, their copies out of the
// flow's plan.
// @spec-link [[specification_marketing_push_state]]
func (g *Game) endPushes(t int64) { g.market.EndPushes(t, &g.traffic) }

// answerOffer answers open offer k at the tick being processed: accepted,
// it takes the next acceptance rank, its effects apply, and it gives
// offer_accepted; declined, it closes with offer_declined.
// @spec-link [[specification_offer_state]]
func (g *Game) answerOffer(k int, accept bool) {
	if !g.market.AnswerOffer(k, accept, g.tick) {
		return
	}
	g.applyEffects(k, false)
	g.market.OfferAccepted(k, g.tick)
}
