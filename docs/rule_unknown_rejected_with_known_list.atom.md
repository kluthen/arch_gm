---
id: rule_unknown_rejected_with_known_list
status: STABLE
dependents:
  - [[module_registry]]
priority: 2
human_name: Anything unknown is rejected with what is known
type: RULE
layer: BUSINESS
version: 0.1
tags: [v0.1, scenario-format, versioning]
parents:
  - [[req_scenario_contract]]
---

# Anything unknown is rejected with what is known

## INTENT
A scenario written for a newer engine fails loudly and helpfully on an older one.

## THE RULE / LOGIC
An unknown kind, model, field or reference is rejected, and the rejection lists what this engine knows.

## TECHNICAL INTERFACE
Validator findings at the schema and reference stages.

## EXPECTATION
A scenario naming an unknown event kind is rejected with the list of known event kinds.
