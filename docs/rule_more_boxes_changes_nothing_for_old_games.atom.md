---
id: rule_more_boxes_changes_nothing_for_old_games
status: STABLE
version: 0.5
priority: 2
tags: [v0.5,determinism,compatibility]
dependents:
  - [[specification_flow_call_tree]]
  - [[specification_scenario_canonical_v05_defaults]]
  - [[specification_sim_box_order]]
  - [[specification_sim_class_index]]
human_name: Earlier games compute as before
parents:
  - [[req_deterministic_simulation]]
  - [[req_more_boxes]]
type: RULE
layer: BUSINESS
---

# Earlier games compute as before

## INTENT
Adding boxes must not change how a game that does not use them plays.

## THE RULE / LOGIC
By default, a v0.1 to v0.4 scenario that uses none of v0.5's mechanics plays as before: a chain has no siblings, a box with one class keeps the single-class reduction, a map without workloads, gates, cycles, input/output or data creates none of their state, and no satisfaction model moves without a data loss. Where nothing calls for a change, such a scenario also saves and hashes as before and its golden replays stay byte-identical, which is the proof that v0.5 changes nothing for a game that does not use it. Earlier scenarios and golden replays are not frozen across versions, though, and neither are old test scenarios and committed scenarios: when a version's new feature makes one play differently or no longer fit, the scenario is upgraded (file changed, re-validated, its replays re-recorded), with the reason said and logged, rather than the engine bent to keep it. In particular: an engine change that needs it may change an earlier scenario's hash, saves and replays, provided the reason is given, each re-recording is logged, and the diff shows nothing in the scenario's play moving unless that is the change. v0.5's known case is the hardware models' rates, which change the bytes, not the play, of every scenario naming a disk, internet line or switch model. A field the format gained is written in a scenario's canonical form only when the scenario departs from its default. Saves owe nothing to the past until v1.0, but v0.5 still adds only: formats stay 1.

## TECHNICAL INTERFACE
Canonical JSON; golden replays.

## EXPECTATION
- Every committed golden replay passes unchanged, or each re-recording is logged with its reason and shows nothing in the play moving unless that is the change; every earlier scenario that a v0.5 feature makes play differently or no longer fit is upgraded, re-validated and its replays re-recorded, with the reason logged.
