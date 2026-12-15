package hardware

// @spec-link [[rule_repair_clocks]]
// @spec-link [[specification_suppliers_and_tickets_state]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// The clocks of a supplier's wait (MS v0.4 §9.3).
const (
	// ClockBusiness counts the business hours of the part's site, Monday to
	// Friday, no public holidays.
	ClockBusiness = "business"
	// ClockAlways counts every hour.
	ClockAlways = "always"
)

// BusinessHours are a site's business hours, Monday to Friday, in its
// local time: From and To in minutes after local midnight (From before
// To), Offset the site's UTC offset in minutes east of UTC.
type BusinessHours struct {
	From, To int
	Offset   int
}

const (
	secondsPerMinute = calendar.SecondsPerMinute
	secondsPerHour   = calendar.SecondsPerHour
	secondsPerDay    = calendar.SecondsPerDay
)

// End is the instant the wait ends when it starts at from: always adds its
// hours; business counts only the hours inside bh, Monday to Friday in the
// site's local time, a wait ending at a day's closing ending then.
func (c Clock) End(from time.Time, bh BusinessHours) time.Time {
	left := c.Hours * secondsPerHour
	switch c.Clock {
	case ClockAlways:
		return from.Add(time.Duration(left) * time.Second)
	case ClockBusiness:
	default:
		panic(fmt.Sprintf("hardware: a clock %q", c.Clock))
	}
	if bh.From < 0 || bh.From >= bh.To || bh.To > 24*60 {
		panic(fmt.Sprintf("hardware: business hours %d to %d", bh.From, bh.To))
	}
	offset := int64(bh.Offset) * secondsPerMinute
	local := from.Unix() + offset
	for {
		day := local - mod(local, secondsPerDay)
		opens, closes := day+int64(bh.From)*secondsPerMinute, day+int64(bh.To)*secondsPerMinute
		switch wd := time.Unix(day, 0).UTC().Weekday(); {
		case wd == time.Saturday || wd == time.Sunday || local >= closes:
			local = day + secondsPerDay
			continue
		case local < opens:
			local = opens
		}
		if open := closes - local; left > open {
			left -= open
			local = day + secondsPerDay
			continue
		}
		return time.Unix(local+left-offset, 0).UTC()
	}
}

// mod is a modulo b, from 0 to b − 1 whatever a's sign.
func mod(a, b int64) int64 {
	return ((a % b) + b) % b
}
