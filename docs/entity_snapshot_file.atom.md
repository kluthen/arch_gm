---
id: entity_snapshot_file
status: STABLE
type: ENTITY
human_name: The snapshot file: its fields and encoding
dependents: []
layer: ARCHITECTURE
version: 0.1
priority: 2
tags: [v0.1, architecture, saves, snapshots]
parents:
  - [[rule_snapshot_is_a_load_cache]]
---

# The snapshot file: its fields and encoding

## INTENT
A snapshot is one small binary file beside its save, read strictly and written atomically, so a corrupt or foreign one is always detected and refused, and an interrupted write never leaves a half-written one in place.

## THE RULE / LOGIC
- internal/save/snapshot.go holds the snapshot file: its type, its strict reading and its atomic writing. save knows its recorded fields and treats the payload as opaque bytes; what the payload holds is the session's (specification_snapshot_validity). save still imports version, jsonschema and the standard library only.
- save.Snapshot's fields: Engine, the engine version that wrote it; Scenario, the scenario's sha256 as the save writes it; Tick, the daily checkpoint's tick; Actions, the number of the save's actions stamped before Tick; ActionsHash, the hash of those actions; Payload, the session state.
- save.ActionsHash(actions []Action) string: sha256: then 64 lowercase hexadecimal digits, the SHA-256 of the actions written as one compact JSON array, each action as the save writes it (its keys in the save's order, its params' keys in byte order).
- The encoding, binary, little-endian: the bytes archgm-snapshot with no length prefix; the snapshot format version, 1, as an int64; Engine, Scenario and ActionsHash each as an int64 byte length then their UTF-8 bytes; Tick and Actions as int64; the payload as an int64 byte length then its bytes; then the 32 bytes of the SHA-256 of everything before them.
- Reading (ReadSnapshot): the size is checked first against MaxSnapshotSize, then read through a limit one byte above it; refused, wrapping ErrInvalid or ErrTooLarge, are a wrong header, another format version, a length running past the end, a checksum that differs, and anything after the checksum. A refused snapshot is a cache miss for its caller, never a game error.
- Writing (WriteSnapshot): encoded in full first, then written to a new temporary file in the target's directory, synced, closed and renamed over the target, the temporary file removed on any failure, as save.WriteFile does.
- The size is checked when the file is written too: a snapshot over MaxSnapshotSize (64 MiB; a variable only tests change) is written all the same, never refused, and WriteSnapshot then returns an error wrapping ErrTooLarge, a report and not a failed write. Both writers warn of it and go on: the live server logs a warning, an author command prints one on stderr and exits as it would without it. The next load ignores the file and replays the save.
- SnapshotPath(savePath) is the save's path with .snap added (game.json.snap). The file is git-ignored and never handed to a player.

## TECHNICAL INTERFACE
internal/save/snapshot.go: Snapshot, SnapshotVersion, MaxSnapshotSize, ReadSnapshot(path), WriteSnapshot(path, *Snapshot), SnapshotPath, ActionsHash. <save>.snap beside each save.

## EXPECTATION
- A snapshot written and read back gives the same fields and payload.
- A snapshot with a byte changed, truncated, with trailing data, or of another format version is refused.
- A write interrupted before its rename leaves the previous snapshot intact.
- A snapshot over the size limit is on disk after its write and reported; the next load ignores it and replays the save.
