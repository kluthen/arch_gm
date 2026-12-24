---
id: rule_validator_monitoring_checks
status: DRAFT
version: 0.6
tags: [v0.6, monitoring]
parents:
  - [[req_monitoring]]
  - [[req_validator]]
dependents: []
type: RULE
layer: BUSINESS
priority: 2
human_name: The validator checks what a scenario sells
---

# The validator checks what a scenario sells

## INTENT
The author trusts a scenario that sells monitoring before students see it.

## THE RULE / LOGIC
- The validator checks the products' values and that an outage event names a product the scenario sells.
- In a scenario that sells bought monitoring, the warnings on a box or a line nothing uses stay silent for a box that can host monitoring and for its line.
- It warns of a price above the starting cash, and of bought monitoring that no host could use to watch another box.
- The idle player buys nothing, so its run is unchanged.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A price above the starting cash is warned about.
