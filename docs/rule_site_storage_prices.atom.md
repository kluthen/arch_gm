---
id: rule_site_storage_prices
status: STABLE
version: 0.5
dependents:
  - [[specification_part_kind_enclosure]]
layer: BUSINESS
priority: 2
human_name: Site storage and carrying have hardware prices
tags: [v0.5,durability,economy]
parents:
  - [[req_data_durability]]
  - [[req_hardware_catalogue]]
type: RULE
---

# Site storage and carrying have hardware prices

## INTENT
Owned storage costs money once, and a courier costs a trip.

## THE RULE / LOGIC
On a site, a NAS costs $300 (2-bay) to $600 (4-bay) without disks and a hard disk about $45 per TB, as hardware catalogue models; removable disks are parts; a courier's trip costs the destination site's travel cost, ledger kind courier. Policies themselves are free.

## TECHNICAL INTERFACE
Hardware catalogue models; ledger kind courier.

## EXPECTATION
- A courier trip books the travel cost of the site it goes to.
