---
id: rule_seeded_random_streams
status: STABLE
layer: BUSINESS
version: 0.1
tags: [v0.1, determinism, randomness]
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[module_rng]]
  - [[rule_background_timing]]
  - [[specification_background_occurrences]]
priority: 2
human_name: Seeded random streams per source
type: RULE
---

# Seeded random streams per source

## INTENT
Chance is reproducible, and adding a source of chance never changes the draws of another.

## THE RULE / LOGIC
Every random draw derives from the scenario's seed, an integer in [0, 2^53). Each random source has a stream of its own, keyed by a stable name (an event's timing draw uses the key event:<event-id>), so adding or removing a source never shifts another's draws. The engine never uses a shared or system random generator. Currently the only draw is a windowed event's tick, made once at load; the customer model uses no randomness.

## TECHNICAL INTERFACE
Scenario field seed. The generator and the key derivation are fixed by the engine and covered by fixed-vector tests.

## EXPECTATION
The same scenario and seed always draw the same ticks; adding an event leaves every other windowed event's tick unchanged.
