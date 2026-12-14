---
id: rule_data_named_apart_from_box
status: STABLE
type: RULE
version: 0.5
priority: 2
human_name: Data is named apart from its box
tags: [v0.5,data,disk]
parents:
  - [[req_data_durability]]
  - [[req_more_boxes]]
layer: BUSINESS
dependents:
  - [[specification_scenario_box_data]]
  - [[specification_v05_view_documents]]
---

# Data is named apart from its box

## INTENT
What is worth protecting is the data, not the machine it sits on; naming them apart keeps the lessons true when machines change.

## THE RULE / LOGIC
A database box may declare its data: an id, an optional label (its id when absent: not yet built), and a size in GB at the start. A data is named data.<id> wherever a policy, an observable, a restore or an event refers to it, never by its box; the player view shows its label beside that name (not yet built). It grows each minute by the writes of every admitted call whose step has writes_kb, summed per minute and applied at the minute's end. Copies kept on a database box use the same capacity as its data. The player sees which data a box holds and the share of its capacity in use, never the data's size.

## TECHNICAL INTERFACE
Box field data {id, label, gb} (label not yet built); observable <box>.disk.

## EXPECTATION
- A database with writes_kb steps grows by the admitted writes per minute.
- Policies and restores name data.<id>.
- A data's label shows in the player view, its id when none is set (not yet built).
