---
id: rule_more_boxes_changes_nothing_for_old_games
status: STABLE
version: 0.5
priority: 2
tags: [v0.5,determinism,compatibility]
dependents:
  - [[specification_flow_call_tree]]
  - [[specification_scenario_canonical_v05_defaults]]
human_name: Earlier games compute as before
parents:
  - [[req_deterministic_simulation]]
  - [[req_more_boxes]]
type: RULE
layer: BUSINESS
---

# Earlier games compute as before

## INTENT
Adding boxes must not move a game that does not use them.

## THE RULE / LOGIC
Every v0.1 to v0.4 scenario computes, saves and hashes as before and every golden replay stays: a chain has no siblings, a box with one class keeps the single-class reduction, a map without workloads, gates, cycles, input/output or data creates none of their state, and no satisfaction model moves without a data loss. A field the format gained is written in a scenario's canonical form only when the scenario departs from its default. A chunk that finds this costly says why and re-records. Saves owe nothing to the past until v1.0, but v0.5 still adds only: formats stay 1.

## TECHNICAL INTERFACE
Canonical JSON; golden replays.

## EXPECTATION
- Every committed golden replay passes unchanged, or each re-recording is logged with its reason.
