package sim

// The coordinator's calls across the market's types: what a push's start or
// end does to the flow's plan, and what answering an offer does to the game.
// A type of the market never reaches the game: it is told to do its part and
// the coordinator does the rest, in today's order.
//
// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_marketing_push_state]]
// @spec-link [[specification_offer_state]]

import "github.com/kluthen/arch_gm/internal/registry"

// startPush puts a push on the running list from the current tick, adds
// its copies of its segment's journeys to the flow's plan, laid out from
// the tick's layout step, and, announced at_start, emits
// marketing_push_started.
func (g *Game) startPush(o pushOrigin, segment int, p registry.Push) {
	g.addPushTrees(g.market.Psh.start(o, segment, p, g.tick))
	g.market.Psh.startedAtStart(g.tick)
}

// endPushes runs at the end of the run phase of tick t, before its layout:
// the pushes no visitor is left of leave the list, their copies out of the
// flow's plan.
func (g *Game) endPushes(t int64) { g.market.Psh.finish(t, g.removePushTrees) }

// answerOffer answers open offer k at the tick being processed: accepted,
// it takes the next acceptance rank, its effects apply, and it gives
// offer_accepted; declined, it closes with offer_declined.
func (g *Game) answerOffer(k int, accept bool) {
	if !g.market.Ofr.answer(k, accept, g.tick) {
		return
	}
	g.applyEffects(k, false)
	g.market.Ofr.accepted(k, g.tick)
}
