---
id: specification_scenario_hardware_resolution
status: REVIEW
priority: 2
tags: [v0.4, architecture, hardware, scenario-format, loader]
type: SPECIFICATION
version: 0.4
human_name: A scenario's models resolved into its canonical JSON
parents:
  - [[req_sites]]
  - [[rule_hardware_models_resolved_into_scenario]]
  - [[rule_scenario_canonical_json]]
  - [[rule_scenario_hardware_models]]
dependents: []
layer: ARCHITECTURE
---

# A scenario's models resolved into its canonical JSON

## INTENT
A scenario's typed value, and so its canonical JSON and hash, holds the exact hardware it plays, independent of the catalogue it was resolved from.

## THE RULE / LOGIC
- At load, each entry of hardware.models with use is resolved against the catalogue given to the loader: the catalogue's model, then each field the entry overrides replacing that field. An entry without use is the model as written. Every resolved model, defaults filled in, is checked as a catalogue file is.
- The scenario's typed value holds the resolved models only, each under its id; nothing in it refers back to the catalogue. A model's shop mark is kept when more or hidden; a mark given as shown is read as no mark, shown being every model's default.
- The canonical JSON writes each resolved model in full, as an inline model (no use), so the canonical text loads without a catalogue and load(canonical(s)) = s holds as before; its hash therefore moves when, and only when, a model the scenario uses changes.
- Every field the format gains for sites and hardware is written only when the scenario has it or departs from its default: the hardware block when present, a box's site and hardware when given, a size's shop mark when more or hidden and its reason when given, a model's shop mark when more or hidden, a site's sensors when it names any. A scenario without them keeps its canonical bytes and its hash.
- A site's sensors (the hardware sensors that cover it, by registry name) are held in the typed value in file order, none by default, and checked against the sensor registry's hardware sensors as an event's kind is against its registry: a name that is not a hardware sensor, or a repeat, is refused. The canonical JSON writes them after the site's spares, in file order, and leaves them out when none are given or the list is empty; the scenario schema's enum is generated from the same registry.

## TECHNICAL INTERFACE
internal/scenario/hardware.go (the block's types, decoding and resolution), internal/scenario/hardware_semantics.go (a site's sensors checked against the registry), internal/scenario/canonical.go (the resolved models and the v0.4 fields), internal/scenario/decode.go (Load and LoadFile with the catalogue); internal/scenario/canonical_hardware_test.go.

## EXPECTATION
- A scenario's canonical JSON holds its models resolved, and loads back to the same value with no catalogue.
- Changing a catalogue model the scenario does not use leaves its hash unchanged; changing one it uses moves it.
- Every scenario without a hardware block keeps its canonical JSON and hash.
- A site naming hardware_health keeps it through the canonical JSON and back; a site naming an unknown sensor, host_metrics_basic or one sensor twice is refused.
