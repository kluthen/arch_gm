---
id: rule_hardware_models_resolved_into_scenario
status: DRAFT
layer: BUSINESS
version: 0.4
parents:
  - [[req_hardware_catalogue]]
  - [[rule_scenario_canonical_json]]
priority: 2
human_name: A scenario carries the hardware it plays, resolved
tags: [v0.4, hardware, catalogue, scenario-format]
dependents:
  - [[specification_scenario_hardware_resolution]]
type: RULE
---

# A scenario carries the hardware it plays, resolved

## INTENT
A save never depends on the catalogue, and a scenario's hash names the hardware it plays.

## THE RULE / LOGIC
A scenario's canonical JSON writes every model the scenario uses in full, resolved: the catalogue's data, then the scenario's overrides. Every field the format gains for sites and hardware is written only when the scenario has it or departs from its default, so a scenario without a hardware block keeps its canonical form and its hash.

## TECHNICAL INTERFACE
The canonical JSON's hardware.models; the save's embedded scenario document and its SHA-256.

## EXPECTATION
- A save whose scenario uses catalogue models loads and replays with hardware/ removed.
- Changing a catalogue model changes the hash of exactly the scenarios that use it; a scenario without a hardware block keeps the hash it had before.
