---
id: req_scenario_structure
status: STABLE
priority: 1
human_name: Scenario structure
parents:
  - [[req_scenario_contract]]
version: 0.1
tags: [v0.1, scenario-format]
dependents:
  - [[entity_scenario]]
type: REQUIREMENT
layer: BUSINESS
---

# Scenario structure

## INTENT
Every scenario has the same top-level shape, and everything that varies by type has the same entry shape.

## THE RULE / LOGIC
Top-level fields: format (archgm/scenario), version (1), id (the folder name), title, seed, start, end, currency, briefing (shown to the player at start), gm_notes (never shown to the player), and the blocks catalogue {sizes[]}, architecture {boxes[] of {id, kind, label, size, params?}, lines[] of {from, to}}, customers {segments[] of {id, kind, label, initial_customers, price_per_month, utc_offset, activity, journey, satisfaction?, churn?, acquisition?, billing?}}, economy {starting_cash, overdraft, recurring_expenses[]}, availability {actions[], sizes{box: [size ids]}}, objectives[] of {kind, params?} and events[] of {id, kind, target, timing, params, expect}.
Typed entries: everything that varies by type has an id where it can be referenced, a kind (for a segment trait, a model) naming a registry entry, and that entry's parameters, inline (sizes, boxes, segment traits) or under params: (events, objectives). The parameters' schema is the registry entry's. A box's component parameters (boot_time, base_mem_mb, mem_per_inflight_mb, max_queue) are optional under params:, with the component's defaults.

## TECHNICAL INTERFACE
scenario.yaml; the scenario JSON Schema.

## EXPECTATION
A scenario missing a required field, or carrying an unknown one, fails the schema stage with the field's path.
