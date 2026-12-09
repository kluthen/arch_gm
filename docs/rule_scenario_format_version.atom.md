---
id: rule_scenario_format_version
status: STABLE
parents:
  - [[req_scenario_contract]]
dependents: []
human_name: Scenario format version
tags: [v0.1, scenario-format, versioning]
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
---

# Scenario format version

## INTENT
An engine never guesses at a scenario written for another format.

## THE RULE / LOGIC
Every scenario file starts with format: archgm/scenario and version: 1. The version changes only on an incompatible change: a field renamed, removed, or given another meaning. Additions do not change it: a new registry entry, a new optional field or block. An engine accepts the versions it knows and rejects any other loudly ("scenario format version 2 is newer than this engine (archgm 0.1.0) supports (1)").

## TECHNICAL INTERFACE
Scenario fields format and version.

## EXPECTATION
A scenario with version 2, or another format name, is rejected naming the versions this engine supports.
