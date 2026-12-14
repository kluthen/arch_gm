---
id: rule_array_levels_and_states
status: DRAFT
tags: [v0.4, hardware, raid]
parents:
  - [[req_parts_and_failures]]
dependents:
  - [[rule_lost_array_is_an_outage_only]]
  - [[rule_lost_array_loses_declared_data]]
  - [[rule_rebuild_window]]
  - [[specification_hardware_kind_registries]]
type: RULE
version: 0.4
layer: BUSINESS
priority: 2
human_name: Array levels and states
---

# Array levels and states

## INTENT
Redundancy buys time, not immunity: an array survives a failure up to its tolerance, and no further.

## THE RULE / LOGIC
Array levels: single, 1 disk, tolerates none; raid1, 2 to 4 disks, tolerates n − 1; raid5, 3 to 8 disks, tolerates 1. An array's state is ok; degraded (failed members within its tolerance: the box serves as before, with no slowdown); rebuilding; or lost (beyond its tolerance), and then the box goes down. A single disk that fails is a lost array.

## TECHNICAL INTERFACE
Array level single | raid1 | raid5; array state ok | degraded | rebuilding | lost.

## EXPECTATION
- A raid1 of two disks with one failed is degraded and its box serves as before; with both failed it is lost and the box is down.
- A raid5 of four disks with two failed is lost.
