---
id: rule_restore_phases_and_time
status: STABLE
type: RULE
version: 0.5
priority: 2
tags: [v0.5,durability,restore]
parents:
  - [[req_data_durability]]
layer: BUSINESS
human_name: A restore's phases and time
dependents:
  - [[specification_restore_expected_end]]
  - [[specification_sim_restore]]
  - [[specification_sim_restore_description]]
  - [[specification_sim_restore_state]]
---

# A restore's phases and time

## INTENT
Time to restore is the number that matters, and it has parts.

## THE RULE / LOGIC
A restore has a start (a fixed 30 minutes), a fetch (only for carried removable media: the courier's trip back), a copy (from the copy's target into the box, tick by tick as for any transfer; for a dump also capped at 15 GB/h; from an incremental, the whole chain; for a point in time, the full copy then the log segments), and a replay (point in time only: the log between the copy and the chosen time, at 100 MB/s asked of the box's I/O). A partial restore moves only its share of the copy's size, and its start is not scaled.

## TECHNICAL INTERFACE
Restore phase and progress in the player view.

## EXPECTATION
- A restore's duration matches a hand computation from its phases.
