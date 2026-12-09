---
id: entity_scenario
status: STABLE
tags: [v0.1, architecture, scenario-format, loader]
human_name: The scenario Go value
parents:
  - [[req_scenario_structure]]
  - [[req_scenario_values]]
dependents: []
type: ENTITY
layer: ARCHITECTURE
version: 0.1
priority: 2
---

# The scenario Go value

## INTENT
After loading, the engine works on one typed Go value per scenario, never on the file's text or YAML nodes, so every later reader (the validator, the simulation, the save) sees each field with its one exact reading.

## THE RULE / LOGIC
- The type follows the scenario's structure field for field, in the file's order: format, version, id, title, seed, start, end, currency, briefing, gm_notes, then the blocks catalogue, architecture, customers, economy, availability, objectives and events.
- Every value is held in its engine type: identifiers, enum words and text as strings; integers as int64 (the seed within [0, 2^53)); decimals as float64, read once from their exact text; money as money.Amount (micro-units); durations as time.Duration; instants as time.Time in UTC; a segment's UTC offset as whole minutes (an int).
- A typed entry (a box, a segment, a segment trait's model, an objective, an event) holds its id where it has one, its registry name (kind, or model for a segment trait) and its parameter block as checked against that entry's parameter specification, every default filled in. An optional segment trait the file omits holds the segment kind's default model with its defaults.
- A size and an event's timing are fixed shapes, not parameter blocks: a size holds its id, its for, its vCPUs, RAM in MB, disk in GB and monthly price; a timing holds its key (at or window) and its instant or window. A size's for is checked against the component registry, and a timing's key against the event-timings registry.
- What the file writes as a map with free keys (availability.sizes, box to size ids) is held as a list ordered by key, never as a Go map, so nothing that walks the value depends on map order.
- The value is built only by the loader, from the strict YAML reader's node tree or from the scenario's canonical JSON: a file that fails stages 1 to 3 of validation gives findings (entity_scenario_finding), never a partial value.

## TECHNICAL INTERFACE
internal/scenario/types.go (the Scenario type and its parts), values.go (the value syntaxes), decode.go (node tree or JSON to Scenario, unknown fields refused), semantics.go (stage 3). The loader's entry point is Load(reg, data, Input{JSON, Folder}): the registry set, the file's bytes, whether they are JSON rather than YAML, and the folder's name when the file is read as a folder's scenario.yaml. It returns the Scenario or the findings. LoadFile reads a path, as JSON when its name ends in .json, and as a folder's scenario when it is named scenario.yaml.

## EXPECTATION
- The structure's example scenario loads, from its YAML and from its canonical JSON, to equal values.
- A missing required field, an unknown field and a value outside its syntax or range each give a finding, and no value.
