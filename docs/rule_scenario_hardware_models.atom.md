---
id: rule_scenario_hardware_models
status: DRAFT
type: RULE
version: 0.4
tags: [v0.4, hardware, catalogue, scenario-format]
dependents:
  - [[specification_scenario_hardware_resolution]]
layer: BUSINESS
priority: 2
human_name: A scenario lists the models it uses
parents:
  - [[req_hardware_catalogue]]
---

# A scenario lists the models it uses

## INTENT
A scenario picks its hardware from the catalogue and may change it for itself, without touching the catalogue.

## THE RULE / LOGIC
A scenario's hardware.models lists every model it uses. An entry with use names a catalogue model, and may override any of its fields for this scenario (price, lead_time, life, failure, its kind's fields, and the shop's mark and reason). An entry without use defines a model inline, in full, checked as a catalogue file is. Every model a part, a spare, an offer or an event names is listed in models, and every listed model has a curve for the scenario's preset.

## TECHNICAL INTERFACE
Scenario hardware.models[] {use, overrides (shop and reason among them)} or an inline model.

## EXPECTATION
- A part naming a model not in hardware.models, or a listed model without a curve for the scenario's preset, is refused.
- An override of a model's price applies to that scenario only.
