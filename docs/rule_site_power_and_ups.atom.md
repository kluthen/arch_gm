---
id: rule_site_power_and_ups
status: DRAFT
dependents:
  - [[rule_battery_ends_shown]]
  - [[specification_site_power_state]]
type: RULE
version: 0.4
human_name: A UPS carries a site through short cuts
parents:
  - [[req_sites]]
  - [[rule_power_cut_event]]
layer: BUSINESS
priority: 2
tags: [v0.4, sites, power, hardware]
---

# A UPS carries a site through short cuts

## INTENT
A UPS covers short cuts, and its battery wears out silently.

## THE RULE / LOGIC
On an office, everything runs through its UPS, if it has one: boxes, switches and internet lines. On shared premises, the player's UPS covers the player's boxes only; the landlord's switch and line are off for the whole cut and back when power returns. With no UPS, or a failed one, the whole site is off from the cut's start. With a working UPS, what it covers is on battery for the UPS's runtime, and off at the cut's start plus the runtime if the cut lasts longer. When power returns, switches and lines work at once; on a site that was off, each box not up boots, a crashed one included (restarting for its boot time), going back down if a part it needs has failed. A site that stayed on battery never lost power, so a box that crashed meanwhile stays down until restarted.

## TECHNICAL INTERFACE
Site power on | battery | off.

## EXPECTATION
- A 30-minute cut on an office with a working 50-minute UPS leaves every box serving.
- A 2-hour cut on the same office turns it off 50 minutes in; each box is restarting when power returns, then up.
- A 30-minute cut on shared premises with the player's UPS keeps the player's boxes running but unreachable from outside, the landlord's line being off.
