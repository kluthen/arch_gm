package sim

import (
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// A game of a peak_end segment winning customers by bass, with the block
// customers.reputation.
func bassSpec() spec {
	s := peakEndSpec()
	s.events = ""
	s.acquisition = "{model: bass, market_size: 2000, innovation: 0.5}"
	s.reputation = "{initial: 0.8, recovery_half_life: 1d}"
	return s
}

// Bass wins customers at the company's reputation, which the acquisition
// stage reads as it is; the omniscient view reads the reputation, and a
// spike's damage recovers towards the block's initial value every minute.
//
// @test-link [[rule_bass_acquisition]]
// @test-link [[rule_reputation]]
// @test-link [[rule_omniscient_customer_observables]]
func TestBassAndReputationInTheGame(t *testing.T) {
	g := newGame(t, bassSpec(), Options{})
	if v := omniscient(t, g, "reputation"); !v.Data || v.Float != 0.8 {
		t.Fatalf("reputation at the start %+v; want 0.8", v)
	}
	stepTo(t, g, 14*86400)
	s := market.SeamOf(&g.market).Seg(0)
	if s.State().Won == 0 || s.State().NotWon != 0 || omniscient(t, g, "reputation").Float != 0.8 {
		t.Errorf("two happy weeks: won %d, not won %v, reputation %v; want customers won, none turned away, 0.8",
			s.State().Won, s.State().NotWon, g.Reputation())
	}

	// The same game at reputation 0 wins nobody; at a damaged reputation
	// fewer, and the reputation recovers half its gap in a day.
	zero := bassSpec()
	zero.reputation = "{initial: 0}"
	z := newGame(t, zero, Options{})
	stepTo(t, z, 14*86400)
	if market.SeamOf(&z.market).Seg(0).State().Won != 0 {
		t.Errorf("at reputation 0, %d customers won", market.SeamOf(&z.market).Seg(0).State().Won)
	}
	d := newGame(t, bassSpec(), Options{})
	market.SeamOf(&d.market).ForceSpike()
	if v := omniscient(t, d, "reputation"); !near(v.Float, 0.7, 1e-15) {
		t.Fatalf("after a spike %v; want 0.7", v.Float)
	}
	stepTo(t, d, 86400)
	if !near(d.Reputation(), 0.75, 1e-9) {
		t.Errorf("a day after the spike %v; want 0.75", d.Reputation())
	}
	stepTo(t, d, 14*86400)
	if market.SeamOf(&d.market).Seg(0).State().Won > s.State().Won {
		t.Errorf("a damaged reputation won %d, more than %d", market.SeamOf(&d.market).Seg(0).State().Won, s.State().Won)
	}
}

func near(got, want, tol float64) bool { return got-want <= tol && want-got <= tol }

// The reputation is encoded only where a signals model other than none
// can move it: no v0.3 game without one carries it. Where present, a game
// restored from its encoding has the reputation it had.
//
// @test-link [[rule_state_encoded_only_when_present]]
// @test-link [[specification_state_optional_sections]]
// @test-link [[rule_reputation]]
func TestReputationSection(t *testing.T) {
	g := newGame(t, bassSpec(), Options{})
	if slices.Contains(g.optional, reputationSection) {
		t.Error("a game whose segments raise no signals encodes the reputation")
	}
	signals := &scenario.Scenario{Customers: scenario.Customers{Segments: []scenario.Segment{
		{Traits: []scenario.Trait{{Trait: registry.TraitSignals, Model: scenario.ModelNoSignals}}},
		{Traits: []scenario.Trait{{Trait: registry.TraitSignals, Model: "delayed_signals"}}},
	}}}
	if !reputationSection.present(signals) || reputationSection.present(g.sc) {
		t.Error("the reputation's presence is not a segment raising signals")
	}

	// Its encoding, as a game with signals has it.
	always := *reputationSection
	always.present = func(*scenario.Scenario) bool { return true }
	withSections(t, memoriesSection, &always)
	g = newGame(t, bassSpec(), Options{})
	market.SeamOf(&g.market).ForceSpike()
	stepTo(t, g, 3*3600)
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	if r.Reputation() != g.Reputation() || r.Reputation() >= 0.8 {
		t.Errorf("restored reputation %v; want %v, below its initial value", r.Reputation(), g.Reputation())
	}
	enc := g.Encode()
	bad := append(slices.Clone(enc[:len(enc)-8]), 0, 0, 0, 0, 0, 0, 0, 0x40) // 2.0
	if _, err := Restore(g.sc, g.set, bad, g.EncodeOutputs()); err == nil {
		t.Error("a reputation of 2 restored")
	}
}

// A bass segment requires market_size, at least its initial customers.
//
// @test-link [[rule_bass_acquisition]]
func TestBassMarketSize(t *testing.T) {
	for _, c := range []struct{ acquisition, want string }{
		{"{model: bass}", "market_size"},
		{"{model: bass, market_size: 5}", "below the segment's initial_customers"},
		{"{model: bass, market_size: 20000000}", "market_size"},
	} {
		s := bassSpec()
		s.acquisition = c.acquisition
		_, err := scenario.Load(registries(t), []byte(s.yaml()), scenario.Input{})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want a refusal naming %s", c.acquisition, err, c.want)
		}
	}
}
