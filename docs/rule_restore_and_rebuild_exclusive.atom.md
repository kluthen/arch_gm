---
id: rule_restore_and_rebuild_exclusive
status: STABLE
priority: 2
human_name: The restore button and rebuilding exclude each other
tags: [v0.5,durability,restore,hardware]
parents:
  - [[req_data_durability]]
  - [[req_hardware_repairs]]
dependents:
  - [[specification_sim_recovery_record]]
type: RULE
layer: BUSINESS
version: 0.5
---

# The restore button and rebuilding exclude each other

## INTENT
Two recoveries must not fight over one array.

## THE RULE / LOGIC
The array-rebuild action is refused on a box while the restore button's recovery runs there, and the restore button is refused while the rebuild or reinstall the player started runs.

## TECHNICAL INTERFACE
Action refusals.

## EXPECTATION
- Each is refused while the other's work runs on the box.
