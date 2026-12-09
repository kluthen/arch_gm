---
id: rule_scenario_schema_generated
status: REVIEW
dependents: []
type: RULE
layer: BUSINESS
version: 0.1
parents:
  - [[req_scenario_contract]]
priority: 2
human_name: The scenario schema is generated from the engine
tags: [v0.1, scenario-format, schema]
---

# The scenario schema is generated from the engine

## INTENT
Editors and the game master work from a schema that can never drift from the engine.

## THE RULE / LOGIC
The schema is defined by the engine's own types and each registry entry's parameter specification, which are the authority. archgm schema emits a JSON Schema (draft 2020-12) from them, committed at schema/scenario-v1.schema.json; CI fails if the committed file differs from the generated one.

## TECHNICAL INTERFACE
archgm schema scenario; schema/scenario-v1.schema.json.

## EXPECTATION
Regenerating the schema leaves the committed file unchanged.
