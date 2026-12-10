---
id: req_scenario_structure
status: STABLE
priority: 1
human_name: Scenario structure
parents:
  - [[req_scenario_contract]]
version: 0.3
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
Top-level fields: format (archgm/scenario), version (1), id (the folder name), title, seed, start, end, currency, briefing (shown to the player at start), gm_notes (never shown to the player), and the blocks catalogue {sizes[]}, architecture {boxes[] of {id, kind, label, size, params?}, lines[] of {from, to}}, customers {segments[] of {id, kind, label, active?, then the fields and trait blocks its kind takes}, reputation?}, economy {starting_cash, overdraft, recurring_expenses[] of {id, label, amount, due?}}, availability {actions[], sizes{box: [size ids]}}, objectives[] of {kind, params?} and events[] of {id, kind, target?, timing, params, expect}.
A self_serve segment takes initial_customers, price_per_month, utc_offset and the trait blocks activity, journey, satisfaction?, churn?, acquisition?, billing? and signals?; a contract segment takes utc_offset, accounts[] and the trait blocks activity, journey, satisfaction?, renewal?, billing? and signals?. An event's target is required or refused by its kind.
Typed entries: everything that varies by type has an id where it can be referenced, a kind (for a segment trait, a model) naming a registry entry, and that entry's parameters, inline (sizes, boxes, segment traits) or under params: (events, objectives, an offer's effects). The parameters' schema is the registry entry's. A box's component parameters (boot_time, base_mem_mb, mem_per_inflight_mb, max_queue) are optional under params:, with the component's defaults.

## TECHNICAL INTERFACE
scenario.yaml; the scenario JSON Schema.

## EXPECTATION
A scenario missing a required field, or carrying an unknown one, fails the schema stage with the field's path.
