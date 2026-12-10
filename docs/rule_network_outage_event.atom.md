---
id: rule_network_outage_event
status: DRAFT
type: RULE
layer: BUSINESS
priority: 2
human_name: Event: a network outage
parents:
  - [[req_sites]]
  - [[rule_event_declares_felt_or_unnoticed]]
version: 0.4
tags: [v0.4, sites, network, events]
dependents:
  - [[api_hardware_game_surface]]
  - [[specification_site_power_state]]
---

# Event: a network outage

## INTENT
A site's own line can be fine while the network beyond it is down: the landlord's router reboots, the provider has an incident.

## THE RULE / LOGIC
Event kind network_outage targets a site, with a duration as a power cut's: the site is offline for that duration. It declares felt or unnoticed, judged by ablation like a crash.

## TECHNICAL INTERFACE
Scenario event {kind: network_outage, target: <site id>, timing, params {duration}, expect: felt | unnoticed}.

## EXPECTATION
A network outage on a site leaves its boxes running and unreachable from outside for its duration.
