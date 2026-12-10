---
id: rule_site_box_states
status: DRAFT
parents:
  - [[req_box_states]]
  - [[req_parts_and_failures]]
type: RULE
version: 0.4
human_name: A site box uses the existing box states
tags: [v0.4, hardware, box-states]
dependents:
  - [[specification_box_cause]]
layer: BUSINESS
priority: 2
---

# A site box uses the existing box states

## INTENT
Hardware brings new reasons for a box to be down, not new states.

## THE RULE / LOGIC
No box state is added. A site box down for a failed part, a lost array or a power cut is down; when it boots it is restarting for its boot time, and it goes back down if a part it needs has failed. A restart clears a crash, not its cause.

## TECHNICAL INTERFACE
Box state down and restarting; the omniscient view's cause.

## EXPECTATION
A site box whose only power supply failed shows down; after a restart it is restarting for its boot time, then down again.
