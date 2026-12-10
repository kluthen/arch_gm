---
id: rule_go_on_site_action
status: DRAFT
version: 0.4
human_name: Action: go on site
tags: [v0.4, actions, repairs, sites]
parents:
  - [[req_hardware_repairs]]
  - [[rule_player_location]]
type: RULE
layer: BUSINESS
priority: 2
dependents:
  - [[specification_player_location_state]]
---

# Action: go on site

## INTENT
Going there takes time and costs money.

## THE RULE / LOGIC
go_on_site targets a site and takes no parameters. It is available when the player is not travelling and not on that site. Its effect: the site's travel cost is booked, the player is travelling, and on the site after the site's travel time.

## TECHNICAL INTERFACE
Action kind go_on_site, target a site id, params {}; notice arrived_on_site; ledger kind travel.

## EXPECTATION
A go_on_site books the travel cost at once and the player arrives after the travel time, with the notice arrived_on_site.
