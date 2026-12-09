---
id: rule_scenario_input_bounded
status: STABLE
priority: 2
tags: [v0.1, scenario-format, loader, guards]
parents:
  - [[req_scenario_contract]]
type: RULE
human_name: A scenario is bounded before it is parsed
dependents:
  - [[api_strict_yaml_reader]]
  - [[rule_scenario_size_limits]]
layer: BUSINESS
version: 0.1
---

# A scenario is bounded before it is parsed

## INTENT
A scenario is untrusted input (an LLM writes it, and an online version would take uploads), so it cannot exhaust the engine.

## THE RULE / LOGIC
A scenario file over 1 MiB is refused before parsing, and nesting deeper than 32 is refused. A scenario given as JSON is decoded with unknown fields refused and anything after the document rejected.

## TECHNICAL INTERFACE
The scenario loader.

## EXPECTATION
A file over 1 MiB, YAML nested past depth 32, and JSON with unknown fields or trailing data are each refused.
