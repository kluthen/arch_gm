---
id: req_scenario_contract
status: STABLE
type: REQUIREMENT
layer: BUSINESS
version: 0.1
human_name: The scenario contract
tags: [v0.1, scenario-format]
parents: []
priority: 1
dependents:
  - [[req_scenario_structure]]
  - [[req_scenario_values]]
  - [[req_validator]]
  - [[rule_incompatible_change_means_new_entry]]
  - [[rule_old_scenarios_play_unchanged]]
  - [[rule_registry_entry_contract]]
  - [[rule_scenario_canonical_json]]
  - [[rule_scenario_folder_layout]]
  - [[rule_scenario_format_version]]
  - [[rule_scenario_input_bounded]]
  - [[rule_scenario_schema_generated]]
  - [[rule_scenario_size_limits]]
  - [[rule_scenario_yaml_strict_subset]]
  - [[rule_segment_traits_are_models]]
  - [[rule_supported_topology]]
  - [[rule_unknown_rejected_with_known_list]]
---

# The scenario contract

## INTENT
The scenario file is the only contract between the game master and the engine. An author describes a lesson as data, not code; the file is self-contained, versioned and typed by extensible registries, and anything unknown is rejected loudly, so an older engine never silently misreads a newer scenario.

## THE RULE / LOGIC
- A scenario is self-contained: seed, company, customers, architecture, catalogue, economy, availability, objectives and events. A game is that file plus the player's action log.
- It is authored in YAML, one file per scenario, chosen because an LLM writes it and a human reviews it (multi-line text, comments, little punctuation); it can also be given as its canonical JSON.
- Every type it can name is an entry in a registry; the schema and the agents' references are generated from the registries.
- It carries a format name and version, and the engine rejects what it does not know.

## TECHNICAL INTERFACE
scenarios/<id>/scenario.yaml; the JSON Schema committed at schema/scenario-v1.schema.json; archgm validate.

## EXPECTATION
A valid scenario loads to the same typed value from its YAML and from its canonical JSON; anything unknown is rejected with the list of what the engine knows.
