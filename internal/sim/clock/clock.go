// Package clock is the game's clock (specification_sim_clock): it turns a
// tick into its UTC instant and an instant into its tick, from a start and
// an end fixed when the game is built. It reads no wall clock and imports
// the calendar and the standard library only.
package clock

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// MaxTicks is the most ticks a game may have: 366 days (MS §6.1).
const MaxTicks int64 = calendar.MaxDays * calendar.SecondsPerDay

// The clock's units, as the game's code reads them.
const (
	SecondsPerMinute = calendar.SecondsPerMinute
	SecondsPerDay    = calendar.SecondsPerDay
)

// Clock is a game's calendar: tick t covers [start + t, start + t + 1), in
// UTC, without leap seconds. Its start and end never change.
type Clock struct {
	start   int64 // the start instant, in Unix seconds
	endTick int64 // the end instant's tick: the last tick processed is endTick − 1
}

// New checks the scenario's span: start and end on whole minutes, end
// after start, at most MaxTicks ticks.
// @spec-link [[specification_sim_clock]]
// @spec-link [[rule_real_utc_calendar]]
func New(start, end time.Time) (Clock, error) {
	if start.Nanosecond() != 0 || start.Unix()%SecondsPerMinute != 0 {
		return Clock{}, fmt.Errorf("sim: start %s is not on a whole minute", start.UTC().Format(time.RFC3339Nano))
	}
	if end.Nanosecond() != 0 || end.Unix()%SecondsPerMinute != 0 {
		return Clock{}, fmt.Errorf("sim: end %s is not on a whole minute", end.UTC().Format(time.RFC3339Nano))
	}
	n := end.Unix() - start.Unix()
	if n <= 0 || n > MaxTicks {
		return Clock{}, fmt.Errorf("sim: the game spans %d seconds; it must span 1 to %d", n, MaxTicks)
	}
	return Clock{start: start.Unix(), endTick: n}, nil
}

// Start is the start instant, in Unix seconds.
func (c Clock) Start() int64 { return c.start }

// EndTick is the end instant's tick; the last tick processed is EndTick − 1.
func (c Clock) EndTick() int64 { return c.endTick }

// Instant is the start of tick t, start + t seconds, in UTC.
// @spec-link [[specification_sim_clock]]
// @spec-link [[rule_tick_is_one_game_second]]
func (c Clock) Instant(t int64) time.Time {
	return calendar.Instant(time.Unix(c.start, 0).UTC(), t)
}

// TicksTo is the tick whose start is at, rounded down to the second.
// @spec-link [[specification_sim_clock]]
func (c Clock) TicksTo(at time.Time) int64 {
	return calendar.Tick(time.Unix(c.start, 0), at)
}

// EndsMinute reports whether tick t ends a minute: (t + 1) mod 60 = 0. The
// start lies on a whole minute, so this is a UTC minute.
func EndsMinute(t int64) bool {
	return (t+1)%SecondsPerMinute == 0
}

// EndsDay reports whether tick t ends a UTC day: start + t + 1 is 00:00 UTC.
func (c Clock) EndsDay(t int64) bool {
	return (c.start+t+1)%SecondsPerDay == 0
}

// Seconds is a whole number of seconds; a fraction is a bug in a checked
// scenario or an entry.
// @spec-link [[specification_sim_clock]]
func Seconds(d time.Duration) int64 {
	if d < 0 || d%time.Second != 0 {
		panic(fmt.Sprintf("sim: duration %s is not a whole, non-negative number of seconds", d))
	}
	return int64(d / time.Second)
}
