package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The bakeries' journeys in the six-box fixture: login, then browse, which
// requires it.
const (
	login  = 0
	browse = 1
)

// downAuth takes the auth database down: login, which calls it, fails.
func downAuth(t *testing.T, g *Game) {
	t.Helper()
	g.forceBoxState(boxIndex(t, g, "db-auth-1"), registry.BoxDown)
}

// demandOf is journey k of segment s's demand d_j at the tick the game is
// about to run, its activity that of the last tick, the same hour.
func demandOf(g *Game, s, k int) float64 {
	seg := market.SeamOf(&g.market).Seg(s)
	return float64(seg.People()) * seg.Journey(k).Rate() * seg.Activity()
}

// restored is g saved and restored.
func restored(t *testing.T, g *Game) *Game {
	t.Helper()
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if r.Hash() != g.Hash() {
		t.Fatal("the restored game's hash differs")
	}
	return r
}

// A gate failing blocks the journey that requires it the tick after: its
// demand times the gate's success of the previous tick reaches the
// service, the rest is blocked; the gate itself is not blocked.
//
// @test-link [[rule_journey_requires_another]]
// @test-link [[rule_blocked_demand_is_failed_demand]]
func TestAGateBlocksTheTickAfter(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	step(t, g, tickAt(5, 14, 0))
	bakeries := market.SeamOf(&g.market).Seg(0)
	if !g.traffic.IsGate(bakeries.Journey(login).Tree()) || bakeries.Journey(browse).Requires() != login {
		t.Fatal("browse does not require login")
	}
	if b := bakeries.Journey(browse).Beta(); b > 1e-9*demandOf(g, 0, browse) {
		t.Errorf("served login: browse blocked %v, want next to none", b)
	}
	downAuth(t, g)
	prev := g.successOf(bakeries.Journey(login).Tree())
	step(t, g, 1)
	d := demandOf(g, 0, browse)
	if got := g.traffic.Outputs()[g.place(bakeries.Journey(browse).Tree())].Arrivals; got != d*prev {
		t.Errorf("the tick login fails: browse arrivals %v, want %v × %v", got, d, prev)
	}
	if o := g.traffic.Outputs()[g.place(bakeries.Journey(login).Tree())]; !o.Exposure || o.ErrorRate != 1 || g.successOf(bakeries.Journey(login).Tree()) != 0 {
		t.Fatalf("login with its database down: error rate %v, success %v; want 1, 0", o.ErrorRate, g.successOf(bakeries.Journey(login).Tree()))
	}
	step(t, g, 1)
	d = demandOf(g, 0, browse)
	if got, b := g.traffic.Outputs()[g.place(bakeries.Journey(browse).Tree())].Arrivals, bakeries.Journey(browse).Beta(); got != 0 || b != d {
		t.Errorf("the tick after: browse arrivals %v, blocked %v; want 0, %v", got, b, d)
	}
	if got := g.traffic.Outputs()[g.place(bakeries.Journey(login).Tree())].Arrivals; got != demandOf(g, 0, login) {
		t.Errorf("login's own arrivals %v, want its demand", got)
	}
}

// Blocked requests count as failed ones: a minute of browse blocked has
// error rate 1, Apdex 0, and .blocked the minute's blocked requests; a
// save taken mid-minute reports the same .blocked at the minute's end,
// and the same state, as the game that ran through.
//
// @test-link [[rule_blocked_demand_is_failed_demand]]
// @test-link [[specification_state_gates_section]]
// @test-link [[specification_state_optional_sections]]
func TestBlockedRequestsFailAndASaveKeepsThem(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	if !slices.Contains(g.optional, gatesSection) {
		t.Fatal("no gates section with a journey that requires another")
	}
	step(t, g, tickAt(5, 14, 0)-1)
	downAuth(t, g)
	step(t, g, 61) // the minute 14:00 to 14:01, then a second into the next
	v := omniscient(t, g, "bakeries.browse.blocked")
	j := market.SeamOf(&g.market).Seg(0).Journey(browse)
	if !v.Data || v.Float <= 0 || j.Last().ErrorRate != 1 || j.Last().Apdex != 0 {
		t.Errorf("a minute blocked: .blocked %+v, error rate %v, Apdex %v; want blocked, 1, 0", v, j.Last().ErrorRate, j.Last().Apdex)
	}

	step(t, g, 29)
	if j.Blocked() <= 0 {
		t.Fatal("no blocked request mid-minute")
	}
	r := restored(t, g)
	if market.SeamOf(&r.market).Seg(0).Journey(browse).Blocked() != j.Blocked() {
		t.Errorf("restored mid-minute blocked %v, want %v", market.SeamOf(&r.market).Seg(0).Journey(browse).Blocked(), j.Blocked())
	}
	step(t, g, 30)
	step(t, r, 30)
	if a, b := omniscient(t, r, "bakeries.browse.blocked"), omniscient(t, g, "bakeries.browse.blocked"); a != b {
		t.Errorf("restored mid-minute: .blocked %+v at the minute's end, want %+v", a, b)
	}
	if r.Hash() != g.Hash() {
		t.Error("the restored game runs apart")
	}
}

// A save taken after a gate journey failed restores and blocks the next
// tick's demand as the uninterrupted game does.
//
// @test-link [[specification_state_gates_section]]
// @test-link [[rule_journey_requires_another]]
func TestASaveKeepsTheGatesSuccess(t *testing.T) {
	g := fixtureGame(t, sixBoxes)
	step(t, g, tickAt(5, 14, 0)+10)
	downAuth(t, g)
	step(t, g, 1)
	r := restored(t, g)
	if r.successOf(market.SeamOf(&r.market).Seg(0).Journey(login).Tree()) != 0 {
		t.Fatalf("restored login success %v, want 0", r.successOf(market.SeamOf(&r.market).Seg(0).Journey(login).Tree()))
	}
	step(t, g, 1)
	step(t, r, 1)
	gb, rb := market.SeamOf(&g.market).Seg(0).Journey(browse), market.SeamOf(&r.market).Seg(0).Journey(browse)
	if rb.Beta() != gb.Beta() || gb.Beta() <= 0 || r.traffic.Outputs()[r.place(rb.Tree())].Arrivals != g.traffic.Outputs()[g.place(gb.Tree())].Arrivals {
		t.Errorf("restored: browse blocked %v, arrivals %v; want %v, %v", rb.Beta(), r.traffic.Outputs()[r.place(rb.Tree())].Arrivals, gb.Beta(), g.traffic.Outputs()[g.place(gb.Tree())].Arrivals)
	}
}

// A push's visitors pass the gates on the push's own copy of the gate
// journey, set to 1 at its start; the section counts the running pushes
// ahead of their copies, and a save mid-push restores them.
//
// @test-link [[specification_state_gates_section]]
// @test-link [[rule_journey_requires_another]]
// @test-link [[specification_marketing_push_state]]
func TestAPushPassesItsOwnGates(t *testing.T) {
	g := fixtureGame(t, sixBoxes, "events: []\n", pushEvent)
	// gates is the section's values, the running pushes' count among them:
	// login's success, the count, each push's login copy, browse's blocked.
	gates := func(g *Game) []float64 {
		e := &encoder{}
		gatesSection.encode(g, e)
		d := codec.NewDecoder(e.Bytes())
		out := []float64{d.Float(), float64(d.Int())}
		for d.Left() > 0 && d.Err() == nil {
			out = append(out, d.Float())
		}
		return out
	}
	step(t, g, tickAt(5, 10, 0)-5)
	downAuth(t, g)
	step(t, g, 3)
	if got := gates(g); len(got) != 3 || got[0] != 0 || got[1] != 0 || !(got[2] > 0) {
		t.Errorf("before the push: gates %v, want [0 (login failed), 0 (no push running), browse's blocked]", got)
	}
	step(t, g, 3) // the push starts at 10:00, its first visitors the tick after
	if market.SeamOf(&g.market).PushCount() != 1 {
		t.Fatalf("%d pushes running, want 1", market.SeamOf(&g.market).PushCount())
	}
	p := market.SeamOf(&g.market).Push(0)
	if g.successOf(p.Tree(login)) != 1 {
		t.Errorf("the push's start: its login copy %v, want 1", g.successOf(p.Tree(login)))
	}
	step(t, g, 1)
	if g.successOf(p.Tree(login)) != 0 || p.Beta(browse) != 0 || !(g.traffic.Outputs()[g.place(p.Tree(browse))].Arrivals > 0) {
		t.Errorf("the push's first visitors: its login %v, browse blocked %v, arrivals %v; want 0, 0, some",
			g.successOf(p.Tree(login)), p.Beta(browse), g.traffic.Outputs()[g.place(p.Tree(browse))].Arrivals)
	}
	step(t, g, 1)
	if o := g.traffic.Outputs()[g.place(p.Tree(browse))]; o.Arrivals != 0 || !(p.Beta(browse) > 0) {
		t.Errorf("the push's browse: arrivals %v, blocked %v; want 0, blocked", o.Arrivals, p.Beta(browse))
	}
	if got := gates(g); len(got) != 4 || got[1] != 1 || got[2] != 0 {
		t.Errorf("mid-push: gates %v, want one push running, its login copy 0", got)
	}
	r := restored(t, g)
	step(t, g, 120)
	step(t, r, 120)
	if r.Hash() != g.Hash() {
		t.Error("the restored game runs apart mid-push")
	}
	for _, v := range gates(g) {
		if math.IsNaN(v) {
			t.Error("a NaN in the gates section")
		}
	}
}
