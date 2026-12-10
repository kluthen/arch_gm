---
id: entity_parameter_specification
status: STABLE
priority: 2
dependents: []
version: 0.1
human_name: A registry entry's parameter specification
tags: [v0.1, architecture, scenario-format, registries]
parents:
  - [[req_scenario_values]]
  - [[rule_real_utc_calendar]]
  - [[rule_registry_entry_contract]]
type: ENTITY
layer: ARCHITECTURE
---

# A registry entry's parameter specification

## INTENT
Each parameter a registry entry takes is typed and bounded in one declaration, which both checks a scenario's values and generates the schema.

## THE RULE / LOGIC
- A parameter is declared with its name, type, unit, range, default, and whether it is required.
- Types: integer, decimal, money, duration, instant, identifier, enum, list, utc_offset, text, period. A text is any string, free of the identifier's syntax, as a journey's label is. A period is a block of exactly from and to, each an instant (an objective's during); its order and its place in the game are checked by the scenario's stage 3.
- A utc_offset is written ±HH:MM with the sign always written, minutes 00 to 59, from -12:00 to +14:00; -00:00 is refused (+00:00 is written instead). Its range is the type's own, not set per parameter. It is held as whole minutes, an int from -720 to 840, and written back as +HH:MM or -HH:MM. Its schema form is a string whose pattern accepts exactly the texts the engine accepts.
- Checking a parameter block against its specification checks each value's type and range, fills the default of an absent optional parameter, and refuses an absent required parameter.

## TECHNICAL INTERFACE
internal/registry: the parameter specification type and the check of a parameter block against it.

## EXPECTATION
A parameter block is checked against its specification for each type, a range, a missing required field and a default filled. A UTC offset without its sign, past -12:00 or +14:00, with minutes over 59, or written -00:00 is refused; +05:30 is held as 330 minutes and written back as +05:30.
