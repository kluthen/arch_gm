---
id: req_sites
status: DRAFT
layer: BUSINESS
version: 0.4
tags: [v0.4, sites]
parents:
  - [[req_sites_and_hardware]]
dependents:
  - [[rule_boxes_on_sites]]
  - [[rule_network_outage_event]]
  - [[rule_player_reaches_site_box]]
  - [[rule_power_cut_event]]
  - [[rule_reach_per_call]]
  - [[rule_shared_premises_network_is_the_landlords]]
  - [[rule_site_box_never_resized]]
  - [[rule_site_box_not_billed_hosting]]
  - [[rule_site_box_serves_when_reachable]]
  - [[rule_site_power_and_ups]]
  - [[specification_hardware_kind_registries]]
  - [[specification_scenario_hardware_resolution]]
type: REQUIREMENT
priority: 1
human_name: Sites
---

# Sites

## INTENT
Where hardware stands decides who can reach it, who repairs it and how long that takes.

## THE RULE / LOGIC
- Site kinds are a registry; there are two. office: the company's own switches and internet lines, repaired by the player (a swap) and by the internet service provider (a repair ticket). shared (shared premises, an incubator or a coworking space): the landlord's switch and line, listed in the site but not the player's.
- A site's traits: id and label (as for boxes, required); kind (office or shared, required); utc_offset (±HH:MM, required); business_hours ({from, to}, local HH:MM, Monday to Friday; default 09:00 to 18:00); travel ({time, cost}, from wherever the player is to this site, time 1 minute to 7 days, required); remote_hands (absent, or {cost} per intervention, which may be 0; default absent); contractor (absent, or {cost} per intervention; default absent); landlord (shared sites only: the landlord as a supplier, {label, repair {clock, hours}}; default the label "<site label>'s landlord" and the clock {business, 9}); parts (the site's switches 0 to 2, internet lines 0 to 2, UPS 0 to 1; default none); spares (model to count, 0 to 20 each; default none); sensors (the hardware sensors that cover the site: hardware_health in v0.4, each at most once; default none).
- One travel time per site, from anywhere: distances between sites are not modelled.
- A box with no site is rented from a provider (the cloud).

## TECHNICAL INTERFACE
Scenario hardware.sites[] {id, label, kind, utc_offset, business_hours, travel {time, cost}, remote_hands, contractor, landlord {label, repair {clock, hours}}, parts[], spares, sensors[]}.

## EXPECTATION
- A site without utc_offset or travel, or with three switches, a second UPS, or 21 spares of a model, is refused.
- An office site that omits business_hours works 09:00 to 18:00 local, Monday to Friday.
- A site naming an unknown sensor, host_metrics_basic, or one sensor twice is refused.
