---
id: module_rng
status: STABLE
version: 0.1
human_name: rng: the generator and its keyed streams
tags: [v0.1, architecture, determinism, randomness]
parents:
  - [[rule_seeded_random_streams]]
type: MODULE
layer: ARCHITECTURE
priority: 2
dependents: []
---

# rng: the generator and its keyed streams

## INTENT
Every random draw in the engine comes from one generator implemented in the repository, through streams that are independent by construction.

## THE RULE / LOGIC
- The generator is xoshiro256**, implemented in the repository; the engine never uses math/rand or any system random source.
- A stream is keyed by a stable string (event:<event-id> for an event's timing draw). Its state is the first four outputs of SplitMix64 seeded with the scenario seed XOR FNV-1a-64 of the key, so adding or removing a stream never shifts another's draws.
- Bounded integers are drawn with Lemire's multiply-and-reject method.

## TECHNICAL INTERFACE
internal/rng: a stream built from (seed, key); its next 64-bit output; a bounded integer draw.

## EXPECTATION
- xoshiro256**, SplitMix64 and the stream derivation match their fixed vectors.
- A bounded draw always falls within its bounds and matches its fixed vectors.
