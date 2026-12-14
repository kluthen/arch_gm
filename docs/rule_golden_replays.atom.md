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
version: 0.4
priority: 2
tags: [v0.1, quality, determinism, replay]
---

# Golden replays

## INTENT
Determinism is checked end to end, on real games.

## THE RULE / LOGIC
A golden replay holds a save (or a scenario plus a hand-written action log), its expected end-of-game result and its expected headless stream at a one-hour cadence, both in the omniscient view. The golden test replays each save and requires identical checkpoints, result and stream. The short set (synthetic saves of a few game days: saturation, out of memory, a bankruptcy, a resize, an alert that fires, resolves, is acknowledged and is deleted, a live game whose actions landed on arbitrary ticks; for the customer model in depth, several segments and journeys, a renewal each way, an offer accepted and one lapsed, a marketing push, a background event, anniversary billing and invoices with a bankruptcy between two 1sts; for sites and hardware, a degraded array and its rebuild with and without an unrecoverable read error, a power cut with and without a UPS, a switch failure, an internet line's repair ticket, travel and each doer, an order's delivery, and a shortage event) runs on every push; the whole-game set (the first scenario played idle and played well, and the reference solutions of the customer scenarios) runs in the whole-game checks. The golden files change in one of three ways, each in the change that causes it and said in its message:
- a model change, which may alter checkpoints, results and streams, and is followed by a whole-game check;
- fields added to what clients are shown, which is not a model change: every checkpoint stays identical, the result and stream files gain only the added fields, a test shows that with those fields removed they equal the files before, and no reference solution is re-recorded for it. The whole-game set's files are re-recorded the same way, by replaying its saves, at the release gate;
- a re-recording, a replacement or a removal of any golden recording or whole-game save when a change needs it, with its reason logged: until v1.0 no version owes compatibility to earlier saves.
Golden replays that still pass unchanged are kept as a cheap proof that a change did not touch the games they record, not as a constraint: a version that adds mechanics beside the old ones (sites and hardware among them) expects every earlier golden replay to reach its committed checkpoints, and a change that finds keeping them costly re-records them and says why. The scenarios behind them are not frozen either: when a version's new feature makes an old test scenario or committed scenario play differently or no longer fit, the scenario is upgraded (file changed, re-validated, its replays re-recorded), with the reason said and logged, rather than the engine bent to keep it.

## TECHNICAL INTERFACE
testdata/golden/<name>/ {game.save.json, result.json, stream.ndjson}; go test ./... -update-golden; make golden.

## EXPECTATION
The short golden set passes at every push. After a change that adds fields, every checkpoint is unchanged, and the re-recorded result and stream files, with the added fields removed, equal the files before. Every re-recorded, replaced or dropped golden recording or whole-game save has its reason in the change that did it, an upgrade of a scenario to a version's new feature included.
