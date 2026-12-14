---
id: rule_region_outage_event
status: STABLE
version: 0.5
priority: 2
human_name: Event: a cloud region's outage
tags: [v0.5,durability,events]
dependents: []
type: RULE
parents:
  - [[req_data_durability]]
layer: BUSINESS
---

# Event: a cloud region's outage

## INTENT
A provider's outage takes every cloud box with it, backups included if they sit there.

## THE RULE / LOGIC
region_outage makes every cloud box stop serving and unreachable for a duration, its state unchanged; with data_lost their data and copies are gone. It changes reach, not state, so it never overwrites restoring, and a restore it reaches fails. The player learns of it by a notice from the provider.

## TECHNICAL INTERFACE
Event kind region_outage {duration, data_lost}.

## EXPECTATION
- A cloud-only backup is lost with data_lost; a site copy is not.
