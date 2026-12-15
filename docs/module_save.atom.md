---
id: module_save
status: STABLE
type: MODULE
layer: ARCHITECTURE
version: 0.1
priority: 2
human_name: save: strict reading and atomic writing of save files
tags: [v0.1, architecture, saves]
dependents: []
parents:
  - [[req_save_and_replay]]
  - [[rule_save_input_bounded]]
---

# save: strict reading and atomic writing of save files

## INTENT
Saves are read strictly and written atomically by one package that knows only documents and their files, so a hostile or corrupt save cannot exhaust or confuse the engine, an interrupted write never loses a game, and the save format never depends on the game that writes it.

## THE RULE / LOGIC
- internal/save holds the save document (entity_save_document) and the snapshot file (entity_snapshot_file): their types, their strict reading and their writing, and nothing else. It imports version, jsonschema and the standard library only; never session, sim, scenario, registry or anything above them. The golden replay tests live beside it as an external test package, which may import the session.
- Reading: a file's size is checked before it is read, at most 16 MiB (16 × 1024 × 1024 bytes), and the input is read through a limit one byte above it, so an input whose size is unknown beforehand is bounded too. Before any of it is used, the JSON is refused when it holds a field the document does not have (names match exactly, so a miscased key is unknown), a key given twice, a required field missing or null, a value of the wrong type, or anything after the document other than white space; then the document's shape is checked.
- Errors: a refused save's error wraps one of two sentinels: ErrTooLarge, or ErrInvalid through an *InvalidError carrying the JSON path and a message for people. A caller maps them to its own codes (too_large, invalid_request). A file or reader error wraps the operating system's error.
- Writing: the document's shape is checked and it is encoded in full first; it is then written, as a snapshot is, through the package's one atomic write: to a new temporary file in the target's directory, synced and closed, and renamed over the target. The directory itself is not synced after the rename. On any failure the temporary file is removed and the previous save is left as it was.

## TECHNICAL INTERFACE
internal/save/io.go: Read(io.Reader) (*Document, error), ReadFile(path), WriteFile(path, *Document) error, ErrTooLarge, ErrInvalid, InvalidError{Path, Message}, MaxSize. internal/save/document.go: Encode(*Document) ([]byte, error). internal/save/snapshot.go: the snapshot file (entity_snapshot_file) and writeAtomic, the atomic write WriteFile and WriteSnapshot share. internal/cli/schema.go lists save among the schemas archgm schema prints.

## EXPECTATION
- A save over 16 MiB, one with an unknown field, and one with trailing data are refused before any of it is used.
- A write interrupted before its rename leaves the previous save intact and no partial file in its place.
- internal/save imports no package above it.
