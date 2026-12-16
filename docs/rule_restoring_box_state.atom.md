---
id: rule_restoring_box_state
status: STABLE
parents:
  - [[req_box_states]]
  - [[req_data_durability]]
dependents:
  - [[specification_restore_expected_end]]
  - [[specification_sim_flow_marks]]
  - [[specification_sim_recovery_record]]
  - [[specification_sim_restore]]
version: 0.5
human_name: The restoring box state
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.5,durability,box-states]
---

# The restoring box state

## INTENT
A box being restored serves nothing, and shows why.

## THE RULE / LOGIC
restoring is a box state: the box serves nothing, as a box down, and is billed as up; its phase, progress and expected end are shown. A restoring box is judged by its power only: the engine leaves it as it is unless it loses power, its array being lost does not stop an image restore, which remakes it. While restoring, its queues serve the restore's own classes at the box's full capacity and reject everything else, every call and every other workload fails there as at a box down.

## TECHNICAL INTERFACE
Box state restoring, an open string value in the API and stream.

## EXPECTATION
- A restoring box fails every customer call and shows its progress.
