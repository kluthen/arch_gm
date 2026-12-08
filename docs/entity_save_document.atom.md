---
id: entity_save_document
status: DRAFT
type: ENTITY
layer: ARCHITECTURE
version: 0.1
priority: 2
tags: [v0.1, architecture, saves]
parents:
  - [[req_save_and_replay]]
  - [[rule_save_document_contents]]
human_name: The save document: its Go type
dependents: []
---

# The save document: its Go type

## INTENT
A save has one Go type and one JSON form, written the same way every time, so it diffs cleanly and a save written and read back is the same document, byte for byte.

## THE RULE / LOGIC
- save.Document's fields, in this order, which is the JSON's key order: format, the text archgm/save; version, 1; engine, the engine version that wrote it, read from internal/version; scenario, holding id, sha256 (64 lowercase hexadecimal digits) and document (the canonical scenario JSON, held as a raw JSON value, as written); tick, how far the game has been played; status, in_progress or ended; actions; checkpoints.
- An action holds tick, kind (restart, resize, alert_set, alert_delete, alert_ack), target (the box id, left out for the alert actions) and params (a JSON object, {} when empty; each value a raw JSON value, its keys written in byte order). Actions are in the order they were applied, so their ticks never decrease.
- A checkpoint holds tick and state, written sha256: then 64 lowercase hexadecimal digits; checkpoint ticks strictly increase and none is after the save's tick.
- Written as JSON indented by two spaces, keys in the type's order, HTML escaping off, with a final newline; an empty list is written [] and never null. A raw value is written compact, then indented with the rest, so reading a written save and writing it again gives the same bytes.
- What save checks is the document's own shape: format and version, status, the hash and state syntaxes, ticks not negative, actions' ticks in order, checkpoints increasing and not after tick, every action naming a kind and a params object. What the content means (the embedded scenario loading and hashing to its sha256, each action valid when applied, each checkpoint matching the replay) is the replay's to check, in the session.
- save.Schema() gives the document's JSON Schema (draft 2020-12), with scenario.document referring to the scenario schema by its file name, scenario-v1.schema.json. archgm schema save prints it, and it is committed as schema/save-v1.schema.json, regenerated with the other schemas.

## TECHNICAL INTERFACE
internal/save/document.go: Document, Scenario, Action, Checkpoint, the shape checks, Schema(). The save format: archgm/save, version 1. schema/save-v1.schema.json; archgm schema save.

## EXPECTATION
- A save round-trips byte for byte.
- A save validates against the committed save schema, and the committed schema is what archgm schema save prints.
- A save whose checkpoints are out of order, or whose status is neither in_progress nor ended, is refused.
