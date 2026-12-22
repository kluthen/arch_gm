---
id: specification_state_gates_section
status: REVIEW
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
- It first holds, as float64s in [0, 1], the success the previous tick left for each gate journey (a journey some other requires): per segment in scenario order, its gate journeys in file order.
- Then the running pushes' part: a count, the length of the running pushes list (always written, 0 when none), then one entry per push on that list, in its order, whatever its origin (an event, each overlapping occurrence of a background event, an offer). An entry holds the push's own copies of the gate journeys of its target segment, journeys in file order, one float64 in [0, 1] each. A push's entry is set to 1 when it starts; a push not running has no entry.
- Then the blocked minute integrals: one float64 (finite, at least 0) per journey that requires another, by segment in scenario order then the journeys in file order.
- Every count is fixed by the scenario except the running pushes' part, prefixed by its count.
- Decoding reads the same values in the same order, refuses a success out of [0, 1], a blocked integral negative or not finite, and a count different from the running list's length; entry i belongs to the push at position i of the list.

## TECHNICAL INTERFACE
internal/sim/gates.go (the section, its presence condition and its parts that are market's), internal/sim/traffic/codec.go (the gates' success: its two parts, EncodeSuccesses and DecodeSuccesses, read at the next tick); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario with no requires has no gates section and the bytes it had.
- A save taken after a gate journey failed restores and blocks the next tick's demand as the uninterrupted game does.
- A save taken mid-minute restores each requiring journey's blocked count.
- A save taken while an offer's push, or overlapping occurrences of a background push, run resumes to the uninterrupted game's state.
