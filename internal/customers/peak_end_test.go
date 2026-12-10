package customers

import (
	"math"
	"testing"
	"time"
)

func peakEndSegment(p PeakEndParams) *Segment {
	m := defaultModels(distinctTable())
	m.Satisfaction = NewPeakEnd(p)
	m.Churn = NewRememberedHazard(DefaultLinearHazardParams())
	return New("shop", 10, 0, m)
}

// The defaults of MS v0.3 §7.1.
//
// @test-link [[rule_remembered_satisfaction]]
func TestPeakEndDefaults(t *testing.T) {
	want := PeakEndParams{
		Stock:       DefaultAsymmetricStockParams(),
		WorstWeight: 0.3, WorstHalfLife: 7 * 24 * time.Hour, Patience: 2,
		GrievanceHalfLife: 30 * 24 * time.Hour, GrievancePenalty: 0.1,
	}
	if got := DefaultPeakEndParams(); got != want {
		t.Errorf("defaults %+v; want %+v", got, want)
	}
	// At the start nothing is remembered but the stock: R = (1 − ω) · S + ω.
	seg := peakEndSegment(DefaultPeakEndParams())
	if want := 0.7*0.95 + 0.3; !near(seg.Remembered, want, 1e-15) || seg.Worst != 0 || seg.Grievances != 0 || seg.Incident {
		t.Errorf("starting memories %+v; want R %v and nothing else", seg.State, want)
	}
}

// The worst episode takes the minute's badness scaled by who was there,
// halves every worst_half_life on calendar time, and a minute without
// traffic does not raise it.
//
// @test-link [[rule_worst_episode_remembered]]
func TestWorstEpisode(t *testing.T) {
	seg := peakEndSegment(DefaultPeakEndParams())
	step(t, seg, minute(0.425, 0.5)) // b = (0.85 − 0.425) / 0.85 = 0.5, at half activity
	if !near(seg.Worst, 0.25, 1e-15) {
		t.Fatalf("worst episode %v after a minute of badness 0.5 at half activity; want 0.25", seg.Worst)
	}
	// A milder minute does not lower it, beyond its fading.
	keep := math.Exp(-math.Ln2 * 60 / (7 * 24 * 3600))
	step(t, seg, minute(0.8, 1))
	if !near(seg.Worst, 0.25*keep, 1e-15) {
		t.Errorf("worst episode %v after a milder minute; want %v", seg.Worst, 0.25*keep)
	}
	// A minute nobody uses the service: it keeps fading and is not raised.
	before := seg.Worst
	step(t, seg, MinuteInputs{Asum: 60})
	if !near(seg.Worst, before*keep, 1e-15) {
		t.Errorf("worst episode %v after a minute without traffic; want %v", seg.Worst, before*keep)
	}
	// One worst_half_life of calendar minutes halves it.
	before = seg.Worst
	run(t, seg, MinuteInputs{}, 7*24*60)
	if !near(seg.Worst, before/2, 1e-12) {
		t.Errorf("worst episode %v a half-life later; want %v", seg.Worst, before/2)
	}
}

// An incident is a run of minutes with use below adequacy; minutes without
// use neither extend nor end it; its end adds one grievance, and
// grievances halve every grievance_half_life.
//
// @test-link [[rule_grievance_per_incident]]
func TestGrievancePerIncident(t *testing.T) {
	seg := peakEndSegment(DefaultPeakEndParams())
	keep := math.Exp(-math.Ln2 * 60 / (30 * 24 * 3600))
	// An outage spanning the night: bad, nobody, bad, then good.
	run(t, seg, minute(0, 1), 30)
	run(t, seg, MinuteInputs{}, 12*60)
	if !seg.Incident || seg.Grievances != 0 {
		t.Fatalf("over the night: incident %v, grievances %v; want an incident in progress, none", seg.Incident, seg.Grievances)
	}
	run(t, seg, minute(0, 1), 30)
	step(t, seg, minute(1, 1))
	if seg.Incident || seg.Grievances != 1 {
		t.Fatalf("after the outage: incident %v, grievances %v; want one grievance", seg.Incident, seg.Grievances)
	}
	// Two more short incidents a day apart: three grievances, less what has
	// faded.
	want := 1.0
	for range 2 {
		run(t, seg, MinuteInputs{}, 1440-4)
		run(t, seg, minute(0, 1), 3)
		step(t, seg, minute(1, 1))
		want = want*math.Pow(keep, 1440) + 1
	}
	if !near(seg.Grievances, want, 1e-9) || seg.Grievances >= 3 {
		t.Errorf("grievances %v; want %v", seg.Grievances, want)
	}
	// A whole grievance_half_life halves them.
	before := seg.Grievances
	run(t, seg, MinuteInputs{}, 30*24*60)
	if !near(seg.Grievances, before/2, 1e-9) {
		t.Errorf("grievances %v a half-life later; want %v", seg.Grievances, before/2)
	}
}

// R = clamp((1 − ω) · S + ω · (1 − P) − γ · max(0, G − patience), 0, 1):
// within patience it depends only on the stock and the worst episode.
//
// @test-link [[rule_remembered_satisfaction]]
func TestRememberedSatisfaction(t *testing.T) {
	m := NewPeakEnd(DefaultPeakEndParams())
	for _, c := range []struct {
		s, p, g, want float64
	}{
		{0.9, 0, 0, 0.93},
		{0.9, 0.5, 2, 0.78}, // at patience: no penalty
		{0.9, 0.5, 4, 0.58}, // two past patience
		{0.1, 1, 20, 0},     // clamped at 0
		{1, 0, 2.5, 0.95},   // half a grievance past patience
	} {
		st := State{Satisfaction: c.s, Worst: c.p, Grievances: c.g}
		if got := m.Remembered(&st); !near(got, c.want, 1e-12) {
			t.Errorf("S %v, P %v, G %v: R %v; want %v", c.s, c.p, c.g, got, c.want)
		}
	}
	// Under asymmetric_stock R is the stock.
	st := State{Satisfaction: 0.42, Worst: 1, Grievances: 9}
	if got := NewAsymmetricStock(DefaultAsymmetricStockParams()).Remembered(&st); got != 0.42 {
		t.Errorf("asymmetric_stock's R %v; want the stock 0.42", got)
	}
	// R stays in [0, 1], refreshed after each satisfaction minute.
	seg := peakEndSegment(DefaultPeakEndParams())
	for i := range 3000 {
		x := float64(i%7) / 6
		step(t, seg, minute(x, float64(i%3)/2))
		if seg.Remembered < 0 || seg.Remembered > 1 || seg.Remembered != m.Remembered(&seg.State) {
			t.Fatalf("minute %d: R %v out of [0, 1] or stale", i, seg.Remembered)
		}
	}
}

// Under peak_end, v0.1's churn and acquisition models read the stock: the
// same customers as asymmetric_stock with the same stock parameters.
//
// @test-link [[rule_remembered_satisfaction]]
func TestSimplestModelsReadTheStock(t *testing.T) {
	a := SteadyRateParams{PerMonth: 400, Threshold: 0.7, IndependentShare: 0.05, MarketSize: NoMarketSize}
	stock := segmentWith(50, 0.95, DefaultLinearHazardParams(), a)
	m := defaultModels(distinctTable())
	m.Satisfaction = NewPeakEnd(DefaultPeakEndParams())
	m.Acquisition = NewSteadyRate(a)
	peak := New("shop", 50, 0, m)
	for i := range 5000 {
		in := minute(float64(i%5)/4, 1)
		step(t, stock, in)
		step(t, peak, in)
		if stock.Customers != peak.Customers || stock.LostUnhappy != peak.LostUnhappy || stock.Won != peak.Won ||
			math.Float64bits(stock.NotWon) != math.Float64bits(peak.NotWon) {
			t.Fatalf("minute %d: asymmetric_stock %+v, peak_end %+v", i, stock.State, peak.State)
		}
	}
	if peak.Remembered == peak.Satisfaction {
		t.Error("the memories never moved R off the stock: the test proves nothing")
	}
}

// remembered_hazard is linear_hazard on R: on asymmetric_stock it churns
// as linear_hazard; under peak_end, repeated incidents past patience cost
// customers unhappy with the service where the stock alone would not.
//
// @test-link [[rule_remembered_hazard_churn]]
func TestRememberedHazard(t *testing.T) {
	st := State{Customers: 100, Satisfaction: 0.9, Remembered: 0.35, BaseChurnAcc: 0.5, DissatisfactionChurnAcc: 0.5}
	lin, rem := st, st
	NewLinearHazard(DefaultLinearHazardParams()).Minute(&lin, minute(1, 1))
	NewRememberedHazard(DefaultLinearHazardParams()).Minute(&rem, minute(1, 1))
	if lin.DissatisfactionChurnAcc != 0.5 {
		t.Errorf("linear_hazard on S 0.9 accumulated %v", lin.DissatisfactionChurnAcc-0.5)
	}
	// g = (0.7 − 0.35) / 0.7 = 0.5: 100 · 0.30 / 1440 · 0.5 per active minute.
	if want := 0.5 + 100*0.3/1440*0.5; !near(rem.DissatisfactionChurnAcc, want, 1e-15) {
		t.Errorf("remembered_hazard on R 0.35 accumulated to %v; want %v", rem.DissatisfactionChurnAcc, want)
	}
	if lin.BaseChurnAcc != rem.BaseChurnAcc {
		t.Errorf("base churn differs: %v, %v", lin.BaseChurnAcc, rem.BaseChurnAcc)
	}

	// Under asymmetric_stock, R is S: remembered_hazard is linear_hazard.
	a, b := segmentWith(30, 0.95, DefaultLinearHazardParams(), DefaultSteadyRateParams()), New("shop", 30, 0, Models{
		Activity: distinctTable(), Satisfaction: NewAsymmetricStock(DefaultAsymmetricStockParams()),
		Churn: NewRememberedHazard(DefaultLinearHazardParams()), Acquisition: NewSteadyRate(DefaultSteadyRateParams()),
	})
	for i := range 3000 {
		in := minute(float64(i%9)/8, 0.5)
		step(t, a, in)
		step(t, b, in)
		if a.State != b.State {
			t.Fatalf("minute %d: linear_hazard %+v, remembered_hazard %+v", i, a.State, b.State)
		}
	}
}
