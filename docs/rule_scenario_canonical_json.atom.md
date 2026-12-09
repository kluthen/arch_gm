---
id: rule_scenario_canonical_json
status: STABLE
type: RULE
priority: 2
dependents:
  - [[specification_scenario_canonical_json]]
layer: BUSINESS
version: 0.1
human_name: A scenario has one canonical JSON form
tags: [v0.1, scenario-format, loader]
parents:
  - [[req_scenario_contract]]
---

# A scenario has one canonical JSON form

## INTENT
A scenario has one identity, whatever its formatting.

## THE RULE / LOGIC
After loading, the engine works on a typed value. Its canonical JSON encoding (keys in schema order, defaults filled in, integers as JSON integers and every other number as a decimal string) is what saves embed and what the scenario hash (SHA-256) is taken over. A scenario can also be given as that JSON.

## TECHNICAL INTERFACE
The save's scenario.document and scenario.sha256.

## EXPECTATION
Loading the canonical form of a scenario gives the same scenario (load(canonical(s)) = s), checked by fuzzing.
