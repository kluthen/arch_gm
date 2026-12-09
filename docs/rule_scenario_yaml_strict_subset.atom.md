---
id: rule_scenario_yaml_strict_subset
status: STABLE
type: RULE
priority: 2
tags: [v0.1, scenario-format, loader]
layer: BUSINESS
version: 0.1
human_name: Scenarios use a strict subset of YAML
parents:
  - [[req_scenario_contract]]
dependents:
  - [[api_strict_yaml_reader]]
  - [[entity_scenario_finding]]
---

# Scenarios use a strict subset of YAML

## INTENT
A scenario means exactly what it says: none of YAML's surprising features can change its reading.

## THE RULE / LOGIC
The loader reads the YAML node tree and rejects anchors, aliases, merge keys, explicit tags, duplicate keys and multi-document files before decoding; decoding rejects unknown fields. Every rejection names the line and the path (events[1].timing.window.to).

## TECHNICAL INTERFACE
The scenario loader, behind archgm validate and every command that loads a scenario.

## EXPECTATION
A fixture for each forbidden feature is rejected with its line and path.
