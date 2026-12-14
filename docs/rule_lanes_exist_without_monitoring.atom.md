---
id: rule_lanes_exist_without_monitoring
status: STABLE
dependents:
  - [[specification_omniscient_lanes_block]]
  - [[specification_ui_map_layout_inputs]]
  - [[specification_ui_v05_store_slices]]
  - [[specification_v05_view_documents]]
type: RULE
layer: BUSINESS
tags: [v0.5,view,monitoring]
version: 0.5
priority: 2
human_name: Without monitoring a lane exists and nothing else
parents:
  - [[req_more_boxes]]
  - [[req_player_view]]
  - [[rule_dots_decorative_until_monitored]]
---

# Without monitoring a lane exists and nothing else

## INTENT
Seeing that traffic flows along a route is not knowing how much; the numbers belong to monitoring.

## THE RULE / LOGIC
A lane is one traffic source's traffic along its call tree. Without monitoring the player sees that a lane exists, its source, its name (segment, journey, workload or third party labels) and its route (the boxes and lines it crosses, in call order). Lane dots are decorative and marked not monitored. Hidden without monitoring: which journey requires which, weights, every rate, volume, latency, error or blocked count, per-call costs, a workload's driver and schedule, a third party's lost events, the disk's busy share and the data's write rate. Which sensor reveals what of a lane is a later release's.

## TECHNICAL INTERFACE
Player view lane fields; the omniscient stream's lanes block is for the author.

## EXPECTATION
- The player view carries lane names and routes and no number.
