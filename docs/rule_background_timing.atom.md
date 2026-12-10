---
id: rule_background_timing
status: REVIEW
layer: BUSINESS
human_name: Event timing: background
parents:
  - [[req_simplest_catalogue]]
  - [[rule_seeded_random_streams]]
version: 0.3
priority: 2
tags: [v0.3, events, timing, randomness]
dependents:
  - [[specification_background_occurrences]]
type: RULE
---

# Event timing: background

## INTENT
Some events recur at random, a mean interval apart, so the seed shapes a game while adding a source of chance shifts no other draw.

## THE RULE / LOGIC
The timing background: {mean_interval, from, to, max} is a Poisson process drawn at load. Gaps are -mean_interval x ln(1 - u), u uniform in [0, 1) from the event's own stream background:<event-id>, rounded down to whole seconds and at least 1 second; ln is Go's math.Log. Occurrences start from from (default the scenario's start) and continue while before to (default its end). mean_interval is 1 hour to 365 days; max defaults to 100 and is at most 1,000, with 1,000 occurrences in all per scenario. Each occurrence fires the event kind with the same parameters and counts as a firing.

## TECHNICAL INTERFACE
Event timing key background {mean_interval, from, to, max}; random stream background:<event-id>.

## EXPECTATION
- The same seed draws the same occurrence ticks; adding another event leaves them unchanged.
- No two occurrences are less than one second apart, and none falls at or after to.
