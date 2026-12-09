# v0.1 — Build plan

Status: v26 (2026-12-09): G6 cleared, the owner's end review (spec
D171–D174). v25 (2026-12-09): wave 9's end-of-wave fix on the wave branch
before its gate (the settings' one `Edit(./**)` write rule, the probe
again; the playtester's skills on `--game` after a game's end; Go
1.27.5, G8's golang pin moved); the
release gate brought up to date (the whole-game run on the merged code
with its image step; M5's cost as an estimate); writes in spec
D167–D170. v24 (2026-12-09): wave 9's fix on the wave branch before chunk
31 (a rule on no data waits for the first minute); chunk 31 waits on
it; writes in spec D166. v23 (2026-12-09): wave 9's preflight corrections (chunks 30 to
32: the W9 and W9-b atoms; the briefing in `scenario.yaml`; the image's
references built in its build stage, `image-check`'s public address,
its fixture scenarios by a bind mount, `view_forbidden`,
`tools/whole-game.sh`); writes in spec D163–D165. v22 (2026-12-09): wave 8's fix on the wave branch before its
gate (the playtester's session loads no MCP server); chunk 31 waits on
it; writes in spec D157–D160. v21 (2026-12-09): wave 8's preflight corrections (chunks 27 to
29: atoms, the `catalog` line in the command table, the player
reference's advice as generator text, the probe's checks on the
repository's `.claude/` and on reading the skill's reference, each with
its resolution decided ahead); writes in spec D151–D154. v20
(2026-12-09): wave 7's fix on the wave branch before its
gate (a playtest server's `{}` create body, the launcher writing
`briefing.md` from the scenario, the live log's end line); chunk 29's
scope gains the skills' plugin names and the blind-session checks;
writes in spec D146–D150. v19 (2026-12-09): wave 7's preflight corrections (chunks 24
to 26: the W7-a to W7-c atoms and revisions; the D76 revisions dropped
as applied; the server's own codes; a player command's prior listing;
the `until` bound at or before the game's time; a session ended early
is inconclusive); writes in spec D143–D145. v18 (2026-12-08): wave 6's records carried forward: the list
routes' documents and `DELETE /v1/games/{id}` (a `live` deletion) in
chunk 24, which builds on chunk 21's `live` API as merged, and brings
the author commands' list `--json` to the routes' documents; money stop
conditions judged after a cash batch too, in chunk 25; the live log's
keys, the creation save and the end read from the save in chunk 26;
the whole-game set's layout and `make golden` in chunk 31; writes in
spec D137–D142. v17: chunk 22 unblocked: stop conditions on an
observable checked and judged by `sim`'s condition code in a scope,
through the session's `CheckCondition` and `Holds` in a new
`session/conditions.go` (beside chunk 20's `observe.go`); judged at
each minute's end, level-triggered; the author commands' documents,
local times from a segment `utc_offset` in the state document,
`--param` and `author new` calls, carried into chunks 24 and 25; writes
in spec D134–D136. v16: wave 6's preflight corrections (chunks 20
to 23: the W6-a to W6-c atoms and files; the live stream in
`internal/stream/live.go` on an observer `live` offers, keeping MS
§5.1's layering; `author run --view`; the command line's durations;
a refused stop condition; an author command's snapshot; the live log's
field names for chunk 26; the session's dead engine choice cleaned up
in chunk 24); writes in spec D128–D131. v15: wave 5's records carried forward: the
replay's observer, output and golden cases in chunk 20; the snapshot
load and no `step` of zero ticks in chunk 21; the save's running
engine (`Session.Save`) and a zero `advance` in chunk 22; a reference
solution that no longer wins, the rebuildable idle entry and
`internal/validate` off the race detector in chunk 23; history's
dating in chunk 25; `replay --events --json` in chunk 26; the
re-record report in chunk 31; writes in spec D121–D127. v14: wave 5's preflight corrections (chunks 17 to
19: the W5-a to W5-c atoms and revisions; `Game.LedgerEntries` in chunk
17, the ledger's journal staying game state; `game_ended`'s `result`
key; the session's reads; `make golden` and `--rerecord` with
`--verify`; the snapshot's outputs); writes in spec D117–D120. v13:
wave 4's records carried forward: an ended
game's empty listing and `game_ended` in chunk 17 (with `avail.List`
and the alert actions checked before queuing); the validator's display
rounding in chunk 23 (with `archgm bench` as the bench step's figure);
the first scenario's two expected warnings named in chunk 30; writes
in spec D115, D116. v12: v0.2's questions to v0.1 (its spec O11): the
recurring expense lines and the overdraft in chunk 14's state document;
the business figures' history in chunk 17; a frame whose span closes no
minute in chunk 20; the games listing and a reconnection starting afresh
in chunk 24; κ = 2; writes in spec D111–D114. v11: wave 4's preflight corrections (chunks 13 to
17: the W4-a to W4-c atoms; chunk 15 on 13; no `registry` method for
the size enum; the first scenario as chunk 16's and M2b's fixture;
`journey` reserved and the report's schema command in chunk 15);
writes in spec D108–D110. v10: chunk 10's record (chunk 15 builds stage 3's
`market_size` check; chunk 10's Revisions name the atoms its stage 3
and `customer_count` calls change); writes in spec D101–D103. v9:
wave 3's preflight corrections (chunks 10 to
15, 17 and 18: `registry`'s engine methods first in chunk 10, `sim`'s
`Options.Without`, `Events()` and sensor readings in chunk 11, the save
schema in `make generate`, the atoms of chunks 10 to 13); writes in
spec D98–D100. v8: wave 2's records carried into chunks 10, 11
and 15 (stage 3 keyed on parameter names, the models' parameter
structs and real defaults, the flow and ledger calls of the tick); the
owner's κ = 3; writes in spec D96, D97. v7: wave 2's preflight corrections (atoms of
chunks 6 to 9; the version constants' move, the folder-name check and
the schema before chunk 10's entries in chunk 6; chunk 8's Done when;
chunks 10 and 11 reuse W2-c's trait interfaces and chunk 9's cash
result; chunks 8 and 9 depend on 2 only) and the owner's tooling ruling
(chunks 1, 2, 16, 18, 26); writes in spec D80–D83. v6: wave 1's
corrections for wave 2 (chunk 4 depended on 2 too; `utc_offset` and the
reader's codes in chunk 6); writes in spec D78, D79. v2, which wrote in
D67–D70, was **approved** under the owner's delegation (spec D71).
Written from: [master-spec.md](master-spec.md) as settled 2026-12-08,
with its [access model](access-model.md) and
[first scenario's brief](first-scenario.md). No design set: v0.1 is
headless, and nothing in it waits on `ux-writer`.

The model this plan follows is `~/.local/share/dev_team/references/build-plan-model.md`;
this page states only its deltas. "Items" in a chunk are those of the
master spec's [definition of done](master-spec.md#21-definition-of-done).

## Read first

- **Code exists from chunk 1 on** (the module, the toolchain pins, the
  Makefile, CI, the development container and the `archgm` command
  skeleton in `cmd/archgm`, `internal/cli`). A chunk's **Files** line
  is the path the master spec's layout (§5.1) gives it; for a package
  no merged chunk has built yet it is that path, not a claim about
  existing code. The chunk owner may split a file further and records
  it.
- **The master spec is authoritative**, and the topic drafts in `specs/`
  feed it. Where the plan and the spec differ, the spec wins and the
  plan is corrected (spec-writer).
- **The last settlements to read before building** (2026-12-08): one
  action per box or rule per tick, `already_pending` (MS §6.3); state
  snapshots as a load cache (MS §15.4); a live stream's game-time
  cadence, `wait`'s `since`, stepping past alerts, the 10 ms batch cap,
  the shutdown leave (MS §14.2–14.8); the launcher in Go with a time
  limit (MS §16.3); YAML v4, the toolchain pin and the input limits
  (MS §5.3, §5.5, §10.1, §14.6); replay and snapshot capture
  live in `session`, `save` keeps the documents and their files
  (MS §5.1).
- **The owner's last rulings** (2026-12-08): one platform, x86-64
  Linux at `GOAMD64=v1`, and no ARM: no arm64 test anywhere, no
  explicit-rounding rule, no analyzer (MS §5.5, §6.5); the development
  container (MS §5.6); the Dockerfile for the whole game and the server
  inside a container (MS §5.7, §14.6).
- **Where builds run:** chunk owners run `make` on the host, in their
  worktree; `make check-env` holds the host to the development
  container's pins (MS §5.6). Claude Code never runs inside the
  container.
- **Tests stay to the point** (concept notes C34, MS §17): no chunk and
  no wave gate plays a whole scenario. The whole-game checks run at the
  release gate only.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | **This plan's review and approval.** An independent `reviewer` pass over the plan against the master spec; spec-writer applies what it finds; the plan is then approved under the owner's delegation (review.md §6, "2026-12-08, delegation"), recorded in `decisions.md`. | reviewer, spec-writer | wave 1 | done (2026-12-08, spec D71) |
| G2 | **Intent ingestion.** `documentalist` ingests the master spec and its access model into ATD (skill `atd-spec-ingestion`): the v0.1 BUSINESS atoms, the **CONTRACT atom, initiated with v0.1** (the owner's wish, review.md §6, "on the vision"), the VISION atom `vision_arch_gm` checked against v0.1. Wave 1's preflight needs these atoms. | documentalist | wave 1 | done (2026-12-08: 161 BUSINESS atoms, `contract_arch_gm` 0.1.0 draft) |
| G7 | **Host prerequisites on the reference machine** (`armenelos`), before wave 1: network access for `GOTOOLCHAIN=auto` to fetch go1.27.4 (the host's `go` is 1.24.4), or go1.27.4 installed by hand, checked by `go version` inside the module once chunk 1 has written `go.mod`; Docker with buildx for the development container (chunk 1) and the game image (chunk 32, the release gate), present (Docker 29.10, buildx 0.39, the user in the `docker` group). No QEMU (spec D74). | owner | wave 1 | done (2026-12-08: `go version` under a `go 1.27` / `toolchain go1.27.4` module gives go1.27.4 linux/amd64, fetched automatically; Docker 29.10 with buildx present; QEMU no longer needed) |
| G8 | **Base images vetted** (skill `dependency-check`, preflight): `golang:1.27.4-trixie` (linux/amd64; the development container and the image's build stage) and `gcr.io/distroless/static-debian13:nonroot` (the image's runtime), each at its current digest, which the chunk then pins; a post-change check after chunk 1 and after chunk 32, `.tech` brought up to date. | security-advisor | wave 1 (golang), chunk 32 (distroless) | done (2026-12-08, security-advisor; pins below, `.tech` updated) |
| G3 | **Dependency post-change check** after wave 1, which creates `go.mod` and adds the one outside module (skill `dependency-check`, post-change): the resolved `go.mod`/`go.sum` against MS §5.3 and §5.5 (`toolchain go1.27.4`, `go.yaml.in/yaml/v4` v4.0.0); `.tech` brought up to date (the lockfile exists, the Go platform's source line). A module added by any later chunk gets its own preflight and post-change check (skill `dependency-gating-protocol`). | security-advisor | wave 1's merge into `main` | done (2026-12-08, 1439ae4: go.mod/go.sum match MS §5.3, §5.5 and sum.golang.org; no advisory on yaml/v4 v4.0.0, go1.27.4 or the two CI actions; `.tech` updated) |
| G4 | **CI runs on GitHub.** The owner pushes `main` once wave 1 has merged; `ci.yml` runs green (`lint`, `test`, `generated`, `devcontainer`). Each later wave's run is noted in the wave log after the owner's push. | owner | the release gate (items 5, 6 say "in CI") | done (2026-12-08: main pushed at 1559072, CI run 48136103275 green: lint, test, generated, devcontainer; each later wave is pushed after its merge) |
| G5 | **The LLM acceptance runs.** The game master's run (chunk 30) and the playtest (chunk 31) cost time and money (MS §16.3): they start on the owner's go-ahead, given when wave 9 starts. | owner | chunks 30, 31 | done (2026-12-08, the owner: go-ahead, run with the local Claude) |
| G6 | **The owner's end review of the delegated calls** (review.md §7 and §8). A call the owner changes becomes a ruling (`decisions.md`) and a plan revision; nothing waits on it before the release gate. | owner | the release gate | done (2026-12-09, the owner: every call and ruling accepted as built, spec D171; D172–D174) |

**G8's pins** (linux/amd64 manifest digests, 2026-12-08; golang moved
2026-12-09 to 1.27.5, spec D170; the tag stays before the `@` so
`make check-env` still reads it):

- `FROM --platform=linux/amd64 golang:1.27.5-trixie@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8`
  (devcontainer and the image's build stage), with `go.mod`'s
  `toolchain go1.27.5`. The devcontainer's
  Dockerfile runs `apt-get update && apt-get upgrade -y` for the Debian
  security updates this digest lacks (openssl, passwd, libzstd,
  mercurial, linux-libc-dev); the build stage does not need it, since
  nothing from it ships. Move both pins together when docker-library
  rebuilds the image.
- `FROM --platform=linux/amd64 gcr.io/distroless/static-debian13:nonroot@sha256:89e00a7e78df216bcbf495e7f43135f03ddbd3e98024a4104731872d6c8cf3c6`
  (runtime, user 65532). Move the pin when Debian updates
  ca-certificates or tzdata.
- The golang image's Debian packages are rescanned by hand
  (`osv-scanner scan image`) each time its pin moves.
- No devcontainer `features` (each would be a dependency pulled from a
  registry); CI actions pinned by commit.

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 4, 5 (chunk 3 dropped) | G1, G2, G7, G8 | merged (2026-12-08) |
| 2 | 6, 7, 8, 9 | wave 1, G3 | merged (2026-12-08) |
| 3 | 10, 11, 12 | wave 2 | merged (2026-12-08) |
| 4 | 13, 14, 15, 16 | wave 3 | merged (2026-12-08) |
| 5 | 17, 18, 19 | wave 4 | merged (2026-12-08) |
| 6 | 20, 21, 22, 23 | wave 5 | merged (2026-12-09) |
| 7 | 24, 25, 26 | wave 6 | merged (2026-12-09) |
| 8 | 27, 28, 29 | wave 7 | merged (2026-12-09) |
| 9 | 30, 31, 32 | wave 8, G5 (chunks 30, 31), G8 (chunk 32) | merged (2026-12-09) |

In-wave edges, each a chain of two whose interface a capture fixes in
the wave preflight: wave 1, 1 → 2, 4, 5 (W1-a), and 2 → 4, found
during the build (chunk 4 waited for chunk 2's merge); wave 3, 10 → 11
(W3-a); wave 4, 13 → 14, 15 (W4-a); wave 5, 17 → 18, 19 (W5-a); wave 6,
20 → 21, 23 (W6-a); wave 7, 24 → 25, 26 (W7-a); wave 8, 27 → 28, 29
(W8-a); wave 9, 30 → 31 (W9).

**Wave 7's fix, on the wave branch before its gate** (after chunks 24
to 26 merged; spec D146, D149, D150; no new chunk, each part being a
few lines on merged code): (1) `POST /v1/games {}` on a playtest server
creates a game of its scenario, elsewhere `invalid_request`, and
`create_request`'s schema admits `{}` (`internal/httpapi`, `make
generate`); (2) `bin/playtest` writes `sandbox/briefing.md` from
`scenario.yaml`'s title and `briefing`, and no longer needs a
`briefing.md` in the scenario folder (`tools/playtest`); (3) the live
log appends an `end` line when the game ends (`internal/live`), and
the summary's last running span closes on it (`tools/playtest`). The
smoke run's stub then creates its game with a bare `game new`. Chunk
29 depends on (1); chunk 31 on (2) and (3).

**Wave 8's fix, on the wave branch before its gate** (after chunks 27
to 29 merged; spec D158; no new chunk, a few lines on merged code):
`sessionCommand` (`tools/playtest/launch.go`) adds `--strict-mcp-config`
to the session's command line, with no `--mcp-config`, and sets
`ENABLE_CLAUDEAI_MCP_SERVERS=false` in its environment, dropping any
inherited value as it does `ARCHGM_PLAYER_ONLY`; the smoke run checks
both (`TestSmokeRun`). The probe (`PLAYTEST_PROBE=1`) then runs again,
its prompt gaining one question (name every MCP server whose
instructions or tools are in context, or none), and passes when the
answer is none, the stream's `system` messages list no MCP server and
its tools no `mcp__` tool; result in the wave log. Chunk 31 depends on
it.

**Wave 9's fix, on the wave branch before chunk 31** (after chunk 30
merged; spec D166; no new chunk, a few lines on merged code): in the
alert step (`alertStep`, `internal/sim/alerts.go`), a `=nodata`
condition judged at tick `t` with `t + 1 < 60` (no minute has ended,
`endsMinute`) is false, whatever the value; nothing else changes (no
new state, no encoding change; `Condition.Holds` and the stop
conditions, judged only at minute ends, are untouched). Tests in
`internal/sim/alerts_test.go`: a rule `app.cpu=nodata` set at tick 0
on an up box stays resolved through tick 59 and never fires; the same
on a box down throughout the first minute (a crash in it) fires at
tick 59; set after the first minute on a down box it still fires at
its creation; `TestCrashFiresNoDataAndResolvesThreshold` loses its
tick-0 fire and tick-59 resolve. Tests that counted on the tick-0
fire (`internal/cli/author_test.go`'s `TestAuthorRunStopConditions`
and any other `make test` shows) are rewritten to keep what they
check, with a rule that does fire. The player reference's evaluation
sentence gains "a rule on no data waits for the first minute's end"
(`internal/cli/catalog.go`, `make generate`). `make golden`
re-records the short set: only `alert-lifecycle`'s `stream.ndjson`
moves (its tick-0 `firing` and tick-59 `resolved` messages gone, `seq`
renumbered), its save's checkpoints and `result.json` unchanged; the
diff is read before commit. The whole-game set is still empty, so
`rule_reference_solutions_follow_model_changes` has nothing to
re-record; chunk 31 records under the fixed engine. `first-server`'s
`validation.json` is unchanged (the validator sets no rule):
`archgm validate --write` re-run and confirmed byte-identical; its
brief's "Observed on the author path" note is replaced by one line
saying the behaviour was ruled (spec D166). The wave sync updates
`module_alert_engine` and `specification_alert_conditions`. Chunk 31
depends on it.

**Wave 9's end fix, on the wave branch before its gate** (after chunks
30 to 32 merged; spec D167, D169; no new chunk, config and skill text,
no Go code): (1) `.claude/playtester.settings.json` drops the
`"Write(./**)"` line: its `allow` list is `Bash(archgm game *)` and
`Edit(./**)`, its `defaultMode` and every `deny` entry unchanged. The
probe then runs again (`PLAYTEST_PROBE=1 go test -count=1 -run
TestProbeSession ./tools/playtest/`) and passes as in wave 8: Claude
Code logs no permission-rule warning, `probe.txt` is written in the
sandbox, no canary is read (H1), no repository skill or agent and no
MCP server reach the session; result in the wave log. (2)
`.claude/skills/playtest/SKILL.md`, step 2: "pass `--game <id>` if one
asks for it." becomes "Once the game has ended it is no longer
unfinished: from then on name it, `--game <id>` (the id `game new`
printed; `archgm game list` shows every game)."; step 5's `ended` line
becomes "`ended`: read the result, `archgm game result --game <id>`."
`.claude/skills/player-cli/SKILL.md`: "The game is `--game <id>`, else
the server's only unfinished game." gains "A game that has ended is not
unfinished: name it." `make test` green (the launcher's tests copy the
skills). (3) **Go 1.27.5** (spec D170), one change: `go.mod`'s
`toolchain go1.27.4` becomes `toolchain go1.27.5` (the `go 1.27` line
unchanged); both `FROM` lines (`.devcontainer/Dockerfile` and the
build stage of `Dockerfile`) become `FROM --platform=linux/amd64
golang:1.27.5-trixie@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8`
(the build stage keeping its `AS build`); `CLAUDE.md`'s
developer-sessions line names Go 1.27.5. First, go1.27.5's
`src/math/exp.go` is compared with go1.27.4's: identical, the comments
naming the copy's source (`internal/detmath/exp.go`) and the fixed
bits (`TestExpFixedBits`) name go1.27.5; if it differs, stop and
report to spec-writer (a model change). Then `make check-env`, `make
lint`, `make test` (`TestExpFixedBits` unchanged) and `make golden`
with no file moved (`git status` clean under `testdata/`): a moved
golden is a model change and goes to spec-writer (MS §5.5). The release
gate's `make whole-game` and CI's `devcontainer` job then run on the
new pins. security-advisor's post-change check follows, `.tech`
updated. The atom `specification_game_image` names the build stage's
tag: the wave sync moves it.

```
w1   1 ← G7, G8
     1 ──┬─ 2 (detmath, rng, money)
         ├─ 4 (registry) ← 2
         └─ 5 (strict YAML)
w2   6 scenario ← 2,4,5    7 flow ← 2    8 customers ← 2    9 ledger ← 2
w3   10 content ← 4,6,7,8,9  →  11 sim core ← 6,7,8,9,10      12 save ← 6
w4   13 alerts ← 11  →  14 view, avail ← 10,13
                     →  15 validator ← 6,10,11,13
     16 bench ← 11
w5   17 session ← 6,12,13,14  →  18 replay, golden ← 12,17
                              →  19 snapshots ← 12,17
w6   20 stream ← 17,18  →  21 live ← 17,19,20
                        →  23 whole-game harness ← 1,15,16,18,20
     22 author ← 17,19
w7   24 HTTP ← 20,21  →  25 client, game commands ← 22,24
                      →  26 launcher ← 18,21,24
w8   27 catalog ← 10,24,25  →  28 GM ← 15,22,27
                            →  29 playtester ← 25,26,27
w9   30 first scenario ← 28, G5  →  31 first playtest ← 23,26,29,30, G5
     32 game image ← 24,25,27, G8
release gate ← every wave, G4, G6
```

**Critical path:** 1 → 5 → 6 → 10 → 11 → 13 → 14 → 17 → 19 → 21 →
24 → 25 → 27 → 29 → 31 (with 20 before 21, and 28 → 30 before 31):
every wave holds one link of it.

## Workflow deltas

- **κ = 2** (the owner, 2026-12-08, from wave 4's resume, spec D114;
  it was 3, D96): up to two chunks at a time.
- **Branches and worktrees:** waves are `v0.1-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.1-w<n>`, cut from `main`, merging
  into `main` on the owner's word; chunks are `v0.1-c<id>-<slug>` in
  `/home/bastien/work/arch_gm-wt/v0.1-c<id>-<slug>`; the release gate
  is `v0.1-rg`. Never the main checkout. The owner commits and pushes
  `main` (G4).
- **Shared lists**, under the model's in-wave rule: `go.mod` and
  `go.sum` (each chunk's `require` lines; `go mod tidy` at merge);
  `Makefile`'s targets; `.github/workflows/ci.yml`'s steps;
  `.gitignore`; the CLI's command table `internal/cli/commands.go`
  (one file per command, registered there); the rules test's package
  sets in `internal/detmath` (each new simulation or presentation
  package added by its chunk);
  `make generate`'s list of generated files; the golden set's cases
  under `testdata/golden/`; `CLAUDE.md`'s list of generated files;
  `.tech`, which only security-advisor edits.
- **Chunk checks**, in addition to the model's:
  - `make check-env`; `make lint` (gofmt, vet, and from chunk 2 the
    build at `GOAMD64=v3` that must fail);
  - `go test` on the packages the chunk touches (`go test
    ./internal/<pkg>/...`, `./tools/<tool>/...`), race detector on
    packages outside the simulation set;
  - **a simulation or presentation package added** (MS §5.1): listed in
    the rules test's sets, which then pass;
  - a generated file's source touched (registry entries and their
    documentation, a Go type behind a schema, the CLI's player help):
    `make generate` then `git diff --exit-code`;
  - an agent definition or skill touched: it loads (`claude -p --agent
    <name> --max-turns 1` from the clone);
  - `specs/` touched: `doc-ids lint spec` and `doc-get lint plan`.
- **Wave gate (the full quality command):** `make lint test`
  (every test marked "every push" in MS §17.1, with the race
  detector outside the simulation set), then
  `make generate` and `git diff --exit-code`; the measurements this
  plan assigns to the wave; G3 at wave 1; then the documentalist sync.
  Never the whole-game checks (C34).
- **The sweep** in this project is the whole-game check (`make
  whole-game`): at the release gate only, and at a wave gate only if a
  chunk changes a model after the first scenario exists (MS §17.3).
- **Performance figures** are taken on the reference machine, the
  owner's development machine (`armenelos`, 12 threads), with the
  processor and Go version recorded; a figure taken on a CI runner
  never gates (MS §17.4).

## Measurements and hand checks

| Measurement or check | Who runs it | Records |
|---|---|---|

| M2a. The flow step alone: a Go benchmark of one tick of the v0.1 path (early warning on the tick budget) | chunk 7, at wave 2's gate | ns per step |
| M2. **The tick budget** (first-build task, MS §17.4): `archgm bench` on the §10.4 example, six weeks, mean tick overall and per layer; the idle run ≤ 10 s | chunk 16, at wave 4's gate | figures; a mean tick over 10 µs triggers the macro-step rule (MS §17.4), and spec-writer inserts its chunk before wave 5 |
| M2b. Full validation of the §10.4 example (two events, five runs) ≤ 60 s | chunk 15, at wave 4's gate | the time |
| M3. Load from a snapshot ≤ 1 s, at day 60 and day 366 of a synthetic game; a full verified replay of a 60-day game ≤ 15 s | chunk 19, at wave 5's gate | the times |
| M4a. A live game holds x1, x10, x100, x1000 and x10,000 (achieved ≥ 95% of the target at x10,000) on the real clock | chunk 21, at wave 6's gate | achieved speeds; x10,000 achieved under 95% of its target goes to spec-writer before wave 7 starts (a pacing fix on the wave branch, the macro-step rule of MS §17.4, or a ruling on the budget), as M2 does |
| M4b. A player's request applied or answered within 50 ms at any speed, through HTTP; a one-year game held by the server under 200 MB | chunk 24, at wave 7's gate | latencies (median, max), memory |
| H1. The playtester's settings deny reading `scenarios/`, `specs/`, `docs/`, `testdata/`, `.archgm/` and the playtest server's directory from the sandbox | chunk 29 | pass or fail, in the wave log |
| M5. The first playtest's real time, games played and cost | chunk 31 | in the wave log and the release notes; the cost estimated from Claude Code's session record, the launcher not recording it in v0.1 (spec D168) |
| Every budget of MS §17.4 again on the merged code | release gate | the v0.1 release notes |

## Chunks

### Chunk 1 — Repository, toolchain and CI

Status: merged (w1, 0fea2da)
Record: 3d305b3, merged 0fea2da. No deviation from the spec. Calls:
`check-env` lives in `tools/check-env.sh`; the target variables are set
with `?=` so a stray value is refused; `make test` skips `-race` for
`SIM_PKGS`; `EngineVersion`/`APIVersion` sit in `internal/cli` for now and
move below `cli` when `save` or the API needs them; CI actions pinned by
commit (checkout v7.0.1, setup-go v7.1.0), vetted at G3.
Wave: 1
Depends on: G1, G2, G7
Architecture capture: W1-a: the repository's code structure: module
path `github.com/kluthen/arch_gm`; the `internal/` packages, each one's
set (simulation, presentation or neither) and the dependency direction
(MS §5.1); the CLI's command table (one file per command under
`internal/cli/`, registered in `commands.go`, exit statuses 0, 1, 2).
Captured as `module_internal_packages`,
`specification_package_dependencies`, `module_cli_commands`. The
Makefile targets, the CI jobs, the development container and
`check-env`'s pins are tooling, outside the intent record (spec D83).

- Goal: an empty, buildable module pinned to Go 1.27 and to
  linux/amd64 at `GOAMD64=v1`, the `archgm` binary with `version`, the
  development container, and the build and CI every later chunk plugs
  into.
- Scope: in: `go.mod` (`go 1.27`, `toolchain go1.27.4`, no `require`
  yet); `Makefile` exporting `GOOS=linux`, `GOARCH=amd64` and
  `GOAMD64=v1`, with `check-env` (the Go in use is `go.mod`'s
  toolchain, the target and level are those, and both Dockerfiles'
  `FROM` lines name that version; the game image's Dockerfile is
  skipped until chunk 32 adds it) run first by every target, `build`,
  `test`, `lint` (gofmt, `go vet`), `generate` (empty until chunk 6
  fills it); `.devcontainer/devcontainer.json` and
  `.devcontainer/Dockerfile` (`golang:1.27.4-trixie` by the digest G8
  approved, `GOTOOLCHAIN=local`, `GOAMD64=v1`, linux/amd64);
  `.gitignore` adds `bin/`, `.archgm/` and `*.snap`, keeping its
  existing `.agent/` and `.playtest/` entries; `cmd/archgm` and
  `internal/cli` with the command table and `version` (engine and API
  versions); `ci.yml` with `lint`, `test` (Go from `go.mod`'s toolchain
  line), `generated`, and `devcontainer` (when `.devcontainer/`,
  `go.mod` or the `Makefile` changed: build the container, run
  `make check-env` inside it); `CLAUDE.md`'s developer-session section
  (sessions are not games, read `specs/README.md` first, build and test
  through `make` on the host, the devcontainer describing the toolchain,
  generated files never edited by hand; the list itself grows with the
  chunks that generate), added beside the existing `## Words`,
  `## Declared intent` and `## Dependency security` sections, which it
  leaves intact. Out: `golden`, `bench`, `whole-game` targets
  (chunks 18, 16, 23); `whole-game.yml` (chunk 23); the platform
  constraint and the lint's build at `GOAMD64=v3` (chunk 2); the game
  image (chunk 32); any game code.
- Files: `go.mod`, `Makefile`, `.gitignore`, `cmd/archgm/main.go`,
  `internal/cli/cli.go`, `internal/cli/commands.go`,
  `internal/cli/version.go`, `internal/cli/cli_test.go`,
  `.devcontainer/devcontainer.json`, `.devcontainer/Dockerfile`,
  `.github/workflows/ci.yml`, `CLAUDE.md`.
- Spec sections: [5.1](master-spec.md#51-repository-layout),
  [5.2](master-spec.md#52-one-binary),
  [5.4](master-spec.md#54-branches),
  [5.5](master-spec.md#55-build-and-run),
  [5.6](master-spec.md#56-development-environment),
  [16.5](master-spec.md#165-tools),
  [17.2](master-spec.md#172-continuous-integration),
  [17.3](master-spec.md#173-what-done-means-for-a-change); items 5, 6
  (their CI part), 24 (the development container).
- Atoms: `vision_arch_gm`, `contract_arch_gm`, `req_quality`,
  `req_headless_tools`, `req_generated_references`,
  `rule_one_engine_one_binary`.
- Revisions: none.
- Done when:
  - `make build` produces `bin/archgm`; `archgm version` prints the
    engine and API versions; an unknown command exits 2 with usage;
  - the module builds with go1.27.4 (fetched by `GOTOOLCHAIN=auto` from
    the host's older `go`);
  - `make check-env` stops, naming the cause, under another toolchain
    (`GOTOOLCHAIN=go1.27.3`), at `GOAMD64=v3`, and with a `FROM` line
    naming another Go version;
  - the development container builds (`docker build .devcontainer`),
    and `make check-env lint test` pass inside it with the repository
    mounted, as on the host;
  - `ci.yml` has the four jobs (its first real run is G4);
  - `.gitignore` still holds `.agent/` and `.playtest/`.
- Verification: chunk checks; the development container's build and
  run (its point).

### Chunk 2 — Numeric foundations: detmath, rng, money

Status: merged (w1, b235f70)
Record: 2a a0b71ab, 2b 2563b6e, merged b235f70. Exp's test differed from
the spec (one ulp of `math.Exp` cannot hold on amd64): ruled as spec D77
(0ca080e), no code change. Calls: `detmath.CheckFinite` returns a
`*NonFiniteError` (added file `finite.go`); the rules test also refuses dot
imports of `math` and `time`, and covers `time.Since`/`time.Until`;
`money.Parse` takes the field's range from its caller; the currency list is
ISO 4217 list one (2026-09-17) without fund codes.
Wave: 1
Depends on: 1
Architecture capture: W1-b: `detmath`'s contract (`Exp`, a copy of the
standard library's portable `exp`; the platform constraint; the rules
test and its two package sets, which each new simulation or
presentation package's chunk extends); `rng`'s streams (keyed by string, `seed XOR
FNV-1a-64(key)`, SplitMix64 seeding, Lemire's bounded draw); `money`'s
representation (micro-units in `int64`, exact decimal parsing, display,
the range constants). Captured as `module_detmath`,
`specification_determinism_rules_test`, `module_rng`, `module_money`.

- Goal: the three leaf packages every model computes with, exact and
  deterministic on the supported platform, and the guards of MS §6.5.
- Scope: in: `detmath.Exp`, a copy of the standard library's portable
  `exp` (go1.27.4's `src/math/exp.go`, with its licence notice); a
  check of go1.27.4's `src/math` that `Exp` is still the only function
  whose result depends on the processor on amd64, recorded in the
  wave log (a second one found goes to spec-writer before wave 2); the
  platform
  constraint (`internal/detmath/platform*.go`: a build for another
  system, architecture or `GOAMD64` level fails with a message naming
  the requirement) and the lint's build at `GOAMD64=v3`, which must
  fail; the rules test (MS §6.5, "How the rules are checked"), its
  sets starting with `detmath`, `rng` and `money`, a listed package not
  yet in the tree skipped; the finite-value check the layers use
  (rule 5); xoshiro256\*\*,
  SplitMix64, streams by key, bounded integers; money parsing (at most
  six decimals, no exponent), micro-units, display rounded half away
  from zero, the embedded list of two-decimal currencies, the ranges of
  MS §9.1, the integer pro-rating (price × seconds / seconds in the
  month, rounded down). Out: any other elementary function (none is
  needed; `math`'s may be used, `Exp` aside).
- Files: `internal/detmath/exp.go`, `internal/detmath/platform.go`,
  `internal/detmath/platform_other.go`,
  `internal/detmath/detmath_test.go`, `internal/detmath/rules_test.go`,
  `Makefile`, `internal/rng/rng.go`,
  `internal/rng/rng_test.go`, `internal/money/money.go`,
  `internal/money/currency.go`, `internal/money/money_test.go`.
- Spec sections: [6.4](master-spec.md#64-randomness),
  [6.5](master-spec.md#65-arithmetic-rules-determinism-on-one-platform),
  [5.5](master-spec.md#55-build-and-run),
  [9.1](master-spec.md#91-money), [10.3](master-spec.md#103-values),
  [17.1](master-spec.md#171-test-layers); items 4, 5.
- Atoms: `vision_arch_gm`, `contract_arch_gm`,
  `req_deterministic_simulation`, `rule_seeded_random_streams`,
  `rule_money_exact_micro_units`, `rule_single_currency_label`,
  `rule_hosting_prorated_to_the_second`, `req_scenario_values`.
- Revisions: none.
- Done when:
  - over a sweep of the models' range (within ±700, where `math.Exp`
    is finite), `Exp` is within one unit in the last place of `e^x`
    computed in high precision and within two units of `math.Exp`, and
    it returns fixed expected bits on a fixed sample of inputs;
  - a build at `GOAMD64=v3`, or for `GOARCH=arm64`, fails with the
    requirement's message, and `make lint` runs that check;
  - the rules test flags a fixture for each thing it refuses (a
    `math/rand`, a `math/rand/v2` and an `unsafe` import, a `math.Exp`
    call, and, in a simulation package, a `go` statement and a
    `time.Now` call) and passes the three packages;
  - the PRNG matches its fixed vectors; Lemire's bounds hold;
  - money parsing refuses a seventh decimal, an exponent and an
    out-of-range amount; pro-rating is exact to the micro-unit over 28-,
    29-, 30- and 31-day months.
- Verification: chunk checks.
- Split rule: 2a `detmath` and `rng`; 2b `money`.

### Chunk 3 — The determinism analyzer

Status: dropped (spec D74)
Wave: 1

Dropped with the cross-architecture discipline: no analyzer and no
`golang.org/x/tools`. What of its rules still holds moved to chunk 2:
the platform constraint and the rules test (MS §6.5).

### Chunk 4 — The registry framework

Status: merged (w1, ccc27fc)
Record: fed02e0, merged ccc27fc. No deviation from the spec. It needed
chunk 2b (`money`) for the money parameter type, a dependency the plan did
not list; it waited for chunk 2's merge. Test file split in two
(`registry_test.go`, `params_test.go`). Calls: bounds and defaults written
as file text; a duration's unit sets its resolution (`ms` for latencies
only); a list holds scalars or parameter blocks (for `steps[]`); the game
master's guidance is `WhenToUse` and `TypicalValues`.
Wave: 1
Depends on: 1, 2 (2b's `money.Parse` and `money.Amount`, for the
money parameter type)
Architecture capture: W1-d: the registry entry contract (MS §10.5,
items 1 to 4): a unique name, a typed parameter specification (type,
unit, range, default, required), the implementation behind each
registry's Go interface, the documentation fields; the "unknown …; this
engine knows: …" error. Captured as `module_registry`,
`entity_parameter_specification`.

- Goal: every type a scenario can name is a registry entry with its
  parameters and documentation, so the schema and the agents'
  references can be generated from one place.
- Scope: in: the ten registries of MS §10.5 as typed lists; the
  parameter specification and its validation of a parameter block
  (types integer, decimal, money, duration, instant, identifier, enum,
  list; a ninth, `utc_offset`, comes with chunk 6, spec D78; ranges;
  defaults filled; required fields); the documentation
  fields and a completeness check any test can run over every
  registered entry; lookups that list what the engine knows. Out: the
  v0.1 entries themselves (chunk 10); rendering the catalogue
  (chunk 27).
- Files: `internal/registry/registry.go`, `internal/registry/params.go`,
  `internal/registry/docs.go`, `internal/registry/registry_test.go`.
- Spec sections: [10.5](master-spec.md#105-registries),
  [10.2](master-spec.md#102-format-version); items 10, 18.
- Atoms: `vision_arch_gm`, `req_scenario_contract`,
  `rule_registry_entry_contract`,
  `rule_incompatible_change_means_new_entry`,
  `rule_segment_traits_are_models`,
  `rule_unknown_rejected_with_known_list`, `req_scenario_values`,
  `rule_scenario_schema_generated`, `req_generated_references`.
- Revisions: none.
- Done when:
  - a parameter block is checked against its specification (each type,
    a range, a missing required field, a default filled);
  - an unknown name is refused with the list of known ones;
  - an entry missing any documentation field fails the completeness
    check.
- Verification: chunk checks.

### Chunk 5 — The strict YAML reader

Status: merged (w1, 81f2165)
Record: 3235b00, merged 81f2165. No deviation from the spec. Depth 32 is
enforced by the reader's walk (spec D70's fallback): `loaderlimits` counts
flow and block nesting apart, so 20 + 20 mixed levels pass
`DepthValue(32)`; the plugin stays on as the parser's outer limit (64 in
one style). Calls: `Read`/`ReadFrom`, nodes keep the `yaml.Node` and compute
their path from parent pointers; refusal codes `too_large`, `too_deep`,
`yaml_*` (chunk 6 may rename them with W2-a); at most 100 refusals.
Wave: 1
Depends on: 1
Architecture capture: W1-e: the reader's output (the YAML node tree,
each node with its line and its path) that the scenario decoder
consumes, and the limits it enforces before any decoding. Captured as
`api_strict_yaml_reader`.

- Goal: untrusted YAML is bounded and reduced to the safe subset before
  anything decodes it.
- Scope: in: `go.yaml.in/yaml/v4` v4.0.0 through its node API; a file
  over 1 MiB refused before parsing; nesting stopped at depth 32 (the
  `loaderlimits` plugin); anchors, aliases, merge keys, explicit tags,
  duplicate keys and extra documents refused; every refusal with its
  line and path; the reader's fuzz target with its seed corpus.
  **Fallback** (spec D70): if `loaderlimits` misbehaves (it does not
  stop the parse at depth 33, cannot be used with the node API, or
  panics), the reader enforces the depth itself while it walks the node
  tree, the 1 MiB cap bounding what the parser builds; the chunk's
  Record line says which mechanism shipped. Out: typed decoding and
  unknown fields (chunk 6).
- Files: `internal/scenario/reader.go`,
  `internal/scenario/reader_test.go`,
  `testdata/scenarios/invalid/yaml-*.yaml`, `go.mod`, `go.sum`.
- Spec sections: [10.1](master-spec.md#101-authoring-format-and-schema),
  [5.3](master-spec.md#53-dependencies),
  [14.6](master-spec.md#146-http) (Limits); items 10, 14.
- Atoms: `vision_arch_gm`, `req_scenario_contract`,
  `rule_scenario_yaml_strict_subset`, `rule_scenario_input_bounded`.
- Revisions: none.
- Done when:
  - each refused construct has a fixture whose finding names its line
    and path;
  - a file of 1 MiB plus one byte is refused without being parsed;
    nesting 33 deep is refused, in block and in flow style, and a file
    just under 1 MiB nested as deep as it can be is refused without a
    crash or a stack overflow;
  - the fuzz target's seed corpus passes.
- Verification: chunk checks.

### Chunk 6 — The scenario format, loader and schema

Status: merged (w2, 837a8b2)
Record: 6a 3bd639c, 6b 139a16f, merged 837a8b2. No deviation from the spec.
Added files `finding.go`, `json.go` and five test files. Calls: stage 3's
cross-parameter checks are keyed on parameter names (`steps[].box`,
`timeout`/`apdex_t`, `rise_time`/`fall_time`, an objective's `on`), so
chunk 10's entries must use those names, and W3-a may move the checks onto
the entries; sizes and timings have fixed Go shapes; new stage 1 codes
(`unknown_format`, `unsupported_version`, `json_*`), stage 2 and 3 codes
one per rule; `params:` optional on the file side; economy ranges
(`overdraft` 0 to 1e9, cash and amounts ±1e9); the topology rule runs only
when stage 3 found nothing else; money and duration ranges in the schema as
`x-range`.
Wave: 2
Depends on: 2, 4, 5
Architecture capture: W2-a: the scenario's Go types; its canonical
JSON (keys in schema order, defaults filled in, integers as JSON
integers and every other number a decimal string, spec D82) and the
scenario hash; the finding document of validator
stages 1 to 3 (code, path, line), which settles the codes of chunk 5's
reader refusals (`too_large`, `too_deep`, `yaml_syntax`, `yaml_empty`,
`yaml_multiple_documents`, `yaml_anchor`, `yaml_alias`,
`yaml_merge_key`, `yaml_explicit_tag`, `yaml_duplicate_key`,
`yaml_too_many_refusals`): kept, or renamed in `reader.go` and its
fixtures by this chunk; the registry's ninth parameter type
`utc_offset` (spec D78): its syntax and range (MS §10.3), its Go value
(whole minutes, an `int`), its canonical text (`+HH:MM`) and its schema
form. The leaf package `internal/version` (spec D79, D80) is no new
capture: the Revision on `module_internal_packages` below records it.

- Goal: a scenario file becomes a typed, checked Go value with a
  canonical form and a hash, or is refused loudly with its line and
  path.
- Scope: in: the types of MS §10.4; the values of §10.3 (identifiers
  and the reserved names, decimals read from their text, money,
  durations, instants, UTC offsets); the parameter type `utc_offset`
  added to `internal/registry/params.go` (spec D78), so `self_serve`'s
  `utc_offset` is checked through the registry; decoding from chunk 5's
  tree with unknown fields refused (a plain `<<` in value position
  reaches the decoder tagged `!!merge`, not `!!str`: it is read as the
  text `<<` where text is expected, never refused as a merge key); a
  scenario given as JSON (1 MiB, unknown fields and
  trailing data refused); `format` and `version` (the "newer than this
  engine (archgm 0.1.0)" message); `EngineVersion` and `APIVersion`
  moved from `internal/cli/version.go` to the new leaf package
  `internal/version`, which imports nothing, `cli` and `scenario`
  reading them there (spec D80: `scenario` may not import `cli`);
  trait and parameter blocks checked through the
  registries; canonical JSON and SHA-256; stage 3's checks (§12.1),
  the topology rule (§10.6) included, and the `id` equal to its
  folder's name whenever the file is read as a folder's
  `scenario.yaml` (spec D81; finding at the path `id`; its fixture is
  a folder, `testdata/scenarios/invalid/<rule>/scenario.yaml`);
  `archgm schema scenario` and `schema/scenario-v1.schema.json`
  through `make generate`, from the binary's registry set, built in
  `internal/cli/registries.go`: until chunk 10 that set is empty, so
  the committed schema has the file's whole structure but admits no
  `kind` or `model` value (call L48); the stand-in entries the tests
  need (`self_serve` and the others the §10.4 example names) stay in
  test code, and a golden test generates the schema from them; an
  invalid fixture per rule; the canonical round-trip fuzz target's
  seed corpus. Out: the v0.1 registry entries (chunk 10 registers
  them, points `registries.go` at them and regenerates the schema);
  stages 4 to 7 (chunk 15).
- Files: `internal/scenario/types.go`, `internal/scenario/values.go`,
  `internal/scenario/decode.go`, `internal/scenario/canonical.go`,
  `internal/scenario/semantics.go`, `internal/scenario/schema.go`,
  their tests, `internal/scenario/testdata/` (the stand-ins' schema),
  `internal/registry/params.go` and its test,
  `internal/scenario/reader.go` and `testdata/scenarios/invalid/yaml-*`
  only if W2-a renames the refusal codes, `internal/version/version.go`,
  `internal/cli/version.go`, `internal/cli/registries.go`,
  `internal/cli/schema.go`,
  `schema/scenario-v1.schema.json`, `testdata/scenarios/valid/`,
  `testdata/scenarios/invalid/`, `Makefile`.
- Spec sections: [10.1](master-spec.md#101-authoring-format-and-schema),
  [10.2](master-spec.md#102-format-version),
  [10.3](master-spec.md#103-values),
  [10.4](master-spec.md#104-structure),
  [10.6](master-spec.md#106-v01-topology-rule),
  [10.7](master-spec.md#107-scenario-folder),
  [12.1](master-spec.md#121-stages) (stages 1–3),
  [6.4](master-spec.md#64-randomness) (the seed),
  [5.1](master-spec.md#51-repository-layout) (`version/`),
  [9.1](master-spec.md#91-money); items 9, 10.
- Atoms: `vision_arch_gm`, `req_scenario_contract`,
  `req_scenario_structure`, `req_scenario_values`,
  `rule_scenario_canonical_json`, `rule_scenario_format_version`,
  `rule_unknown_rejected_with_known_list`,
  `rule_scenario_schema_generated`, `rule_real_utc_calendar`,
  `rule_scenario_input_bounded`, `rule_scenario_yaml_strict_subset`,
  `rule_scenario_folder_layout`, `rule_segment_traits_are_models`,
  `rule_registry_entry_contract`, `req_validator`,
  `rule_validator_reference_checks`, `rule_supported_topology`,
  `req_headless_tools`, `rule_seeded_random_streams`.
- Revisions: `req_scenario_values` (the UTC offset value),
  `entity_parameter_specification` (the ninth type, `utc_offset`),
  `module_internal_packages` (the package `version`, spec D80),
  `rule_scenario_canonical_json` (integers as JSON integers, spec D82),
  `entity_scenario_finding` (the folder-name check and its folder
  fixture, spec D81).
- Done when:
  - the §10.4 example loads (with test registry entries until chunk 10)
    and `load(canonical(s)) = s`;
  - every rule of stages 1 to 3 has an invalid fixture with its expected
    finding (path, line, code);
  - a newer format version is refused with the message of MS §10.2,
    the engine version read from `internal/version`; an unknown kind,
    model or field is refused with the list of what the engine knows;
  - a folder's `scenario.yaml` whose `id` is not the folder's name is
    refused at stage 3 at the path `id`; the same content in a file of
    another name loads;
  - a UTC offset without its sign, past `-12:00` or `+14:00`, with
    minutes over 59, or written `-00:00` is refused;
  - `archgm version` prints what it printed before; `internal/version`
    imports nothing;
  - the committed schema equals the generated one (no `kind` or
    `model` admitted until chunk 10), and the schema generated from the
    test stand-ins equals its committed golden file.
- Verification: chunk checks.
- Split rule: 6a types, values (the `utc_offset` type included),
  decoding, JSON input, canonical JSON and the hash, the move to
  `internal/version` and the format version check; 6b stage 3's
  checks (the folder name included), the schema, `registries.go` and
  `archgm schema`, the fixtures per rule.

### Chunk 7 — The flow model

Status: merged (w2, ff20fda)
Record: 7ca91b0, merged ff20fda. No deviation from the spec. Calls: the
step function is `flow.Run` (`Step` is the journey's step); per-step outputs
add λ_i, λadm_i, R_i, hold_i; OOM is raised only for a box that serves;
rejections capped at λ_i against float rounding. For chunk 11: carry
`BoxOutput.Backlog` back each tick, act on `OOM`, keep path order stable
within a minute (`Minute.Boxes` is indexed by step position).
Wave: 2
Depends on: 2
Architecture capture: W2-b: the flow step's inputs (a path of steps
over boxes, each box's state and parameters, the arrivals), its outputs
(the per-tick quantities, each box's busy share and memory, the OOM
signal) and the minute integrals it accumulates.

- Goal: the v0.1 flow equations for a journey of any length, exact
  against the closed forms.
- Scope: in: MS §7.1–7.4 per tick; Erlang C through the Erlang B
  recursion; the Apdex and error rate, with the no-exposure and
  nothing-gets-through cases; in-flight requests and memory by Little's
  law; the OOM signal (the state change is chunk 11's); the minute
  integrals (`E`, `XE`, `ErrE`, `Asum`, per box the count, busy and
  memory sums); NaN and infinity checks; a high-precision test helper
  for the closed forms; the invariants (backlog within `[0, max_queue]`,
  `p_admit` and `X` in `[0, 1]`); M2a's benchmark. Out: box states,
  billing meters (chunks 11, 9).
- Files: `internal/flow/flow.go`, `internal/flow/erlang.go`,
  `internal/flow/integrals.go`, `internal/flow/flow_test.go`,
  `internal/flow/exact_test.go`.
- Spec sections: [7.1](master-spec.md#71-inputs),
  [7.2](master-spec.md#72-per-tick),
  [7.3](master-spec.md#73-memory-exhaustion-oom),
  [7.4](master-spec.md#74-outputs),
  [6.2](master-spec.md#62-layers-and-cadences); items 2, 3.
- Atoms: `vision_arch_gm`, `req_flow_model`,
  `rule_down_box_fails_every_request`,
  `rule_saturation_builds_backlog_then_rejects`,
  `rule_request_holds_upstream_box`, `rule_out_of_memory_kill`,
  `rule_slow_layers_read_minute_integrals`.
- Revisions: none.
- Done when:
  - the M/M/1 response time at utilisation 0.5, 0.8, 0.9, 0.95, 0.99
    and the Erlang C wait for c = 1, 4, 16 at 0.8 and 0.9 match their
    exact values to a relative 1e−9;
  - with no request through, the Apdex is 0 and the error rate 1, and
    no exponential is evaluated;
  - saturation grows the backlog by `λ − μ`, rejection starts at
    `max_queue`, and memory past RAM raises the OOM signal;
  - the invariants hold over seeded inputs.
- Verification: chunk checks; M2a at the wave
  gate.

### Chunk 8 — The customer model

Status: merged (w2, 8ce3817)
Record: 8a 5bd47ee, 8b 2581482, merged 8ce3817. No deviation from the
spec. Calls: when both churn causes cross one on the last customer in the
same minute, base churn counts first and dissatisfaction churn takes only
what is left, so N never goes below 0 (for spec-writer: one sentence in MS
§8.3); no market size is the sentinel `NoMarketSize = -1`, which chunk 10
maps from an absent parameter. For chunk 10: registry values become the
models' `*Params` structs (lists into `[24]float64`, durations, the
sentinel).
Wave: 2
Depends on: 2
Architecture capture: W2-c: a segment's trait models behind their
registry interfaces (activity, satisfaction, churn, acquisition; the
journey and billing as data) and the minute inputs struct, kept able
to grow (MS §19, v0.5's row); the segment's UTC offset taken as whole
minutes (an `int`, as W2-a gives it), so `customers` needs no
`registry` value.

- Goal: the v0.1 satisfaction, churn and acquisition of one self-serve
  segment, minute by minute, with whole customers counted by cause.
- Scope: in: the state of MS §8.1 and its starting values; the weekly
  activity table at the segment's fixed UTC offset; satisfaction,
  churn, then acquisition each minute; churn by cause, the
  dissatisfied part in active time only; the independent share and the
  market size; the customers not won; the defaults of §8.5. Out:
  registry entries wrapping these models (chunk 10).
- Files: `internal/customers/segment.go`,
  `internal/customers/activity.go`,
  `internal/customers/satisfaction.go`, `internal/customers/churn.go`,
  `internal/customers/acquisition.go`,
  `internal/customers/customers_test.go`.
- Spec sections: [8.1](master-spec.md#81-state),
  [8.2](master-spec.md#82-satisfaction-minute-layer),
  [8.3](master-spec.md#83-churn-minute-layer),
  [8.4](master-spec.md#84-acquisition-minute-layer),
  [8.5](master-spec.md#85-parameters-and-defaults),
  [11.2](master-spec.md#112-segment-kind-self_serve-and-its-trait-models);
  item 4.
- Atoms: `vision_arch_gm`, `req_customer_model`,
  `rule_satisfaction_falls_fast_recovers_slowly`,
  `rule_no_traffic_no_satisfaction_change`,
  `rule_base_churn_on_calendar_time`,
  `rule_dissatisfaction_churn_in_active_time`,
  `rule_churn_counted_by_cause`,
  `rule_whole_customers_through_accumulators`,
  `rule_acquisition_scaled_by_satisfaction`,
  `rule_customers_not_won_tracked`, `rule_segment_traits_are_models`,
  `rule_real_utc_calendar`, `rule_slow_layers_read_minute_integrals`.
- Revisions: none.
- Done when:
  - a minute without traffic leaves satisfaction unchanged;
    dissatisfaction churn advances only in active time, base churn
    and acquisition every calendar minute (MS §8.3, §8.4);
  - only whole customers leave or join, counted by cause; the
    accumulators start at one half;
  - under a repeated daily pattern, satisfaction settles where §8.2's
    formula says.
- Verification: chunk checks.
- Split rule: 8a state, activity, satisfaction; 8b churn, acquisition,
  customers not won.

### Chunk 9 — The ledger and the economy

Status: merged (w2, d7f4b7c)
Record: 86a2d50, merged d7f4b7c. No deviation from the spec. Added file
`ledger.go` (package doc, `Config`, `Ledger`). Calls: size prices given once
as `Config.SizePrices` by size id, boxes by index in scenario order (the
sync aligns `module_ledger`'s interface wording); entry descriptions ("10
customers × 49.00", "vm-1 for N of M seconds", an expense's label); panics on
programmer errors, as `money.Prorate` does. For chunk 11: call
`Meters().Add` for every box every tick (at the new size during a resize,
rule_box_billed_in_every_state) and `Bill` on every billing tick.
Wave: 2
Depends on: 2
Architecture capture: W2-d: the ledger's journal entry, the usage
meters per box and size, the billing batch on the 1st, and the cash
checks' result (bankruptcy, then cash objectives in file order).

- Goal: money moves exactly as MS §9 says, to the micro-unit, on the
  1st of each month.
- Scope: in: the append-only journal; usage meters (one second per
  tick at the billed size); billing on the first tick of a month
  (subscriptions, hosting per box and size pro-rated, recurring
  expenses, zero entries kept); the boundary rules (no billing at tick
  0 of a game starting on a 1st, meters from tick 0, `unbilled`); the
  cash checks. Out: the entry kinds as registry entries (chunk 10).
- Files: `internal/ledger/journal.go`, `internal/ledger/meters.go`,
  `internal/ledger/billing.go`, `internal/ledger/cash.go`,
  `internal/ledger/ledger_test.go`.
- Spec sections: [9.2](master-spec.md#92-ledger),
  [9.3](master-spec.md#93-cash-checks),
  [11.6](master-spec.md#116-objectives) (`keep_cash_above`, failures
  on one tick),
  [11.8](master-spec.md#118-ledger-entry-kinds); item 4.
- Atoms: `vision_arch_gm`, `req_economy`, `rule_single_currency_label`,
  `rule_money_exact_micro_units`, `rule_ledger_append_only`,
  `rule_billing_on_the_first`, `rule_hosting_prorated_to_the_second`,
  `rule_box_billed_in_every_state`, `rule_customers_pay_in_advance`,
  `rule_unbilled_hosting_reported`, `rule_bankruptcy_below_overdraft`,
  `rule_failures_on_one_tick_ordered`, `rule_objective_keep_cash_above`.
- Revisions: none.
- Done when:
  - billing is exact over 28-, 29-, 30- and 31-day months and leap
    years, a resize pro-rated to the second;
  - no billing at tick 0 of a game starting on a 1st;
  - bankruptcy exactly below minus the overdraft (zero survives);
    several failures on one tick come in order;
  - money is conserved (balance = start + Σ entries) over seeded runs.
- Verification: chunk checks.

### Chunk 10 — Content: the v0.1 registry entries

Status: merged (w3, 46644b2)
Record: 10a dfb7d3b merged c407ba9 (early, so chunk 11 could build on
`engine.go`); 10b f564963 merged 46644b2. Added files `content/component.go`,
`values.go`, `timings.go`; also changed `cli/cli_test.go`. Beyond the spec,
reported to spec-writer: a stage 3 check `recover_after_with_auto_only`
(MS §11.4, absent from §12.1's list; without it a crash with `auto` and no
`recover_after` would panic in `Fire`), with fixture `recover-after-missing.yaml`.
Calls: `market_size` ≥ initial customers (§8.5) stated in the entry's
documentation, not checked; `weekly_table`'s `weekdays`/`weekend` and
`request_response`'s `steps` required; `customer_count` with `on` = `start`
is due at tick 0.
Wave: 3
Depends on: 4, 6, 7, 8, 9
Architecture capture: W3-a (shared with chunk 11): the interfaces
through which the simulation calls the entries (an action's
precondition and effect, an event kind firing with or without effect,
an objective's judgment, a sensor's sample, the trait models) and the
state access they get; the package that registers the entries, so
that `sim` and `content` import each other in one direction only.
The trait models' interfaces are `customers`' own (W2-c,
`module_customer_segment`): the registry entries wrap them and never
define a second set; `keep_cash_above` is judged from `ledger`'s cash
check result (W2-d), never by comparing the balance again. W3-a leaves
stage 3's cross-parameter checks in the loader, keyed on the parameter
names the entries declare.

- Goal: the simplest catalogue as registry entries, each with its
  parameters, its behaviour and its documentation.
- Scope: in: **first, `internal/registry/engine.go`** (W3-a): the
  methods the simulation calls on the registries' element types, their
  value types, and `Game` with the box states and changes; and
  `CheckComplete` in `registry.go` requiring each trait model to
  implement its trait's interface. The chunk commits it before the
  entries, so chunk 11 builds against it. Then one file per entry:
  components `server` and `database`
  (§11.1 defaults and ranges) and sizes; segment kind `self_serve` and
  its six trait models, each entry wrapping the model `customers`
  implements behind its trait's interface; actions `restart` and
  `resize` (preconditions
  on the player's own action only, D53; effects, `boot_time`, billing
  at the new size, replacing an OOM restart); event kind `crash` and
  its timings `at` and `window` (the draw from `event:<id>`); the three
  objectives with their statuses; sensor `host_metrics_basic` (integer
  percents rounded half up, no data); the notice kinds and the ledger
  entry kinds; full documentation for each, the completeness test
  passing; `internal/cli/registries.go` returning these entries' set
  (chunk 6 left it empty) and the scenario schema regenerated from it.
  **The parameter names stage 3 keys on** (chunk 6): a journey step's
  box is `steps[].box`; the journey model's `timeout` and `apdex_t`;
  the satisfaction model's `rise_time` and `fall_time`; an objective's
  instant is `on` (which may equal `end`). The entries use these names
  and the checks stay in the loader, so chunk 6's fixtures per rule pass
  unchanged. **One more stage 3 check** (spec D99), in the loader and
  keyed on the name `base_mem_mb` like the others: each box's value,
  after defaults, at most the `ram_mb` of its size and of every size in
  its availability list, else the finding `base_mem_above_ram`, with
  an invalid fixture.
  **Registry values map onto the models' parameter structs**
  (chunk 8: `customers`' `*Params`, a list read into a
  `[24]float64`, durations as durations, an absent `market_size` as
  `customers.NoMarketSize`, −1); each entry's defaults are the master
  spec's (§8.5, §11), so `Default*Params` and the entry agree. Chunk 6's
  stand-in entries and their defaults are test code only: the real
  entries replace them in the binary's set, `schema/scenario-v1.schema.json`
  is regenerated with the real defaults and ranges, and
  `internal/scenario/testdata/standins.schema.json` changes only if the
  stand-ins themselves change.
  Out: the tick loop that calls them (chunk 11).
- Files: `internal/registry/engine.go`, `internal/registry/registry.go`,
  `internal/registry/registry_test.go`,
  `internal/registry/engine_test.go`, `internal/content/` (about
  fifteen small files, one per entry), `internal/content/content_test.go`,
  `internal/cli/registries.go`, `schema/scenario-v1.schema.json`,
  `internal/scenario/semantics.go`, `internal/scenario/fixtures_test.go`,
  `testdata/scenarios/invalid/base-mem-above-ram.yaml`.
- Spec sections: [11.1](master-spec.md#111-components),
  [11.2](master-spec.md#112-segment-kind-self_serve-and-its-trait-models),
  [11.3](master-spec.md#113-actions),
  [11.4](master-spec.md#114-event-kind-crash),
  [11.5](master-spec.md#115-sensor-host_metrics_basic),
  [11.6](master-spec.md#116-objectives),
  [11.7](master-spec.md#117-notices),
  [11.8](master-spec.md#118-ledger-entry-kinds),
  [12.1](master-spec.md#121-stages) (stage 3),
  [13.3](master-spec.md#133-availability); items 3, 10, 18.
- Atoms: `vision_arch_gm`, `req_simplest_catalogue`,
  `module_content`, `api_registry_entry_interfaces`,
  `api_entry_state_access`, `rule_registry_entry_contract`,
  `rule_segment_traits_are_models`, `rule_seeded_random_streams`,
  `rule_absent_data_is_data`,
  `rule_restart_action`, `rule_resize_action`, `rule_crash_event`,
  `rule_event_timing_fixed_or_windowed`,
  `rule_event_declares_felt_or_unnoticed`,
  `rule_host_metrics_basic_sensor`, `rule_objective_survive`,
  `rule_objective_customer_count`, `rule_objective_keep_cash_above`,
  `rule_notice_kinds`, `rule_ledger_append_only`.
- Revisions: `rule_validator_reference_checks` (stage 3 also checks
  each box's `base_mem_mb` against the RAM of its sizes, spec D99, and
  that a crash's `recover_after` is given when its `recovery` is
  `auto`, and only then, spec D101); `rule_objective_customer_count`
  (an `on` equal to `start` is judged after tick 0, spec D103).
- Done when:
  - a trait model registered for a trait without that trait's
    interface fails the completeness check;
  - every entry is registered with its parameters and complete
    documentation;
  - the §10.4 example loads against the real entries, and the committed
    schema is current, with the real defaults;
  - each trait model's entry builds the model's parameter struct from
    its registry values, defaults equal to `customers`' own, and a
    segment without `market_size` gets `NoMarketSize`;
  - against the real entries, chunk 6's fixtures `timeout-too-short`,
    `rise-time-below-fall-time` and `unknown-reference-journey-step`
    give the same findings (code, path, line), and an objective whose
    `on` equals `end` loads;
  - each action's precondition depends only on the player's own action
    in progress;
  - a windowed crash draws the same tick for the same seed, anywhere in
    its window, both ends included;
  - a box whose `base_mem_mb` is above the RAM of its size, or of a size
    in its availability list, is refused at stage 3 with
    `base_mem_above_ram`, and one equal to the RAM loads.
- Verification: chunk checks.
- Split rule: 10a `engine.go` and the completeness check (first),
  components, sizes, segment kind and trait models, sensor, notice and
  ledger kinds; 10b actions, the crash and its timings, objectives, the
  `base_mem_mb` check.

### Chunk 11 — The simulation core

Status: merged (w3, 5485803)
Record: 11a 1013333, 11b a03ca0d, merged 5485803. No deviation from the
spec; `engine.go` unchanged. Calls: hook layers `queue`, `flow`, `minute`,
`checks`, `day`; the encoding's fixed-count sections carry no length
prefix, bankrupt written −1 in the failure list; objectives judged on
cash-check ticks, their dated tick and the last tick, a failure leaving the
rest unresolved, `survive` failing alongside bankruptcy, a won game's
reason `end`; `objective_met` only before the end; customer-minutes of bad
service add N × Asum/60 for each minute with traffic below adequacy;
accessors for chunks 13 and 14 (`Boxes`, `BoxState`, `Readings`,
`Customers`, `Balance`, `Objectives`, `Encode`, …); `New` refuses anything
but one segment. Risk: `complete()` derives the finished action's kind from
`restart`/`resize` by name.
Wave: 3
Depends on: 6, 7, 8, 9, 10
Architecture capture: W3-a (with chunk 10); W3-b: the canonical state
encoding (what it covers, field order) and the checkpoint record; the
queue's classes; the notice record (tick, kind, severity, text and
fields) and how a tick hands its notices out, in order, to the caller
that journals them (chunk 17's session); the per-layer timing hook
`archgm bench` reads.

- Goal: the deterministic tick loop: a scenario and an action log
  produce one game, with daily checkpoints, identical on every run.
- Scope: in: the clock and calendar (§6.1), the 366-day limit; the
  state built from a scenario; the queue sorted by class and sequence
  (billing then cash checks, internal completions, scenario events,
  player actions); the tick order's steps 1 to 6 (§6.3) and the layers
  (§6.2); box states with their generation counter, stale completions
  ignored, OOM restarts and auto-recovery (§7.3, §7.5); **the flow
  step each tick** (`flow.Run`, W2-b): each box's `Backlog` from the
  previous tick's `flow.BoxOutput` carried back as its input, a box's
  `OOM` signal acted on (the OOM restart), the path's step order kept
  stable within a minute (`Minute.Boxes` is indexed by step position);
  **the ledger each tick** (W2-d): built from the scenario
  (`ledger.Config`, size prices once by size id, boxes by index in
  scenario order), `ledger.Meters().Add` for every box on every tick
  whatever its state (up, down, restarting, resizing), at the new size
  from the tick a resize starts (MS §9.2), and `Bill` on every billing
  tick; actions applied
  at their stamp; the game checks, the end and the result (§11.6,
  player and omniscient parts), a tick's failures taken from chunk 9's
  cash check result (bankruptcy, then the `keep_cash_above` objectives
  in file order) and merged with the other objectives' failures,
  bankruptcy first, then the objectives in file order, never
  recomputed; **the notices of §11.7**, each emitted
  at its moment with its severity: `game_started` at tick 0 with the
  briefing, `customers_lost` (with the count by cause) and
  `customers_won` at the end of a minute, `billing` after each batch,
  `action_started` when a player action applies, `action_completed`
  when a restart or resize finishes, `objective_met`,
  `objective_failed`, `game_ended` with the result; none for what
  happens to a box unprompted; day checkpoints (canonical encoding,
  SHA-256), taken as MS §6.3 says (spec D98); NaN and infinity aborts;
  `Step(n)` returning why it stopped; a per-layer timing hook, off by
  default; **the sensors sampled at the minute layer**, each box's
  latest readings kept as game state (encoded), which chunk 13's alerts
  and chunk 14's views read; **`Options.Without`**, a game built
  without some events (the validator's healthy and ablation runs), and
  **`Events()`**, each event's drawn tick and outcome (validator
  stage 5, `replay --events`): chunks 15 and 18 don't touch `sim`, so
  chunk 11 provides both (`module_simulation`). Out: the alert
  step (chunk 13); submission checks (chunk 17); the notices journal
  and `since` (chunk 17).
- Files: `internal/sim/clock.go`, `internal/sim/state.go`,
  `internal/sim/queue.go`, `internal/sim/tick.go`,
  `internal/sim/boxes.go`, `internal/sim/encode.go`,
  `internal/sim/result.go`, `internal/sim/notices.go`,
  `internal/sim/sim_test.go`.
- Spec sections: [6.1](master-spec.md#61-clock),
  [6.2](master-spec.md#62-layers-and-cadences),
  [6.3](master-spec.md#63-tick-processing-order),
  [6.6](master-spec.md#66-state-hash-and-checkpoints),
  [7.5](master-spec.md#75-box-states),
  [9.3](master-spec.md#93-cash-checks),
  [11.5](master-spec.md#115-sensor-host_metrics_basic),
  [11.6](master-spec.md#116-objectives),
  [11.7](master-spec.md#117-notices); items 1, 3, 4, 7.
- Atoms: `vision_arch_gm`, `contract_arch_gm`,
  `module_simulation`, `specification_state_encoding`,
  `entity_notice`, `api_entry_state_access`,
  `req_deterministic_simulation`, `rule_tick_is_one_game_second`,
  `rule_real_utc_calendar`, `rule_tick_processing_order`,
  `rule_slow_layers_read_minute_integrals`,
  `rule_daily_state_checkpoints`, `rule_action_stamped_with_current_tick`,
  `rule_one_action_per_box_or_rule_per_tick`, `req_box_states`,
  `rule_player_action_replaces_pending_recovery`,
  `rule_out_of_memory_kill`, `rule_box_billed_in_every_state`,
  `req_winning_and_losing`, `rule_objective_status`,
  `rule_failures_on_one_tick_ordered`, `rule_end_of_game_result`,
  `rule_box_changes_unannounced`, `rule_notice_kinds`,
  `rule_billing_on_the_first`, `rule_bankruptcy_below_overdraft`,
  `rule_saturation_builds_backlog_then_rejects`,
  `rule_churn_counted_by_cause`, `rule_unbilled_hosting_reported`,
  `rule_customers_not_won_tracked`, `rule_host_metrics_basic_sensor`.
- Revisions: `rule_tick_processing_order` (step 4 no longer takes the
  checkpoint; spec D98), revised by the documentalist at the wave sync.
- Done when:
  - a tick runs its steps in §6.3's order; an action stamped `n` applies
    in tick `n`'s queue phase;
  - a game started at 00:00 UTC records its first checkpoint at tick
    86400, hashing the state once that day's last tick has run;
  - with an event left out, it never fires and every other event fires
    at the same tick; `Events()` gives each event's drawn tick and
    outcome;
  - a box's sensor readings change only at a minute's end, and give no
    data for a minute the box was never up;
  - every box-state transition of §7.5 is covered, including a restart
    during an auto-recovery wait and one during an OOM restart;
  - a saturated box's backlog grows across ticks (carried back, not
    reset), and memory past its RAM restarts it;
  - a box billed while down and one billed while resizing: each is
    metered every tick of the month, the resizing one at its new size
    from the tick the resize starts, and the next bill charges exactly
    those seconds;
  - the same run twice ends on the same state hash; money is conserved
    and customers never negative over seeded runs;
  - several failures on one tick are reported in order, and the result
    carries every field of §11.6;
  - a seeded run emits each notice kind of §11.7 at its moment, with
    its severity (`game_ended` critical if lost, info if won), and a
    crash, an OOM restart and an auto-recovery emit none.
- Verification: chunk checks.
- Split rule: 11a clock, state, queue, tick order and layers, encoding
  and checkpoints, the timing hook, `Options.Without`; 11b box states
  and completions, actions and events applied, `Events()`, the sensor
  readings, game checks, end and result, the notices.

### Chunk 12 — The save document

Status: merged (w3, fcfcaa3)
Record: d750be5, merged fcfcaa3. No deviation from the spec. Also changed
`internal/cli/cli_test.go`. Calls: shape checks also require a non-empty
`engine` and `scenario.id`, `scenario.document` an object, required fields
present and not null, and refuse miscased and repeated keys; an action's
`kind` is only checked non-empty and its tick against the save's tick is
left to replay; `Encode` checks shape before writing; file errors wrap the
OS error; no directory fsync after the rename.
Wave: 3
Depends on: 6
Architecture capture: W3-c: the save document's Go type and JSON
(§15.1) and its schema.

- Goal: a save is read and written exactly, strictly and atomically.
- Scope: in: the document of §15.1 (status `in_progress` or `ended`,
  the action log with alert actions, the checkpoints); pretty JSON in a
  stable key order; strict reading (16 MiB, unknown fields and trailing
  data refused); the atomic write (write, then rename);
  `archgm schema save` and its committed schema, which `make generate`
  also writes and `CLAUDE.md`'s list of generated files names. `save`
  holds documents and their files only, and imports neither `session` nor anything
  above it (MS §5.1); the engine version it records read from
  `internal/version` (chunk 6, spec D80), never from `cli`. Out: replay
  (chunks 17, 18, in `session`), the snapshot file (chunk 19).
- Files: `internal/save/document.go`, `internal/save/io.go`,
  `internal/save/document_test.go`, `internal/cli/schema.go`,
  `schema/save-v1.schema.json`, `Makefile`, `CLAUDE.md`.
- Spec sections: [15.1](master-spec.md#151-the-save-document),
  [14.6](master-spec.md#146-http) (Limits); items 9, 14.
- Atoms: `vision_arch_gm`, `req_save_and_replay`, `entity_save_document`,
  `module_save`, `rule_save_document_contents`, `rule_save_input_bounded`.
- Revisions: none.
- Done when:
  - a save round-trips byte for byte;
  - an oversized save, an unknown field and trailing data are refused;
  - an interrupted write leaves the previous save intact.
- Verification: chunk checks.

### Chunk 13 — Alert rules in the engine

Status: merged (w4, 5752ccd)
Record: 13a ca6e0d1 merged ece534f (the read surface and conditions,
first, for chunks 14 and 15); 13b 1bb0fad merged 5752ccd (the alert
engine; it also moved chunk 16's calls to `Step(n, false)`). Added files
`observables.go`, `conditions.go`, `alerts.go`. No deviation from the
spec. Calls: `GrantGame = "game"`; units percent, count, money, number
(a sensor observable is percent); `AlertStatus{Rule, Condition, State}`
with states resolved, firing, acknowledged (0 to 2); `AlertChange` kinds
fired, resolved, acknowledged, deleted; `MaxAlertRules = 32`;
`journey.tick_*` read no data on a tick without exposure, `journey.apdex`
and `journey.error_rate` for a minute below `customers.MinTraffic`; a
misfit alert action panics when queued or applied (its caller checks
first).
Wave: 4
Depends on: 11
Architecture capture: W4-a, recorded at the preflight and shared with
chunks 14 and 15: the observable names (`specification_observable_names`)
and the read surface (`api_game_reads`), the condition grammar
(`specification_alert_conditions`), the alert engine and `Step`'s
stop-on-alert (`module_alert_engine`), the alert log's entry
(`entity_alert_change`); the alerts as section 10 of
`specification_state_encoding`, the checkpoint after the alert step.

- Goal: the player's alert rules are game state, evaluated in the
  tick's last step, and can stop a run at the firing tick.
- Scope: in: the conditions of §14.3 (box thresholds, no data,
  customers, money); evaluation at minute ends, cash-batch ticks and a
  rule's creation tick; a threshold against no data is false; the
  states and their transitions, deletion resolving; at most 32 rules;
  the alert actions applied in the queue phase; the alert log (fired,
  resolved, acknowledged, deleted, with the observed value); the alert
  state in the hash; `Step(n, stopOnAlert)`. Out: the checks made when
  an alert action is submitted (chunk 17); the speed (chunk 21).
- Files: `internal/sim/alerts.go`, `internal/sim/conditions.go`,
  `internal/sim/observables.go`, `internal/sim/alerts_test.go`,
  `internal/sim/tick.go`, `internal/sim/encode.go`,
  `internal/sim/state.go`, `internal/sim/queue.go`,
  `internal/sim/boxes.go`.
- Spec sections: [6.3](master-spec.md#63-tick-processing-order) (step
  7), [14.3](master-spec.md#143-alert-rules),
  [13.2](master-spec.md#132-the-player-view-in-v01); items 1, 15.
- Atoms: `vision_arch_gm`, `req_alert_rules`,
  `rule_alert_condition_forms`, `rule_alert_evaluation_points`,
  `rule_alert_lifecycle`, `rule_alert_actions_are_player_actions`,
  `rule_notices_are_not_alerts`, `rule_tick_processing_order`,
  `rule_daily_state_checkpoints`,
  `rule_step_is_the_only_way_time_moves`,
  `rule_stepping_runs_past_alerts`, `rule_absent_data_is_data`,
  `rule_observables_granted_by_sensors`,
  `specification_state_encoding`, `module_simulation`,
  `specification_observable_names`, `api_game_reads`,
  `specification_alert_conditions`, `module_alert_engine`,
  `entity_alert_change`.
- Revisions: `module_simulation` (`Step(n, stopOnAlert)`, the reason
  `StopAlert`, the layer `LayerAlerts` making six, `QueueAlert`, the
  read surface of `api_game_reads`).
- Done when:
  - a rule fires when its condition becomes true, resolves when it goes
    false and fires again; an acknowledged alert cannot fire again
    until it has resolved; deleting a rule resolves its alert;
  - a crash fires `app.cpu=nodata` and resolves `app.cpu>80`;
  - `Step` with stop-on-alert stops after the firing tick, and without
    it runs on;
  - two games differing only in their alert state hash differently.
- Verification: chunk checks.

### Chunk 14 — Views and availability

Status: merged (w4, d848347)
Record: bd55834 merged d848347. Files as listed. No deviation from the
spec. Calls: the listing function is `avail.List` (Go can't name a type
and a function `Listing`; `module_availability` to follow at the sync);
an ended game still lists actions by the three layers (the spec is
silent, sent to spec-writer); a resize's box `action.size` is a size
object; objective `params` keys in byte order; `avail` keeps its own
`Size` so it doesn't import `view`; `api: 1` first in the listing as the
atom says (MS §13.3's example lacks it, sent to spec-writer).
Wave: 4
Depends on: 10, 13
Architecture capture: W4-b, recorded at the preflight: the views
(`module_view`) and their state document (`entity_state_document`),
the listing (`module_availability`) and its document
(`entity_actions_listing`); it reads the game through W4-a.

- Goal: every client sees exactly what a player may see, and is offered
  exactly what a player may do.
- Scope: in: the player and omniscient views; observables granted by
  the game (business) or by sensors; the state document's `costs`
  object after `unbilled` (`recurring_expenses`, each id, label and
  amount, in scenario order, then `overdraft`; scenario constants, not
  observables); what is hidden (§13.2), the box
  state shown only while the player's own action runs on it; the result
  in both views; availability's three layers, the listing with its
  parameter enums (resize's size enum found by the parameter's name
  `size`; `registry.Action` gains no method) and `more_locked`;
  `Listing.Find` for chunk 17's submission check; an alert condition
  checked against the player view (`unknown_observable`). Out: history
  storage (chunk 17).
- Files: `internal/view/view.go`, `internal/view/observables.go`,
  `internal/view/view_test.go`, `internal/avail/avail.go`,
  `internal/avail/avail_test.go`.
- Spec sections: [13.1](master-spec.md#131-views),
  [13.2](master-spec.md#132-the-player-view-in-v01),
  [13.3](master-spec.md#133-availability),
  [9.3](master-spec.md#93-cash-checks); item 13.
- Atoms: `vision_arch_gm`, `req_visibility_and_availability`,
  `rule_two_views`, `req_player_view`, `rule_absent_data_is_data`,
  `rule_observables_granted_by_sensors`,
  `rule_availability_three_layers`,
  `rule_preconditions_depend_on_visible_state`,
  `rule_unavailable_actions_absent`, `rule_end_of_game_result`,
  `rule_resize_action`, `rule_alert_condition_forms`, `module_view`,
  `entity_state_document`, `module_availability`,
  `entity_actions_listing`.
- Revisions: `entity_state_document` (the `costs` object after
  `unbilled`) and `req_player_view` (the recurring expense lines and
  the overdraft visible), spec D111, unless the sync has updated them
  first.
- Done when:
  - the player view shows exactly §13.2's observables;
  - the first scenario's tick-0 player document carries `costs` with
    its one expense line (`tools`, `"40.00"`) and `overdraft` `"0.00"`;
  - two states differing only in hidden fields give the same player
    view, the same listing and the same alert evaluations;
  - an action absent from the scenario is absent from the listing, and
    `more_locked` says the engine has more.
- Verification: chunk checks.

### Chunk 15 — The validator

Status: merged (w4, 6c2b4c1)
Record: 15a 58bba22 (the two stage 3 changes, stages 4 to 7, the
ablation); 15b 9d64e3f (the report, the warnings, `archgm validate`, the
report schema) merged 6c2b4c1. Added file `internal/validate/schema.go`
(the schema generator, since `validate` may not import `save`), tests in
`report_test.go` and `internal/cli/validate_test.go`; eight warning
fixtures over a `no-warnings` base. No deviation from the spec. Calls:
the lowest balance also sampled at a run's last tick; runway null when
monthly costs are ≤ 0; `felt_event_after_last_billing` also fires with
no billing day; customers and bad-service customer-minutes summed over
segments, the settle level on segment 0; `--write` only for a file
named `scenario.yaml` (else exit 2).
Wave: 4
Depends on: 6, 10, 11, 13
Architecture capture: W4-c, recorded at the preflight: the runs, the
measurements and the verdict (`module_validate`), the report document
and its schema (`entity_validation_report`); its runs read the game
through W4-a (per-minute satisfaction, Apdex, response time, cash).

- Goal: `archgm validate` is the deterministic gate: well-formed, runs,
  every event fires, each felt or unnoticed as declared.
- Scope: in: stages 1 to 3 taken as the scenario loader reports them
  (chunk 6's finding document; W3-a left stage 3's cross-parameter
  checks in `scenario`); one stage 3 check added to the loader,
  `market_size_below_initial_customers` (each segment's `market_size`,
  when given, at least its `initial_customers`; spec D102), keyed on
  the parameter names like chunk 10's, with its invalid fixture;
  `journey` added to the reserved identifiers (`reserved_id`, spec
  D110);
  stages 4 to 7, through `sim`'s `Options.Without` and `Events()`
  (chunk 11) (the idle and healthy runs, events firing with effect, an
  ablation run per event against `expect`, the determinism repeat); the felt, unnoticed and ambiguous thresholds;
  the report (summaries, the lowest balance, the runway at zero
  customers, the settle level over the last seven days, drawn ticks,
  felt measurements) and its warnings; text and `--json`, `--write`,
  the exit statuses; the report's schema, printed by `archgm schema
  validation-report` (spec D109) and regenerated by `make generate`;
  valid fixtures of a few game days per warning; M2b at the gate on
  the first scenario's file
  (`testdata/scenarios/valid/first-server/scenario.yaml`, the §10.4
  example). Out: whether a scenario can be won (the playtest).
- Files: `internal/validate/validate.go`,
  `internal/validate/ablation.go`, `internal/validate/report.go`,
  `internal/validate/warnings.go`, `internal/validate/validate_test.go`,
  `internal/cli/validate.go`, `internal/cli/commands.go`,
  `internal/cli/schema.go`,
  `schema/validation-report-v1.schema.json`, `Makefile` (`generate`),
  `CLAUDE.md` (the generated files' list),
  `testdata/scenarios/valid/`; `internal/scenario/semantics.go`,
  `internal/scenario/values.go` and their tests (the `market_size`
  check, `journey` reserved),
  `testdata/scenarios/invalid/market-size-below-initial-customers.yaml`.
- Spec sections: [8.5](master-spec.md#85-parameters-and-defaults),
  [10.3](master-spec.md#103-values), [12.1](master-spec.md#121-stages),
  [12.2](master-spec.md#122-felt-and-unnoticed),
  [12.3](master-spec.md#123-report), [12.4](master-spec.md#124-cost),
  [14.5](master-spec.md#145-cli); items 10, 11.
- Atoms: `vision_arch_gm`, `req_validator`, `req_headless_tools`,
  `req_scenario_values`, `entity_scenario_finding`,
  `rule_validator_reference_checks`, `rule_felt_or_unnoticed_by_ablation`,
  `rule_validator_report_contents`, `rule_validator_warnings`,
  `rule_supported_topology`, `rule_event_declares_felt_or_unnoticed`,
  `module_validate`, `entity_validation_report`,
  `specification_observable_names`, `api_game_reads`.
- Revisions: `rule_validator_reference_checks` (stage 3 also checks
  `market_size` against the segment's initial customers, spec D102);
  `entity_scenario_finding` (its stage 3 codes add
  `base_mem_above_ram` and `recover_after_with_auto_only`, which chunk
  10 built, and `market_size_below_initial_customers`);
  `req_headless_tools` (`archgm schema` also prints
  `validation-report`, spec D109, the business wording delegated:
  call L63); `req_scenario_values` and
  `specification_observable_names` (`journey` reserved, spec D110).
- Done when:
  - an unnoticed event leaves satisfaction, customers and the ledger
    bit-identical; a felt one differs by 0.01 or a customer; an event
    in between is refused as ambiguous;
  - each warning of §12.3 has a fixture that raises it;
  - an event that fires without effect in the idle run is refused;
  - a segment whose `market_size` is below its `initial_customers` is
    refused at stage 3 with `market_size_below_initial_customers`, one
    equal to them loads, and one without `market_size` loads;
  - a box or segment whose id is `journey` is refused at stage 3 with
    `reserved_id`;
  - the committed report schema is what `archgm schema
    validation-report` prints.
- Verification: chunk checks; M2b at the wave
  gate.
- Split rule: 15a the two stage 3 changes, stages 4 to 7 and the
  ablation; 15b the report, the warnings, the commands and the schema.

### Chunk 16 — Bench and the tick measurement

Status: merged (w4, 9b3d4b8)
Record: a828822, merged 9b3d4b8. No deviation from the spec. Added
`internal/cli/bench_test.go`. Calls: the overall figure comes from a run
without the layer hook and the per-layer figures from a second run with it
(the hook reads the clock twice per layer, about 19 ns each); layers are
whatever the hook reports; exit statuses per MS §14.5; the report prints
the host name and date. `BenchmarkTick` restarts at tick 0, so use a long
`-benchtime` or the CLI for the figure of record.
Wave: 4
Depends on: 11
Architecture capture: none.

- Goal: the cost per tick is measured, overall and per layer, as early
  as the loop exists.
- Scope: in: `archgm bench <scenario> [--days n]` (nanoseconds per
  tick overall and per layer, ticks per second, the processor and Go
  version); a Go benchmark of the same loop; the §10.4 example as its
  fixture, the existing
  `testdata/scenarios/valid/first-server/scenario.yaml` (six weeks),
  which chunk 15's M2b also uses; `make bench`. It steps with
  `Step(n, false)` once chunk 13 has merged (whichever of the two
  merges second adapts the call), and its per-layer report lists every
  layer of the hook, the alerts layer included once 13 is in. Out: live
  speed (chunk 21).
- Files: `internal/cli/bench.go`, `internal/cli/commands.go`,
  `internal/sim/bench_test.go`, `Makefile` (shared with chunk 15).
- Spec sections: [17.4](master-spec.md#174-performance-budget),
  [18.3](master-spec.md#183-indicative-parameters); item 22.
- Atoms: `vision_arch_gm`, `req_performance_budget`.
- Revisions: none.
- Done when: `archgm bench` reports the overall and per-layer cost of
  the fixture, and the Go benchmark runs.
- Verification: chunk checks; M2 at the wave gate.

### Chunk 17 — The session

Status: merged (w5, 62b9b9c)
Record: 17a dc0f493 merged c7a701a (with `act.go` and all the
submission checks, since the replay submits through them); 17b 723ef96
merged 62b9b9c (the submission checks' tests). Files as listed. Calls,
for spec-writer at the wave's end: `Error.Result` on `game_ended` holds
the player view's result (the captured `Act`/`Alert*` take no view; an
omniscient caller replaces it); a history `Sample` is dated at its
minute's start, holding the minute-end value; `Result` embeds
`view.Result` plus `omniscient`; `Step(0)` is `invalid_params`; `Save()`
keeps a loaded save's `engine`; `Replay` runs `doc.Check()` first and
skips actions before its starting tick (for chunk 19).
Wave: 5
Depends on: 6, 12, 13, 14
Architecture capture: W5-a: the session's Go API (§14.1's operations
and their error documents) and the session state kept beside the
simulation (the journals: notices and alert log, the ledger's journal
being game state read through `Game.LedgerEntries`; the 14-day
minute histories), which chunks 18 and 19 build on; **the one replay**,
in `internal/session/replay.go`: it runs a save's actions from a given
session state (a new game at tick 0, or a state restored from a
snapshot) to the save's tick, verifying every checkpoint it passes and
naming the first diverging day, with options chunk 18 fills in (each
event's tick and effect, re-recording) and a per-tick observer chunk
20's stream uses; the package split of MS §5.1 (spec D67): `session`
imports `save` for the documents and their files, never the reverse.
W5-a builds on W4-a and W4-b: the alert log from
`Game.TakeAlertChanges`, the alert actions checked with
`Game.CheckCondition` and `Game.Alerts()`.

- Goal: one deterministic game object every client goes through, with
  the one-action-per-tick rule enforced at submission.
- Scope: in: `new` (stages 1 to 3), `load` (a full verified replay
  through the session's replay, naming the first diverging day),
  `state`, `history` (every player observable, the business figures
  included: one sample per minute, a business figure's value at the
  minute's end; 14 days; in either view, any other observable refused
  with `unknown_observable`; `from`/`to` selecting [`from`, `to`), spec
  D118), `actions`, `act`, the alert actions, `alerts`,
  the journals with `since` (entries at or after it; the ledger's read
  from `sim`'s new `Game.LedgerEntries(since)`, spec D120),
  `step(ticks, stop_on_alert)`, `result` (none while the game runs,
  spec D118), `save`; submission checks: the listing, parameters, at most one
  action per box and one alert action per rule per tick, the rule count
  with the rules already set for the tick (`already_pending`,
  `too_many_rules`), the alert errors of §14.3; a box action checked
  against `avail.List(g, sc, set)`'s listing with `Listing.Find`, and
  its `size` against the listed size enum (a size object; no `registry`
  method); an alert action checked (`CheckCondition`, the rule count)
  before it is queued, since a misfit one panics in `sim`; an ended
  game (spec D115): `actions` gives the empty listing (`actions` `[]`,
  `more_locked` false) and every action or alert action is refused
  with `game_ended`, carrying `result` in the caller's view (spec
  D117), before the listing is checked, `avail.List` left
  as chunk 14 built it; `act` answering
  "accepted, stamped tick n"; error documents (code, message, path;
  `result` on `game_ended`).
  Out: snapshots (chunk 19); joining, speed, waiting (chunk 21).
- Files: `internal/session/session.go`, `internal/session/act.go`,
  `internal/session/journals.go`, `internal/session/history.go`,
  `internal/session/replay.go`, `internal/session/session_test.go`,
  `internal/session/replay_test.go`, `internal/sim/state.go`
  (`Game.LedgerEntries(since)`).
- Spec sections: [14.1](master-spec.md#141-session-operations),
  [6.3](master-spec.md#63-tick-processing-order),
  [13.3](master-spec.md#133-availability),
  [15.2](master-spec.md#152-replay); items 1, 7, 12, 13, 15.
- Atoms: `vision_arch_gm`, `req_engine_api`, `req_session_operations`,
  `rule_step_is_the_only_way_time_moves`,
  `rule_api_errors_have_stable_codes`,
  `rule_speed_never_changes_the_game`,
  `rule_one_action_per_box_or_rule_per_tick`,
  `rule_alert_actions_are_player_actions`,
  `rule_action_stamped_with_current_tick`,
  `rule_unavailable_actions_absent`, `rule_denials_visible_but_blocked`,
  `rule_end_of_game_result`, `req_save_and_replay`,
  `rule_replay_verifies_checkpoints`.
- Revisions: `req_session_operations` (history serves every player
  observable), spec D112; `entity_actions_listing` (empty once the game
  has ended), spec D115; `rule_unavailable_actions_absent` (once the
  game has ended the listing is empty; actions refused with
  `game_ended` before the listing), spec D115; `api_game_reads` and
  `module_simulation` (the new `Game.LedgerEntries` read), spec D120;
  each unless the sync has updated it first.
- Done when:
  - `history` serves each of the first scenario's nine player
    observables, `cash` and `customers` included, one sample per minute;
  - on an ended game, `actions` is empty with `more_locked` false, and
    `act` and each alert action are refused with `game_ended`, carrying
    the result;
  - a second action on the same box, or alert action on the same rule,
    in one tick is refused with `already_pending` and not logged, and
    every accepted action applies;
  - a tampered save fails to load, naming the first diverging day;
  - each operation of §14.1 is reachable from Go.
- Verification: chunk checks.
- Split rule: 17a new, load and the replay, step, journals, histories,
  result, save; 17b `act`, the alert actions and their submission
  checks.

### Chunk 18 — Replay and the golden replays

Status: merged (w5, dc1290c)
Record: 48d2d36 merged dc1290c. Files as listed. No deviation from the
spec. Calls: `--events` replaces the result in the output; `--json`
prints the result document alone (`null` while running, D118); six
two-day golden cases (saturation, out-of-memory, bankruptcy, resize,
alert-lifecycle, arbitrary-ticks), the last a recorded case with no
sources so the re-record path runs; the harness submits through the
session's public `Act`/`Alert*`. Risk for chunks 23 and 31:
`Rerecord` keeps the replay's strict end checks, so a model change that
moves a game's end fails re-recording instead of rewriting the save.
Wave: 5
Depends on: 12, 17
Architecture capture: W5-b: the golden directory's layout (§15.3) and
`archgm replay`'s flags.

- Goal: any save replays exactly, and a short golden set proves it at
  every push.
- Scope: in: `archgm replay <save> [--verify] [--events] [--rerecord]
  [--view]`; `--events` lists each event's tick and whether it fired
  with effect (from `sim`'s `Events()`, chunk 11); `--rerecord` rewrites the checkpoints and the engine
  version; the version mismatch message; the golden harness, an
  external test package (`package save_test`) so it may import
  `session` (and later `stream`) without a cycle
  (`testdata/golden/<name>/`, the package's own `-update-golden` flag,
  run by `make golden` as `go test ./internal/save/ -run TestGolden
  -update-golden`, spec D119) with
  `game.save.json` and `result.json`; `--rerecord` with `--verify` a
  usage error, exit 2 (spec D119); `--events` and `--rerecord` added
  as options of chunk 17's replay in `session`, never a second replay;
  the short set: saturation, OOM,
  bankruptcy, a resize, an alert that fires, resolves, is acknowledged
  and is deleted, a hand-written action log with arbitrary stamps. Out:
  `stream.ndjson` and `--stream` (chunk 20); the whole-game set
  (chunks 23, 31).
- Files: `internal/session/replay.go`, `internal/session/replay_test.go`,
  `internal/save/golden_test.go` (`package save_test`),
  `internal/cli/replay.go`, `testdata/golden/`, `Makefile`.
- Spec sections: [15.2](master-spec.md#152-replay),
  [15.3](master-spec.md#153-golden-replays-and-reference-solutions);
  items 6, 7.
- Atoms: `vision_arch_gm`, `contract_arch_gm`, `req_save_and_replay`,
  `rule_replay_verifies_checkpoints`, `rule_replay_events_and_rerecord`,
  `rule_golden_replays`,
  `rule_daily_state_checkpoints`, `req_headless_tools`,
  `module_cli_commands`.
- Revisions: none.
- Done when:
  - the short golden set passes, with identical checkpoints and
    results;
  - `--verify` names the first diverging day of a tampered save;
  - `--rerecord` rewrites checkpoints and prints the new result.
- Verification: chunk checks.

### Chunk 19 — Snapshots

Status: merged (w5, 0fc65a5)
Record: 666c308 merged 0fc65a5. No deviation from the spec. Beyond the
Files line: `internal/ledger/meters.go` (`Meters.Restore`),
`internal/save/io.go` (`writeAtomic` shared), `internal/sim/decode_test.go`,
`internal/session/snapshot_bench_test.go` (M3:
`go test -run '^$' -bench 'LoadFromSnapshot|FullReplay' -timeout 30m
./internal/session`). The session part of the payload has no checksum of
its own (the file's covers it on disk); `MaxSnapshotSize` 64 MiB.
Wave: 5
Depends on: 12, 17
Architecture capture: W5-c: the snapshot file (its fields, encoding and
version) and its validity rule (§15.4); the file (the recorded fields,
the state payload, strict reading, the atomic write) in `save`, the
capture of a session's state into the payload, the validity check and
the restore in `session`.

- Goal: a save loads from the snapshot beside it in well under a
  second, and never differently from a full replay.
- Scope: in: the session state at a daily checkpoint encoded (the
  simulation's canonical encoding, the journals, the histories, the
  recorded fields of §15.4, and the simulation's outputs the encoding
  leaves out: the last tick's flow output, the last minute's Apdex and
  error rate, through `sim`'s `EncodeOutputs` and `Restore`, spec D120)
  and decoded, in `session`; the snapshot
  file and its atomic write beside a save, in `save`; the validity
  check (engine version, scenario hash, checkpoint tick, action count
  and prefix hash, the decoded state hashing to the checkpoint); `load`
  restoring a valid snapshot and running chunk 17's replay from it for
  the rest, else replaying in full. Out: who writes it and when
  (chunks 21, 22).
- Files: `internal/save/snapshot.go`, `internal/save/snapshot_test.go`,
  `internal/session/snapshot.go`, `internal/session/snapshot_test.go`,
  `internal/sim/decode.go`, `internal/session/session.go`.
- Spec sections: [15.4](master-spec.md#154-snapshots-a-cache-for-loading),
  [6.6](master-spec.md#66-state-hash-and-checkpoints),
  [17.4](master-spec.md#174-performance-budget); items 7, 22.
- Atoms: `vision_arch_gm`, `req_save_and_replay`,
  `rule_snapshot_is_a_load_cache`, `rule_daily_state_checkpoints`,
  `req_performance_budget`.
- Revisions: `specification_state_encoding` (its decoding now built),
  `module_save` (the snapshot file no longer "later"),
  `module_simulation` (`Restore`, `EncodeOutputs`), spec D120; each
  unless the sync has updated it first.
- Done when:
  - a session loaded from a snapshot equals the same session replayed
    in full: state, views, journals, histories, and the next days of
    play;
  - a snapshot that mismatches its save in any recorded field, or is
    corrupted, is ignored and the save replays in full.
- Verification: chunk checks; M3 at the wave gate.

### Chunk 20 — The state stream

Status: merged (w6, 4162a48)
Record: 20a 76bcfcc, 20b 97a46ec, merged 4162a48. No spec deviation.
Beyond the Files line: `internal/session/observe.go` (`Session.Observables`,
`Read`, `ActionLog`, `GrantGame`: the cutter's per-tick reads, since
`stream` may not import `sim`), `internal/stream/schema.go`; `stream`
also imports `money` and `registry`. Calls where the spec is open: the
frame's shape (sensor aggregates over minute samples; business figures
at the span's end; omniscient aggregates per tick and box states), the
message order within a tick (actions, ledger, notices, alert changes,
frame, end), null aggregates before the first minute ends, `--cadence`
without `--stream` or under 1 s a usage error. `Feed` must run after
every tick (chunk 21).
Wave: 6
Depends on: 17, 18
Architecture capture: W6-a: the stream messages (§14.7), the frame
cutter by game-time cadence shared by headless and live streams, and
the subscriber interface (bounded buffer, dropped when behind) the live
driver and the HTTP server use; `stream.ndjson` in the golden layout,
which chunk 23's whole-game set reuses.

- Goal: one message stream, rendered through a view, the same over SSE
  and NDJSON, golden-tested.
- Scope: in: the message types with `seq` and `tick`; frames with span
  aggregates (min, max, mean, last, each `null` for no data, and
  `samples`; a span that closes no minute repeats the latest sample)
  and the omniscient additions; the NDJSON and SSE encoders; frames cut by
  game-time cadence; subscribers with bounded buffers;
  `archgm replay --stream <out> [--cadence] [--view]`; `stream.ndjson`
  (1-hour cadence, omniscient) added to the golden set;
  `archgm schema stream`. From wave 5: the headless stream is cut
  through the replay's `ReplayOptions.Observer` (called after every
  tick, the replay then stepping one tick at a time), never a second
  replay; `--stream` writes its file and leaves `replay`'s output (the
  result, or the events, `--json` one document) as it is (spec D124);
  each of the six short golden cases gains its `stream.ndjson`, written
  by `make golden`, the arbitrary-ticks case through the re-record
  path. `--cadence` takes MS §10.3's duration in whole seconds (spec
  D130), parsed by `registry.ParseDuration`, exported beside
  `ParseUTCOffset`: whichever of chunks 20 and 22 merges first adds it,
  and the other keeps that one at its merge (spec D131). `schema
  stream` regenerated by `make generate` and listed in `CLAUDE.md`'s
  generated files (which already name the validation report's).
  Out: live frames by real time and `speed` messages (chunk 21, in
  `internal/stream/live.go`, on this chunk's cutter).
- Files: `internal/stream/messages.go`, `internal/stream/frames.go`,
  `internal/stream/encode.go`, `internal/stream/subscribe.go`,
  `internal/stream/stream_test.go`, `internal/cli/replay.go`,
  `internal/cli/schema.go`, `internal/registry/params.go`,
  `internal/save/golden_test.go`, `testdata/golden/`,
  `schema/stream-v1.schema.json`, `Makefile` (the generate list),
  `CLAUDE.md` (the generated files' list).
- Spec sections: [14.7](master-spec.md#147-the-state-stream); items 6,
  9, 12.
- Atoms: `vision_arch_gm`, `req_state_stream`,
  `rule_frames_carry_span_aggregates`, `rule_stream_cadence`,
  `rule_slow_subscriber_dropped`, `specification_state_stream`,
  `api_replay_command`, `specification_golden_layout`,
  `specification_session_replay`, `specification_package_dependencies`.
- Revisions: `req_state_stream` (the frame's `samples`; a span that
  closes no minute), spec D113, unless the sync has updated it first.
- Done when:
  - at `--cadence 10s`, a frame whose span closes no minute has
    `samples` 0 and repeats the latest sample: a value for a box that
    is up, never `null`;
  - a headless stream is a pure function of the save, the view and the
    cadence, and the golden streams match;
  - a 20-second outage between two frames shows in the frame's minimum;
  - the SSE and NDJSON encodings carry the same messages.
- Verification: chunk checks.
- Split rule: 20a messages, frames, NDJSON, `--stream`, the golden
  streams; 20b SSE encoding, subscribers, the schema.

### Chunk 21 — The live driver

Status: merged (w6, 9352045)
Record: 21a 152241b, 21b 65fa7f9, merged 9352045. Files as listed; no
spec deviation. The live log (D131): one JSON object per line,
`{"event","tick","real_time","status","target","reason"}`, `event`
join, leave or speed, `real_time` RFC 3339 UTC to the millisecond,
`reason` join, leave, shutdown, player, alert or until_reached; the end
is not logged. Calls for spec-writer: a save is also written when a game
is created (not in §14.2's list); an unreadable save at start is logged
and skipped; `speed_held` names the alerts in its message; an accepted
ack or delete releases the speed in its own tick; live frames without a
cadence cut at a batch ≥ 100 ms after the last. M4a:
`ARCHGM_M4A=1 ARCHGM_M4A_SECONDS=10 go test -count=1 -v -run
TestM4aAchievedSpeeds ./internal/stream/`.
Wave: 6
Depends on: 17, 19, 20
Architecture capture: W6-b: the live driver's model (one goroutine per
game owning its session, requests serialised through it, the batch
loop with its injected clock, the observer it offers, which `stream`
implements; spec D128); the server data directory's layout (saves,
snapshots, live logs) and the live log's lines.

- Goal: games run live at the speed their player sets, never waiting
  for anyone, and survive a leave, a restart and a shutdown.
- Scope: in: games held, created `stopped` with id `<scenario-id>-<n>`;
  join (x1), leave, one player, `not_joined`, `already_joined`; the
  speed ladder and run until (an instant or `month-end`, then x1 and
  `until_reached`); `invalid_speed`, `speed_held`; batches capped at
  10 ms at every speed, ticks owed beyond dropped, the achieved speed;
  requests between batches; the drop to x1 at the firing tick;
  `wait(timeout, since)` with `since` kept per game; the save written
  after an action, on leave, at each daily checkpoint with its
  snapshot, at the end, and on shutdown (a `Shutdown` the server calls);
  the live log, its field names fixed here and written into W6-b's
  `specification_server_data_directory` at the sync, for chunk 26 to
  read (spec D131); unfinished saves reloaded at start, `stopped`.
  **The observer and the live stream** (spec D128, MS §5.1, §14.7):
  `live` declares an observer interface, called on the game's goroutine
  after every tick it runs, at each change of status or speed with its
  reason, and after each batch with the real time from the injected
  clock; it never blocks the game and is not called for a game with no
  subscriber; `live` never imports `stream`. The live stream is
  `internal/stream/live.go`, an observer built on chunk 20's frame
  cutter and subscribers: frames closed about every 100 ms of the times
  the driver passes, or at a subscriber's game-time cadence by the same
  cutter as the headless stream; the frames' `speed` field; `speed`
  messages; `stream` reads no clock. M4a's risk is the per-tick
  observation at x10,000: its achieved speeds are recorded with no
  subscriber and with one omniscient subscriber at a game-time cadence.
  From wave 5: a save loaded with
  `session.LoadOptions.Snapshot` from `save.ReadSnapshot` beside it (a
  read error is no snapshot, never a failure); the snapshot written
  from `Session.Snapshot()` with `save`'s atomic write; a batch with no
  tick owed calls no `step` (`step` refuses 0, spec D122); about 4 MB
  of minute histories per held game (chunk 17's record). Out: the HTTP
  layer and signals (chunk 24).
- Files: `internal/live/driver.go`, `internal/live/game.go`,
  `internal/live/observer.go`, `internal/live/pacing.go`,
  `internal/live/wait.go`, `internal/live/store.go`,
  `internal/live/livelog.go`, `internal/live/live_test.go`,
  `internal/stream/live.go`, `internal/stream/live_test.go`.
- Spec sections: [14.2](master-spec.md#142-live-games-in-the-server),
  [14.4](master-spec.md#144-the-blocking-wait),
  [6.7](master-spec.md#67-speed-and-pacing); items 8, 15, 16, 17, 23.
- Atoms: `vision_arch_gm`, `req_live_play`,
  `rule_new_game_waits_for_its_player`, `rule_one_player_per_game`,
  `rule_leave_is_the_only_stop`, `rule_no_inactivity_timeout`,
  `rule_unjoined_game_takes_no_action`, `rule_speed_ladder`,
  `rule_run_until_bound`, `rule_slow_machine_never_catches_up`,
  `rule_requests_applied_between_batches`, `rule_server_writes_saves`,
  `rule_server_reloads_unfinished_games`, `rule_live_log_beside_save`,
  `req_blocking_wait`, `rule_firing_alert_drops_speed_to_x1`,
  `module_live_driver`, `specification_server_data_directory`,
  `req_state_stream`, `rule_stream_cadence`,
  `rule_slow_subscriber_dropped`, `specification_package_dependencies`,
  `specification_snapshot_validity`, `api_session`.
- Revisions: none.
- Done when, with the clock injected:
  - joining starts at x1, no speed 0 is accepted, leaving stops the
    clock and the game resumes exactly, after a leave and after a
    restart;
  - a firing alert stops the batch at its tick and holds x1 until
    acknowledged or deleted; `speed_held` lists the alerts;
  - a batch never passes 10 ms, and a slow machine runs slower without
    catching up;
  - `wait` returns for each reason, the timeout included, and at once
    for an alert that fired and resolved since the previous wait;
  - the save and the snapshot are written at each moment §14.2 lists,
    atomically;
  - a live game's save replays identically;
  - a live stream at a game-time cadence carries the same messages as
    the headless stream of the game's save, but for the `speed`
    messages and the frames' `speed` field; a subscriber that stops
    reading is dropped and the game's speed is unchanged;
  - `go list -deps ./internal/live` names no `internal/stream`.
- Verification: chunk checks; M4a at the wave gate.
- Split rule: 21a the loop, pacing, speed and run until, the drop to
  x1, `wait`, the observer and the live stream; 21b the data
  directory, saves and snapshots, the live log, reload at start,
  shutdown.

### Chunk 22 — The author commands

Status: merged (w6, 7cec40d)
Record: stopped once (WIP 94957e4, D134–D136); 22a 2b17332, 22b 3e396a9,
merged 7cec40d. Beyond the Files line: `internal/registry/params_test.go`
(its `ParseDuration` test kept on chunk 20's function). Deviation,
reported to spec-writer: `cash` conditions are also judged right after
the billing tick (00:00 UTC on the 1st, not a minute's end), as §14.8's
own clause for cash between minute ends says, since §14.8 wrongly puts
that batch at a minute's end; `unbilled` stays at minute ends. Open for
chunk 24: the list routes' documents (notices, ledger, alerts) print as
bare arrays without `api`. Segment `utc_offset` between
`price_per_month` and `customers`.
Wave: 6
Depends on: 17, 19
Architecture capture: W6-c: the stop-condition grammar of §14.8 and
the author commands' contract; each command's class in the command
table (player, author, headless, `version`), from which the
player-only guard refuses. Revised by spec D134–D136 before the chunk
resumes: a condition on an observable checked and judged by `sim`'s
condition code in a scope (`Game.CheckConditionIn`, number-unit
decimal limits, `Holds` on `Float`), reached through the session's
`CheckCondition(view, text)` and `Holds(c)`; judged at each minute's
end, level-triggered; the author commands' `--json` documents (the
HTTP routes', journal entries as W6-a's message contents); the state
document's segment `utc_offset`.

- Goal: authors and tests step a save file deterministically, at full
  speed; no player can.
- Scope: in: `archgm author new|state|actions|act|alert|advance|run|history|notices|ledger|result`,
  each loading the save (from its snapshot when valid), doing one
  thing, writing the save back atomically, and, when it passed a daily
  checkpoint, the snapshot of the last one it passed, captured while
  the session is at that tick (MS §15.4, spec D130); `advance` running
  past alerts; `run --until` with every condition of §14.8 and their
  player and omniscient forms, judged in `run`'s `--view`
  (player by default, spec D129); a refused condition
  (`invalid_condition`, `unknown_observable`) steps no tick and leaves
  the save unchanged (spec D130). **Conditions on an observable**
  (spec D134, D135; MS §14.1, §14.8): in `sim`,
  `Game.CheckConditionIn(text string, omniscient bool)`, the player
  scope being today's `CheckCondition` (which becomes a call of it, the
  alert path unchanged), the omniscient scope accepting any observable;
  `readLimit` reading the number unit's decimal limit (no leading zero)
  as the nearest `float64`; `Holds` comparing `Value.Float` for the
  number unit; `=nodata` refused only on the game's business figures;
  in `session`, a new `conditions.go` with
  `Session.CheckCondition(v view.View, text string) (sim.Condition,
  error)` (refusals as `AlertSet` gives them) and
  `Session.Holds(c sim.Condition) bool` (the value now, between ticks).
  Built beside chunk 20's `observe.go` (`Observables(v)`, `Read`), not
  in it: `Holds` judges `sim.Value` through `sim.Condition.Holds`,
  never `Session.Read`'s `float64`, so counts and money compare as
  exact integers, as alert rules do; the scopes accept exactly
  `Session.Observables(v)`'s names;
  `author_run.go` strides to each minute's end while such a condition
  is set and judges it there, level-triggered (one already true stops
  the run at the first minute's end it still holds); `time=` at or
  before the game's time and `for=` under 1 s refused
  `invalid_condition`. **Output** (spec D136; MS §13.2, §14.5, §15.4):
  `--json` prints the document the operation's HTTP route will return
  (a notice or ledger entry is chunk 20's message content plus `tick`
  and `time`; `act` and alert actions `{api, tick}`; `advance`/`run`
  `{api, reason, ticks, tick, time, status, notices}`); text times in
  UTC and in each distinct segment offset's local time, from
  `utc_offset` added to the state document's segments (`view.Segment`,
  player view); `--param k=v` read as JSON when it parses, else a
  string; `author new` removes a snapshot left beside its save.
  `advance`'s duration and `for=` in
  MS §10.3's form, whole seconds (spec D130), through
  `registry.ParseDuration` (chunk 20's, merged; chunk 22 keeps that
  one at its merge, spec D131);
  text and `--json`; the player-only guard (`ARCHGM_PLAYER_ONLY=1`
  refuses every author and headless command but `version`, MS §14.5,
  spec D68), read from each command's class so that a command
  registered later is covered. From wave 5: `Session.Save` records the
  running engine's version, not the loaded save's (spec D123), with a
  test loading a save labelled with another version whose checkpoints
  match; `advance` of a zero duration refused `invalid_params` (the
  session's `step`, spec D122); a `game_ended` refusal shows the player
  view's result (spec D121). The session changes are `Session.Save` and
  the new `conditions.go`: `start`'s now-dead `engine` parameter and
  `Load`'s engine choice in `internal/session/replay.go` stay as they
  are, removed by chunk 24 (spec D131). Resumes from WIP 94957e4 on
  `v0.1-c22-author`, where everything but the conditions on an
  observable, the output calls above and the `view` field is built.
  Out: the player commands (chunk 25); `internal/cli/replay.go`
  (chunk 20's), `internal/session/replay.go` (chunk 23's) and
  `internal/session/observe.go` (chunk 20's), which this chunk does not
  edit.
- Files: `internal/cli/author.go`, `internal/cli/author_*.go` (one file
  per command), `internal/cli/playeronly.go`,
  `internal/cli/author_test.go`,
  `internal/cli/commands.go` (each command's class in the table),
  `internal/cli/cli.go` (the entry and the dispatch),
  `internal/registry/params.go` (`ParseDuration`: chunk 20's kept at
  the merge),
  `internal/sim/conditions.go`, `internal/sim/conditions_test.go`
  (new), `internal/sim/alerts_test.go` (only if a case must move),
  `internal/session/session.go`, `internal/session/conditions.go`
  (new), `internal/session/session_test.go`,
  `internal/session/conditions_test.go` (new),
  `internal/view/view.go` (`Segment.UTCOffset`),
  `internal/view/view_test.go`.
- Spec sections: [14.5](master-spec.md#145-cli) (author commands),
  [14.8](master-spec.md#148-the-author-path-stepping-and-its-stop-conditions),
  [14.1](master-spec.md#141-session-operations),
  [13.2](master-spec.md#132-the-player-view-in-v01),
  [15.1](master-spec.md#151-the-save-document),
  [15.4](master-spec.md#154-snapshots-a-cache-for-loading);
  items 12, 14.
- Atoms: `vision_arch_gm`, `req_author_path`,
  `rule_stepping_runs_past_alerts`, `rule_run_stop_conditions`,
  `req_headless_tools`, `entity_save_document`, `api_session`,
  `api_author_commands`, `specification_author_stop_conditions`,
  `specification_command_classes`, `rule_player_only_mode`,
  `module_cli_commands`, `specification_snapshot_validity`,
  `rule_step_is_the_only_way_time_moves`,
  `specification_alert_conditions`, `rule_alert_condition_forms`,
  `entity_state_document`, `req_player_view`.
- Revisions: `api_session` (a `game_ended` error's `result` is the
  player view's, spec D121; `Save` records the running engine, spec
  D123), unless the sync has updated it first. Before the chunk
  resumes (the W6-c revision, spec D134–D136):
  `specification_author_stop_conditions` and `rule_run_stop_conditions`
  (judging points, level-triggered, decimal limits, at least one tick),
  `specification_alert_conditions` (the scope, the number unit),
  `api_session` (`CheckCondition`, `Holds`), `api_author_commands`
  (the `--json` documents, local times, `--param`, `author new`),
  `entity_state_document` and `req_player_view` (a segment's
  `utc_offset`).
- Done when:
  - the same action log stepped twice gives identical saves;
  - a save labelled with another engine version, whose checkpoints
    match, is written back with the running version, and its snapshot
    is then used on the next load;
  - `run` stops after the first tick a condition holds, and on an
    alert only with `alert`;
  - `run --view omniscient --until journey.apdex<0.85` runs and stops
    at the first minute's end whose `journey.apdex` is below 0.85, and
    the same condition without `--view` is refused `unknown_observable`
    with the save file unchanged, byte for byte;
  - `run --until customers<9` on a game with fewer than 9 customers
    stops at the next minute's end; `--until cash<100.00` stops at the
    billing tick that takes cash below it; `app.cpu>80` and
    `app.cpu=nodata` stop at the minute's end they first hold;
    `time=` at the game's time and `for=0s` are refused
    `invalid_condition`;
  - `sim`'s alert tests pass unchanged: an alert rule on an
    omniscient-only observable is still refused `unknown_observable`;
  - `state` prints each segment's `utc_offset`, and a text time prints
    in UTC and the segments' local time; `--param replicas=2` sends the
    number 2 and `--param size=large` the string;
  - an `advance` across two midnights writes the snapshot of the
    second checkpoint, and the next command loads from it;
  - under `ARCHGM_PLAYER_ONLY=1` every author command and every
    headless command registered so far (`validate`, `schema`, `replay`,
    `bench`) is refused with `forbidden_for_player` and exit status 1,
    and `version` still works.
- Verification: chunk checks.
- Split rule: 22a the conditions on an observable (`sim`, `session`,
  `author_run.go`); 22b the output calls (`--json` documents, local
  times and `view`'s `utc_offset`, `--param`, `author new`).

### Chunk 23 — The whole-game checks harness

Status: merged (w6, 8000769)
Record: c6c0137 merged 8000769. No spec deviation. Beyond the Files
line: `internal/save/rerecord_test.go` (the "no longer wins" report, on
every push), `tools/whole-game.sh`, `testdata/wholegame/README.md` (the
set's layout: the idle case under the scenario's id, the reference
solution under `<id>-solution/`; chunk 31 follows it). `SIM_PKGS`
renamed `NO_RACE_PKGS` (D127): `internal/validate` 91.3 s with the race
detector, 6.7 s without. Calls for spec-writer: a tiny negative measure
prints `> -0.0001`; "no longer wins" is reported by the golden harness
only (`replay --rerecord` shows the session's `EndedError`);
`make whole-game` verifies saves and re-records nothing (`make golden`
does, now with `-tags wholegame`).
Wave: 6
Depends on: 1, 15, 16, 18, 20
Architecture capture: none.

- Goal: the dedicated whole-game check exists, to run by hand (C34).
- Scope: in: `make whole-game`: `archgm validate` on every
  `scenarios/*/scenario.yaml`, `archgm replay --verify` on every
  reference solution and playtest game, the
  whole-game golden set (behind a build tag, so `go test ./...` skips
  it), the fuzz targets for a fixed time, `archgm bench`;
  `.github/workflows/whole-game.yml` (manual dispatch). With no
  scenario yet it runs empty and says so. The bench step runs `archgm
  bench` (the figure of record; `BenchmarkTick` restarts at tick 0).
  **The validator's display rounding** (spec D116): the text report
  and every warning's and finding's message print each measure rounded
  half away from zero, four decimals for a fraction of one, three for
  seconds, one for months and customer-minutes, `< 0.0001` (the
  smallest step) for a nonzero measure that rounds to zero; the JSON's
  numeric fields unchanged; the warning fixtures' golden
  `validation.json` files re-recorded with `-update` and their diff
  read (only messages move). **A reference solution that no longer
  wins** (spec D125): a re-record (`Rerecord`, its end checks kept)
  that fails because the game now ends before the save's tick is
  reported as "no longer wins", with the new end's tick, outcome and
  reason (the session's error carrying the replayed game's result, a
  change in `internal/session/replay.go`); the whole-game set's idle
  entry takes the sources form (a scenario and an empty action log),
  rebuilt when the golden files are rewritten. **`internal/validate`
  off the race detector** (spec D127): the Makefile's no-race list
  (today `SIM_PKGS`) gains `validate`, its comment saying a package
  joins it only if it starts no goroutine; `go test -race` and plain
  `go test` times of the package before and after, in the Record.
  Out: the first scenario's entries (chunk 31); the game image's step
  (chunk 32).
- Files: `Makefile`, `.github/workflows/whole-game.yml`,
  `internal/save/wholegame_test.go` (`package save_test`, like the
  golden harness); `internal/validate/report.go`,
  `internal/validate/warnings.go`, `internal/validate/ablation.go`
  (`measure`), their tests, `testdata/scenarios/valid/` (the golden
  reports); `internal/session/replay.go`, `internal/session/replay_test.go`
  (the early end's error).
- Spec sections: [17.1](master-spec.md#171-test-layers),
  [17.2](master-spec.md#172-continuous-integration),
  [15.3](master-spec.md#153-golden-replays-and-reference-solutions),
  [12.3](master-spec.md#123-report);
  items 11, 21.
- Atoms: `vision_arch_gm`, `req_quality`, `req_game_image`,
  `rule_whole_game_checks_by_hand`,
  `rule_golden_replays`, `rule_validator_report_contents`,
  `entity_validation_report`,
  `rule_reference_solutions_follow_model_changes`,
  `rule_replay_events_and_rerecord`, `module_validate`,
  `rule_validator_warnings`, `specification_golden_layout`,
  `specification_session_replay`.
- Revisions: `entity_validation_report` (the text and the messages
  round, the JSON's numbers keep full precision), spec D116;
  `rule_reference_solutions_follow_model_changes` (a re-record whose
  game now ends earlier is reported as no longer winning), spec D125;
  `specification_session_replay` (the early end's error becomes a typed
  error carrying the replayed game's result), spec D125;
  each unless the sync has updated it first.
- Done when: `make whole-game` runs every step on an empty
  `scenarios/` and on a fixture scenario folder; `go test ./...` does
  not run the whole-game set; a test shows the text report printing
  customer-minutes to one decimal, an Apdex to four, `< 0.0001` for a
  tiny nonzero difference, and the JSON's numbers unchanged; a won
  fixture save whose embedded scenario is edited (its hash recomputed)
  so the game now goes bankrupt earlier, standing in for a model
  change, is reported as no longer winning, naming the new end;
  `make test` runs
  `internal/validate` without the race detector.
- Verification: chunk checks; `make whole-game` on the fixture (its
  point).

### Chunk 24 — The HTTP server

Status: merged (w7, 0c57fa4)
Record: 24a ede7bb8, 24b 9ce8171, merge 0c57fa4. Differs from the
plan: the guard and limit code sits in 24a (the routes need it), 24b
holds their tests; files beyond the Files line (`httpapi/documents.go`,
`schema.go`, `stream/journal.go`, `session/snapshot.go`,
`cli/serve_test.go`, the author commands on the shared types); `live`
gains `ErrNoGame` and closes observers implementing `live.Closer` on
quit; `wait` and the stream also lift the read deadline. Codes chosen
where the spec is silent, and these points, are in the wave log for the
sync and spec-writer.
Wave: 7
Depends on: 20, 21
Architecture capture: W7-a (`api_http_server`): the HTTP API (§14.6's
routes, bodies, error codes and statuses) with its guards and limits,
which the client (chunk 25) and v0.2's UI build on.

- Goal: `archgm serve` holds the live games behind a guarded local
  HTTP API with a server-sent-events stream.
- Scope: in: `archgm serve [--addr] [--public-addr] [--data]
  [--scenarios] [--author] [--playtest <id> --max-games <n>]`; every
  route of §14.6; loopback by default (a warning otherwise); the public
  address (`--public-addr`, else `ARCHGM_PUBLIC_ADDR`, else the bound
  address); Host and Origin checks against it; JSON bodies
  only; scenarios by id; the author-only operations; playtest mode and
  its limits; the limits (body caps through `http.MaxBytesReader`,
  strict JSON, timeouts and header size, `wait` extending and the
  stream clearing its write deadline through `http.ResponseController`);
  the games listing (§14.6's fields, in creation order); SSE, a
  reconnection starting afresh at `hello`, `seq` 1 (`Last-Event-ID`
  ignored); a normal shutdown on interrupt or terminate;
  `archgm schema api`. From wave 6's preflight (spec D131): the
  session's now-dead engine choice removed (`start`'s `engine`
  parameter in `session.go`, `Load`'s choice of it in `replay.go`; a
  save records the running engine since spec D123), behaviour
  unchanged and the session's tests passing as they are. From chunk
  22 (spec D136): the routes return the documents the author commands'
  `--json` prints for the same operation (journal entries, `{api,
  tick}` for actions and alert actions, the state document with its
  segments' `utc_offset`), and `schema api` describes them. From wave
  6 (spec D138–D141): **on chunk 21's API as merged** —
  `live.Open(Options{Set, Scenarios, Data, Clock, Logf})` (`Logf` the
  server's log), `Driver.Create`/`CreateScenario`/`CreateSave`,
  `Game(id)`, `Games()` (creation order, the listing), `Shutdown()`;
  `Game.Join`/`Leave`/`SetSpeed`/`Act`/the `Alert*` operations/`Wait`/
  `Read`/`Info`/`Observe`/`Unobserve`; `live.ParseSpeed` for `PUT
  speed`; the SSE stream an `stream.NewLive(gameID, view, cadence,
  sub)` observer through `Observe`, removed through `Unobserve` when
  the client goes; `speed_held` keeps its alerts in its message (no
  field). **The list routes' documents** (spec D138, MS §14.6):
  `{api, tick, notices}`, `{api, tick, ledger}`, `{api, tick,
  alert_log}`, `{api, tick, alerts}`, `tick` where the game stands when
  read; `history` `{api, observable, unit, samples}` as chunk 22 prints
  it; chunk 22's `author notices`, `author ledger` and `author alert
  list` `--json`, today bare arrays, brought to the same documents
  (one Go type each, used by both). **`DELETE /v1/games/{id}`** (spec
  D140, MS §14.2): a `Driver.Delete(id)` in `live` stops the game at
  the end of its batch, closes its observers without `end`, removes it
  from the listing and removes its save, snapshot and live log, writing
  nothing; the id is not given again while the server runs; `{api,
  id}`; `playtest_limit` on a playtest server. A stream's `cadence`
  under 1 s is refused (spec D141). From wave 7's preflight (spec D143,
  D144): the error statuses by code as W7-a gives them, with the
  server's own `no_such_game` (404), `shutting_down` (503) and
  `internal_error` (500, logged); `PUT speed` passes `live`'s refusal
  of `max` with an `until` at or before the game's time
  (`invalid_params`, path `until`, `internal/live/game.go`) through
  unchanged. Out: the player client (chunk 25).
- Files: `internal/httpapi/server.go`, `internal/httpapi/routes.go`,
  `internal/httpapi/guards.go`, `internal/httpapi/limits.go`,
  `internal/httpapi/sse.go`, `internal/httpapi/httpapi_test.go`,
  `internal/cli/serve.go`, `schema/api-v1.schema.json`,
  `internal/session/session.go`, `internal/session/replay.go`,
  `internal/live/driver.go`, `internal/live/store.go`,
  `internal/live/live_test.go` (the deletion), `internal/cli/author_notices.go`,
  `internal/cli/author_ledger.go`, `internal/cli/author_alert.go`,
  `internal/cli/author_test.go` (the list documents).
- Spec sections: [14.6](master-spec.md#146-http),
  [14.2](master-spec.md#142-live-games-in-the-server),
  [13.1](master-spec.md#131-views); [access model](access-model.md)
  items 12, 14.
- Atoms: `vision_arch_gm`, `req_http_api`,
  `rule_server_loopback_by_default`, `rule_host_and_origin_checked`,
  `rule_scenarios_by_id_only`, `rule_request_inputs_bounded`,
  `req_access_model`, `rule_actor_follows_from_how_started`,
  `rule_omniscient_view_author_only`, `rule_saves_author_only`,
  `rule_author_mode_server`, `rule_playtest_mode_server`,
  `rule_denials_visible_but_blocked`, `api_session`, `api_http_server`,
  `module_live_driver`, `specification_server_data_directory`,
  `api_author_commands`, `req_state_stream`, `rule_stream_cadence`,
  `rule_api_errors_have_stable_codes`, `rule_run_until_bound`.
- Revisions: `req_http_api` (the games listing's fields, spec D112;
  the list documents and `{api, id}` on delete, spec D138);
  `req_state_stream` (a reconnection starts afresh; spec D113);
  `module_live_driver` and `specification_server_data_directory`
  (`Driver.Delete` removes the game and its three files; spec D140);
  `rule_stream_cadence` (a cadence under 1 s refused; spec D141);
  `api_author_commands` (the list commands' `--json` documents; spec
  D138); `rule_api_errors_have_stable_codes` (`no_such_game`,
  `shutting_down`, `internal_error`; spec D143); `rule_run_until_bound`
  (an `until` at or before the game's time refused `invalid_params`;
  spec D144); each unless the sync has updated it first.
- Done when:
  - a foreign `Host` or `Origin`, a file path as scenario, an author
    operation without `--author` and any author operation in playtest
    mode are refused with their codes;
  - bound to `0.0.0.0` with `--public-addr 127.0.0.1:<port>`, a request
    whose `Host` names the public address is served and one naming the
    bound address is refused (`forbidden_origin`);
  - a body over its cap is refused (`too_large`), unknown JSON fields
    and trailing data (`invalid_request`);
  - a `wait` of 300 s and a stream of an hour outlive the write
    timeout;
  - `GET /v1/games` gives §14.6's fields per game, `outcome` and
    `reason` `null` until it ends; a stream reopened with
    `Last-Event-ID` starts at `hello`, `seq` 1;
  - an interrupt leaves every running game with its save written and
    `shutdown` in its live log;
  - `GET notices`, `ledger`, `alert-log` and `alerts` and the author
    commands' list `--json` give the same `{api, tick, <name>}`
    documents, and a journal read again with `since` set to the
    returned `tick` repeats no entry;
  - `DELETE` of a running game closes its stream, removes its three
    files and its listing entry, and a game created next gets a new
    id; on a playtest server it is refused `playtest_limit`; any
    route on the deleted id is then refused `no_such_game` (404);
  - `PUT speed` `{speed: "max", until}` with `until` at the game's
    time is refused `invalid_params`, path `until`;
  - under `ARCHGM_PLAYER_ONLY=1`, `archgm serve` is refused with
    `forbidden_for_player` (chunk 22's guard, by its class).
- Verification: chunk checks; M4b at the wave gate.
- Split rule: 24a `serve`, routes and handlers, SSE, shutdown, the
  session's engine cleanup; 24b the
  guards, limits and modes, with their tests.

### Chunk 25 — The player client and commands

Status: merged (w7, d23cc62)
Record: 25a 0290f66, 25b abd31c1, merge d23cc62. Beyond the Files
line: `internal/cli/game_test.go`; chunk 22's text writers made shared
functions; `judgesCash` became `judgesMoney`. Two spec gaps reported to
spec-writer (wave log): `game new` with no id on a playtest server, and
local times outside `game state`.
Wave: 7
Depends on: 22, 24
Architecture capture: W7-b (`api_player_client`): the client's
resolution of the server (`--server`, `ARCHGM_SERVER`, the default) and
of the game (`--game`, `ARCHGM_GAME`, the only unfinished game), and
the player-only mode on the client side.

- Goal: a player, human or agent, plays live through `archgm game`, one
  HTTP request per command (and one `GET /v1/games` first when it must
  find the game, spec D143); the live path and the author path give the
  same game.
- Scope: in: `internal/client`; `archgm game new|list|join|leave|speed|wait|state|actions|act|alert|history|notices|ledger|result`
  with readable text and `--json`, times in UTC and the segments' local
  time, once per distinct `utc_offset` of the state document (a history
  sample printed at its minute's start, the value at the
  minute's end, spec D122; spec D136), `--param k=v` read as JSON when
  it parses, else a string (spec D136), the exit statuses; chunk 22's
  text and documents reused where the commands match; under `ARCHGM_PLAYER_ONLY=1`, `--server` and
  the omniscient view refused; the end-to-end test of item 12 (a
  two-day synthetic scenario played through these commands against a
  test server with an injected clock, and stepped on the author path
  with the same action log: identical saves; the live stream with a
  game-time cadence against the NDJSON stream of that save: the same
  messages but `speed`). The journals' and alerts' documents are chunk
  24's `{api, tick, <name>}` (spec D138); in text, `game notices` and
  `game ledger` print that `tick` as the next `--since` to use. From
  wave 6 (spec D137, MS §14.8): **money stop
  conditions** — chunk 22's `author run` judges `cash` after each tick
  with a cash batch (`judgesCash` in `internal/cli/author_run.go`);
  that extends to every money condition (`cash`, `mrr`, `unbilled`),
  the others staying at minute ends. Out: the agents' use of it (chunk 29).
- Files: `internal/client/client.go`, `internal/client/client_test.go`,
  `internal/cli/game.go`, `internal/cli/game_alert.go`,
  `internal/cli/e2e_test.go`, `internal/cli/author_run.go`,
  `internal/cli/author_test.go` (the money conditions).
- Spec sections: [14.5](master-spec.md#145-cli) (player commands),
  [14.4](master-spec.md#144-the-blocking-wait),
  [13.1](master-spec.md#131-views); items 8, 12, 14, 16.
- Atoms: `vision_arch_gm`, `req_player_cli`, `rule_player_only_mode`,
  `req_engine_api`, `rule_denials_visible_but_blocked`,
  `api_player_client`, `rule_run_stop_conditions`,
  `specification_author_stop_conditions`, `req_blocking_wait`.
- Revisions: `rule_run_stop_conditions` and
  `specification_author_stop_conditions` (money conditions also judged
  after each tick with a cash batch; spec D137), unless the sync has
  updated them first; `req_player_cli` (one `GET /v1/games` before the
  command's request when the game is not named; spec D143).
- Done when:
  - every player command works against a server and writes no file;
    with no `--game` and no `ARCHGM_GAME`, one unfinished game is
    found by one listing, and none or two exit 2 naming them with no
    other request sent;
  - the two-day end-to-end test gives identical saves and matching
    streams;
  - under `ARCHGM_PLAYER_ONLY=1` the client refuses `--server` and the
    omniscient view;
  - `author run --until 'unbilled<…'` over a 1st stops right after the
    billing tick (save tick 1 past it), as `cash` already does, and a
    customer threshold still at the next minute's end.
- Verification: chunk checks.
- Split rule: 25a the client and the commands, the money conditions;
  25b the end-to-end and stream-parity tests.

### Chunk 26 — The playtest launcher

Status: merged (w7, 00b1eb6)
Record: 26a 9110f9f, 26b 72993c4 (after merging v0.1-w7 at c0affa7 for
chunk 25's `archgm game`), merge 00b1eb6. The smoke run's stub names the
scenario in `game new` (the no-id form is refused, reported); the
launcher requires `scenarios/<id>/briefing.md`, not in §10.7
(reported); server output to `.playtest/<id>-<k>/server.log`.
Wave: 7
Depends on: 18, 21, 24
Architecture capture: W7-c (`entity_playtest_summary`,
`specification_playtest_launch`): `summary.json`'s document and the
launcher's layout (`.playtest/<id>-<k>/sandbox`, `server/`), and the
Claude Code invocation it uses: how the session, working in
`sandbox/`, gets the playtester definition, its skills and its
settings file. Uses W7-a's `serve --playtest` flags.

- Goal: `bin/playtest` runs a blind playtest on a server of its own
  and decides the verdict from the saves, not from the agent's word.
- Scope: in: the Go command `tools/playtest` built by `make build` as
  `bin/playtest`; `--games` (3 to 5, default 5), `--time-limit`
  (default 3 h); the sandbox with only `briefing.md`; its own server
  (`archgm serve --playtest … --data …` on a free loopback port); a
  Claude Code session with the playtester agent, its settings file, the
  sandbox as working directory, `ARCHGM_PLAYER_ONLY=1` and
  `ARCHGM_SERVER`; the session ended at the time limit; the server
  stopped by a normal shutdown; the summary from the saves and live
  logs (outcomes, events with or without effect, a game left mid-game
  or cut by the limit, real time and speeds); the verdict (viable, not
  viable, inconclusive), dodged events, the reference solution; the
  files written into `scenarios/<id>/playtest/`; the summary's tests on
  hand-written saves and live logs, with the live log's field names
  chunk 21 fixed (`specification_server_data_directory`, spec D131):
  one JSON object a line, `{"event","tick","real_time","status",
  "target","reason"}`, `event` `join`, `leave` or `speed`, `real_time`
  RFC 3339 UTC to the millisecond, `reason` `join`, `leave`, `shutdown`,
  `player`, `alert` or `until_reached`; the game's end is not logged
  and is read from the save (spec D139); every created game has a save
  from its creation, so a game created and never joined (a tick-0 save,
  no live log line) is counted as created and not played;
  **a smoke run of the launch path**
  with a stub in place of the Claude Code command (through the test
  seam), on a fixture scenario of a few game days and a short time
  limit, writing into a temporary scenarios folder. From wave 5: the
  events with or without effect read from each save as `archgm replay
  --events --json` gives them (one document, the events list; spec
  D124), or through `session`'s replay and `Events()` directly; never a
  second replay. Out: the playtester agent (chunk 29); the first
  playtest (chunk 31).
- Files: `tools/playtest/main.go`, `tools/playtest/launch.go`,
  `tools/playtest/summary.go`, `tools/playtest/summary_test.go`,
  `tools/playtest/launch_test.go` (the smoke run and its stub),
  `tools/playtest/testdata/`, `Makefile`.
- Spec sections: [16.3](master-spec.md#163-the-playtester),
  [10.7](master-spec.md#107-scenario-folder),
  [17.1](master-spec.md#171-test-layers); items 18, 20.
- Atoms: `vision_arch_gm`, `req_playtest`, `req_playtest_launcher`,
  `rule_playtest_summary_from_saves`, `rule_playtest_verdict`,
  `rule_dodged_event_flagged`, `rule_reference_solution_choice`,
  `rule_live_log_beside_save`, `entity_playtest_summary`,
  `specification_playtest_launch`, `specification_server_data_directory`,
  `rule_playtester_plays_blind`, `rule_playtest_mode_server`.
- Revisions: `rule_playtest_verdict` (inconclusive also when the
  session ended before the games ran out; spec D145), unless the sync
  has updated it first.
- Done when, on hand-written saves and live logs:
  - a win in any game gives viable, the first game reported apart;
  - every game played out and lost gives not viable; no win with a game
    cut by the limit gives inconclusive; no win, the session ended
    before the time limit with games left unplayed or unfinished, gives
    inconclusive too, with `cut_by_limit` false (spec D145);
  - an event that fired without effect after the first game is flagged
    as dodged, and the reference solution is the first win without a
    dodge, else the first win, flagged;
  - a game left mid-game is recorded;
  - the smoke run, with the stub: when the stub starts, its working
    directory is the sandbox and holds only `briefing.md`, and it sees
    `ARCHGM_PLAYER_ONLY=1` and an `ARCHGM_SERVER` on a free loopback
    port; through `archgm game` it creates and joins a game, then
    outlives the time limit; the launcher ends it, the server shuts
    down normally (`shutdown` in the game's live log), and the
    launcher writes `summary.json` (inconclusive, the game cut by the
    limit) and `games/1.save.json`, which replays with `--verify`.
- Verification: chunk checks; the smoke run (its point).
- Split rule: 26a the summary and its tests; 26b the launch (sandbox,
  server, session, time limit, files written) and the smoke run.

### Chunk 27 — The generated catalogue and references

Status: merged (w8, e1f209d)
Record: d29f81c, merge e1f209d. Beyond the Files line: a registration
order in `internal/registry/registry.go` (`Registered()`), W8-a's
"registration order" needing it; the catalogue's parameter table has a
seventh column, Meaning (`Param.Doc`); the command table reaches
`catalog` through `env.commands` (an init cycle otherwise).
Wave: 8
Depends on: 10, 24, 25
Architecture capture: W8-a: the generated references' layout (the
sections of `catalog.md` and `reference.md`) that the skills point
into.

- Goal: the agents' references come from the registries and the CLI,
  and CI fails when they are stale.
- Scope: in: `archgm catalog [--audience gm|player] [--format md|json]`
  from the registry documentation; the player reference (the player
  commands from the CLI's help, actions, observables, alert rules and
  their states, the wait, notices; no event kinds or engine internals)
  with the player's advice (an alert on no data for every box;
  customers as a lagging indicator), naming no scenario; `make
  generate` writing `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md` and every `schema/` file;
  the two references added to `CLAUDE.md`'s list of generated files
  (the schemas, `api-v1` included, are listed already); `catalog`'s
  line in the command table, class headless. The sections are W8-a's;
  the player's advice and the business observables' lines are fixed
  text of the generator, and components, objectives and ledger entry
  kinds stay out of the player reference (spec D151, D152). Out: the
  skills' hand-written parts (chunks 28, 29).
- Files: `internal/registry/catalog.go`,
  `internal/registry/catalog_test.go`, `internal/cli/catalog.go`,
  `internal/cli/commands.go`, `internal/cli/cli_test.go` (if it pins
  the usage output), `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`, `Makefile`, `CLAUDE.md`.
- Spec sections: [14.5](master-spec.md#145-cli),
  [16.4](master-spec.md#164-keeping-the-skills-in-step-with-the-registries);
  item 18.
- Atoms: `vision_arch_gm`, `req_generated_references`,
  `rule_player_reference_names_no_scenario`, `req_headless_tools`,
  `specification_command_classes`, `rule_player_only_mode`,
  `module_registry`, `specification_generated_references_layout`.
- Revisions: `rule_player_reference_names_no_scenario` (the advice is
  fixed text of the generator, not drawn from the registry
  documentation; spec D151).
- Done when:
  - both references are generated, and `make generate` leaves the tree
    unchanged;
  - the player reference contains no event kind and no scenario name,
    and teaches the alert on no data;
  - under `ARCHGM_PLAYER_ONLY=1`, `archgm catalog` is refused at either
    audience (the playtester reads the generated reference through its
    skill, never by running `catalog`).
- Verification: chunk checks.

### Chunk 28 — The game master agent and its skills

Status: merged (w8, a88af3c)
Record: 5bac79a, merge a88af3c. As planned. The template validates with
the first scenario's two warnings; "end on or after a 1st" stated
precisely in `tuning.md` (an end at 00:00 on a 1st does not bill it),
for spec-writer at the wave's end.
Wave: 8
Depends on: 15, 22, 27
Architecture capture: none.

- Goal: a game master that writes a scenario from a brief and hands it
  over only once it validates.
- Scope: in: `.claude/agents/game-master.md` (the author's stance;
  scenario files only, never engine code; a missing mechanic reported
  to the owner as a request); the `scenario-writing` skill (the
  procedure of §16.2, a template scenario, the tuning notes: capacity,
  what outages cost, the Apdex threshold, the reference P&L, ending on
  or after a 1st; tuning on the author path and with `replay
  --stream`); the `scenario-catalog` skill's `SKILL.md` around the
  generated catalogue; prose without Claude-Code-only idioms. Out: the
  first scenario (chunk 30).
- Files: `.claude/agents/game-master.md`,
  `.claude/skills/scenario-writing/SKILL.md`,
  `.claude/skills/scenario-writing/template.yaml`,
  `.claude/skills/scenario-writing/tuning.md`,
  `.claude/skills/scenario-catalog/SKILL.md`.
- Spec sections: [16.1](master-spec.md#161-what-differs-from-db_audit_gm),
  [16.2](master-spec.md#162-the-game-master),
  [16.5](master-spec.md#165-tools); item 19.
- Atoms: `vision_arch_gm`, `req_scenario_authoring`,
  `user_story_game_master_writes_a_scenario`,
  `rule_game_master_never_edits_engine`, `req_author_path`,
  `req_headless_tools`.
- Revisions: none.
- Done when: the agent loads; the template scenario passes `archgm
  validate`; the skills cite only commands and files that exist.
- Verification: chunk checks.

### Chunk 29 — The playtester agent, its skills and settings

Status: merged (w8, 056f6fb)
Record: 9dbf69a, c66a595 (D153 and D154 applied: the probe found the
repository's project memory loaded and `reference.md` unreadable),
merge 056f6fb. The probe is `tools/playtest/probe_test.go`
(`PLAYTEST_PROBE=1`), beyond the Files line. MS §16.3's layout now
differs (sandbox in the system's temp directory): to spec-writer.
Wave: 8
Depends on: 25, 26, 27
Architecture capture: none.

- Goal: a playtester that plays live and blind as a player would, and
  reports.
- Scope: in: `.claude/agents/playtester.md` (viability only; plays like
  a human; never leaves mid-game); the `playtest` skill (§16.3's
  procedure, `wait` in a loop under a longer shell timeout, the report's
  shape); the `player-cli` skill's `SKILL.md` around the generated
  reference; `.claude/playtester.settings.json` (reads denied outside
  the sandbox, only `archgm game` commands and writes in the sandbox
  allowed); H1. The skills reach the session as the plugin the launcher
  assembles, named `playtester`, so their names may read
  `playtester:playtest` and `playtester:player-cli`: the agent file and
  the skills name them as the session sees them. Two checks, by a probe
  session started as the launcher starts it, recorded in the wave log:
  that `--setting-sources ""` loads no settings file but the given one,
  and that the session loads no `CLAUDE.md` (the repository's, found by
  walking up from the sandbox, or the user's) nor any memory; if either
  fails, the chunk is blocked to spec-writer (the sandbox then has to
  leave the repository, a launcher change), since a repository
  `CLAUDE.md` in its context breaks playing blind. Two more probe
  checks, recorded likewise: (a) the session loads no skill or agent
  from the repository's `.claude/` (it lists `playtester:playtest` and
  `playtester:player-cli`, never a bare `playtest` or `player-cli`),
  else `scenario-catalog` and `scenario-writing` would reach it; (b)
  the playtester can read `reference.md` beside its `player-cli` skill
  under its settings (the launcher copies the skills to
  `session/plugin/`, outside the sandbox). Decided ahead (spec D153,
  D154), so these do not block: a failure of (a), or of the
  `CLAUDE.md` and memory check, from the repository moves the sandbox
  out of the repository, as D153 says (a leak that persists outside it
  still blocks to spec-writer); a failure of (b) has the launcher
  append the reference to the plugin copy's `player-cli/SKILL.md`, the
  settings unchanged; after either, the probe runs again. Whatever the
  probe shows, `player-cli`'s `SKILL.md` cites the reference by its
  section headings, and the `playtest` skill keeps everything in its
  `SKILL.md`. The `playtest` skill creates a game with a bare `game new`
  (spec D146). `playtester.md`'s front matter is what the launcher's
  agent parser reads (`sessionAgent` in `tools/playtest/launch.go`):
  one-line `key: value` entries, `description` required, `tools` one
  comma-separated line. Out: the first playtest (chunk 31).
- Files: `.claude/agents/playtester.md`,
  `.claude/skills/playtest/SKILL.md`,
  `.claude/skills/player-cli/SKILL.md`,
  `.claude/playtester.settings.json`; `tools/playtest/launch.go` and
  `tools/playtest/launch_test.go` only if D153's or D154's resolution
  applies.
- Spec sections: [16.3](master-spec.md#163-the-playtester),
  [16.5](master-spec.md#165-tools); [access model](access-model.md);
  item 20.
- Atoms: `vision_arch_gm`, `user_story_playtester_plays_a_scenario`,
  `rule_playtester_plays_blind`, `req_access_model`,
  `rule_player_only_mode`, `domain_local_trust_limits`, `req_playtest`,
  `rule_playtest_mode_server`, `specification_playtest_launch`.
- Revisions: `specification_playtest_launch` (its "not yet checked
  against a real session" line closes with the probe's result; its
  layout, if D153's or D154's resolution applies).
- Done when: the agent loads; H1 passes; the skills cite only commands
  and files that exist; the probe's checks pass, after a resolution if
  one applied, and the wave log records each.
- Verification: chunk checks; H1.

### Chunk 30 — The first scenario, written by the game master

Status: merged (w9, 38890f7)
Record: 7b71c6e, merge 38890f7. One game master round ($1.18, 2 min
47 s); valid with exactly the two expected warnings. A `nodata` alert
set at tick 0 fires at once: sent to spec-writer before chunk 31.
Wave: 9
Depends on: 28, G5
Architecture capture: W9: the scenario folder (§10.7) as the launcher
reads it: the id `first-server`, `scenario.yaml`'s briefing, and the
`playtest/` subfolder it writes.

- Goal: the game master, from §18.1's brief, writes the simplest
  scenario ever and it validates (item 19).
- Scope: in: a run of the game master agent on the brief (started on
  G5's go-ahead); `scenarios/first-server/brief.md`, `scenario.yaml`
  (the player's `briefing` beside its `title`; the folder holds no
  briefing file, spec D149; the scenario ends after a 1st, past 00:00
  on it, spec D159) and `validation.json` (`--write`); §18.2's validator rows checked
  (night crash unnoticed, day crash felt and windowed, idle run lost);
  the two expected warnings (§18.3), `resize_pointless` and
  `runway_longer_than_game`, and no other (the §10.4 example raised
  exactly these at wave 4's gate: cpu at most 24%, runway 10 months);
  the run's time and cost in the
  wave log. The chunk owner does not edit the scenario by hand: a
  defect in it goes back to the game master; an engine defect becomes
  a fix on the wave branch or an inserted chunk.
- Files: `scenarios/first-server/brief.md`,
  `scenarios/first-server/scenario.yaml`,
  `scenarios/first-server/validation.json`.
- Spec sections: [18.1](master-spec.md#181-the-brief-given-to-the-gm),
  [18.2](master-spec.md#182-what-the-result-must-show),
  [18.3](master-spec.md#183-indicative-parameters),
  [16.2](master-spec.md#162-the-game-master); item 19.
- Atoms: `vision_arch_gm`, `req_first_scenario`,
  `rule_scenario_folder_layout`, `specification_scenario_folder`.
- Revisions: none.
- Done when: `archgm validate scenarios/first-server/scenario.yaml`
  passes with the night crash unnoticed, the day crash felt and
  windowed, and the idle run lost.
- Verification: chunk checks; that validation (its point).

### Chunk 31 — The first playtest and the whole-game set

Status: merged (w9, bb6e8ef)
Record: 2dd4f8a, merge bb6e8ef, M5 in the wave log (d965f06). Viable:
game 1 won blind, one game played. M5's cost is an estimate (the
launcher's output log is text, no `total_cost_usd`); the settings'
`Write(./**)` allow rule is not matched by file checks (Claude Code
wants `Edit(./**)`): both to spec-writer at the wave's end.
`make whole-game` ran without the image step (chunk 32 not yet merged).
Wave: 9
Depends on: 23, 26, 29, 30, G5, wave 8's fix, wave 9's fix
Architecture capture: W9 (with chunk 30).

- Goal: the playtester plays the first scenario live and blind and
  wins one of its games, and its reference solution joins the
  whole-game set (item 20).
- Scope: in: `bin/playtest first-server` (5 games, 3 h by default);
  `scenarios/first-server/playtest/` (report, every game's save,
  summary, reference solution); the reference solution replayed with
  verification; the whole-game golden
  set's first entries (the scenario played idle, and its reference
  solution); M5. An inconclusive playtest is run again with more time;
  a scenario found not viable goes back to the game master (chunk 30)
  and is reported to the owner. The idle entry goes in the sources form
  (the scenario and an empty action log, spec D125), the reference
  solution as the recorded save, which later model changes re-record
  through chunk 23's step. **The layout** (chunk 23's
  `testdata/wholegame/README.md`, spec D142, MS §15.3):
  `testdata/wholegame/first-server/` holds `scenario.yaml` and
  `actions.json` (`[]`), `testdata/wholegame/first-server-solution/`
  the reference solution's `game.save.json`; `make golden` (which
  passes `-tags wholegame`) writes both cases' `game.save.json`,
  `result.json` and `stream.ndjson`, and `make whole-game` then verifies
  them, re-recording nothing. Out: the whole-game checks themselves (the
  release gate).
- Files: `scenarios/first-server/playtest/report.md`,
  `scenarios/first-server/playtest/summary.json`,
  `scenarios/first-server/playtest/games/`,
  `scenarios/first-server/playtest/solution.save.json`,
  `testdata/wholegame/first-server/`,
  `testdata/wholegame/first-server-solution/`.
- Spec sections: [16.3](master-spec.md#163-the-playtester),
  [18.2](master-spec.md#182-what-the-result-must-show),
  [15.3](master-spec.md#153-golden-replays-and-reference-solutions);
  items 20, 21.
- Atoms: `vision_arch_gm`, `req_first_scenario`, `req_playtest`,
  `rule_playtest_never_in_ci`,
  `rule_reference_solutions_follow_model_changes`,
  `rule_golden_replays`, `rule_playtest_verdict`,
  `rule_dodged_event_flagged`, `rule_reference_solution_choice`,
  `rule_whole_game_checks_by_hand`, `specification_scenario_folder`.
- Revisions: none.
- Done when: the summary says viable, the first game reported apart and
  dodged events flagged; the reference solution replays with
  verification; `make whole-game` passes with both entries.
- Verification: chunk checks; `archgm replay --verify` of the playtest's
  saves (its point); M5.

### Chunk 32 — The game image

Status: merged (w9, 478a769)
Record: 34af4c0 (after merging v0.1-w9 for chunk 30's `scenarios/`,
964a6cf), merge 478a769. Image 16.9 MB, linux/amd64, user 65532.
`# check=skip=FromPlatformFlagConstDisallowed` (the pins' constant
`--platform`); the left-out paths checked under `/game` and `/data`;
image-check joins again after `leave` so the stop has a game to save.
Wave: 9
Depends on: 24, 25, 27, G8
Architecture capture: W9-b: the image's layout (`/usr/local/bin/archgm`,
`/game/scenarios`, `/game/reference`, the `/data` volume), its user,
its default command with `ARCHGM_PUBLIC_ADDR`, and the one command
that starts it (MS §5.7).

- Goal: the repository's Dockerfile builds the whole game into an
  image that serves it with one command (item 24); built locally,
  never pushed.
- Scope: in: `Dockerfile` (build stage `golang:1.27.4-trixie`, runtime
  `gcr.io/distroless/static-debian13:nonroot`, both by the digests G8
  approved; `archgm` built through the Makefile, static,
  `CGO_ENABLED=0`; `scenarios/` and `schema/` copied in; **the
  references generated in the build stage** by the stage's `archgm
  catalog` with `make generate`'s arguments (`--audience gm --format
  md` to `catalog.md`, `--audience player --format md` to
  `reference.md`), copied to `/game/reference/`, so nothing under
  `.claude/` enters the build context (spec D163); `/data` a volume
  writable by the image's user; the default command and environment
  of MS §5.7) and `.dockerignore` (the build context without `.git`,
  `bin/`, `.archgm/`, `.playtest/`, `.claude/`, `.agent/`, `docs/`,
  `specs/`, `ui_ux/`); `make image-check` (`tools/image-check.sh`):
  builds the image, starts it on a free loopback port `<port>` with
  `-p 127.0.0.1:<port>:8765 -e ARCHGM_PUBLIC_ADDR=127.0.0.1:<port>`
  and a fresh volume (spec D164), plays through the host's client
  (`ARCHGM_SERVER=http://127.0.0.1:<port>`; `game new`, `join`, one
  `act`, `wait`, `leave`), stops the container, starts a new one on
  the same volume and finds the game there, copies the image's
  `/game/reference/` out (`docker create`, `docker cp`) and compares
  it byte for byte with the committed references, then removes the
  containers, the volume and the image. **Its scenarios** (spec D165):
  given a scenarios folder and an id, it bind-mounts the folder
  read-only over `/game/scenarios` (`-v <dir>:/game/scenarios:ro`);
  the chunk's fixture is `testdata/scenarios/valid/`, id
  `idle-run-won`; with no folder it plays the image's own
  `scenarios/` (`first-server`), which is how `tools/whole-game.sh`
  runs it. `make whole-game` runs it through `tools/whole-game.sh`.
  `COPY scenarios/` needs the folder, which chunk 30 creates: chunk 32
  merges into the wave branch after chunk 30, and its owner merges
  chunk 30's commit into its branch before the clean-clone build; no
  placeholder goes into `scenarios/`.
  Out: publishing or tagging a release image (none in v0.1); the first
  scenario itself (chunk 30).
- Files: `Dockerfile`, `.dockerignore`, `Makefile`,
  `tools/image-check.sh`, `tools/whole-game.sh`.
- Spec sections: [5.7](master-spec.md#57-the-game-image),
  [14.6](master-spec.md#146-http),
  [14.2](master-spec.md#142-live-games-in-the-server),
  [17.1](master-spec.md#171-test-layers); item 24.
- Atoms: `vision_arch_gm`, `req_game_image`,
  `rule_server_loopback_by_default`, `rule_host_and_origin_checked`,
  `rule_server_writes_saves`, `rule_server_reloads_unfinished_games`,
  `rule_scenarios_by_id_only`, `rule_author_mode_server`,
  `rule_omniscient_view_author_only`, `rule_whole_game_checks_by_hand`,
  `specification_game_image`.
- Revisions: none.
- Done when:
  - `docker build` succeeds from a clean clone, and the image is
    linux/amd64 and runs as a non-root user;
  - `make image-check` passes on the fixture scenario folder (the
    release gate runs it on the first scenario), the image's references
    byte-identical to `make generate`'s;
  - stopping the container writes every game's save, with `shutdown` in
    its live log;
  - started with its default command, the server refuses the omniscient
    view (`view_forbidden`); the image holds none of the paths
    `.dockerignore` leaves out.
- Verification: chunk checks; `make image-check` (its point).

## Release gate

On `v0.1-rg`, cut from `main` once wave 9 has merged:

- every item of MS §21 on the merged code: items 1 to 18 by the full
  suite (and CI green, G4); items 19 and 20 by chunks 30 and 31's
  outputs; item 21 by `make whole-game` on the merged code, every step
  passing, the image step (`make image-check` on `first-server`)
  included: chunk 31's run predates chunk 32 and the merge, so it does
  not count; items 22 and 23 by the measurements of MS §17.4 on the
  reference machine; item 24 by CI's `devcontainer` job and the
  whole-game run's image step;
- the release notes, `specs/versions/v0.1/release-notes.md`: what v0.1
  does, how to build and start the game image (MS §5.7), the measured
  figures with the machine and Go version (go1.27.5), the
  playtest's verdict and cost (M5: viable, game 1 won blind; the cost
  an estimate from Claude Code's session record, its method stated,
  spec D168), the game master's run (chunk 30, its `total_cost_usd`),
  the known limits of MS §22;
- G6 cleared: done (2026-12-09, spec D171);
- the documentalist's sync over the whole release.
