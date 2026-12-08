---
id: entity_save_document
status: REVIEW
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
- An action holds tick, kind (the action's name: restart, resize, alert_set, alert_delete or alert_ack), target (the box id, left out for the alert actions) and params (a JSON object, {} when empty; each value a raw JSON value, its keys written in byte order). Actions are in the order they were applied, so their ticks never decrease.
- A checkpoint holds tick and state, written sha256: then 64 lowercase hexadecimal digits; checkpoint ticks strictly increase and none is after the save's tick.
- save.New(id, sha256, document) is the save of a game not yet played: this engine's version, the scenario embedded, in_progress at tick 0, no action and no checkpoint.
- Written as JSON indented by two spaces, keys in the type's order, HTML escaping off, with a final newline; an empty list is written [] and never null. A raw value is written compact, then indented with the rest, so reading a written save and writing it again gives the same bytes.
- What save checks is the document's own shape (Check): format and version; engine and scenario.id not empty; the scenario's sha256 syntax; scenario.document a JSON object; tick not negative; status; each action's tick not negative and not before the previous one, and its kind not empty; checkpoint ticks not negative, strictly increasing and not after tick, and their state syntax. Encode checks the shape before writing. What the content means (the embedded scenario loading and hashing to its sha256, each action's kind and parameters valid when applied, its tick against the save's tick, each checkpoint matching the replay) is the replay's to check, in the session.
- save.Schema() gives the document's JSON Schema (draft 2020-12), generated from the document's types, with scenario.document referring to the scenario schema by its file name, scenario-v1.schema.json. archgm schema save prints it, and it is committed as schema/save-v1.schema.json, regenerated with the other schemas.

## TECHNICAL INTERFACE
internal/save/document.go: Format and Version, Status with StatusInProgress and StatusEnded, Document, Scenario, Action, Checkpoint, New, Document.Check, Encode, Schema(). The save format: archgm/save, version 1. schema/save-v1.schema.json; archgm schema save (internal/cli/schema.go).

## EXPECTATION
- A save round-trips byte for byte.
- A save validates against the committed save schema, and the committed schema is what archgm schema save prints.
- A save whose checkpoints are out of order, or whose status is neither in_progress nor ended, is refused.
