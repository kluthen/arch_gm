// Package sim is the simulation (MS §6): one Game runs a game tick by tick
// from a checked scenario, the registry set and the player actions queued
// for each tick, and hands its caller what the ticks produced: notices,
// alert changes, daily checkpoints, the state hash and, at the end, the
// result. It never reads the wall clock and decides nothing about when to
// stop beyond the game's own end and, when its caller asks, a firing
// alert. It calls the registry entries only through the
// registries' interfaces and never imports the package that holds them.
package sim

// @spec-link [[module_simulation]]
// @spec-link [[rule_tick_is_one_game_second]]
// @spec-link [[rule_real_utc_calendar]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// MaxTicks is the most ticks a game may have: 366 days (MS §6.1).
const MaxTicks int64 = calendar.MaxDays * calendar.SecondsPerDay

// The clock's units, as the game's code reads them.
const (
	secondsPerMinute = calendar.SecondsPerMinute
	secondsPerDay    = calendar.SecondsPerDay
)

// clock is a game's calendar: tick t covers [start + t, start + t + 1), in
// UTC, without leap seconds.
type clock struct {
	start   int64 // the start instant, in Unix seconds
	endTick int64 // the end instant's tick: the last tick processed is endTick − 1
}

// newClock checks the scenario's span: start and end on whole minutes, end
// after start, at most MaxTicks ticks.
func newClock(start, end time.Time) (clock, error) {
	if start.Nanosecond() != 0 || start.Unix()%secondsPerMinute != 0 {
		return clock{}, fmt.Errorf("sim: start %s is not on a whole minute", start.UTC().Format(time.RFC3339Nano))
	}
	if end.Nanosecond() != 0 || end.Unix()%secondsPerMinute != 0 {
		return clock{}, fmt.Errorf("sim: end %s is not on a whole minute", end.UTC().Format(time.RFC3339Nano))
	}
	n := end.Unix() - start.Unix()
	if n <= 0 || n > MaxTicks {
		return clock{}, fmt.Errorf("sim: the game spans %d seconds; it must span 1 to %d", n, MaxTicks)
	}
	return clock{start: start.Unix(), endTick: n}, nil
}

// instant is the start of tick t, start + t seconds, in UTC.
func (c clock) instant(t int64) time.Time {
	return calendar.Instant(time.Unix(c.start, 0).UTC(), t)
}

// ticksTo is the tick whose start is at, rounded down to the second.
func (c clock) ticksTo(at time.Time) int64 {
	return calendar.Tick(time.Unix(c.start, 0), at)
}

// endsMinute reports whether tick t ends a minute: (t + 1) mod 60 = 0. The
// start lies on a whole minute, so this is a UTC minute.
func endsMinute(t int64) bool {
	return (t+1)%secondsPerMinute == 0
}

// endsDay reports whether tick t ends a UTC day: start + t + 1 is 00:00 UTC.
func (c clock) endsDay(t int64) bool {
	return (c.start+t+1)%secondsPerDay == 0
}

// seconds is a whole number of seconds; a fraction is a bug in a checked
// scenario or an entry.
func seconds(d time.Duration) int64 {
	if d < 0 || d%time.Second != 0 {
		panic(fmt.Sprintf("sim: duration %s is not a whole, non-negative number of seconds", d))
	}
	return int64(d / time.Second)
}
