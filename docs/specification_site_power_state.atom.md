---
id: specification_site_power_state
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
version: 0.4
human_name: A site's power and network state
tags: [v0.4, architecture, hardware, power, state-encoding]
parents:
  - [[rule_network_outage_event]]
  - [[rule_power_cut_event]]
  - [[rule_site_power_and_ups]]
dependents: []
---

# A site's power and network state

## INTENT
Power cuts, the UPS and network outages are state a site holds, applied at fixed instants, so they replay exactly.

## THE RULE / LOGIC
- Each site holds, in the hardware section after the parts and the arrays (specification_hardware_state_section), in site order: its power, on, battery or off; the tick the cut in progress ends; the tick its battery runs out; the tick the network outage in progress ends; each -1 for none.
- A cut at a site with no cut in progress: with a working UPS the site goes to battery, its battery running out at the cut's start plus the UPS's runtime when the cut lasts longer; with no UPS or a failed one, it goes off. The UPS is full at each cut's start from mains power. A cut while one is in progress ends at the later of the two ends, the power and the battery keeping their state and tick; it has an effect only when it moves the end later. A UPS replaced or installed during a cut acts from power's return: the site's power stays as it is until then.
- What the power feeds: on an office, everything runs through its UPS: boxes, switches and lines work on battery. On shared premises, the player's UPS feeds the player's boxes only: the landlord's switch and line are unpowered while any cut is in progress (power not on). Off: nothing on the site is powered, and every site box goes down (cause power).
- The battery running out, or the UPS failing while on battery, turns the site off at once. Power returning at the cut's end turns it on: switches and lines work at once; on a site that was off, each site box of the site that is not up boots, a crashed one included (restarting for its boot time), going back down at its boot's end if a part it needs has failed. A site that stayed on battery never lost power: a box that crashed meanwhile stays down until restarted.
- An outage starting while none is in progress ends at its start plus its duration; one starting during another ends at the later of the two ends, with an effect only when it moves the end later. Its end is a hardware instant.
- Power returning, a battery running out and an outage ending are hardware instants of the first kind (specification_hardware_instants_queue).

## TECHNICAL INTERFACE
internal/sim/site/power.go: the sites' power and network state, CutPower and StartOutage, their instants and their part of the hardware section; internal/content/power_cut.go and network_outage.go: the event kinds.

## EXPECTATION
- A 30-minute cut on an office with a working 50-minute UPS leaves every box serving; a 2-hour cut turns it off 50 minutes in, and each box is restarting when power returns, then up.
- On shared premises, a 30-minute cut keeps the player's UPS-fed boxes running while the landlord's line is off.
- Two overlapping cuts end at the later end.
