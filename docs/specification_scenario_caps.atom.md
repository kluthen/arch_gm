---
id: specification_scenario_caps
status: REVIEW
layer: ARCHITECTURE
version: 0.5
human_name: The scenario caps
parents:
  - [[rule_supported_topology]]
  - [[rule_topology_caps_are_performance_limits]]
dependents: []
type: SPECIFICATION
priority: 2
tags: [v0.5,architecture,scenario-format,validator,caps]
---

# The scenario caps

## INTENT
The limits on a map's size are named constants checked in one place, so lowering one after a benchmark is a one-line change and every refusal names the cap it hit.

## THE RULE / LOGIC
- The caps are constants of the scenario package, each with a name: boxes 64, segments 16, journeys per segment 6, steps per call tree 12, workloads 32, third parties 16, backup policies 16. The first six were set by measurement (journeys per segment from 12 and steps per tree from 16); the policies cap is the policy registry's constant, which the engine reads too, and is checked in the same list.
- Stage 3 refuses a scenario above a cap with a finding that names the cap, its value and the path of the first excess item (for the policies, limit_exceeded at policies[16]).
- The caps are performance limits, not format limits: lowering one is a change to the constant, with a note in the decision log, and changes no format version.

## TECHNICAL INTERFACE
internal/scenario/semantics.go (the checks), the constants beside them; the generated schema states the caps as maximums where JSON Schema can.

## EXPECTATION
- A scenario with 65 boxes, 17 segments, 7 journeys in a segment, 13 steps in a tree, 33 workloads, 17 third parties or 17 backup policies is refused, each naming its cap.
- A scenario at every cap loads.
