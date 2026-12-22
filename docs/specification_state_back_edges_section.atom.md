---
id: specification_state_back_edges_section
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
tags: [v0.5
dependents: []
human_name: The back-edges section of the state
parents:
  - [[rule_circular_dependencies]]
  - [[rule_state_encoded_only_when_present]]
---

# The back-edges section of the state

## INTENT
A save keeps the previous tick's load on each back edge, so a cycle replays across a save as it runs uninterrupted.

## THE RULE / LOGIC
- An optional section named back_edges, registered right after the gates section. Present when the scenario's calls graph, workloads' calls included, has a cycle; decided from the scenario alone.
- It first holds, as float64s (finite, at least 0), the admitted calls of the previous tick of each back-edge class's caller, one per back-edge class: segments in scenario order, journeys in file order, step order; 0 at the first tick.
- Then the running pushes' part: a count, the length of the running pushes list (always written, 0 when none), then one entry per push on that list, in its order, whatever its origin (an event, each overlapping occurrence of a background event, an offer). An entry holds one float64 (finite, at least 0) per back-edge step of the push's own copies of its target segment's journeys, journeys in file order then step order. A push's entry is set to 0 when it starts; a push not running has no entry.
- Then the workloads' part: for each workload in scenario order, one float64 (finite, at least 0) per back-edge step of its tree, in step order; no prefix, its length fixed by the scenario.
- Every count is fixed by the scenario except the running pushes' part, prefixed by its count.
- Decoding refuses a value negative or not finite and a count different from the running list's length; entry i belongs to the push at position i of the list.

## TECHNICAL INTERFACE
internal/sim/layout_index.go (the section, its presence condition and the back-edge marks), internal/sim/traffic/codec.go (the back edges' values: its parts, EncodeBacks and DecodeBacks); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario without a cycle has no back_edges section.
- A cycle's game saved and restored mid-run reaches the same state hash as one that ran through.
- The first tick's back edge carries 0.
- A save taken while an offer's push, or overlapping occurrences of a background push, run resumes to the uninterrupted game's state.
- A workload whose tree closes a cycle keeps its back edge's load across a save and resumes to the uninterrupted game's state.
