---
id: specification_state_optional_sections
status: REVIEW
dependents: []
version: 0.4
priority: 2
human_name: Optional sections of the state encoding
tags: [v0.3, determinism, replay, compatibility, state-encoding]
parents:
  - [[rule_state_encoded_only_when_present]]
type: SPECIFICATION
layer: ARCHITECTURE
---

# Optional sections of the state encoding

## INTENT
State that only some scenarios have is added to the encoding without changing a byte of the encoding of a game that does not have it. This is kept on its merits: an earlier save or golden replay that still reaches its checkpoints is a cheap proof the new state did not touch it. It is not owed to earlier saves: until v1.0 a change that finds it costly may re-record or replace them, with its reason logged.

## THE RULE / LOGIC
- The encoding keeps its header, its encoding version (1) and its ten sections, unchanged in content and order. State that only some scenarios have is written in optional sections.
- Presence is a property of the scenario, never of the bytes: each optional section has a presence condition read from the checked scenario alone (for example, the daily batch's: an anniversary or contract_invoice segment, or a last_working_day expense line), evaluated once when the game is built and fixed for the whole game. No marker, flag byte or count records in the encoding whether a section is present.
- The present sections follow section 10, in one fixed registration order; an absent section writes nothing. A game whose scenario has no optional section therefore encodes to exactly the bytes it did before, and keeps its state hash and checkpoints.
- Decoding evaluates the same conditions on the same scenario and reads exactly the present sections, in the same order, under the encoding's existing checks: every value in its range, nothing left over, the state re-encoding to the same bytes.
- A later change adds its state by registering one optional section, at the end of the registration order: its name, its presence condition, how it is encoded and how it is decoded. Inside a section the encoding's primitives and rules apply as everywhere (little-endian int64, a float64's bits, one byte for a boolean or an enumeration, length-prefixed strings and lists whose length the play can change, no prefix for counts the scenario fixes).
- A snapshot carries the encoding as before, optional sections included, and restores through the same decoder.

## TECHNICAL INTERFACE
internal/sim/encode.go and internal/sim/decode.go: the registration list of optional sections, each with its presence condition, encoder and decoder, shared by every v0.3 change that adds state; internal/sim/state.go; internal/session/snapshot.go.

## EXPECTATION
- A game whose scenario has no optional section encodes byte for byte as before; the golden replays reach their committed checkpoints, unless a logged re-recording replaced them.
- A game with an optional section present encodes it after section 10, and restores from that encoding, directly and through a snapshot, to a state that re-encodes to the same bytes.
- An encoding whose present optional section is truncated, or followed by other bytes, is refused.
