// Package calendar is the game's clock written once (MS §10): the
// constants of its calendar, the conversion between a tick and its
// instant, and the tick of the next UTC midnight, where a daily
// checkpoint falls. A tick is one game second; the calendar is UTC,
// without leap seconds.
package calendar

import "time"

// The clock's units, in the unit each name gives. A year is 365 days: the
// rate conversions (bass's yearly rates, a part's failure rate) count it so.
const (
	SecondsPerMinute = 60
	MinutesPerHour   = 60
	SecondsPerHour   = SecondsPerMinute * MinutesPerHour
	HoursPerDay      = 24
	MinutesPerDay    = MinutesPerHour * HoursPerDay
	SecondsPerDay    = SecondsPerHour * HoursPerDay
	DaysPerYear      = 365
	MinutesPerYear   = DaysPerYear * MinutesPerDay
	SecondsPerYear   = DaysPerYear * SecondsPerDay
)

// MaxDays is the longest a game may run: 366 days, a leap year's.
// @spec-link [[rule_real_utc_calendar]]
const MaxDays = 366

// Instant is the start of tick t of a game that starts at start: start + t
// seconds.
// @spec-link [[rule_tick_is_one_game_second]]
func Instant(start time.Time, t int64) time.Time {
	return start.Add(time.Duration(t) * time.Second)
}

// Tick is the tick whose start is at, rounded down to the second, for a
// game that starts at start.
// @spec-link [[rule_tick_is_one_game_second]]
func Tick(start, at time.Time) int64 {
	return at.Unix() - start.Unix()
}

// NextMidnight is the first tick after tick t that starts at 00:00 UTC: the
// tick of the next daily checkpoint, for a game that starts at start.
// @spec-link [[rule_real_utc_calendar]]
// @spec-link [[rule_daily_state_checkpoints]]
func NextMidnight(start time.Time, t int64) int64 {
	return t + SecondsPerDay - (start.Unix()+t)%SecondsPerDay
}
