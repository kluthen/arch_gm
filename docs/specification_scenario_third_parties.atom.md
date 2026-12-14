---
id: specification_scenario_third_parties
status: REVIEW
version: 0.5
priority: 2
human_name: The scenario block of third parties
parents:
  - [[rule_map_nodes_and_lines]]
  - [[rule_third_party_events_lost_when_rejected]]
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.5,architecture,scenario-format,third-party]
dependents: []
---

# The scenario block of third parties

## INTENT
A third party is a node outside the service, declared like a customer segment's place in the map, so its traffic has lines to the boxes it enters by.

## THE RULE / LOGIC
- architecture gains an optional third_parties list, each {id, label}; ids are unique among third parties. Absent, it is empty and not written in the canonical JSON.
- Lines (the architecture's connections) may name a third party as one end, as they name a segment.
- A third party's traffic enters through an inbound workload that names it as its source; the loaded third party holds nothing else.
- The list is capped at 16; a longer one is refused.

## TECHNICAL INTERFACE
internal/scenario/types.go, decode.go, semantics.go (references and the cap), canonical.go; schema regenerated.

## EXPECTATION
- The gateway fixture declares a payment provider as a third party with a line to the gateway and loads.
- A line to an unknown third party is refused.
