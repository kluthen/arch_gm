---
id: module_registry
status: STABLE
layer: ARCHITECTURE
version: 0.4
priority: 2
parents:
  - [[rule_incompatible_change_means_new_entry]]
  - [[rule_registry_entry_contract]]
  - [[rule_unknown_rejected_with_known_list]]
type: MODULE
human_name: The registry framework
tags: [v0.1, architecture, scenario-format, registries]
dependents: []
---

# The registry framework

## INTENT
Every type a scenario can name lives in one place, with its parameters and documentation, so the schema and the agents' references are generated from it and an unknown name is refused helpfully.

## THE RULE / LOGIC
- Sixteen registries, each a typed list of entries: components, segment kinds, segment trait models, actions, event kinds, event timings, objectives, sensors, notice kinds, ledger entry kinds, offer effects, part kinds, array levels, site kinds, supplier kinds (specification_hardware_kind_registries), workload drivers (specification_scenario_workloads). Each registry has a Go interface that its entries' implementations satisfy (api_registry_entry_interfaces).
- An entry carries: a name, unique in its registry; a parameter specification (entity_parameter_specification); its implementation, behind the registry's interface; and its documentation fields: a one-line summary, what it teaches, the game master's guidance (when to use it, typical values), and what a player sees of it. An action's entry also carries its words, how a listing entry names it before its target's label ("Rebuild array of", "Accept offer:"), with words of its own for a target kind where they differ (install_part's "Install a part at" on a site, "Install a part in" on a box).
- A registry keeps its entries' registration order and lists them in it; that is the order the game master's catalogue gives them in.
- A completeness check, which any test can run over every registered entry, fails on an entry missing its name, its parameter specification, its implementation or any documentation field, on an action without words or with words holding an underscore, and on a trait model that does not implement its trait's interface; on a segment kind's own default for a trait model's parameter that names a model the trait does not accept or a parameter the model lacks, is given twice, or is outside the parameter's range; and on an objective kind whose modes do not fit (on and during with a default on or during, or a fixed whole_game, renewal or push) or that declares on or during among its own parameters.
- A lookup by name returns the entry, or an error naming the registry and the unknown name and listing every name the registry knows, in the form: unknown <what> "<name>"; this engine knows: <names>.
- A name is never reused with another meaning: an incompatible change is a new entry with a new name beside the old one.
- The registries are the one source from which the scenario schema, the game master's catalogue and the player reference are generated. The framework holds no entries itself; the entries live in the content package.

## TECHNICAL INTERFACE
internal/registry: the registry and entry types, the parameter specification, the documentation fields, the completeness check, lookup by name, the listing in registration order (Registered) (registry.go, params.go, docs.go); the registries' interfaces, the value types they exchange and the game surface entries reach (engine.go); the catalogue's registry sections and their Markdown (catalog.go).

## EXPECTATION
- An unknown name is refused with the list of known ones.
- An entry missing any documentation field fails the completeness check.
- A trait model registered for a trait without that trait's interface fails the completeness check.
- An action without words, or whose words hold an underscore, fails the completeness check.
