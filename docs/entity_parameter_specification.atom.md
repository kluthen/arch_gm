---
id: entity_parameter_specification
status: STABLE
priority: 2
dependents: []
version: 0.4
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
- Types: integer, decimal, money, duration, instant, identifier, enum, list, utc_offset, text, period, block, objective, effects, duration_range. A text is any string, free of the identifier's syntax, as a journey's label is. A period is a block of exactly from and to, each an instant (an objective's during); its order and its place in the game are checked by the scenario's stage 3. A block (Record) is one block of named fields, each with its own specification (an offer effect's account or expense line). An objective (ObjectiveDef) is an objective as the objectives list writes it, its kind and its parameters, read by the scenario loader, the registry knowing no objective kind (an add_objective effect's). effects (EffectList) is a list of offer effects, each its kind, an entry of the offer effects registry, and its fields checked against that entry's specification (an opportunity's). A duration_range (DurationOrRange) is a duration, or a block of exactly from and to, each a duration, drawn per occurrence (a power cut's or a network outage's duration); its unit is s, and its range bounds each end; it is held as a DurationRange{From, To}, a single duration's ends equal, written back as that single duration when its ends are equal and as {from, to} otherwise; the order of its two ends is checked by the scenario's stage 3 (window_reversed when from is after to). Its schema form is one of a duration or {from, to}.
- A parameter marked Relative (an added objective's on and during) also accepts an instant written as an offset from a reference the context gives, +<duration> (+30d); the value holds the offset until Value.Resolved(ref) turns it into an instant, an offer's acceptance being the reference.
- A utc_offset is written ±HH:MM with the sign always written, minutes 00 to 59, from -12:00 to +14:00; -00:00 is refused (+00:00 is written instead). Its range is the type's own, not set per parameter. It is held as whole minutes, an int from -720 to 840, and written back as +HH:MM or -HH:MM. Its schema form is a string whose pattern accepts exactly the texts the engine accepts.
- Checking a parameter block against its specification checks each value's type and range, fills the default of an absent optional parameter, and refuses an absent required parameter.

## TECHNICAL INTERFACE
internal/registry: the parameter specification type and the check of a parameter block against it (params.go, DurationOrRange and DurationRange among them).

## EXPECTATION
A parameter block is checked against its specification for each type, a range, a missing required field and a default filled. A UTC offset without its sign, past -12:00 or +14:00, with minutes over 59, or written -00:00 is refused; +05:30 is held as 330 minutes and written back as +05:30.
