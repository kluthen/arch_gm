package sim

import "testing"

// The market reads the game's events where the schedule holds them, so an
// event added after build is seen.
//
// @test-link [[specification_sim_market_api]]
func TestTheMarketSeesAnEventAddedAfterBuild(t *testing.T) {
	g := newGame(t, effectsSpec(allEffects), Options{})
	late := g.schedule.events[0]
	late.id = "late"
	g.schedule.events = append(g.schedule.events, late)
	g.market.ReceiveOffer(len(g.schedule.events)-1, 0, g.tick)
	offers := g.Offers()
	if len(offers) != 1 || offers[0].ID != "late" {
		t.Fatalf("offers %+v, want the late event's", offers)
	}
}
