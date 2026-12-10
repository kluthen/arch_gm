---
id: module_rng
status: STABLE
version: 0.4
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
- A stream is keyed by a stable string (event:<event-id> for a windowed event's draw, background:<event-id> for a background event's occurrences, renewal:<segment-id>:<account-id> for a contract account's renewal draws, part:<part-id>:<generation> for a part's failure draw, the generation in decimal, power:<event-id>:<n> for a power cut's or a network outage's drawn duration, n the firing's occurrence counted from 1). Its state is the first four outputs of SplitMix64 seeded with the scenario seed XOR FNV-1a-64 of the key, so adding or removing a stream never shifts another's draws.
- Bounded integers are drawn with Lemire's multiply-and-reject method.
- A uniform float64 in [0, 1) is the top 53 bits of the next output times 2^-53, so every draw is an exact multiple of 2^-53.

## TECHNICAL INTERFACE
internal/rng: a stream built from (seed, key); its next 64-bit output; a bounded integer draw; a uniform float64 in [0, 1) (Float64).

## EXPECTATION
- xoshiro256**, SplitMix64 and the stream derivation match their fixed vectors.
- A bounded draw always falls within its bounds and matches its fixed vectors.
