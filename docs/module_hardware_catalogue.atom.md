---
id: module_hardware_catalogue
status: DRAFT
parents:
  - [[req_hardware_catalogue]]
  - [[rule_failure_rate_presets]]
  - [[rule_published_model_never_changes_meaning]]
dependents: []
type: MODULE
layer: ARCHITECTURE
version: 0.4
priority: 2
human_name: The hardware catalogue package and its check
tags: [v0.4, architecture, hardware, catalogue]
---

# The hardware catalogue package and its check

## INTENT
One package reads, holds and checks the game master's part models, so every tool that reads scenarios sees the same catalogue and a model file is judged the same way everywhere.

## THE RULE / LOGIC
- internal/hardware holds the part model type, Model: the fields every model has (id, kind, label, price, lead_time, life, sources, assumption, provider, notes), its kind's own fields (a disk's capacity_gb, medium, ure_class and rebuild_mb_s; a line's class and repair clock; a UPS's runtime; a support contract's response clock), and its failure curves, one per preset (modern and harsh), each a list of bands from an age: afr for a part, per_year for an internet line, none for a contract.
- A Catalogue is the models read from a hardware directory, one file per model, the file name its id. Reading applies the catalogue's limits (at most 1,000 files, each at most 64 KiB) and the scenario reader's strict YAML rules, and checks every model.
- Checking a model takes its kind's fields, units and ranges from the part kinds registry, never from a list of its own, and refuses with its own message each fault: an unknown kind, a field its kind does not have or lacks, a value out of range, bands whose from does not start at 0 and increase, a number with neither a source nor an assumption. A model defined inline in a scenario is checked by the same function.
- archgm hardware check, a headless command, reads the catalogue, reports every invalid file, and lists for each model the scenarios under the scenarios root that name it, read through the reader's node tree only, so it applies no scenario semantics.
- A game being played or replayed never reads the catalogue: its scenario carries its models resolved.

## TECHNICAL INTERFACE
internal/hardware: model.go (Model, its kind fields, its curves and bands), catalogue.go (Catalogue, reading a directory), check.go (a model's check against its kind); internal/cli/hardware.go (archgm hardware check); hardware/<id>.yaml.

## EXPECTATION
- The ten starting model files load and pass the check.
- Each invalid fixture under internal/hardware/testdata fails with its own message.
- archgm hardware check lists, per model, the scenarios using it.
