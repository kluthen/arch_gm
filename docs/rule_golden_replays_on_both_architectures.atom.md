---
id: rule_golden_replays_on_both_architectures
status: DRAFT
parents:
  - [[req_quality]]
human_name: Golden replays on amd64 and arm64
dependents: []
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, quality, determinism, replay]
---

# Golden replays on amd64 and arm64

## INTENT
Determinism across architectures is checked end to end, on real games.

## THE RULE / LOGIC
A golden replay holds a save (or a scenario plus a hand-written action log), its expected end-of-game result and its expected headless stream at a one-hour cadence, both in the omniscient view. The golden test replays each save and requires identical checkpoints, result and stream. The short set (synthetic saves of a few game days: saturation, out of memory, a bankruptcy, a resize, an alert that fires, resolves, is acknowledged and is deleted, a live game whose actions landed on arbitrary ticks) runs on every push on both architectures; the whole-game set (the first scenario played idle and played well) runs in the whole-game checks. Rewriting golden files is a model change, regenerated in the same commit and said in its message, and followed by a whole-game check.

## TECHNICAL INTERFACE
testdata/golden/<name>/ {game.save.json, result.json, stream.ndjson}; go test ./... -update-golden; make golden.

## EXPECTATION
The short golden set passes on amd64 and arm64 at every push.
