---
id: specification_sim_codec
status: DRAFT
version: 0.5
tags: [v0.5.2]
parents:
  - [[req_deterministic_simulation]]
dependents: []
layer: ARCHITECTURE
priority: 2
human_name: The codec package: one encoder and decoder for every section
type: SPECIFICATION
---

# The codec package: one encoder and decoder for every section

## INTENT
Every section of the saved state is written and read through one encoder and one decoder, so the bytes of the canonical encoding are fixed in one place and each subsystem owns only its own values.

## THE RULE / LOGIC
- Package internal/sim/codec holds the encoder and the decoder of the canonical encoding and nothing else: it holds no game state, has no owner in the ownership table, and imports nothing of the engine above it.
- The encoder appends to a byte buffer: an integer, a count or a length as an int64, little-endian; a float64 as its IEEE 754 bits, little-endian; a boolean or an enumeration as one byte; a string as its byte length then its bytes; a list as its length then its items. It hands back the bytes written.
- The decoder reads the same values from a byte slice and fails, once and for good, on the first short read, bad enumeration value, bad boolean, unreasonable count (checked against the bytes left), wrong magic or trailing bytes, so a later read returns a zero value and the error stays the first. It reports its error when asked at the end.
- A section's owner writes and reads its values through these two types, never through bytes of its own: a section writes no header, only its values, so several owners can write one section in turn without changing a byte.
- The encoding itself is unchanged by the move: the same state gives the same bytes.

## TECHNICAL INTERFACE
internal/sim/codec/codec.go: the encoder (integer, float, byte, boolean, string, and a way to take its bytes) and the decoder (integer, float, byte, enumeration checked against its count, boolean, count checked against the bytes left, string, magic, a failure that keeps the first error, an end check that refuses trailing bytes), with their exported names fixed when the package is built and recorded here then. internal/sim/encode.go and decode.go call it; the section owners call it from their own packages.

## EXPECTATION
- A state encoded before and after the move gives the same bytes, and the golden replays pass unchanged.
- The decoder refuses a short read, a boolean other than 0 or 1, an enumeration out of range, a count larger than the bytes left, a wrong magic and trailing bytes, each with the first error kept.
- The package imports nothing of the engine and holds no state.
