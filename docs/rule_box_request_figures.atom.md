---
id: rule_box_request_figures
status: DRAFT
human_name: A box's sold figures
parents:
  - [[req_monitoring]]
dependents:
  - [[module_sim_figures]]
  - [[specification_sim_traffic_box_read]]
layer: BUSINESS
tags: [v0.6, monitoring]
type: RULE
version: 0.6
priority: 2
---

# A box's sold figures

## INTENT
Bought monitoring shows what a box does with its requests and its disk, which CPU and memory do not.

## THE RULE / LOGIC
- Requests (box.<id>.requests): calls arriving at the box, from customers, internal traffic and third parties, per second to one decimal.
- Error rate (box.<id>.errors): the share of those calls the box itself refused or failed, a call failing because its data was lost included, as a percent to one decimal.
- Response time (box.<id>.latency): the average time a call spends in this box, its waits included and the boxes it calls excluded, in milliseconds.
- Disk busy share (box.<id>.io): the share of the disk's capacity for reads and writes in use, a percent of at most 100, only for a box with a disk queue.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Each figure agrees with the engine's own quantities for that box and minute.
- A box with no disk queue has no disk busy share.
