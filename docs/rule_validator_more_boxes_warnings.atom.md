---
id: rule_validator_more_boxes_warnings
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: The validator's warnings and refusals for maps
tags: [v0.5,validator]
parents:
  - [[req_more_boxes]]
  - [[req_validator]]
version: 0.5
dependents: []
---

# The validator's warnings and refusals for maps

## INTENT
The author trusts a scenario before students see it, so the validator says what is wrong with a map.

## THE RULE / LOGIC
New warnings: a circular dependency, a box or a line nothing uses (unless a workload or a policy gives it a role), a heavy hitter. New refusals: a cost on a resource the box's kind lacks; a call tree broken by its rules (an unknown from, a from to a later step, a duplicate id, a call with no line, a tree starting at a box that cannot start it); a requires cycle or across segments; a cap exceeded. The report carries the omniscient figures for the author. The first-server scenario's report is unchanged.

## TECHNICAL INTERFACE
Validation report findings.

## EXPECTATION
- Each warning and refusal has a fixture.
- first-server's report is unchanged.
