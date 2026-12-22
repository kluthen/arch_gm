---
id: specification_push_prospects_lost_count
status: DRAFT
priority: 2
human_name: A push's prospects not won
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.4, architecture, objectives, pushes, state-encoding]
parents:
  - [[rule_objective_push_prospects_lost_at_most]]
  - [[rule_push_conversion_by_service_quality]]
  - [[rule_state_encoded_only_when_present]]
dependents: []
version: 0.4
---

# A push's prospects not won

## INTENT
The launch's objective reads a count of one push's prospects not won, kept apart from the push's own state, so a game without that objective encodes exactly as before.

## THE RULE / LOGIC
- The state keeps, for each marketing push a push_prospects_lost_at_most objective names, the running sum over the push's minutes of arrivals x conversion x (1 - q), added at the conversion stage of the push's target segment where its conversion is computed; the count the objective judges is that sum rounded down. Customers not won from another push, or from the segment's own acquisition, never enter it.
- The sums live in their own optional state section, registered at the end of the registration order and present only when the scenario has a push_prospects_lost_at_most objective; the marketing pushes' section is unchanged, so every existing save and golden replay encodes byte for byte as before.
- The objective's mode is a fixed mode of its own, taking neither on nor during: its period is its push's, from the push's start to its end, which the player view states as over that push, with the push's start and end once announced.
- The counts-since section's presence is read from the objective kinds that count (their registry entry), not from one kind's name written in the engine, so a counting kind added later needs no change there.

## TECHNICAL INTERFACE
internal/sim/market/push_objective.go (the count and its encoding); internal/sim/market_sections.go (the section); internal/sim/market/push.go (the count's hook in the conversion); internal/sim/objectives.go (counting); internal/sim/conditions.go (sinceSection's presence); internal/content/push_prospects_lost_at_most.go; internal/sim/encode.go (the section's registration).

## EXPECTATION
- A fixed push's prospects not won, counted by hand from its minutes, equal the objective's count, and the objective is failed, met, pending or unresolved accordingly.
- A scenario without a push_prospects_lost_at_most objective encodes byte for byte as before, its marketing push included.
- A game with the objective restores from its encoding, directly and through a snapshot, to the same count.
