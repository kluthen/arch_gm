---
id: rule_run_until_bound
status: DRAFT
layer: BUSINESS
version: 0.1
priority: 2
human_name: Run until: as fast as possible, up to a bound
parents:
  - [[req_live_play]]
dependents: []
type: RULE
tags: [v0.1, live-play, speed]
---

# Run until: as fast as possible, up to a bound

## INTENT
The player can skip ahead as fast as the machine allows, and is brought back to real time when something needs them.

## THE RULE / LOGIC
Run until (speed max with an until bound) runs as fast as the machine allows until an alert fires, the until bound is reached (an instant, or month-end, the default), or the game ends. At the bound the speed returns to x1. A run until always runs at least one tick: month-end is always after the game's time, and an instant bound is given in RFC 3339 in UTC, after the current game time and before the game's end; any other instant is refused with invalid_speed, naming until as the field at fault.

## TECHNICAL INTERFACE
archgm game speed max [--until <instant>|month-end]; PUT speed {speed: "max", until}, an instant in RFC 3339 UTC or "month-end"; the error invalid_speed with path "until"; the wait reason until_reached.

## EXPECTATION
Run until month-end returns the speed to x1 at 00:00 UTC on the next 1st, or earlier when an alert fires; an until instant at or before the current game time (the game's time itself included), at or after the game's end, or not in RFC 3339 UTC is refused with invalid_speed and the path until.
