---
id: rule_save_document_contents
status: REVIEW
type: RULE
version: 0.1
priority: 2
human_name: What a save contains
tags: [v0.1, saves]
parents:
  - [[req_save_and_replay]]
dependents:
  - [[entity_save_document]]
layer: BUSINESS
---

# What a save contains

## INTENT
A save plays anywhere, diffs cleanly, and records exactly the game played.

## THE RULE / LOGIC
A save is a JSON document: format archgm/save, version 1, the engine version, the scenario {id, sha256, document (the canonical scenario JSON)}, tick (how far the game has been played), status (in_progress or ended), actions (the accepted player actions only, in order, each stamped with the tick it applied at, alert actions included; rejected actions changed nothing and are not recorded) and checkpoints (the state hash at the end of every game day, up to tick). The speed is not recorded. Because the scenario is embedded, a save plays even if the scenario file changes later, and the hash identifies the version played. It is pretty-printed with a stable key order, so it diffs cleanly in git.

## TECHNICAL INTERFACE
Save files (<game>.save.json); schema printed by archgm schema save.

## EXPECTATION
A save validates against the committed save schema and contains no rejected action and no speed.
