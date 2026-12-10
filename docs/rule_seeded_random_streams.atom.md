---
id: rule_seeded_random_streams
status: STABLE
layer: BUSINESS
version: 0.4
tags: [v0.1, determinism, randomness]
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[module_rng]]
  - [[rule_background_timing]]
  - [[specification_background_occurrences]]
  - [[specification_part_failure_draw]]
priority: 2
human_name: Seeded random streams per source
type: RULE
---

# Seeded random streams per source

## INTENT
Chance is reproducible, and adding a source of chance never changes the draws of another.

## THE RULE / LOGIC
Every random draw derives from the scenario's seed, an integer in [0, 2^53). Each random source has a stream of its own, keyed by a stable name (event:<event-id> for a windowed event's tick, background:<event-id> for a background event's occurrences, renewal:<segment-id>:<account-id> for a contract account's renewal draws, part:<part-id>:<generation> for a part's failure, rebuild:<box-id>:<n> for a rebuild's unrecoverable read error, power:<event-id>:<n> for a power cut's or a network outage's drawn duration), so adding or removing a source never shifts another's draws. The engine never uses a shared or system random generator. The draws are a windowed event's tick and a background event's occurrences, made once at load; each contract renewal's draw; each part's failure instant, once per generation (at the start, or when the part is swapped, installed or repaired); each rebuild's unrecoverable-read-error draw at its start; and each drawn duration of a power cut or a network outage. The rest of the customer model uses no randomness.

## TECHNICAL INTERFACE
Scenario field seed. The generator and the key derivation are fixed by the engine and covered by fixed-vector tests.

## EXPECTATION
The same scenario and seed always draw the same ticks, renewals, failures, rebuild outcomes and durations; adding an event or a part leaves every other source's draws unchanged.
