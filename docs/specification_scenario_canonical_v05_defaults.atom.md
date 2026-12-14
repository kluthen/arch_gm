---
id: specification_scenario_canonical_v05_defaults
status: REVIEW
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
tags: [v0.5,architecture,scenario-format,canonical,compatibility]
parents:
  - [[rule_more_boxes_changes_nothing_for_old_games]]
priority: 2
human_name: What v0.5 adds to the canonical JSON
---

# What v0.5 adds to the canonical JSON

## INTENT
Every field v0.5 adds is written in a scenario's canonical JSON only when the scenario departs from its default, so every earlier scenario keeps its text and its hash; the one exception is the rates of the hardware models a scenario names, which are resolved in full.

## THE RULE / LOGIC
- Left out at the default: a step's id (when equal to its box id), from (when it names the step before), mem_mb, io_ops (0), io_kb (16), writes_kb (0); a journey's requires; a size's iops and mb_s (3,000 and 125 for a server or database; 5,500 and 1,000 for an object storage size); an object storage box's latency_ms (20); a box's data; the architecture's third_parties and workloads when empty.
- Fields given are written in the order of their parameter specification, after the fields that existed, so an old scenario's key order is unchanged.
- A field a scenario writes at its default value, a step's from naming the step just before it and an id equal to its box id included, is read, held and written as absent: load(canonical(s)) = s still holds, and two files differing only by a written default hash alike.
- The format version stays 1; the schema gains the fields as optional.

## TECHNICAL INTERFACE
internal/scenario/canonical.go; internal/scenario/canonical_v05_test.go (the round trip and the defaults left out); internal/scenario/canonical_hardware_test.go (TestHashesUnchangedWithoutHardware: the unchanged hash of every committed scenario that names no hardware model).

## EXPECTATION
- Every committed scenario that names no disk, internet line or switch model keeps its canonical JSON and hash; one that names such a model carries the model's rates in full and its hash moves once, as the hardware rate fields' specification states.
- The six-box fixture round-trips its canonical JSON.
- A step written with from naming the step before it, and one with id equal to its box id, hash as the same scenario without them.
