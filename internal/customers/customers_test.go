package customers

import (
	"math"
	"testing"
	"time"
)

// A table whose every hour has its own value, so a test can tell which hour,
// and which of the two lists, was read.
func distinctTable() *WeeklyTable {
	var weekdays, weekend [24]float64
	for h := range 24 {
		weekdays[h] = float64(h) / 100
		weekend[h] = 0.5 + float64(h)/100
	}
	return NewWeeklyTable(weekdays, weekend)
}

func defaultModels(table Activity) Models {
	return Models{
		Activity:     table,
		Satisfaction: NewAsymmetricStock(DefaultAsymmetricStockParams()),
		Churn:        NewLinearHazard(DefaultLinearHazardParams()),
		Acquisition:  NewSteadyRate(DefaultSteadyRateParams()),
	}
}

// @test-link [[module_customer_segment]]
// @test-link [[rule_real_utc_calendar]]
func TestActivityAtLocalTime(t *testing.T) {
	cases := []struct {
		name   string
		offset int // minutes
		utc    string
		want   float64
	}{
		{"UTC weekday", 0, "2027-01-20T11:00:00Z", 0.11}, // Wednesday 11:00
		{"one value for the whole hour", 0, "2027-01-20T11:59:59Z", 0.11},
		{"UTC Saturday", 0, "2027-01-23T09:30:00Z", 0.59},
		{"+01:00 moves the hour", 60, "2027-01-20T10:00:00Z", 0.11},
		{"+01:00 crosses into Saturday", 60, "2027-01-22T23:30:00Z", 0.50},
		{"-05:30 goes back into Sunday", -330, "2027-01-25T03:00:00Z", 0.71},  // Sunday 21:30
		{"-05:30 Monday morning", -330, "2027-01-25T14:29:59Z", 0.08},         // Monday 08:59:59
		{"+14:00 Monday from Sunday UTC", 14 * 60, "2027-01-24T10:00:00Z", 0}, // Monday 00:00
		{"-12:00 Friday from Saturday UTC", -12 * 60, "2027-01-23T11:59:00Z", 0.23},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			seg := New("shop", 10, c.offset, defaultModels(distinctTable()))
			at, err := time.Parse(time.RFC3339, c.utc)
			if err != nil {
				t.Fatal(err)
			}
			if got := seg.ActivityAt(at); got != c.want {
				t.Errorf("ActivityAt(%s) at offset %d = %v; want %v", c.utc, c.offset, got, c.want)
			}
		})
	}
}

// @test-link [[req_customer_model]]
// @test-link [[rule_whole_customers_through_accumulators]]
// @test-link [[module_customer_segment]]
func TestSegmentStartingState(t *testing.T) {
	p := DefaultAsymmetricStockParams()
	p.Initial = 0.8
	m := defaultModels(distinctTable())
	m.Satisfaction = NewAsymmetricStock(p)
	seg := New("shop", 12, 60, m)
	want := State{Customers: 12, Satisfaction: 0.8, BaseChurnAcc: 0.5, DissatisfactionChurnAcc: 0.5, AcquisitionAcc: 0.5, Remembered: 0.8}
	if seg.State != want {
		t.Errorf("starting state = %+v; want %+v", seg.State, want)
	}
	if seg.ID != "shop" || seg.UTCOffset != 60 {
		t.Errorf("id, offset = %q, %d", seg.ID, seg.UTCOffset)
	}
}

// @test-link [[module_customer_segment]]
func TestDefaults(t *testing.T) {
	s := DefaultAsymmetricStockParams()
	if s != (AsymmetricStockParams{Initial: 0.95, Adequacy: 0.85, FallTime: time.Hour, RiseTime: 72 * time.Hour}) {
		t.Errorf("satisfaction defaults = %+v", s)
	}
	if got := NewAsymmetricStock(s).Adequacy(); got != 0.85 {
		t.Errorf("adequacy = %v", got)
	}
	if c := DefaultLinearHazardParams(); c != (LinearHazardParams{Threshold: 0.70, BasePerMonth: 0.03, DissatisfiedPerActiveDay: 0.30}) {
		t.Errorf("churn defaults = %+v", c)
	}
	if a := DefaultSteadyRateParams(); a != (SteadyRateParams{PerMonth: 0, Threshold: 0.70, IndependentShare: 0.05, MarketSize: NoMarketSize}) {
		t.Errorf("acquisition defaults = %+v", a)
	}
}

// @test-link [[rule_no_traffic_no_satisfaction_change]]
// @test-link [[req_customer_model]]
// @test-link [[entity_customer_minute_inputs]]
func TestNoTrafficNoSatisfactionChange(t *testing.T) {
	for _, in := range []MinuteInputs{
		{},
		{E: 0, XE: 0, Asum: 60},     // customers active, nobody sends a request
		{E: 9e-10, XE: 0, Asum: 60}, // below the 1e-9 threshold, all of it bad
	} {
		seg := New("shop", 10, 0, defaultModels(distinctTable()))
		seg.Satisfaction = 0.6
		before := math.Float64bits(seg.Satisfaction)
		if _, err := seg.Minute(0, in); err != nil {
			t.Fatal(err)
		}
		if got := math.Float64bits(seg.Satisfaction); got != before {
			t.Errorf("inputs %+v moved satisfaction to %v", in, seg.Satisfaction)
		}
	}
	// At the threshold, the minute counts.
	seg := New("shop", 10, 0, defaultModels(distinctTable()))
	if _, err := seg.Minute(0, MinuteInputs{E: 1e-9, XE: 0, Asum: 60}); err != nil {
		t.Fatal(err)
	}
	if seg.Satisfaction >= 0.95 {
		t.Errorf("a bad minute at E = 1e-9 left satisfaction at %v", seg.Satisfaction)
	}
}

// One minute of traffic at Apdex x and active share f.
func minute(x, f float64) MinuteInputs {
	e := 1000 * f
	return MinuteInputs{E: e, XE: e * x, Asum: 60 * f}
}

func run(t *testing.T, seg *Segment, in MinuteInputs, minutes int) {
	t.Helper()
	for range minutes {
		if _, err := seg.Minute(0, in); err != nil {
			t.Fatal(err)
		}
	}
}

func near(got, want, tol float64) bool { return math.Abs(got-want) <= tol }

// @test-link [[rule_satisfaction_falls_fast_recovers_slowly]]
func TestSatisfactionFallsFastRecoversSlowly(t *testing.T) {
	m := NewAsymmetricStock(DefaultAsymmetricStockParams())

	// One bad minute and one good minute, the same distance from the stock.
	down := State{Satisfaction: 0.5}
	m.Minute(&down, minute(0.3, 1))
	up := State{Satisfaction: 0.5}
	m.Minute(&up, minute(0.7, 1))
	fell, rose := 0.5-down.Satisfaction, up.Satisfaction-0.5
	if wantFell := 0.2 * (1 - math.Exp(-60.0/3600)); !near(fell, wantFell, 1e-15) {
		t.Errorf("fell by %v; want %v (fall_time)", fell, wantFell)
	}
	if wantRose := 0.2 * (1 - math.Exp(-60.0/(72*3600))); !near(rose, wantRose, 1e-15) {
		t.Errorf("rose by %v; want %v (rise_time)", rose, wantRose)
	}
	if fell <= 60*rose {
		t.Errorf("fell %v, rose %v: the fall should be about 72 times the rise", fell, rose)
	}

	// MS §8.2's figures: an hour of total failure in business hours takes
	// 0.98 to about 0.36, and climbing back to 0.7 takes about 55 active
	// hours of good service.
	st := State{Satisfaction: 0.98}
	for range 60 {
		m.Minute(&st, minute(0, 1))
	}
	if !near(st.Satisfaction, 0.98*math.Exp(-1), 1e-12) || !near(st.Satisfaction, 0.36, 0.005) {
		t.Errorf("after an hour of total failure: %v; want about 0.36", st.Satisfaction)
	}
	hours := 0
	for st.Satisfaction < 0.7 {
		for range 60 {
			m.Minute(&st, minute(1, 1))
		}
		hours++
	}
	if hours < 54 || hours > 56 {
		t.Errorf("climbing back to 0.7 took %d active hours; want about 55", hours)
	}
}

// @test-link [[rule_satisfaction_falls_fast_recovers_slowly]]
func TestSatisfactionCountsActiveTime(t *testing.T) {
	m := NewAsymmetricStock(DefaultAsymmetricStockParams())
	half := State{Satisfaction: 0.9}
	m.Minute(&half, minute(0.2, 0.5))
	m.Minute(&half, minute(0.2, 0.5))
	full := State{Satisfaction: 0.9}
	m.Minute(&full, minute(0.2, 1))
	if !near(half.Satisfaction, full.Satisfaction, 1e-15) {
		t.Errorf("two minutes at half activity: %v; one at full activity: %v", half.Satisfaction, full.Satisfaction)
	}
	// The Apdex the stock moves to is the request-weighted one, XE / E.
	st := State{Satisfaction: 0.5}
	m.Minute(&st, MinuteInputs{E: 300, XE: 30, Asum: 60}) // Apdex 0.1
	if want := 0.5 - 0.4*(1-math.Exp(-60.0/3600)); !near(st.Satisfaction, want, 1e-15) {
		t.Errorf("satisfaction = %v; want %v", st.Satisfaction, want)
	}
}

// Under one slow hour a day at Apdex 0.4 and eight good hours, satisfaction
// settles where MS §8.2's formula says, about 0.46, whatever it started at.
//
// @test-link [[rule_satisfaction_falls_fast_recovers_slowly]]
func TestSatisfactionSettleLevel(t *testing.T) {
	const hb, xb, hg, xg = 1.0, 0.4, 8.0, 1.0
	const fall, rise = 1.0, 72.0 // hours, the defaults
	settle := (hb*xb/fall + hg*xg/rise) / (hb/fall + hg/rise)
	if !near(settle, 0.46, 0.005) {
		t.Fatalf("the formula gives %v; MS §8.2 says about 0.46", settle)
	}
	// The exact periodic level at the end of the good hours, for the
	// tighter check: S0 = xg + (xb + (S0 − xb)·eb − xg)·eg.
	eb, eg := math.Exp(-hb/fall), math.Exp(-hg/rise)
	endOfGood := (xg + (xb-xg-xb*eb)*eg) / (1 - eb*eg)
	m := NewAsymmetricStock(DefaultAsymmetricStockParams())
	for _, start := range []float64{0.95, 0.1} {
		st := State{Satisfaction: start}
		low, high := 1.0, 0.0
		for day := range 120 {
			for range int(hb * 60) {
				m.Minute(&st, minute(xb, 1))
				low = math.Min(low, st.Satisfaction)
			}
			for range int(hg * 60) {
				m.Minute(&st, minute(xg, 1))
				high = math.Max(high, st.Satisfaction)
			}
			// The rest of the day: nobody active, nothing moves.
			m.Minute(&st, MinuteInputs{})
			if day < 119 {
				low, high = 1, 0
			}
		}
		if !near(st.Satisfaction, endOfGood, 1e-9) {
			t.Errorf("from %v: settled at %v at the end of a day; want %v", start, st.Satisfaction, endOfGood)
		}
		if low > settle || high < settle || !near(low, settle, 0.05) || !near(high, settle, 0.05) {
			t.Errorf("from %v: the last day ranged over [%v, %v]; want it around %v", start, low, high, settle)
		}
	}
}

// A segment of n customers at satisfaction s, with the given churn and
// acquisition parameters.
func segmentWith(n int64, s float64, c LinearHazardParams, a SteadyRateParams) *Segment {
	m := defaultModels(distinctTable())
	m.Churn = NewLinearHazard(c)
	m.Acquisition = NewSteadyRate(a)
	seg := New("shop", n, 0, m)
	seg.Satisfaction = s
	return seg
}

func step(t *testing.T, seg *Segment, in MinuteInputs) MinuteResult {
	t.Helper()
	r, err := seg.Minute(0, in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// With nobody active, base churn and acquisition still run on the calendar;
// dissatisfaction churn waits for customers to come back.
//
// @test-link [[rule_base_churn_on_calendar_time]]
// @test-link [[rule_dissatisfaction_churn_in_active_time]]
// @test-link [[rule_acquisition_scaled_by_satisfaction]]
// @test-link [[rule_customers_not_won_tracked]]
// @test-link [[module_customer_segment]]
func TestCalendarTimeAndActiveTime(t *testing.T) {
	c := DefaultLinearHazardParams()
	a := DefaultSteadyRateParams()
	a.PerMonth = 30
	seg := segmentWith(100, 0.35, c, a) // g = 0.5, below the acquisition threshold
	night := MinuteInputs{}
	fBase, fDis, fAcq, nw := seg.BaseChurnAcc, seg.DissatisfactionChurnAcc, seg.AcquisitionAcc, seg.NotWon
	for range 600 {
		step(t, seg, night)
	}
	if seg.DissatisfactionChurnAcc != fDis {
		t.Errorf("dissatisfaction churn moved with nobody active: %v", seg.DissatisfactionChurnAcc)
	}
	if seg.Satisfaction != 0.35 {
		t.Errorf("satisfaction moved without traffic: %v", seg.Satisfaction)
	}
	if want := fBase + 600*100*0.03/(30*1440); !near(seg.BaseChurnAcc, want, 1e-12) {
		t.Errorf("base churn accumulator = %v; want %v", seg.BaseChurnAcc, want)
	}
	if want := fAcq + 600*30.0/(30*1440)*0.05; !near(seg.AcquisitionAcc, want, 1e-12) {
		t.Errorf("acquisition accumulator = %v; want %v (the independent share only)", seg.AcquisitionAcc, want)
	}
	if want := nw + 600*30.0/(30*1440)*0.95; !near(seg.NotWon, want, 1e-12) {
		t.Errorf("customers not won = %v; want %v", seg.NotWon, want)
	}

	// Customers come back, half of them, and send no request: satisfaction
	// holds, dissatisfaction churn resumes.
	fDis = seg.DissatisfactionChurnAcc
	step(t, seg, MinuteInputs{Asum: 30})
	if want := fDis + 100*(0.30/1440)*0.5*0.5; !near(seg.DissatisfactionChurnAcc, want, 1e-15) {
		t.Errorf("dissatisfaction churn accumulator = %v; want %v", seg.DissatisfactionChurnAcc, want)
	}

	// At or above the threshold, active time adds no dissatisfaction churn.
	seg.Satisfaction = 0.70
	fDis = seg.DissatisfactionChurnAcc
	step(t, seg, MinuteInputs{Asum: 60})
	if seg.DissatisfactionChurnAcc != fDis {
		t.Errorf("dissatisfaction churn moved at the threshold: %v", seg.DissatisfactionChurnAcc)
	}
}

// Only whole customers leave, at the minute their expected loss, from the
// accumulator's start at one half, adds up to one: an expected loss of half
// a customer loses one. Each loss is counted by its cause.
//
// @test-link [[rule_whole_customers_through_accumulators]]
// @test-link [[rule_churn_counted_by_cause]]
// @test-link [[rule_base_churn_on_calendar_time]]
// @test-link [[req_customer_model]]
func TestWholeCustomersCountedByCause(t *testing.T) {
	t.Run("other reasons", func(t *testing.T) {
		// Ten customers at 3% a month expect to lose half a customer in
		// 50 days, 72,000 minutes.
		seg := segmentWith(10, 0.95, DefaultLinearHazardParams(), DefaultSteadyRateParams())
		first := 0
		for i := 1; i <= 72_010; i++ {
			r := step(t, seg, MinuteInputs{})
			if r.Unhappy != 0 || r.Won != 0 || r.Other > 1 {
				t.Fatalf("minute %d: %+v", i, r)
			}
			if r.Other == 1 && first == 0 {
				first = i
			}
		}
		if first < 71_990 {
			t.Errorf("the first customer left at minute %d; want about 72,000", first)
		}
		if seg.Customers != 9 || seg.LostOther != 1 || seg.LostUnhappy != 0 {
			t.Errorf("customers %d, lost %d other and %d unhappy; want 9, 1, 0", seg.Customers, seg.LostOther, seg.LostUnhappy)
		}
		if seg.BaseChurnAcc < 0 || seg.BaseChurnAcc >= 1 {
			t.Errorf("base churn accumulator %v outside [0, 1)", seg.BaseChurnAcc)
		}
	})
	t.Run("unhappy with the service", func(t *testing.T) {
		// At zero satisfaction and full activity, ten customers expect to
		// lose 0.3 × 10 / 1440 a minute: half a customer in 240 minutes.
		seg := segmentWith(10, 0, DefaultLinearHazardParams(), DefaultSteadyRateParams())
		active := MinuteInputs{Asum: 60} // no traffic: satisfaction holds at 0
		var lost []int
		for i := 1; i <= 800; i++ {
			r := step(t, seg, active)
			for range r.Unhappy {
				lost = append(lost, i)
			}
			if r.Other != 0 {
				t.Fatalf("minute %d: a customer left for other reasons", i)
			}
		}
		// The second leaves once the nine left have lost one more:
		// 1440 / (0.3 × 9) ≈ 533 minutes later.
		if len(lost) != 2 || lost[0] < 239 || lost[0] > 241 || lost[1] < 772 || lost[1] > 775 {
			t.Errorf("unhappy customers left at minutes %v; want about 240 and 774", lost)
		}
	})
	t.Run("the causes add up", func(t *testing.T) {
		c := LinearHazardParams{Threshold: 0.7, BasePerMonth: 0.5, DissatisfiedPerActiveDay: 1}
		a := SteadyRateParams{PerMonth: 400, Threshold: 0.7, IndependentShare: 0.05, MarketSize: NoMarketSize}
		seg := segmentWith(200, 0.95, c, a)
		var unhappy, other, won int64
		for i := range 20 * 1440 {
			in := minute(1, 1)
			if i%1440 >= 600 && i%1440 < 660 {
				in = minute(0, 1) // an hour of total failure every day
			}
			if i%1440 >= 720 {
				in = MinuteInputs{}
			}
			r := step(t, seg, in)
			unhappy, other, won = unhappy+r.Unhappy, other+r.Other, won+r.Won
		}
		if unhappy == 0 || other == 0 || won == 0 {
			t.Fatalf("lost %d unhappy, %d other, won %d: the test should exercise all three", unhappy, other, won)
		}
		if unhappy != seg.LostUnhappy || other != seg.LostOther || won != seg.Won {
			t.Errorf("minute results %d, %d, %d; totals %d, %d, %d", unhappy, other, won, seg.LostUnhappy, seg.LostOther, seg.Won)
		}
		if seg.Customers != 200-unhappy-other+won {
			t.Errorf("customers %d; want 200 − %d − %d + %d", seg.Customers, unhappy, other, won)
		}
	})
}

// Two causes crossing one in the same minute never take the count below
// zero.
//
// @test-link [[req_customer_model]]
// @test-link [[rule_churn_counted_by_cause]]
func TestCustomersNeverNegative(t *testing.T) {
	seg := segmentWith(1, 0, DefaultLinearHazardParams(), DefaultSteadyRateParams())
	seg.BaseChurnAcc = 0.9999999
	seg.DissatisfactionChurnAcc = 0.9999
	r := step(t, seg, MinuteInputs{Asum: 60})
	if seg.Customers != 0 || r.Other+r.Unhappy != 1 {
		t.Errorf("customers %d after losing %+v; want 0 after losing one", seg.Customers, r)
	}
	for _, f := range []float64{seg.BaseChurnAcc, seg.DissatisfactionChurnAcc} {
		if f < 0 || f >= 1 {
			t.Errorf("accumulator %v outside [0, 1)", f)
		}
	}
	for range 1440 {
		if r := step(t, seg, MinuteInputs{Asum: 60}); r.Other+r.Unhappy != 0 {
			t.Fatalf("a segment of no customers lost %+v", r)
		}
	}
}

// @test-link [[rule_acquisition_scaled_by_satisfaction]]
// @test-link [[rule_customers_not_won_tracked]]
// @test-link [[rule_whole_customers_through_accumulators]]
func TestAcquisition(t *testing.T) {
	perMinute := 30.0 / (30 * 1440)
	cases := []struct {
		name           string
		n, market      int64
		s              float64
		wantV, wantM   float64
		wantNoMoreGain bool
	}{
		{"full word of mouth", 10, NoMarketSize, 1, 1, 1, false},
		{"at the threshold: the independent share only", 10, NoMarketSize, 0.7, 0.05, 1, false},
		{"below the threshold", 10, NoMarketSize, 0.2, 0.05, 1, false},
		{"halfway up", 10, NoMarketSize, 0.85, 0.05 + 0.95*0.5, 1, false},
		{"a market half full", 50, 100, 1, 1, 0.5, false},
		{"a full market", 100, 100, 1, 1, 0, true},
		{"a market over full", 120, 100, 0.2, 0.05, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := SteadyRateParams{PerMonth: 30, Threshold: 0.7, IndependentShare: 0.05, MarketSize: c.market}
			st := State{Customers: c.n, Satisfaction: c.s, AcquisitionAcc: 0.5}
			won := NewSteadyRate(a).Minute(&st, MinuteInputs{})
			if won != 0 {
				t.Errorf("won %d in one minute", won)
			}
			if want := 0.5 + perMinute*c.wantV*c.wantM; !near(st.AcquisitionAcc, want, 1e-15) {
				t.Errorf("acquisition accumulator = %v; want %v", st.AcquisitionAcc, want)
			}
			if want := perMinute * (1 - c.wantV) * c.wantM; !near(st.NotWon, want, 1e-15) {
				t.Errorf("customers not won = %v; want %v", st.NotWon, want)
			}
			if c.wantNoMoreGain && (st.AcquisitionAcc != 0.5 || st.NotWon != 0) {
				t.Errorf("a full market still grew: %+v", st)
			}
		})
	}

	// Four sign-ups a month at full satisfaction: four customers won in a
	// 30-day month, none not won.
	a := DefaultSteadyRateParams()
	a.PerMonth = 4
	seg := segmentWith(10, 1, LinearHazardParams{Threshold: 0.7}, a)
	for range 30 * 1440 {
		step(t, seg, MinuteInputs{})
	}
	if seg.Customers != 14 || seg.Won != 4 || seg.NotWon != 0 {
		t.Errorf("customers %d, won %d, not won %v; want 14, 4, 0", seg.Customers, seg.Won, seg.NotWon)
	}
}

// Within a minute: satisfaction, then churn on the new satisfaction, then
// acquisition on the customers churn left.
//
// @test-link [[module_customer_segment]]
// @test-link [[req_customer_model]]
func TestMinuteOrder(t *testing.T) {
	// A bad minute takes 0.71 under the churn threshold of 0.7: the
	// same minute's churn sees it.
	seg := segmentWith(100, 0.71, DefaultLinearHazardParams(), DefaultSteadyRateParams())
	step(t, seg, minute(0, 1))
	if seg.Satisfaction >= 0.7 || seg.DissatisfactionChurnAcc <= 0.5 {
		t.Errorf("satisfaction %v, dissatisfaction churn accumulator %v: churn did not see the minute's satisfaction",
			seg.Satisfaction, seg.DissatisfactionChurnAcc)
	}

	// A full market loses a customer to base churn: the same minute's
	// acquisition sees room for one.
	a := SteadyRateParams{PerMonth: 30, Threshold: 0.7, IndependentShare: 0.05, MarketSize: 10}
	seg = segmentWith(10, 1, DefaultLinearHazardParams(), a)
	seg.BaseChurnAcc = 0.9999999
	r := step(t, seg, MinuteInputs{})
	if r.Other != 1 || seg.AcquisitionAcc <= 0.5 {
		t.Errorf("lost %+v, acquisition accumulator %v: acquisition did not see the customer churn took", r, seg.AcquisitionAcc)
	}
}

// A churn model written for this test, losing one customer a minute for
// other reasons.
type oneAMinute struct{}

func (oneAMinute) Minute(st *State, _ MinuteInputs) Lost {
	if st.Customers == 0 {
		return Lost{}
	}
	return Lost{Other: 1}
}

// @test-link [[rule_segment_traits_are_models]]
// @test-link [[module_customer_segment]]
func TestModelsAreReplaceable(t *testing.T) {
	m := defaultModels(distinctTable())
	m.Churn = oneAMinute{}
	seg := New("shop", 3, 0, m)
	for range 5 {
		step(t, seg, minute(1, 1))
	}
	if seg.Customers != 0 || seg.LostOther != 3 {
		t.Errorf("customers %d, lost %d; want 0, 3", seg.Customers, seg.LostOther)
	}
}
