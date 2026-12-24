---
id: rule_monitoring_sources
status: DRAFT
layer: BUSINESS
priority: 2
type: RULE
version: 0.6
tags: [v0.6, monitoring]
human_name: Three sources of monitoring
parents:
  - [[req_monitoring]]
dependents: []
---

# Three sources of monitoring

## INTENT
The choice between sources is about money, capacity and what survives a failure.

## THE RULE / LOGIC
- Handmade monitoring is what every box already has: CPU, memory and disk usage of its own box, free, ready from the start, with nothing to install or stop; it goes dark with its box.
- Bought monitoring is software installed on a box the player chooses, for an upfront price; after its setup it takes CPU and memory on that box, growing with the boxes it watches, and reads every box and journey figure.
- A monitoring service is hosted by a provider, for a monthly fee per box listed; it is ready sooner, takes nothing on the boxes, reads the same figures and also the outside check.
- Bought and service are each sold whole, not figure by figure.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- On the same watched boxes, bought monitoring and a service give the same box and journey figures, and only the service gives the outside check.
