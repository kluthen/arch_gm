---
id: specification_part_failure_draw
status: REVIEW
dependents: []
human_name: A part's failure draw
layer: ARCHITECTURE
priority: 2
tags: [v0.4, architecture, hardware, failures, determinism]
type: SPECIFICATION
version: 0.4
parents:
  - [[rule_part_failure_drawn_once_at_install]]
  - [[rule_seeded_random_streams]]
---

# A part's failure draw

## INTENT
A part's failure instant follows from its model's curve, its age and one seeded draw, and the same game always draws the same instants.

## THE RULE / LOGIC
- A part draws once per generation, when the generation starts: in sim.New for the parts present at the start (generation 0), and at each repair (the new generation). The stream is part:<part id>:<generation>, the generation in decimal.
- One uniform u, the stream's first Float64, gives E = -ln(1 - u). The curve is the part's current model's for the scenario's preset: bands in increasing age, the first from 0, the last running for ever. A band's hazard per year is h = -ln(1 - afr/100) for a part, or per_year as written for an internet line. A year is 365 days, the unit the catalogue writes band ages in.
- The walk starts at the part's age when the draw is made (the draw's tick less its install instant: 0 for a part installed now; a restored line's or landlord's device, its current age), and adds each band's hazard over the time spent in it, from that age, until the sum reaches E; the failure lands inside that band, (E - sum before it) / h years into it. A band whose hazard is 0 is crossed without reaching E; a curve whose last band's hazard is 0 may never fail.
- The time until failure, in seconds, is rounded down and is at least 1: the failure tick is the draw's tick plus it. A failure tick at or past the game's end tick is none.
- The arithmetic is the background timing's: float64 with the standard library's logarithm, under the engine's determinism rules; the walk is a pure function of u, the bands and the age.

## TECHNICAL INTERFACE
internal/hardware/curve.go: the walk, (bands, age, u) to the time until failure or none; internal/hardware/curve_test.go: hand-worked instants; internal/sim/site/hardware.go: the draw at a generation's start, from internal/rng's stream.

## EXPECTATION
- A disk aged across two bands and an internet line fail at their hand-worked instants.
- The same seed gives the same instants; replacing one part leaves every other part's pending failure unchanged.
- A part restored by a ticket draws from its current age, not from zero.
