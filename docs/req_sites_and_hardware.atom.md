---
id: req_sites_and_hardware
status: STABLE
layer: BUSINESS
human_name: Sites and hardware
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[domain_hardware_failure_fairness]]
  - [[domain_hardware_lessons]]
  - [[req_hardware_catalogue]]
  - [[req_hardware_player_view]]
  - [[req_hardware_repairs]]
  - [[req_hardware_scenarios]]
  - [[req_parts_and_failures]]
  - [[req_sites]]
  - [[req_ui_sites_and_hardware]]
  - [[rule_hardware_ledger_entry_kinds]]
  - [[rule_omniscient_box_cause]]
  - [[rule_removable_media_and_courier]]
  - [[rule_validator_hardware_checks]]
  - [[rule_validator_hardware_warnings]]
  - [[specification_sim_site_api]]
  - [[specification_sim_site_front]]
  - [[specification_sim_site_view]]
type: REQUIREMENT
version: 0.5
priority: 1
tags: [v0.4, sites, hardware]
---

# Sites and hardware

## INTENT
A ten-customer business often starts on a server in its office, and failing hardware is its first real incident. Boxes stand on sites, made of parts that wear out and fail, and the player is the one who goes there to fix them: the player keeps a service up through dying disks, a dead power supply, a failed switch, an internet line down and power cuts, and chooses what to pay for in advance (spares, redundancy, a UPS, a support contract) against what it costs to repair without. A teacher-author gets hardware, sites, failure-rate presets and repair routes as levers, and the game master grows the hardware catalogue without engine work.

## THE RULE / LOGIC
- A box stands either on a site (an office or shared premises), as owned hardware made of parts, or on no site, as a box rented from a provider (the cloud), exactly as before.
- Parts (disks alone or in an array, power supplies, switches, internet lines, a UPS) fail at instants drawn from their model's failure curve; power cuts and network outages strike sites.
- Repairs need hands and time: the player goes on site, or the site's remote hands or a contractor act; a part is swapped from spares, ordered with a lead time, or replaced by a supplier on a repair ticket. Protection (a second power supply, a UPS, a second switch or line) can be installed during play; an array's RAID level stays the game master's.
- The company's suppliers (the landlord, the internet service providers, the vendor under a support contract) take repair tickets in one simple place, the supplier interface.
- The hardware catalogue of part models is data the game master owns; a scenario picks models from it, and the shop shows the player what can be bought now.
- What the player knows of the hardware depends on where they are and on the hardware sensor: an unreachable box and a dead one look the same from afar.
- Left out: cooling and heat, correlated disk failures, theft and fire; memory, RAID controllers and the machine itself as failing parts; RAID 6 and RAID 10 and changing an array's level during play; a degraded array's slower input/output; a diagnose action; on shared premises, carrier-grade NAT and a static IP add-on, contended bandwidth and a blocklisted shared IP; in the supplier interface, messages, priorities, escalation and cancelling a ticket; colocation, rented dedicated servers and moving between sites; travel times between pairs of sites and longer travel at night or at weekends; depreciation and a P&L view; the player's own time as a cost.
- Scenario format 1, api 1 and save format 1 stay; a scenario without a hardware block plays exactly as before.

## TECHNICAL INTERFACE
Scenario block hardware {preset, disclose, player_at, models, sites}; a box's optional site and hardware; the new registries (site kinds, part kinds, array levels), actions, event kinds, sensor, notices, ledger kinds and player-view fields stated by the atoms below.

## EXPECTATION
- A scenario without a hardware block validates and plays exactly as before.
- A scenario with an office site, a mirrored server and a spare plays its disk failure, swap and rebuild deterministically.
