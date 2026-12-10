---
id: rule_lost_array_is_an_outage_only
status: DRAFT
type: RULE
version: 0.4
priority: 2
human_name: A lost array is an outage only
dependents: []
layer: BUSINESS
tags: [v0.4, hardware, raid]
parents:
  - [[rule_array_levels_and_states]]
---

# A lost array is an outage only

## INTENT
Losing an array costs downtime and the work to bring the server back; pricing the data itself is a later lesson, with backups.

## THE RULE / LOGIC
A lost array is an outage only: no data-loss cost. Bringing the box back needs every failed member swapped, then rebuild_array, which reinstalls: the box is down (cause array_lost) for its reinstall_time, then restarting for its boot time, then up.

## TECHNICAL INTERFACE
Notice reinstall_finished; the box's reinstall_time.

## EXPECTATION
- A lost array books no cost of its own; the box comes back up reinstall_time plus its boot time after rebuild_array, once every failed member is replaced.
