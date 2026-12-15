---
id: rule_topology_caps_are_performance_limits
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
tags: [v0.5,topology,validator,performance]
dependents:
  - [[specification_cap_scenario_bench]]
  - [[specification_scenario_caps]]
type: RULE
human_name: Caps are performance limits
parents:
  - [[req_more_boxes]]
  - [[req_performance_budget]]
---

# Caps are performance limits

## INTENT
The map may be large, but the game must stay fast at x10,000; the limits come from measurement, not from design taste.

## THE RULE / LOGIC
The validator refuses a scenario above the caps: 64 boxes, 16 segments, 12 journeys per segment, 16 steps per call tree, 32 workloads, 16 third parties and 16 backup policies. They are targets set from the benchmark of a scenario with every cap full against its performance budget; if that scenario misses its budget the caps come down, steps per tree and journeys per segment first.

## TECHNICAL INTERFACE
Validator refusal; make bench.

## EXPECTATION
- A scenario at every cap meets its budget, or the caps are lowered until it does.
- A scenario above a cap is refused with the cap named.
