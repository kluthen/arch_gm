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
	seg := New("shop", 12, 60, Models{Activity: distinctTable(), Satisfaction: NewAsymmetricStock(p)})
	want := State{Customers: 12, Satisfaction: 0.8, BaseChurnAcc: 0.5, DissatisfactionChurnAcc: 0.5, AcquisitionAcc: 0.5}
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
