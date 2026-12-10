package hardware_test

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
)

// Each wait below was worked by hand on the calendar of January 2027 (the
// 4th a Monday, the 8th a Friday), in a site's local time, then written in
// UTC.
//
// @test-link [[rule_repair_clocks]]
// @test-link [[specification_suppliers_and_tickets_state]]
func TestClockEndsAcrossWeekends(t *testing.T) {
	nineToSix := hardware.BusinessHours{From: 9 * 60, To: 18 * 60, Offset: 60}
	cases := []struct {
		name  string
		clock hardware.Clock
		hours hardware.BusinessHours
		from  string
		want  string
	}{
		// Friday 17:00 local: Friday's last hour, then Monday 09:00 to
		// 17:00, eight more: Monday 17:00 local.
		{"next business day from Friday 17:00", hardware.Clock{Clock: "business", Hours: 9}, nineToSix,
			"2027-01-08T16:00:00Z", "2027-01-11T16:00:00Z"},
		// always counts the night and the weekend: Saturday 02:00 local.
		{"always from Friday 17:00", hardware.Clock{Clock: "always", Hours: 9}, nineToSix,
			"2027-01-08T16:00:00Z", "2027-01-09T01:00:00Z"},
		// always across the weekend: Friday 17:00 plus 60 hours is
		// Monday 05:00 local.
		{"always over a weekend", hardware.Clock{Clock: "always", Hours: 60}, nineToSix,
			"2027-01-08T16:00:00Z", "2027-01-11T04:00:00Z"},
		// Saturday 10:00 local: nothing counts until Monday 09:00; nine
		// hours end at the day's close, Monday 18:00, not on Tuesday.
		{"from a Saturday, ending at the close", hardware.Clock{Clock: "business", Hours: 9}, nineToSix,
			"2027-01-09T09:00:00Z", "2027-01-11T17:00:00Z"},
		// Tuesday 06:30 local, before opening: from 09:00, three hours,
		// Tuesday 12:00 local.
		{"before opening", hardware.Clock{Clock: "business", Hours: 3}, nineToSix,
			"2027-01-05T05:30:00Z", "2027-01-05T11:00:00Z"},
		// Wednesday 19:00 local, after closing: Thursday 09:00 plus two,
		// Thursday 11:00 local.
		{"after closing", hardware.Clock{Clock: "business", Hours: 2}, nineToSix,
			"2027-01-06T18:00:00Z", "2027-01-07T10:00:00Z"},
		// Best effort, 27 business hours, from Thursday 14:30 local:
		// Thursday 3.5 h, Friday 9 h, Monday 9 h, then 5.5 h on Tuesday,
		// 14:30 local.
		{"best effort over a weekend", hardware.Clock{Clock: "business", Hours: 27}, nineToSix,
			"2027-01-07T13:30:00Z", "2027-01-12T13:30:00Z"},
		// The site's offset decides its days: at +10:00, 2027-01-08 23:00
		// UTC is Saturday 09:00 local; nothing counts until Monday 09:00
		// local, Sunday 23:00 UTC; one hour: Monday 10:00 local.
		{"a site east of UTC", hardware.Clock{Clock: "business", Hours: 1},
			hardware.BusinessHours{From: 9 * 60, To: 18 * 60, Offset: 600},
			"2027-01-08T23:00:00Z", "2027-01-11T00:00:00Z"},
		// At −05:00, Friday 2027-01-08 22:00 UTC is Friday 17:00 local:
		// one hour Friday, then Monday 09:00 to 10:00 local, 15:00 UTC.
		{"a site west of UTC", hardware.Clock{Clock: "business", Hours: 2},
			hardware.BusinessHours{From: 9 * 60, To: 18 * 60, Offset: -300},
			"2027-01-08T22:00:00Z", "2027-01-11T15:00:00Z"},
		// Hours 08:30 to 12:00, three and a half a day: seven hours from
		// Monday 08:30 local end on Tuesday 12:00 local.
		{"short business hours", hardware.Clock{Clock: "business", Hours: 7},
			hardware.BusinessHours{From: 8*60 + 30, To: 12 * 60, Offset: 0},
			"2027-01-04T08:30:00Z", "2027-01-05T12:00:00Z"},
		// Mid-hour, seconds kept: Friday 17:59:30 local, 30 s on Friday,
		// then 59 min 30 s on Monday: Monday 09:59:30 local.
		{"seconds carried over", hardware.Clock{Clock: "business", Hours: 1}, nineToSix,
			"2027-01-08T16:59:30Z", "2027-01-11T08:59:30Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			from, err := time.Parse(time.RFC3339, c.from)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.clock.End(from, c.hours).Format(time.RFC3339); got != c.want {
				t.Errorf("%+v from %s: %s, want %s", c.clock, c.from, got, c.want)
			}
		})
	}
}
