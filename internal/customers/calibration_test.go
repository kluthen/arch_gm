package customers

import (
	"testing"
	"time"
)

// calibrationShape is MS v0.3 §7.1's calibration script's scenario shape:
// ten customers on the first scenario's office hours, at UTC (the offset
// changes nothing here), six weeks from Monday 18 January 2027, the service
// healthy (Apdex 1) except in the outages, which serve nothing (Apdex 0),
// and no acquisition.
type outage struct {
	start time.Time // the first outage, local time
	dur   time.Duration
	days  int // on this many days running, at the same time
}

func officeHours() *WeeklyTable {
	var weekdays, weekend [24]float64
	copy(weekdays[:], []float64{0, 0, 0, 0, 0, 0, 0, 0, 0.3, 1, 1, 1, 0.8, 1, 1, 1, 1, 1, 0.3, 0, 0, 0, 0, 0})
	return NewWeeklyTable(weekdays, weekend)
}

// lostToService plays the shape minute by minute and returns the customers
// lost unhappy with the service.
func lostToService(t *testing.T, sat Satisfaction, churn Churn, o outage) int64 {
	t.Helper()
	table := officeHours()
	seg := New("shop", 10, 0, Models{
		Activity: table, Satisfaction: sat, Churn: churn,
		Acquisition: NewSteadyRate(DefaultSteadyRateParams()),
	})
	start := time.Date(2027, 1, 18, 0, 0, 0, 0, time.UTC)
	for at := start; at.Before(start.Add(42 * 24 * time.Hour)); at = at.Add(time.Minute) {
		f := table.Level(at)
		x := 1.0
		for d := range o.days {
			from := o.start.AddDate(0, 0, d)
			if !at.Before(from) && at.Before(from.Add(o.dur)) {
				x = 0
			}
		}
		in := MinuteInputs{Asum: 60 * f}
		if f > 0 {
			in.E = float64(seg.Customers) * f * 30
			in.XE = in.E * x
		}
		if _, err := seg.Minute(0, in); err != nil {
			t.Fatal(err)
		}
	}
	return seg.LostUnhappy
}

// MS v0.3 §7.1's calibration table: one outage costs about what it costs
// with v0.1's models, and repeated short incidents cost customers once
// they pass the segment's patience. Each count within one customer.
//
// @test-link [[req_full_customer_model]]
// @test-link [[rule_remembered_hazard_churn]]
// @test-link [[rule_grievance_per_incident]]
// @test-link [[rule_worst_episode_remembered]]
func TestCalibrationTable(t *testing.T) {
	wed := time.Date(2027, 1, 20, 11, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name     string
		o        outage
		v01, v03 int64
	}{
		{"4 minutes", outage{wed, 4 * time.Minute, 1}, 0, 0},
		{"30 minutes", outage{wed, 30 * time.Minute, 1}, 0, 1},
		{"1 hour", outage{wed, time.Hour, 1}, 2, 2},
		{"2 hours", outage{wed, 2 * time.Hour, 1}, 3, 3},
		{"4 hours", outage{wed, 4 * time.Hour, 1}, 4, 4},
		{"3 minutes on 5 days running", outage{wed, 3 * time.Minute, 5}, 0, 1},
		{"3 minutes on 8 days running", outage{wed, 3 * time.Minute, 8}, 0, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			v01 := lostToService(t, NewAsymmetricStock(DefaultAsymmetricStockParams()), NewLinearHazard(DefaultLinearHazardParams()), c.o)
			v03 := lostToService(t, NewPeakEnd(DefaultPeakEndParams()), NewRememberedHazard(DefaultLinearHazardParams()), c.o)
			t.Logf("v0.1 %d (table %d), v0.3 %d (table %d)", v01, c.v01, v03, c.v03)
			if d := v01 - c.v01; d < -1 || d > 1 {
				t.Errorf("v0.1's models lose %d, the table %d", v01, c.v01)
			}
			if d := v03 - c.v03; d < -1 || d > 1 {
				t.Errorf("peak_end with remembered_hazard loses %d, the table %d", v03, c.v03)
			}
		})
	}
}
