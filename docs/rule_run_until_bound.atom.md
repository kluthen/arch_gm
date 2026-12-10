---
id: rule_run_until_bound
status: STABLE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Run until: as fast as possible, up to a bound
parents:
  - [[req_live_play]]
dependents:
  - [[api_http_server]]
type: RULE
tags: [v0.1, live-play, speed]
---

# Run until: as fast as possible, up to a bound

## INTENT
The player can skip ahead as fast as the machine allows, and is brought back to real time when something needs them.

## THE RULE / LOGIC
Run until (speed max with an until bound) runs as fast as the machine allows until an alert fires, the until bound is reached (an instant, or month-end, the default), or the game ends. At the bound the speed returns to x1. A run until always runs at least one tick: month-end is always after the game's time, and an instant bound is an RFC 3339 instant after the current game time; one at or before it, or one that is not an RFC 3339 instant, is refused with invalid_params, naming until as the field at fault. An instant at or after the game's end is accepted: the run stops at the end, with the reason ended.

## TECHNICAL INTERFACE
archgm game speed max [--until <instant>|month-end]; PUT speed {speed: "max", until}, an RFC 3339 instant or "month-end"; the error invalid_params with path "until"; the reasons until_reached and ended.

## EXPECTATION
Run until month-end returns the speed to x1 at 00:00 UTC on the next 1st, or earlier when an alert fires; an until instant at or before the current game time (the game's time itself included), or not in RFC 3339, is refused with invalid_params and the path until; an until instant at or after the game's end is accepted and the run stops at the end with the reason ended.
