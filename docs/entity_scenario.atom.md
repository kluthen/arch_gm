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
version: 0.5
priority: 2
---

# The scenario Go value

## INTENT
After loading, the engine works on one typed Go value per scenario, never on the file's text or YAML nodes, so every later reader (the validator, the simulation, the save) sees each field with its one exact reading.

## THE RULE / LOGIC
- The type follows the scenario's structure field for field, in the file's order: format, version, id, title, seed, start, end, currency, briefing, gm_notes, then the blocks catalogue, hardware, architecture (boxes, lines, third parties, workloads), customers, economy, availability, objectives and events. The hardware block is absent (nil) when the file has none.
- Every value is held in its engine type: identifiers, enum words and text as strings; integers as int64 (the seed within [0, 2^53)); decimals as float64, read once from their exact text; money as money.Amount (micro-units); durations as time.Duration; instants as time.Time in UTC; a period ({from, to}, an objective's during) as its two instants; a duration range (a duration, or {from, to} drawn per occurrence) as a registry.DurationRange, a single duration's two ends equal; a segment's UTC offset as whole minutes (an int). An opportunity event's effects are held in its parameter block as a list of registry.EffectValue (kind and checked fields), an effect's account or expense line as a block, its objective as a registry.ObjectiveValue whose on and during may hold offsets from the acceptance until the game resolves them; Scenario.OfferEffects visits every offer's effects in file order.
- A typed entry (a box, a segment, a segment trait's model, an objective, an event) holds its id where it has one, its registry name (kind, or model for a segment trait) and its parameter block as checked against that entry's parameter specification, every default filled in. An optional segment trait the file omits holds the segment kind's default model with its defaults. A segment also holds whether it is active, true unless the file declares active: false. A contract segment's accounts are a list of blocks in its parameter block, in file order.
- An objective holds its parameter block as written, on and during included beside its kind's own, and its mode, resolved by stage 3 from them and the kind's default: on at an instant (the end by default); during over [from, to) (the whole game, [start, end), by default; customers_lost_at_most's on: T held as during [start, T)); or the kind's fixed mode, whole_game, renewal or push (over the marketing push its push parameter names, from the push's start to its end). It also holds whether its kind counts over its period (Counts: the kind's entry is a registry.ObjectiveCounter), read from the registry at load, so the engine never names a counting kind.
- Whether the scenario has day-level cash is read from it: an anniversary or contract_invoice segment, or a last_working_day expense line.
- The customers block holds the company's reputation block, customers.reputation, checked against its parameter specification with every default filled in, or none when the file omits it, which plays as its defaults.
- An event holds its target as a string, a box's, a segment's, a part's or a site's id by its kind, empty for a kind without target, and its expect as one of the values its kind accepts.
- The hardware block holds its preset, its disclosure keys, where the player is (player_at), its models and its sites. Its models are held resolved (specification_scenario_hardware_resolution): each a full part model under its id, with the shop's mark (more or hidden; empty when not given or given as shown, the default) and reason when given, nothing in it referring back to the catalogue. A site holds its id, kind, label, UTC offset (whole minutes), business hours, travel time and cost, remote hands' and a contractor's cost when it has them, its landlord (a shared site's, its default filled in), its parts (switches, lines, UPS; each an id, a model and the instant it was installed, the start by default), its spares (per model, a count, in model id order) and its sensors (the hardware sensors' registry names, in file order; none by default).
- A box holds its site, empty for a box rented in the cloud, and with a site its hardware: its array (a level and its disks, each a part), its power supplies (parts), its support contract's model (empty for none) and its reinstall time. A database box holds the data it declares (its id and size in GB at the start), none when it declares none.
- A journey's steps are held as a call tree in file order: each step with its id (the box id when the file gives none), the index of the step that calls it (the step just before when the file gives no from; none for the first), its box, its CPU per call, its calls per request, and its costs (memory held in flight and whether it gave one, disk operations per call, KB per operation, KB written per admitted call), every default filled in. A journey holds the index of the journey it requires among its segment's journeys, none when it requires none. A third party holds its id and label. A workload holds its id and label, its steps as a call tree checked against the step's parameter specification, its driver (the driver's kind and its parameter block, defaults filled in) and its source (a third party's id, empty for internal traffic); the architecture's third parties and workloads are empty when the file has none.
- A size also holds its disk rates (iops and mb_s, its component's defaults filled in) and, for an object storage size, its price per GB-month (0 for another).
- A size and an event's timing are fixed shapes: a size holds its id, its for, its vCPUs, RAM in MB, disk in GB and monthly price, and the shop's mark (empty when not given or given as shown) and its reason (empty when not given); a timing holds its key (at, window, background or when), its instant for at or its window for window, its parameter block for background (mean_interval, from, to, max) and when (observable, op, value, for), every default filled in, and, with when, its delay (0 by default). A size's for (server, database or object_storage) is checked against the component registry, and a timing's key against the event-timings registry. TimingInputOf gives what an event's timing sets its ticks from: the scenario's seed and span, the event's id, the timing's instants and its block.
- What the file writes as a map with free keys (availability.sizes, box to size ids) is held as a list ordered by key, never as a Go map, so nothing that walks the value depends on map order.
- The value is built only by the loader, from the strict YAML reader's node tree or from the scenario's canonical JSON: a file that fails stages 1 to 3 of validation gives findings (entity_scenario_finding), never a partial value.

## TECHNICAL INTERFACE
internal/scenario/types.go (the Scenario type and its parts), hardware.go (the hardware block's and a box's hardware types and their decoding), values.go (the value syntaxes' reading, their canonical texts being registry/text.go's: MoneyText, DurationText, InstantText and DecimalText; and WorkloadDrivers, the workload drivers' parameter specifications by kind: a name-to-specification map of the scenario package, not yet registry entries), decode.go (node tree or JSON to Scenario, unknown fields refused), semantics.go (stage 3). The loader's entry point is Load(reg, data, Input{JSON, Folder, Hardware}): the registry set, the file's bytes, whether they are JSON rather than YAML, the folder's name when the file is read as a folder's scenario.yaml, and the hardware catalogue the models with use are resolved against (nil for none). It returns the Scenario or the findings. LoadFile(reg, cat, path) reads a path, its models resolved against cat, as JSON when its name ends in .json, and as a folder's scenario when it is named scenario.yaml.

## EXPECTATION
- The structure's example scenario loads, from its YAML and from its canonical JSON, to equal values.
- A missing required field, an unknown field and a value outside its syntax or range each give a finding, and no value.
