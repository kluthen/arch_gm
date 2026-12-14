---
id: rule_policy_kinds
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.5,durability,policy]
version: 0.5
human_name: Full, incremental and continuous
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_scenario_policies]]
---

# Full, incremental and continuous

## INTENT
The kinds trade space and time against restore effort.

## THE RULE / LOGIC
full reads and stores everything. incremental stores what was written since the previous copy, with a full copy every set interval, and a restore needs its full copy and every link after it. continuous is point-in-time recovery. An image is always full.

## TECHNICAL INTERFACE
Policy kind, full_every.

## EXPECTATION
- Restoring an incremental copy reads the whole chain.
