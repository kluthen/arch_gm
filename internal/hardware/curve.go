package hardware

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// Year is the year the catalogue writes band ages in, and a band's rate is
// per: 365 days.
const Year = calendar.DaysPerYear * calendar.HoursPerDay * time.Hour

// secondsPerYear is Year in seconds.
const secondsPerYear = float64(Year / time.Second)

// maxSeconds bounds a time until failure: one beyond it falls past any
// game, and past what an int64 tick holds once added to one.
const maxSeconds = float64(1 << 62)

// Hazard is a band's hazard per year: −ln(1 − rate/100) for a rate in
// percent a year (afr), the rate itself for outages a year (per_year).
// @spec-link [[specification_part_failure_draw]]
func Hazard(rate float64, perYear bool) float64 {
	if perYear {
		return rate
	}
	return -math.Log(1 - rate/100)
}

// TimeToFailure walks curve from a part's age, in seconds, with the
// uniform u in [0, 1): E = −ln(1 − u), and each band's hazard added over
// the time spent in it from that age until the sum reaches E. It returns
// the seconds from the draw to the failure, rounded down and at least 1,
// and false when the sum never reaches E (a last band of hazard 0) or the
// failure falls beyond maxSeconds. perYear says the curve's rates are
// outages a year.
// @spec-link [[specification_part_failure_draw]]
// @spec-link [[rule_part_failure_drawn_once_at_install]]
func TimeToFailure(curve Curve, perYear bool, age int64, u float64) (int64, bool) {
	e := -math.Log(1 - u)
	sum := 0.0
	last := len(curve) - 1
	for i, b := range curve {
		start := max(int64(b.From/time.Second), age)
		end := int64(-1) // the last band runs for ever
		if i < last {
			end = int64(curve[i+1].From / time.Second)
			if end <= age {
				continue
			}
		}
		h := Hazard(b.Rate, perYear)
		if h == 0 {
			continue
		}
		var in float64
		if end >= 0 {
			in = h * float64(end-start) / secondsPerYear
		}
		if end < 0 || sum+in >= e {
			t := float64(start-age) + (e-sum)/h*secondsPerYear
			if t >= maxSeconds {
				return 0, false
			}
			return max(int64(math.Floor(t)), 1), true
		}
		sum += in
	}
	return 0, false
}
