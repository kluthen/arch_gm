---
id: rule_battery_ends_shown
status: DRAFT
version: 0.4
priority: 2
dependents:
  - [[specification_v04_view_documents]]
type: RULE
layer: BUSINESS
human_name: A site on battery shows when its battery runs out
tags: [v0.4, visibility, hardware, power]
parents:
  - [[req_hardware_player_view]]
  - [[rule_site_power_and_ups]]
---

# A site on battery shows when its battery runs out

## INTENT
A player who sees a site on battery knows how long they have before it goes dark, from the server, not from arithmetic on the UPS's runtime.

## THE RULE / LOGIC
A site whose power is on battery gives battery_ends: the instant its UPS's runtime runs out if the power cut lasts. It is given wherever the site's power is known, and only there; a site not on battery, or whose power is not known, gives none. The instant is the server's; a client computes none.

## TECHNICAL INTERFACE
The player view's site power: battery_ends, an instant, beside power battery; absent or null otherwise.

## EXPECTATION
- A cut at 10:00 on an office with a working 50-minute UPS, the player on site: power battery, battery_ends 10:50.
- The same cut on the same office unattended and without the hardware_health sensor: power null, no battery_ends.
