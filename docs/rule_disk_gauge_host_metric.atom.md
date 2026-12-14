---
id: rule_disk_gauge_host_metric
status: STABLE
priority: 2
dependents:
  - [[specification_ui_map_layout_inputs]]
  - [[specification_v05_view_documents]]
type: RULE
human_name: The disk gauge
tags: [v0.5,view,disk]
parents:
  - [[req_more_boxes]]
  - [[req_player_view]]
layer: BUSINESS
version: 0.5
---

# The disk gauge

## INTENT
The player can see a disk filling before it is full, with the basic monitoring they already have.

## THE RULE / LOGIC
Host metrics (basic) give, besides cpu and memory, <box>.disk: the share of a data-holding box's capacity in use, a whole percent rounded half up and at most 100, on a box that declares data, on a NAS (copies kept there included), and on every database box when a backup can run (copies kept there included), read as "no data" when the box is down or unreachable. Cloud object storage has no capacity to fill; its stored size shows on the bill. Each data a box holds is listed by name in the player view (data.<id>), with its label (an optional name, its id when absent: not yet built); its size stays the omniscient view's.

## TECHNICAL INTERFACE
Observable <box>.disk; player view data list.

## EXPECTATION
- A growing database's disk gauge rises towards 1 and never exceeds it.
