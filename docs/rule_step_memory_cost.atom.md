---
id: rule_step_memory_cost
status: STABLE
type: RULE
version: 0.5
priority: 2
human_name: One heavy journey can exhaust a box's memory
parents:
  - [[req_more_boxes]]
  - [[rule_out_of_memory_kill]]
dependents:
  - [[specification_flow_memory_per_class]]
  - [[specification_scenario_step_costs]]
layer: BUSINESS
tags: [v0.5,resources,memory]
---

# One heavy journey can exhaust a box's memory

## INTENT
Memory lessons need a call to be able to hold a lot of it.

## THE RULE / LOGIC
A step's mem_mb is the memory held by one call in flight at its box; a box's memory in use is its base memory plus, over its classes, admitted calls times the time held times that cost. Without mem_mb the box's own memory per in-flight request applies. The out-of-memory kill is reachable by one heavy journey's mem_mb alone.

## TECHNICAL INTERFACE
Step field mem_mb.

## EXPECTATION
- A journey with a large mem_mb drives its box out of memory at a lower load than the same journey without.
