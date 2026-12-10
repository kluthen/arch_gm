package hardware_test

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/hardware"
)

// The instants below were worked by hand, to 50 digits, from the formulas of
// MS v0.4 §8.2; the walk must land on the same second.
//
// @test-link [[specification_part_failure_draw]]
// @test-link [[rule_part_failure_drawn_once_at_install]]
func TestTimeToFailureMatchesHandWorkedInstants(t *testing.T) {
	// hdd-4tb-nas's harsh curve.
	disk := hardware.Curve{{From: 0, Rate: 3}, {From: 365 * day, Rate: 6}, {From: 1095 * day, Rate: 9}}
	line := hardware.Curve{{From: 0, Rate: 1}}
	cases := []struct {
		name    string
		curve   hardware.Curve
		perYear bool
		age     int64
		u       float64
		want    int64
	}{
		// Aged 300 days, u = 0.02: E = 0.0202027073…; the first band's 65
		// days left add 0.0054242424…; the rest, at −ln(0.94) a year, is
		// 0.2380…  years into the second band: 13,148,131.36 s.
		{"a disk aged across two bands", disk, false, 300 * 86400, 0.02, 13148131},
		// One outage a year, u = 0.5: ln 2 years, 21,859,089.49 s.
		{"a line", line, true, 0, 0.5, 21859089},
		// A line's draw does not depend on its age when its curve is flat.
		{"a restored line", line, true, 100 * 86400, 0.5, 21859089},
		// u = 0: E = 0, at once, and at least one second after the draw.
		{"at least one second", disk, false, 0, 0, 1},
	}
	for _, c := range cases {
		got, ok := hardware.TimeToFailure(c.curve, c.perYear, c.age, c.u)
		if !ok || got != c.want {
			t.Errorf("%s: got %d, %v; want %d, true", c.name, got, ok, c.want)
		}
	}
}

// A curve whose hazard is 0 from some age never fails past it; a band of
// hazard 0 before a later one is crossed.
//
// @test-link [[specification_part_failure_draw]]
func TestTimeToFailureCrossesZeroHazard(t *testing.T) {
	never := hardware.Curve{{From: 0, Rate: 0}}
	if got, ok := hardware.TimeToFailure(never, false, 0, 0.9); ok {
		t.Errorf("a curve of hazard 0: got %d, want none", got)
	}
	// A year of nothing, then one outage a year: u = 0.5 lands ln 2 years
	// after the first year.
	late := hardware.Curve{{From: 0, Rate: 0}, {From: 365 * day, Rate: 1}}
	got, ok := hardware.TimeToFailure(late, true, 0, 0.5)
	if want := int64(31536000 + 21859089); !ok || got != want {
		t.Errorf("crossing a band of hazard 0: got %d, %v; want %d", got, ok, want)
	}
}

// Hazard is −ln(1 − afr/100) for a part, per_year as written for a line.
//
// @test-link [[specification_part_failure_draw]]
func TestHazard(t *testing.T) {
	if got := hardware.Hazard(1, true); got != 1 {
		t.Errorf("a line's hazard: got %v, want 1", got)
	}
	if got := hardware.Hazard(0, false); got != 0 {
		t.Errorf("an afr of 0: got %v, want 0", got)
	}
	if got := hardware.Hazard(3, false); got < 0.0304592 || got > 0.0304593 {
		t.Errorf("an afr of 3: got %v, want 0.03045920…", got)
	}
}
