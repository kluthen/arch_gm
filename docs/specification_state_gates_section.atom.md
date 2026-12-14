---
id: specification_state_gates_section
status: DRAFT
layer: ARCHITECTURE
version: 0.5
human_name: The gates section of the state
parents:
  - [[rule_blocked_demand_is_failed_demand]]
  - [[rule_journey_requires_another]]
  - [[rule_state_encoded_only_when_present]]
priority: 2
tags: [v0.5
dependents: []
type: SPECIFICATION
---

# The gates section of the state

## INTENT
A save keeps what the next tick's gates need, and a game with no gate encodes to the bytes it did before.

## THE RULE / LOGIC
- An optional section named gates, registered in the optional sections right after the last section of v0.4 (the hardware section) and before every other section of v0.5. Present when some journey of the scenario requires another; decided from the scenario alone.
- It first holds, as float64s in [0, 1], the success the previous tick left for each gate journey (a journey some other requires): per segment in scenario order, its gate journeys in file order; then, per marketing push event in file order, the push's own copy of each gate journey of its target segment. A push that is not running holds 1, as a gate that had no arrivals; a push's copies are set to 1 when it starts.
- After the push copies it holds the blocked minute integrals: one float64 (finite, at least 0) per journey that requires another, by segment in scenario order then the journeys in file order, so a mid-minute save keeps each journey's blocked count.
- The counts are fixed by the scenario, so nothing is prefixed.
- Decoding reads the same values in the same order and refuses a success out of [0, 1] and a blocked integral negative or not finite.

## TECHNICAL INTERFACE
internal/sim/gates.go (the section, its presence condition, encoder and decoder; the gates' success read at the next tick); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario with no requires has no gates section and the bytes it had.
- A save taken after a gate journey failed restores and blocks the next tick's demand as the uninterrupted game does.
- A push not running writes 1 for its gate copies.
- A save taken mid-minute restores each requiring journey's blocked count.
