package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// pushObjectiveSpec is pushSpec's push of 600 prospects over two hours,
// converting 0.1, with every prospect arriving while the server is down
// (00:30 to 04:30): q is 0 each minute, so each minute's 5 arrivals add
// 5 × 0.1 × (1 − 0) = 0.5 prospects not won, 60 over the push. A second
// push, other, on the same segment during the outage, is named by no
// objective. The objective judged over launch allows at_most.
func pushObjectiveSpec(atMost string) spec {
	s := pushSpec(", conversion: 0.1")
	s.events += pushAt("other", "2027-01-04T03:30:00Z", `prospects: 600, duration: "30m", conversion: 0.1`) +
		crashAt("outage", "app", "2027-01-04T00:30:00Z", "4h")
	s.objectives += "  - {kind: push_prospects_lost_at_most, params: {push: launch, at_most: " + atMost + "}}\n"
	return s
}

// The push's last minute's end: the push starts at pushTick and its last
// prospects arrive two hours later.
const pushLastTick = pushTick + 2*3600 - 1

// handNotWon is the prospects not won after the push's first n minutes,
// counted by hand: 0.5 a minute.
func handNotWon(n int64) int64 { return int64(math.Floor(0.5 * float64(min(n, 120)))) }

// A fixed push's prospects not won, counted by hand from its minutes, are
// the objective's count; another push's never enter it. With at_most 10,
// the 22nd minute brings the count to 11 and fails the objective at that
// minute's end, pending until then; with at_most 60 the objective is met
// at the push's end; a game that ends before the push does leaves it
// unresolved.
//
// @test-link [[rule_objective_push_prospects_lost_at_most]]
// @test-link [[specification_push_prospects_lost_count]]
func TestPushObjectiveCountsAndJudges(t *testing.T) {
	g := newGame(t, pushObjectiveSpec("60"), Options{})
	o := &g.objectives.list[1]
	if o.mode != registry.ModePush || o.first != pushTick || o.last != pushLastTick {
		t.Fatalf("mode %v over [%d, %d]; want push over [%d, %d]", o.mode, o.first, o.last, pushTick, pushLastTick)
	}
	for n := int64(0); g.Tick() < pushLastTick+1; n++ {
		stepTo(t, g, pushTick+60*n)
		if g.Tick() <= pushTick {
			continue
		}
		minutes := (g.Tick() - pushTick) / 60
		if got := market.SeamOf(&g.market).ObjectivePushes()[0].NotWon; got != handNotWon(minutes) {
			t.Fatalf("after %d minutes of the push: %d not won, want %d", minutes, got, handNotWon(minutes))
		}
		if g.Tick() <= pushLastTick && o.status != ObjectivePending {
			t.Fatalf("tick %d, before the push's end: %v", g.Tick(), o.status)
		}
	}
	if o.status != ObjectiveMet {
		t.Errorf("after the push's end: %v, want met", o.status)
	}
	// The other push, also during the outage, adds to the segment's not won
	// and never to the count.
	stepTo(t, g, pushTick+4*3600)
	if got := market.SeamOf(&g.market).ObjectivePushes()[0].NotWon; got != 60 || market.SeamOf(&g.market).Seg(0).State().NotWon < 60+29 {
		t.Errorf("after the other push: %d counted, %v not won in the segment; want 60 and at least 89", got, market.SeamOf(&g.market).Seg(0).State().NotWon)
	}

	g = newGame(t, pushObjectiveSpec("10"), Options{})
	o = &g.objectives.list[1]
	stepTo(t, g, pushTick+22*60-1)
	if o.status != ObjectivePending {
		t.Fatalf("after 21 minutes, 10 not won: %v, want pending", o.status)
	}
	step(t, g, 1)
	if o.status != ObjectiveFailed || !g.Ended() || !slices.Equal(g.failures, []Failure{{Objective: 1}}) {
		t.Errorf("after the 22nd minute, 11 not won: %v, ended %t, failures %v; want failed and the game lost", o.status, g.Ended(), g.failures)
	}

	s := pushSpec(", conversion: 0.1")
	s.events += crashAt("outage", "app", "2027-01-04T00:30:00Z", "4h")
	s.objectives += "  - {kind: push_prospects_lost_at_most, params: {push: launch, at_most: 60}}\n"
	s.end = "2027-01-04T02:00:00Z"
	g = newGame(t, s, Options{})
	stepTo(t, g, 2*3600)
	if o := g.objectives.list[1]; !g.Ended() || o.status != ObjectiveUnresolved {
		t.Errorf("a game ending mid-push: ended %t, %v; want unresolved", g.Ended(), o.status)
	}
}

// A game with the objective restores from its encoding to the same count,
// mid-push and after it, and plays on the same; one without it has no
// such section, its marketing push's included.
//
// @test-link [[specification_push_prospects_lost_count]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestPushObjectiveRestores(t *testing.T) {
	g := newGame(t, pushObjectiveSpec("60"), Options{})
	if !slices.Contains(g.optional, pushLostSection) {
		t.Fatal("a game with the objective has no push_prospects_lost section")
	}
	for _, at := range []int64{pushTick + 30*60 + 17, pushLastTick + 1} {
		stepTo(t, g, at)
		r := restoreSame(t, g)
		if !slices.Equal(market.SeamOf(&r.market).ObjectivePushes(), market.SeamOf(&g.market).ObjectivePushes()) || market.SeamOf(&r.market).PushLostNotWon(0) != market.SeamOf(&g.market).PushLostNotWon(0) {
			t.Fatalf("tick %d: restored count %v, want %v", at, market.SeamOf(&r.market).ObjectivePushes(), market.SeamOf(&g.market).ObjectivePushes())
		}
		step(t, g, 600)
		step(t, r, 600)
		if r.Hash() != g.Hash() {
			t.Fatalf("tick %d: the restored game plays on differently", at)
		}
	}
	// The section is the game's last and its one count the encoding's last
	// 8 bytes: a negative count, -1.0, is refused.
	bad := newGame(t, pushObjectiveSpec("60"), Options{})
	stepTo(t, bad, pushTick+600)
	state := bad.Encode()
	copy(state[len(state)-8:], []byte{0, 0, 0, 0, 0, 0, 0xf0, 0xbf})
	if _, err := Restore(bad.sc, bad.set, state, bad.EncodeOutputs()); err == nil {
		t.Error("a negative count restored")
	}

	plain := newGame(t, pushSpec(""), Options{})
	if slices.Contains(plain.optional, pushLostSection) || market.SeamOf(&plain.market).PushLostCount() != 0 {
		t.Error("a game without the objective has the push_prospects_lost section")
	}
}
