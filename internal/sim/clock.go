// Package sim is the simulation (MS §6): one Game runs a game tick by tick
// from a checked scenario, the registry set and the player actions queued
// for each tick, and hands its caller what the ticks produced: notices,
// alert changes, daily checkpoints, the state hash and, at the end, the
// result. It never reads the wall clock and decides nothing about when to
// stop beyond the game's own end and, when its caller asks, a firing
// alert. It calls the registry entries only through the
// registries' interfaces and never imports the package that holds them.
package sim

import (
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
)

// MaxTicks is the most ticks a game may have: 366 days (MS §6.1).
// @spec-link [[rule_real_utc_calendar]]
const MaxTicks = clk.MaxTicks

// The clock's units, as the game's code reads them.
const (
	secondsPerMinute = calendar.SecondsPerMinute
	secondsPerDay    = calendar.SecondsPerDay
)

// clock is a game's calendar, the one package clock holds.
// @spec-link [[rule_tick_is_one_game_second]]
type clock = clk.Clock

// newClock checks the scenario's span and builds the clock.
// @spec-link [[module_simulation]]
// @spec-link [[rule_real_utc_calendar]]
func newClock(start, end time.Time) (clock, error) { return clk.New(start, end) }

// endsMinute reports whether tick t ends a minute.
func endsMinute(t int64) bool { return clk.EndsMinute(t) }
