package customers

import (
	"math"
	"testing"
)

// Bass's fixed vectors: one minute from a given state, against MS v0.3
// §7.4's formulas written out with k = 1 / (365 · 1440).
//
// @test-link [[rule_bass_acquisition]]
func TestBassFixedVectors(t *testing.T) {
	const k = 1.0 / (365 * 1440)
	p := BassParams{MarketSize: 1000, Innovation: 0.03, Imitation: 0.38}
	for _, c := range []struct {
		name              string
		n                 int64
		r, rep, acq, lost float64
		wantAcq, wantLost float64
		wantWon           int64
	}{
		// R one half: neutral word of mouth, only innovation, nobody turned away.
		{"neutral", 100, 0.5, 1, 0.5, 0, 0.5 + 0.03*900*k, 0, 0},
		// R 1: full good word of mouth, q · N / M of the prospects too.
		{"good", 100, 1, 1, 0.5, 0, 0.5 + (0.03+0.38*0.1)*900*k, 0, 0},
		// R 0.75: half of it.
		{"fair", 100, 0.75, 1, 0.5, 0, 0.5 + (0.03+0.38*0.5*0.1)*900*k, 0, 0},
		// R 0: bad word of mouth turns prospects away; innovation still brings.
		{"bad", 100, 0, 1, 0.5, 0, 0.5 + 0.03*900*k, 0.38 * 0.1 * 900 * k, 0},
		// R 0.25 with 50 already turned away: the prospects are 850.
		{"poor", 100, 0.25, 1, 0.5, 50, 0.5 + 0.03*850*k, 50 + 0.38*0.5*0.1*850*k, 0},
		// Reputation scales what comes, not what is turned away.
		{"half reputation", 100, 1, 0.5, 0.5, 0, 0.5 + (0.03+0.38*0.1)*900*0.5*k, 0, 0},
		{"no reputation", 100, 0, 0, 0.5, 0, 0.5, 0.38 * 0.1 * 900 * k, 0},
		// A whole customer: won, then the lost prospects on N with it.
		{"won", 100, 0, 1, 0.99999, 0, 0.99999 + 0.03*900*k - 1, 0.38 * (101.0 / 1000) * 900 * k, 1},
		// A full market: nobody left to reach.
		{"full", 1000, 1, 1, 0.5, 0, 0.5, 0, 0},
		{"overfull", 990, 0, 1, 0.5, 20, 0.5, 20, 0},
	} {
		st := State{Customers: c.n, Remembered: c.r, AcquisitionAcc: c.acq, NotWon: c.lost}
		won := NewBass(p).Minute(&st, MinuteInputs{Reputation: c.rep})
		if won != c.wantWon || !near(st.AcquisitionAcc, c.wantAcq, 1e-15) || !near(st.NotWon, c.wantLost, 1e-12) {
			t.Errorf("%s: won %d, accumulator %v, not won %v; want %d, %v, %v",
				c.name, won, st.AcquisitionAcc, st.NotWon, c.wantWon, c.wantAcq, c.wantLost)
		}
	}
}

// Over a year of minutes, bass on a happy segment grows it and turns nobody
// away; on an unhappy one the customers not won grow and the prospects not
// yet reached shrink. Customers who leave return to the market.
//
// @test-link [[rule_bass_acquisition]]
func TestBassOverAYear(t *testing.T) {
	grow := func(r float64) State {
		st := State{Customers: 100, Remembered: r, AcquisitionAcc: 0.5}
		m := NewBass(BassParams{MarketSize: 1000, Innovation: 0.03, Imitation: 0.38})
		for range 365 * 1440 {
			st.Customers += m.Minute(&st, MinuteInputs{Reputation: 1})
		}
		return st
	}
	happy, neutral, unhappy := grow(1), grow(0.5), grow(0.2)
	if happy.NotWon != 0 || neutral.NotWon != 0 {
		t.Errorf("customers not won %v, %v with R ≥ 0.5; want none", happy.NotWon, neutral.NotWon)
	}
	if !(happy.Customers > neutral.Customers && neutral.Customers > 100) {
		t.Errorf("customers after a year: happy %d, neutral %d; want happy > neutral > 100", happy.Customers, neutral.Customers)
	}
	// Neutral word of mouth: innovation alone, about 0.03 of 900 prospects.
	if neutral.Customers < 120 || neutral.Customers > 130 {
		t.Errorf("neutral word of mouth won %d in a year; want about 27", neutral.Customers-100)
	}
	if unhappy.NotWon < 10 || 1000-unhappy.Customers-int64(unhappy.NotWon) >= 1000-neutral.Customers {
		t.Errorf("unhappy: %d customers, %v not won; want prospects turned away", unhappy.Customers, unhappy.NotWon)
	}

	// Customers who leave return to the market: more prospects, more won.
	st := State{Customers: 100, Remembered: 0.5, AcquisitionAcc: 0.5}
	left := st
	left.Customers = 50
	m := NewBass(BassParams{MarketSize: 1000, Innovation: 0.03, Imitation: 0.38})
	m.Minute(&st, MinuteInputs{Reputation: 1})
	m.Minute(&left, MinuteInputs{Reputation: 1})
	if !(left.AcquisitionAcc > st.AcquisitionAcc) {
		t.Errorf("after 50 left the accumulator grew %v, before %v; want more prospects", left.AcquisitionAcc, st.AcquisitionAcc)
	}
}

// A social spike takes spike_damage off the reputation, floored at 0; it
// recovers half its gap to its initial value every recovery_half_life; at
// its initial value it stays exactly there.
//
// @test-link [[rule_reputation]]
func TestReputation(t *testing.T) {
	if d := DefaultReputationParams(); d.Initial != 1 || d.SpikeDamage != 0.1 || d.RecoveryHalfLife.Hours() != 30*24 {
		t.Errorf("defaults %+v", d)
	}
	r := NewReputation(DefaultReputationParams())
	for range 10000 {
		r.Minute()
	}
	if r.Level != 1 {
		t.Fatalf("an undamaged reputation moved to %v", r.Level)
	}
	r.Spike()
	if r.Level != 0.9 {
		t.Fatalf("after a spike %v; want 0.9", r.Level)
	}
	for range 30 * 1440 {
		r.Minute()
	}
	if !near(r.Level, 0.95, 1e-12) {
		t.Errorf("a recovery half-life later %v; want 0.95", r.Level)
	}
	low := NewReputation(ReputationParams{Initial: 0.05, SpikeDamage: 0.1, RecoveryHalfLife: DefaultReputationRecoveryHalfLife})
	low.Spike()
	if low.Level != 0 {
		t.Errorf("a spike below 0 left %v; want 0", low.Level)
	}
	if low.Minute(); !(low.Level > 0) || math.IsNaN(low.Level) {
		t.Errorf("a minute of recovery from 0 gave %v", low.Level)
	}
}
