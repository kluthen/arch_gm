---
id: rule_monitoring_sold_by_scenario
status: DRAFT
type: RULE
layer: BUSINESS
tags: [v0.6, monitoring]
parents:
  - [[req_monitoring]]
dependents: []
version: 0.6
priority: 2
human_name: Monitoring is for sale only where the scenario sells it
---

# Monitoring is for sale only where the scenario sells it

## INTENT
The game master decides what can be bought, and a scenario that sells nothing plays as before.

## THE RULE / LOGIC
- An optional block of the scenario lists its products with their prices, setup times and load, and which of them a cloud region's outage reaches. Without the block nothing is sold.
- The default values: bought monitoring 180 dollars once, ready after 1 day, taking 2 % of one core and 1 % more per box watched, and 512 MB of memory and 64 MB more per box watched; a service 15 dollars per box per month, ready after 15 minutes; a hardware sensor 50 dollars per site once, ready after 1 day.
- A monitoring service is offered for a storage box only if a box figure exists for it; otherwise it is not offered and the box is not marked as missing something.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A scenario without the block offers no monitoring product.
