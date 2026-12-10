---
id: rule_omniscient_box_cause
status: DRAFT
human_name: The omniscient view says why a box is not serving
dependents:
  - [[specification_box_cause]]
  - [[specification_v04_view_documents]]
layer: BUSINESS
version: 0.4
priority: 2
tags: [v0.4, visibility, omniscient, hardware]
parents:
  - [[req_sites_and_hardware]]
  - [[rule_two_views]]
type: RULE
---

# The omniscient view says why a box is not serving

## INTENT
The author, tuning a scenario, sees what the player must work out.

## THE RULE / LOGIC
The omniscient view adds, beside the player view's hardware: every failure instant and URE draw, each part's status, the next failure instants, and per box why it is down or not serving, its cause: crash, part, power, unreachable or array_lost.

## TECHNICAL INTERFACE
Omniscient view: per box cause: crash | part | power | unreachable | array_lost; per part status and next failure instant.

## EXPECTATION
An up server behind a failed switch shows cause unreachable in the omniscient view and no cause in the player view.
