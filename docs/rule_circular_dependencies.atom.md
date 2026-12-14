---
id: rule_circular_dependencies
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
human_name: Circular dependencies are allowed and warned of
parents:
  - [[req_more_boxes]]
  - [[req_validator]]
dependents:
  - [[specification_sim_box_order]]
  - [[specification_state_back_edges_section]]
priority: 2
tags: [v0.5,call-tree,validator]
---

# Circular dependencies are allowed and warned of

## INTENT
A service calling another that calls it back is a real hazard; the game lets the author build it and tells them.

## THE RULE / LOGIC
A call tree stays a tree, but the graph of boxes may have a cycle (A calls B calls A calls C). The validator warns once per group of boxes that call each other round (a strongly connected group), naming its boxes and the journeys and workloads making those calls. The flow plays a cycle in one pass a tick: a call that goes back to a box placed earlier is fed by its caller's admitted calls of the previous tick (none at the first tick). An acyclic map has no such call. When the caller has gone down meanwhile, the back call still feeds its callee one tick of the earlier load: harmless, as the journeys through it already fail.

## TECHNICAL INTERFACE
Validator warning; internal to the flow.

## EXPECTATION
- A group of boxes calling each other round is warned of once, with its boxes, journeys and workloads, and plays.
- A map with no cycle is unaffected.
