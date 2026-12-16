---
id: rule_real_utc_calendar
status: STABLE
version: 0.1
human_name: Real UTC calendar, bounded span
dependents:
  - [[entity_parameter_specification]]
  - [[specification_sim_clock]]
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.1, determinism, clock]
parents:
  - [[req_deterministic_simulation]]
---

# Real UTC calendar, bounded span

## INTENT
Months, days and business hours fall where a player expects them, and the calendar never introduces ambiguity.

## THE RULE / LOGIC
The calendar is real: Gregorian, UTC, without leap seconds, derived from the tick count with integer arithmetic. Each customer segment has a fixed UTC offset in whole minutes; there is no daylight saving. The scenario's start and end lie on whole minutes, its end instant is exclusive (the last tick processed is end − start − 1, then the end-of-game evaluation runs), and a scenario spans at most 366 days.

## TECHNICAL INTERFACE
Scenario fields start, end and each segment's utc_offset; times print in UTC and in the segment's local time.

## EXPECTATION
Billing falls on real month boundaries across 28-, 29-, 30- and 31-day months, leap years included; a scenario longer than 366 days is rejected.
