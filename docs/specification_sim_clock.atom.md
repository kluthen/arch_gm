---
id: specification_sim_clock
status: REVIEW
tags: [v0.5.2]
parents:
  - [[rule_real_utc_calendar]]
  - [[rule_tick_is_one_game_second]]
dependents: []
layer: ARCHITECTURE
priority: 2
human_name: The clock package: ticks into dates
type: SPECIFICATION
version: 0.5
---

# The clock package: ticks into dates

## INTENT
A tick is turned into a UTC date, and a date into a tick, in one place that holds the game's start and end instants, so no subsystem reads the calendar's arithmetic of its own.

## THE RULE / LOGIC
- Package internal/sim/clock owns the game's clock: its start instant in Unix seconds and its end tick, fixed when the game is built and never changed, and the checks of the span (start and end on whole minutes, the end after the start, at most 366 days).
- It turns a tick into its instant and an instant into its tick (rounded down to the second), and answers the day and minute arithmetic the game takes from the calendar package; a tick covers one second from its start, in UTC, without leap seconds.
- It turns a duration into a whole number of seconds (Seconds, the one copy, exported), refusing a negative or fractional one as a bug of a checked scenario or an entry.
- It reads no wall clock and holds nothing else; it imports the calendar and the standard library only.
- The ownership table lists clock as an owner, its start and end instants being state, marked done and pointed at its package.

## TECHNICAL INTERFACE
internal/sim/clock/clock.go: Clock, built by New(start, end) with the span checks, with Start, EndTick, Instant, TicksTo and EndsDay; EndsMinute, Seconds, MaxTicks, SecondsPerMinute and SecondsPerDay. internal/sim/clock.go keeps only what the coordinator adds.

## EXPECTATION
- A span not on whole minutes, empty, or over 366 days is refused with the same error as before.
- Tick to instant and back agree for every tick of a game.
- The package imports only the calendar and the standard library.
