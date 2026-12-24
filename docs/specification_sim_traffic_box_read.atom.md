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
What a box's figures need from traffic is read per box, without growing the traffic type.

## THE RULE / LOGIC
- Traffic gives its reads per box on a small read type of their own, not as methods of Traffic. There are two, each built with its first caller; the resident memory's is built, the requests' is not yet.
- A box's resident memory is worked out in this one place: its base size, plus the memory of the monitoring tools on it once there are tools. The flow's input is filled from it, and it answers for every box, one no request reaches included, which has no entry in that input.
- The read of the requests at one box adds them up over the tick. It leaves out those that cannot reach the box, which the flow still offers it: a box cut off shows 0.

## TECHNICAL INTERFACE
internal/sim/traffic/box_reads.go: BoxReads, given by BoxReadsOf, with Resident(b). The request read's name is left to the code.

## EXPECTATION
- A box no request reaches answers its base size as resident memory, plus the memory of its tools once there are tools.
- Once the request read is built, the requests of a box cut off read 0.
