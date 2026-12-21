---
id: rule_registry_entry_contract
status: STABLE
layer: BUSINESS
priority: 2
human_name: What every registry entry carries
tags: [v0.1, scenario-format, registries]
parents:
  - [[req_scenario_contract]]
type: RULE
version: 0.3
dependents:
  - [[api_registry_entry_interfaces]]
  - [[entity_parameter_specification]]
  - [[module_content]]
  - [[module_registry]]
  - [[specification_offer_effects_registry]]
  - [[specification_sim_registry_ports]]
---

# What every registry entry carries

## INTENT
Adding a mechanic is adding a fully described entry, from which the schema and the agents' references follow.

## THE RULE / LOGIC
Every type the format can name is an entry in a registry (components, segment kinds, segment trait models, actions, event kinds, event timings, objectives, sensors, notice kinds, ledger entry kinds, offer effects). Each entry carries: a name, unique in its registry and never reused with another meaning; a typed parameter specification (name, type, unit, range, default, whether required); its engine implementation; and its documentation (a one-line summary, what it teaches, guidance for the game master: when to use it and typical values, and what a player sees of it). A unit test fails on any entry missing one of these.

## TECHNICAL INTERFACE
The registries; the generated schema, game master catalogue and player reference.

## EXPECTATION
An entry without documentation or parameter specification fails the registry test.
