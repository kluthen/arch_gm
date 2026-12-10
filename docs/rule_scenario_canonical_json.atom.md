---
id: rule_scenario_canonical_json
status: STABLE
type: RULE
priority: 2
dependents:
  - [[rule_hardware_models_resolved_into_scenario]]
  - [[specification_scenario_canonical_json]]
  - [[specification_scenario_hardware_resolution]]
layer: BUSINESS
version: 0.4
human_name: A scenario has one canonical JSON form
tags: [v0.1, scenario-format, loader]
parents:
  - [[req_scenario_contract]]
---

# A scenario has one canonical JSON form

## INTENT
A scenario has one identity, whatever its formatting.

## THE RULE / LOGIC
After loading, the engine works on a typed value. Its canonical JSON encoding (keys in schema order, defaults filled in, integers as JSON integers and every other number as a decimal string) is what saves embed and what the scenario hash (SHA-256) is taken over. A field the format gained after scenarios could be written without it is written only when the scenario departs from its default (a segment's active: false, a signals trait other than none, a recurring expense's due other than first_of_month, the customers' reputation block when given; the hardware block, a box's site and hardware, and every site and hardware field, when the scenario has them or departs from their default; a size's or a model's shop mark when more or hidden (a mark given as shown reads as no mark, so it hashes as one left out) and its reason when given), and an objective's on or during only when given; so a scenario that uses none of them keeps its canonical form and its hash. The reason stands on its own: a scenario's identity (its hash, its validation report) does not move when the engine gains a feature the scenario does not use. The part models a scenario uses are written in full, resolved (the catalogue's data, then the scenario's overrides), so a save replays exactly the hardware it was played with, whatever the catalogue became, and the hash names that hardware. A scenario can also be given as that JSON.

## TECHNICAL INTERFACE
The save's scenario.document and scenario.sha256.

## EXPECTATION
Loading the canonical form of a scenario gives the same scenario (load(canonical(s)) = s), checked by fuzzing; a scenario that uses none of the fields the format gained later keeps the hash it had before them; a scenario's hash moves with a change to a part model it uses, and only then.
