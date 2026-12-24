---
id: specification_sim_traffic_box_read
status: DRAFT
type: SPECIFICATION
version: 0.6
priority: 2
human_name: traffic's read of the requests at one box
parents:
  - [[rule_box_request_figures]]
layer: ARCHITECTURE
tags: [v0.6, monitoring]
dependents: []
---

# traffic's read of the requests at one box

## INTENT
The minute's figures of a box are added from one read of the flow, without growing the traffic type.

## THE RULE / LOGIC
- Traffic gives a read that adds up the requests at one box, on a small read type of its own, not as a method of Traffic.
- It leaves out the requests that cannot reach the box, which the flow still offers it: a box cut off shows 0.

## TECHNICAL INTERFACE
internal/sim/traffic/box_reads.go. The quantities the read returns, and its name, are not settled.

## EXPECTATION
- The requests of a box cut off read 0.
