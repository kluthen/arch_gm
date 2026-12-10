---
id: specification_golden_layout
status: STABLE
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
human_name: The golden replays' layout and harness
tags: [v0.1, architecture, replay, quality]
dependents: []
version: 0.1
parents:
  - [[rule_golden_replays]]
---

# The golden replays' layout and harness

## INTENT
Every push replays a few short real games end to end, and a model change shows up as a diff of committed files a person reviews.

## THE RULE / LOGIC
- testdata/golden/<name>/ is one case of the short set, one directory each: saturation, out of memory, a bankruptcy, a resize, an alert that fires, resolves, is acknowledged and is deleted, a game whose actions landed on arbitrary ticks; several segments and journeys, a renewal each way, an offer accepted and one lapsed, a marketing push, a background event, and anniversary billing and invoices with a bankruptcy between two 1sts. Every case is a game played to its end.
- A case holds game.save.json, the save (archgm/save version 1, status ended, its checkpoints), and result.json, the end-of-game result in the omniscient view, as archgm replay --json --view omniscient prints it. stream.ndjson, the headless stream at a one-hour cadence in the omniscient view, joins them with the state stream.
- A case written by hand also holds its sources: scenario.yaml, the scenario, and actions.json, the action log as a JSON array of the save's actions (tick, kind, target for a box action, params). From them the harness builds game.save.json: the scenario embedded in its canonical form, each action submitted at its tick through the session's checks, the game stepped to its end.
- The harness is internal/save/golden_test.go, an external test package (package save_test), so it may import session and, later, stream without an import cycle. Run plainly, it replays every case's game.save.json through the session's one replay with verification, and requires the same checkpoints and a result identical, byte for byte, to result.json, and its headless stream identical to stream.ndjson.
- The added-fields check: TestGoldenFilesGainOnlyTheAddedFields removes the fields and observables added to what clients are shown since v0.1 from each v0.1 short case's result.json and stream.ndjson, and requires the SHA-256 of the files v0.1 released; each added field must appear in some case. The whole-game set's check mode applies the same check to first-server's two cases.
- The whole-game set, testdata/wholegame/, uses the same case layout, run only by the whole-game checks through internal/save/wholegame_test.go, behind the wholegame build tag, so go test ./... skips it: first-server played idle, in the sources form (scenario.yaml and actions.json holding []), in a directory named by the scenario's id (first-server/), its game.save.json, result.json and stream.ndjson built from them; each shipped scenario's reference solution (first-server, two-time-zones, launch-week, big-deal), as its recorded game.save.json with its result.json and stream.ndjson, in <scenario-id>-solution/.
- -update-golden, a flag of that test package: a case with sources is rebuilt from them; a recorded case is re-recorded (the replay's Rerecord); then game.save.json, result.json and stream.ndjson are written; a re-recorded reference solution of the whole-game set must still win, and one that no longer wins is reported with its new end. make golden runs both sets with it (go test -tags wholegame ./internal/save/ -run '^(TestGolden|TestWholeGame)$' -update-golden); make whole-game verifies the whole-game set and re-records nothing. Rewriting golden files is said in its commit message, as a model change or as fields added to what clients are shown (checkpoints identical, the added-fields check passing).

## TECHNICAL INTERFACE
testdata/golden/<name>/{game.save.json, result.json, stream.ndjson, and scenario.yaml and actions.json for a hand-written case}; testdata/wholegame/first-server/ (the idle case's sources and its built files) and testdata/wholegame/<scenario-id>-solution/; internal/save/golden_test.go (package save_test), TestGolden, TestGoldenFilesGainOnlyTheAddedFields, the -update-golden flag; internal/save/wholegame_test.go (build tag wholegame), TestWholeGame; make golden; make whole-game.

## EXPECTATION
- The short set passes on every push, with identical checkpoints and results.
- make golden rewrites the files, and running the harness again without the flag passes.
