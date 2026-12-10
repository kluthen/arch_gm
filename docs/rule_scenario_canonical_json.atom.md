---
id: rule_scenario_canonical_json
status: STABLE
type: RULE
priority: 2
dependents:
  - [[rule_hardware_models_resolved_into_scenario]]
  - [[specification_scenario_canonical_json]]
layer: BUSINESS
version: 0.3
human_name: A scenario has one canonical JSON form
tags: [v0.1, scenario-format, loader]
parents:
  - [[req_scenario_contract]]
---

# A scenario has one canonical JSON form

## INTENT
A scenario has one identity, whatever its formatting.

## THE RULE / LOGIC
After loading, the engine works on a typed value. Its canonical JSON encoding (keys in schema order, defaults filled in, integers as JSON integers and every other number as a decimal string) is what saves embed and what the scenario hash (SHA-256) is taken over. A field the format gained after scenarios could be written without it is written only when the scenario departs from its default (a segment's active: false, a signals trait other than none, a recurring expense's due other than first_of_month, the customers' reputation block when given), and an objective's on or during only when given; so a scenario that uses none of them keeps its canonical form and its hash. A scenario can also be given as that JSON.

## TECHNICAL INTERFACE
The save's scenario.document and scenario.sha256.

## EXPECTATION
Loading the canonical form of a scenario gives the same scenario (load(canonical(s)) = s), checked by fuzzing; a scenario that uses none of the fields the format gained later keeps the hash it had before them.
