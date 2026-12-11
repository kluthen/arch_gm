# The whole-game golden set

Run by the whole-game checks only (`make whole-game`, MS §15.3, §17.1),
never by `go test ./...`: its harness, `internal/save/wholegame_test.go`,
is behind the `wholegame` build tag. One case per directory, in the short
set's layout (`testdata/golden/`):

- a scenario played idle, in the sources form: `scenario.yaml` and an
  empty action log, `actions.json` holding `[]`, with the `game.save.json`,
  `result.json` and `stream.ndjson` built from them. The loader requires a
  scenario's id to name its folder, so this case's directory is the
  scenario's id (`first-server/`);
- a reference solution, as its recorded `game.save.json`, with its
  `result.json` and `stream.ndjson`, in a directory of its own
  (`first-server-solution/`).

`make golden` rewrites them with the short set: the idle case rebuilt from
its sources wherever its game now ends, a reference solution re-recorded
and required to still win. One that no longer wins is reported with its
new end (tick, instant, outcome, reason), and its scenario goes back to a
playtest.

Each scenario's reference solution joins when its playtest is viable; the idle case is first-server's.
