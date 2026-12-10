---
id: rule_seeded_random_streams
status: STABLE
layer: BUSINESS
version: 0.3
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
Every random draw derives from the scenario's seed, an integer in [0, 2^53). Each random source has a stream of its own, keyed by a stable name (event:<event-id> for a windowed event's tick, background:<event-id> for a background event's occurrences, renewal:<segment-id>:<account-id> for a contract account's renewal draws), so adding or removing a source never shifts another's draws. The engine never uses a shared or system random generator. The draws are a windowed event's tick and a background event's occurrences, made once at load, and each contract renewal's draw; the rest of the customer model uses no randomness.

## TECHNICAL INTERFACE
Scenario field seed. The generator and the key derivation are fixed by the engine and covered by fixed-vector tests.

## EXPECTATION
The same scenario and seed always draw the same ticks and the same renewals; adding an event leaves every other event's ticks and every renewal unchanged.
