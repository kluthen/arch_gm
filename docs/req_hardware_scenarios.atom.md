---
id: req_hardware_scenarios
status: DRAFT
layer: BUSINESS
version: 0.4
type: REQUIREMENT
priority: 2
human_name: The hardware scenarios
tags: [v0.4, scenarios, hardware, game-master, playtest]
parents:
  - [[req_scenario_authoring]]
  - [[req_sites_and_hardware]]
dependents: []
---

# The hardware scenarios

## INTENT
Each new lesson reaches students through a scenario that was validated and played.

## THE RULE / LOGIC
- The game master writes three scenarios from briefs, each passing the validator and playtested: the office server (an aging mirrored pair, the first degraded array nobody sees without the hardware sensor, spares against a support contract); the power cut (a UPS whose battery is past its life); the coworking space (the landlord's outage and ticket, a second site).
- The game master's scenario-writing guidance gains the hardware block, how to tune presets, travel and repair delays, and an example.
- The player reference gains the hardware actions, the sensor's observables and the notices; the playtester learns that no data may mean unreachable, and to go on site.
- A v0.4 reference scenario uses the richest customer models (bass acquisition, remembered_hazard churn, anniversary billing, an offer with requirements) plus sites and hardware.

## TECHNICAL INTERFACE
scenarios/<id>/; the skills scenario-writing, scenario-catalog, player-cli and the playtester's.

## EXPECTATION
The three scenarios pass validation and their playtests; the reference scenario validates.
