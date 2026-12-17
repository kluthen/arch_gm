---
id: rule_events_during_a_restore
status: STABLE
version: 0.5
tags: [v0.5,durability,restore]
priority: 2
human_name: What events do to a restore in progress
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_durability_front]]
  - [[specification_sim_recovery_record]]
type: RULE
layer: BUSINESS
---

# What events do to a restore in progress

## INTENT
A restore is fragile in the ways real ones are.

## THE RULE / LOGIC
Power lost at the box fails the restore (a notice, the copy untouched, the box back in the state it had before); the player starts it again once power is back. A cloud region's outage reaching the box is treated as power lost. The box's array lost during a data restore fails it; during an image restore it carries on. A line down, or the copy's target down or unreachable, pauses the restore, moving nothing, until the way is back; the start, the courier's trip and the replay are not paused by lines. A disk failing without losing the array lets it carry on.

## TECHNICAL INTERFACE
Notices restore_failed, restore_paused, restore_resumed.

## EXPECTATION
- A power cut fails a restore and the box returns to its earlier state.
