---
id: req_generated_references
status: REVIEW
dependents:
  - [[rule_player_reference_names_no_scenario]]
  - [[specification_generated_references_layout]]
type: REQUIREMENT
version: 0.1
human_name: Agent references generated from the registries
parents:
  - [[req_scenario_authoring]]
layer: BUSINESS
priority: 1
tags: [v0.1, authoring, references]
---

# Agent references generated from the registries

## INTENT
A new registry entry cannot ship without its line in both agents' references, and a skill can never describe an entry the engine no longer has.

## THE RULE / LOGIC
From each registry entry's documentation the engine generates:
- the game master's catalogue (catalog.md in the scenario-catalog skill, by archgm catalog --audience gm --format md): every entry, its parameters, units, ranges, defaults and game master guidance;
- the player reference (reference.md in the player-cli skill, by archgm catalog --audience player --format md, plus the command line's player help): the commands, actions, observables, alert rules and their states, the wait, notices; no event kinds and no engine internals;
- the JSON Schemas (archgm schema).
make generate rewrites them; CI regenerates them and fails on any difference. Generated files are never edited by hand. The hand-written parts of the skills (procedures, stance) are reviewed with each version.

## TECHNICAL INTERFACE
archgm catalog --audience gm|player --format md|json; make generate.

## EXPECTATION
make generate leaves the tree unchanged; every registry entry appears in the references its audience reads.
