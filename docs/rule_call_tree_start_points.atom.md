---
id: rule_call_tree_start_points
status: STABLE
type: RULE
version: 0.5
priority: 2
human_name: Where a call tree may start
tags: [v0.5,topology,validator]
layer: BUSINESS
parents:
  - [[req_more_boxes]]
dependents:
  - [[specification_scenario_call_tree_types]]
  - [[specification_scenario_workloads]]
---

# Where a call tree may start

## INTENT
Customers and partners come in from outside at the boxes that face outside; the data boxes only answer.

## THE RULE / LOGIC
A customer journey starts at a server box or at an object storage box (static files). A third party's traffic starts at a server box. An internal workload starts at any box. A database and object storage make no calls, and a box never calls itself directly. A tree that starts anywhere else, or has a call with no line between its two boxes, is refused by the validator.

## TECHNICAL INTERFACE
Validator refusal at the references stage.

## EXPECTATION
- A journey starting at a database is refused; one starting at object storage loads.
- A call between two boxes with no line is refused.
