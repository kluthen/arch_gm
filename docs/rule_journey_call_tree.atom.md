---
id: rule_journey_call_tree
status: STABLE
human_name: A journey is a call tree
tags: [v0.5,call-tree]
layer: BUSINESS
version: 0.5
priority: 2
parents:
  - [[req_more_boxes]]
  - [[req_segments_and_journeys]]
dependents:
  - [[specification_scenario_call_tree_types]]
type: RULE
---

# A journey is a call tree

## INTENT
Services call several others from one request; a journey must be able to say who calls whom.

## THE RULE / LOGIC
A journey's steps stay a flat list in the scenario. A step may carry an id (its name in its tree, defaulting to its box id; ids are unique in a tree, so a box that appears twice needs an explicit id on one of its steps) and a from (the id of an earlier step that makes this call). A step with no from is called by the step just before it, so every existing journey reads as it did. Children of one step are called in the order listed. A tree is finite by construction, and the cap on steps is its depth cap. A step naming an unknown from, a from to a later step, or a duplicate id is refused.

## TECHNICAL INTERFACE
Journey steps {box, cpu_ms, calls, id, from, mem_mb, io_ops, io_kb, writes_kb}.

## EXPECTATION
- A chain of steps with no from behaves as before.
- A gateway calling an auth database, then service B calling the main database, is expressed with from.
- A from naming a later step is refused.
