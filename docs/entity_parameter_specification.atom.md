---
id: entity_parameter_specification
status: REVIEW
priority: 2
dependents: []
version: 0.1
human_name: A registry entry's parameter specification
tags: [v0.1, architecture, scenario-format, registries]
parents:
  - [[req_scenario_values]]
  - [[rule_registry_entry_contract]]
type: ENTITY
layer: ARCHITECTURE
---

# A registry entry's parameter specification

## INTENT
Each parameter a registry entry takes is typed and bounded in one declaration, which both checks a scenario's values and generates the schema.

## THE RULE / LOGIC
- A parameter is declared with its name, type, unit, range, default, and whether it is required.
- Types: integer, decimal, money, duration, instant, identifier, enum, list.
- Checking a parameter block against its specification checks each value's type and range, fills the default of an absent optional parameter, and refuses an absent required parameter.

## TECHNICAL INTERFACE
internal/registry: the parameter specification type and the check of a parameter block against it.

## EXPECTATION
A parameter block is checked against its specification for each type, a range, a missing required field and a default filled.
