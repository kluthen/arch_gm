---
id: specification_state_back_edges_section
status: DRAFT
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
- An optional section named back_edges, registered right after the gates section. Present when the scenario's calls graph has a cycle; decided from the scenario alone.
- It holds, as float64s, the admitted calls of the previous tick of each back-edge class's caller, in the layout's order of the back-edge classes (the input's journeys, then step order). The count is fixed by the scenario, so nothing is prefixed; 0 at the first tick.
- Decoding refuses a value negative or not finite.

## TECHNICAL INTERFACE
internal/sim/layout_index.go (the section, its presence condition, encoder and decoder, with the back-edge marks); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario without a cycle has no back_edges section.
- A cycle's game saved and restored mid-run reaches the same state hash as one that ran through.
- The first tick's back edge carries 0.
