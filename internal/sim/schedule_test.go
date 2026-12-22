package sim

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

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

// A push announced ahead on an event added after build is announced.
//
// @test-link [[specification_sim_market_api]]
// @test-link [[rule_push_announcement]]
func TestAPushAddedAfterBuildIsAnnounced(t *testing.T) {
	g := newGame(t, pushSpec(""), Options{})
	late := g.schedule.events[0]
	late.id, late.tick = "late", 2*pushTick
	push := *late.push
	push.Announce, push.Ahead = registry.AnnounceAhead, time.Hour
	late.push = &push
	g.schedule.events = append(g.schedule.events, late)
	step(t, g, pushTick+1)
	got := noticesOf(g.TakeNotices(), NoticeMarketingPushAnnounced)
	if len(got) != 1 || got[0].Tick != pushTick || field(got[0], "starts") != "2027-01-04T02:00:00Z" {
		t.Errorf("announced %+v, want the late push's, an hour ahead", got)
	}
}
