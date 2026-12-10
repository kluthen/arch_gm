---
id: rule_golden_replays
status: STABLE
parents:
  - [[req_quality]]
human_name: Golden replays
dependents:
  - [[rule_state_encoded_only_when_present]]
  - [[specification_golden_layout]]
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, quality, determinism, replay]
---

# Golden replays

## INTENT
Determinism is checked end to end, on real games.

## THE RULE / LOGIC
A golden replay holds a save (or a scenario plus a hand-written action log), its expected end-of-game result and its expected headless stream at a one-hour cadence, both in the omniscient view. The golden test replays each save and requires identical checkpoints, result and stream. The short set (synthetic saves of a few game days: saturation, out of memory, a bankruptcy, a resize, an alert that fires, resolves, is acknowledged and is deleted, a live game whose actions landed on arbitrary ticks; and, for the customer model in depth, several segments and journeys, a renewal each way, an offer accepted and one lapsed, a marketing push, a background event, anniversary billing and invoices with a bankruptcy between two 1sts) runs on every push; the whole-game set (the first scenario played idle and played well, and the reference solutions of the customer scenarios) runs in the whole-game checks. The golden files change in one of two ways, each re-recorded in the change that causes it and said in its message:
- a model change, which may alter checkpoints, results and streams, and is followed by a whole-game check;
- fields added to what clients are shown, which is not a model change: every checkpoint stays identical, the result and stream files gain only the added fields, a test shows that with those fields removed they equal the files before, and no reference solution is re-recorded for it. The whole-game set's files are re-recorded the same way, by replaying its saves, at the release gate.
Through the UI version (v0.2), which changes no model, every checkpoint stays identical; a change that alters one is a defect. Through the customer model in depth (v0.3), which adds models beside the old ones without changing them, every golden replay and whole-game save recorded before it replays to its committed checkpoints, unchanged; regenerating them is a ruling for the owner, never a chunk's choice, and then the end states (customers, cash, ledger, result) must still be shown identical.

## TECHNICAL INTERFACE
testdata/golden/<name>/ {game.save.json, result.json, stream.ndjson}; go test ./... -update-golden; make golden.

## EXPECTATION
The short golden set passes at every push. After a change that adds fields, every checkpoint is unchanged, and the re-recorded result and stream files, with the added fields removed, equal the files before. The golden replays and whole-game saves of v0.1 and v0.2 reach their committed checkpoints under v0.3.
