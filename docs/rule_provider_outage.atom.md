---
id: rule_provider_outage
status: DRAFT
type: RULE
version: 0.6
priority: 2
tags: [v0.6, monitoring]
dependents: []
layer: BUSINESS
human_name: A provider's outage
parents:
  - [[req_monitoring]]
---

# A provider's outage

## INTENT
A monitoring service has outages of its own.

## THE RULE / LOGIC
A provider's outage is an event the game master scripts, on a product, for a duration. No notice announces it. A cloud region's outage reaches a provider only if its product says so; by default it does not.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- During a provider's outage, what that service reads stops, with no notice and no cause.
