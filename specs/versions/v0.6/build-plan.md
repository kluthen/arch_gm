# v0.6 — Build plan

Status: **approved by the owner** (2026-12-24, spec D692); wave 1
merged, wave 2 in progress. v11 (2026-12-24): the architect's review at
wave 2's gate (design §3.1, §5.1) written into M3 and chunks 7, 11, 12,
13, 18 and 20; chunk 12 waits on spec O108, the author's part of chunk 20
on spec O109. v10 (2026-12-24): the architect's answers on
chunk 4's findings (design §3.1, §3.4, §3.5) written into chunks 6, 9, 12
and 18. v9 (2026-12-24): wave 2's preflight and the
architect's settlement written into chunks 4, 5, 6, 11 and 12, and the
business atoms of G4 given to their chunks. v8 (2026-12-24): chunk 31
opens wave 2; what wave 1's probes and
reviews taught, and the owner's rulings on them (spec D700–D705), written
into the chunks to come. v7 (2026-12-24): chunk 2 corrected by the wave 1
preflight. From the approved [master spec](master-spec.md) (MS; spec D689)
and the approved [design](design.md) (spec D673, D675, D687).

The model is `~/.local/share/dev_team/references/build-plan-model.md`;
this plan states only its deltas. It adds no behaviour: where it
disagrees with the master spec, the design or `ui_ux/`, they win and the
plan is corrected.

## Read first

- **The player sessions block nothing** (G3, spec D699). When one is held,
  what it teaches goes into the waves not yet built, as a revision of this
  plan.
- **The size check is the first code** (chunk 1; spec D675, D687). From
  then on every chunk keeps to the planned sizes of
  [design §5.1](design.md#51-the-size-budget). `sim.Game` has no margin.
  Raising a figure is the owner's decision, never a chunk's. Chunk 31
  closes the ways round the check, before any product code (spec D701).
- **The design's cuts are the order.** Each chunk's title names its cut.
  A cut's condition ([design §9](design.md#9-the-order-of-the-cuts)) not
  met stops the work for the owner (G10).
- **The design's "first wave" (cuts 0 to 4) is waves 1 to 3 here:** nine
  chunks are too many for one gate. Stop 1 still comes after cut 4.
- **Waves 1 to 3 change nothing a player sees.** `testdata/golden/` is
  identical throughout them. Only generated files that describe the API
  may gain fields (chunk 7).
- **Only chunk 18 may move a golden or a recorded game,** through the
  alert log's new entries, and only with the proof MS §16 item 2 asks
  for: same alerts at the same instants, same customers, same money, each
  case listed. Any other move is a stop. No other chunk runs
  `make golden` but to add its own new case.
- **`sim.Game` gains no method and no field.** New state joins an embedded
  group ([adding a subsystem](../../../docs/adding-a-subsystem.md), step 3).
  A new call source is registered last, a new save part appended last.
- **Between chunks 12 and 18** a sold figure that goes dark still lets its
  alert resolve, as alerts do today. Stop 2 says so to the owner.
- **The architecture document**
  ([architecture.md](../../architecture.md)): the release changes §2, §3
  (3.1, 3.3, 3.6, 3.7 and a section per new package), §4, §6 and §7. Each
  chunk updates the sections on its `Architecture doc:` line in its commit.
- **No data preflight:** the project has no data register
  (`data-register/README.md` does not exist). Pins stay in the player's
  browser; no personal data is added.
- **No new dependency.** A chunk that finds it needs one stops
  (`security-advisor` first).
- **Declared intent covers business only.** Tooling (chunk 1) takes no
  link tags.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | Structural design, master spec, UI specimens approved | owner | every chunk | done (2026-12-23, spec D673, D689) |
| G2 | This plan approved, after the architect's review, and `v0.6-prep` merged into `main` | owner | every chunk | done (2026-12-24, spec D692; merged at 898cdd1e and pushed on the owner's word) |
| G3 | Two or three people play first-server and coworking-space, whenever they are available ([player-sessions.md](player-sessions.md); spec D688, D699). Their notes go to spec-writer and ux-writer, who change the spec, the design and this plan for the waves not yet built | owner, who finds the players | nothing | not held yet. Played on `main` or the online v0.5; from stop 2 (G9), v0.6's own build may be used instead |
| G4 | The master spec ingested as declared intent: the new business atoms written, the changes to STABLE ones named | documentalist | chunk 4 and all after it | done (2026-12-24, 87a2e550) |
| G5 | The names other programs will read; chunk 7's list of figures' short names, units and groups, shown with its capture before it is built | owner | chunks 7, 13, 18, 20 | open for the list alone; the names accepted (2026-12-24, spec D694) |
| G6 | The design brought in line with D690, D691 and G5, its "(proposed)" marks for v0.6 gone. For chunk 20 alone: the width from which the top bar unfolds, settled (below 1920 px it folds by ux D560 and screens/game, from 1440 px it unfolds by `ui_common.css` 4.18, today's game and the approved specimens), and D697's order in flows/control-speed. The design is frozen at the release, as v0.5's was | ux-writer | chunk 14 and every later screen; the two points for chunk 20, that chunk alone | open: D690, D691, the marks, the names of spec D694 done (ux D571–D573), and ux Q98 closed, its wording gone (ux D575); G5's list and chunk 20's two points to come |
| G7 | Merging each gated wave into `main`, every push. The wave's report first gives the size table and names each package over its plan, even inside the margin, with the reason, and each planned figure raised, as the gate prints it | owner | the next wave | standing |
| G8 | **Stop 1,** after wave 3 (cut 4): nothing moved, the measured cost, the size table; M5's memory peak, which a small server must have free (the VPS is not measured), and the pause at game midnight | owner | wave 4 | open |
| G9 | **Stop 2,** after wave 5 (cut 5): the owner plays: buys a tool, loses its box. H1 done; H2, H3 with it | owner | wave 6 | open |
| G10 | A cut's condition, or a probe of chunk 3, not met; a planned size to raise; a golden moved without its proof | owner | what depends on it | standing. Wave 1's two contradictions ([probes.md](probes.md) §2) ruled 2026-12-24: spec D702, D703. Open: `sim/monitoring`'s planned size (spec O108), which blocks chunk 12 |
| G11 | Cut 10 kept or dropped, asked after wave 8's gate. It is the first thing to leave if the version runs long (spec D677) | owner | chunk 27 | open |
| G12 | The brief of v0.6's scenario (MS §13), drafted by spec-writer | owner | chunk 29 | open |
| G14 | Three corrections to the size plan of design §5.1 (`avail`'s planned size; one current cut for Go and one for `web/`; the rows of `tools/quality/shape` and of `web/`'s own files taken after chunk 1's own code), then written into the design by the architect | owner, then architect | chunk 1 | done (2026-12-24, spec D693) |
| G15 | Which reason is given when an offer opens and a data loss is told on the same tick (spec O106) | owner | chunk 20 | done (2026-12-24, spec D697): the data loss |
| G16 | Which reason a `wait` gives when a warning fires and a data loss is told on the same tick (spec O107) | owner | chunk 20 | done (2026-12-24, spec D705): the data loss |
| G17 | Whether an author's run stops on a told data loss by itself, or only when asked (spec O109) | owner | chunk 20, its author's path alone | open |
| G13 | **Stop 3,** before release: M1 and M2 on an idle machine, everything monitored | owner, who leaves the machine idle and reads the result | the release | open |

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 3 | G2, G14 | merged (2026-12-24) |
| 2 | 31, 4, 5, 6, started in that order | wave 1, G4 | gated (2026-12-24), merge asked |
| 3 | 7, 8, 9 | wave 2, G5 | planned; then G8 |
| 4 | 10, 11, 12 | G8, G10 (12) | planned |
| 5 | 13, 14, 15, 16, 17 | wave 4, G6 | planned; then G9 |
| 6 | 18, 19, 20 | G9; G6, G16 and G17 (20) | planned |
| 7 | 21, 22, 23 | wave 6 | planned |
| 8 | 24, 25, 26 | wave 7 | planned |
| 9 | 27, 28, 29, 30 | wave 8, G11 (27), G12 (29) | planned; then G13 and the release gate |

```
1 ─┬─▶ 2 ══▶ 31
   └─▶ 3 ══▶ 4 ─┐
            5 ─┴─▶ 6 ══▶ 7 ─┬─▶ 8
                            └─▶ 9 ══(stop 1)══▶ 10 ─┐
                                                11 ─┴─▶ 12
12 ══▶ 13 ─┬─▶ 15        13 ──▶ 17
       14 ─┴─▶ 15        14 ──▶ 16      ══(stop 2)══▶ 18 ─┬─▶ 19
                                                          └─▶ 20
20 ══▶ 21     22 ──▶ 23 ══▶ 24, 25, 26 ══▶ 27, 30     28 ──▶ 29 ══(stop 3)══▶ release
```

`══▶` is a wave's end. Edges inside a wave are at most one step, each
fixed by the capture its first chunk names; where that chunk has none, the
second needs only that it came first. Chunk 31 goes first in wave 2 by
choice, not by need: no other chunk builds on it, but the check must hold
before product code grows.

## Workflow deltas

- **κ:** 1; the owner may set another for a wave.
- **Branches and worktrees:** waves `v0.6-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.6-w<n>`, cut from `main`; chunks
  `v0.6-c<id>-<slug>` beside them; the release gate `v0.6-rg`. Never the
  main checkout.
- **Shared lists:** `specs/architecture.md`; `specs/api.md`;
  `docs/lexicon.md`;
  `internal/deps_test.go`; `tools/quality/ownership/owners.txt`;
  `tools/quality/package-sizes.txt`; `internal/cli/catalog.go`;
  `internal/content/register.go`; `internal/content/notice_kinds.go`;
  `internal/content/ledger_entry_kinds.go`; `internal/httpapi/schema.go`;
  `web/src/messages.ts`; `web/src/glossary.json`; `web/src/refusals.ts`;
  `web/tests/e2e/keyboard-v06.spec.ts`; `web/tests/ui-monitoring.ts`;
  `testdata/scenarios/`; `testdata/golden/`, `testdata/wholegame/`; and
  the generated
  files, regenerated at each merge, never merged by hand: `schema/`,
  `web/src/api/types.gen.ts`, `web/tests/golden/`,
  `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`.
  Each chunk only adds its own entries to `messages.ts`, `schema.go` and
  `catalog.go`,
  in a block of its own, so two chunks do not meet there.
- **Order-bound, never shared:** `internal/sim/encode.go`,
  `internal/sim/decode.go`, `internal/sim/tick.go`,
  `internal/sim/flow_layout.go`, `internal/sim/observables.go`.
- **The size file's two current cuts** (spec D693), one for Go and one for
  `web/`, are each moved by the first chunk of a cut that changes that
  side, forward only; of two such chunks side by side, each moves it, and
  the merge keeps the later cut. At cut 6, chunk 18 moves Go's and chunk 21
  `web/`'s: the Alerts tab leaves the rail's folder only then.
- **Chunk checks,** beyond the model's: `make check-env`; `make lint` or
  its half; `go test` on the packages touched and always
  `./internal/sim/... ./internal/save ./internal`; `make generate` then
  `git diff --exit-code`; `make check-reports`;
  `make quality-chunk BASE=v0.6-w<n>` (from chunk 1 on, the sizes too);
  `doc-ids lint spec` and `doc-get lint plan` when `specs/` is touched. A
  screen built or changed: its own browser test,
  `make e2e E2E_SPEC=<spec> E2E_BROWSERS="chromium firefox"`, its keyboard
  path in `keyboard-v06.spec.ts` included.
- **Wave gate:** `make lint`; `make quality`; `make test-race`;
  `make generate` and `git diff --exit-code`; `make check-reports`; M1,
  M3; from wave 5 `make e2e` (every spec, both browsers) and M4;
  the architect's structural review; `doc-ids lint spec`; then the
  documentalist sync.
- **The sweep** (`make whole-game`): at the release gate; also after
  chunk 21, its UI step alone, since that chunk moves what the step
  drives.
- **Screens** use the `ui_ux/ui_common.css` classes their design pieces
  name, never values of their own, and every state the design gives.

## Measurements and hand checks

| Check | Who runs it, when | Records |
|---|---|---|
| M0. The comparison build: `main` as chunk 1 finds it, its binary and `make bench` figures kept | driver, before chunk 1 | commit, figures, machine |
| M1. A game that buys nothing is no slower: `make bench` against M0, the two binaries alternated, best of three | driver, every wave gate; G13 on an idle machine | figures, spread between runs, machine load |
| M2. Everything monitored: at most 2 µs a tick on `first-server`, 10 on `api-gateway`, 100 on the largest map (design S4) | chunk 17; every wave gate after it; G13 on an idle machine | same |
| M3. The size table against the figures before chunk 1, `sim.Game`'s six figures first | driver, every wave gate | the table, each package over plan and why; each change of the plan the gate prints. Also read `git diff <last wave's merge> -- tools/quality web/eslint.quality.config.js`: name any change to the margin, the generated-file list or a type ceiling |
| M4. The screens' compressed size against v0.5.2's and the 1 MiB ceiling | driver, every wave gate from wave 5 | bytes |
| M5. History at the largest size, 990 figures, 14 days: at most 200 MB held between ticks, measured after a garbage collection; its file under 128 MiB, written, accepted and read back within 1 s. Recorded beside it, without a limit: the peak while the snapshot is written, the process's resident memory, and the longest pause at game midnight in a live game on a quiet machine (the probe: 0.29–0.31 s, against 0.21–0.33 s before; if it is felt, write the file outside the game's lock, not tried) | chunk 9 on made-up figures; chunk 17 on the real ones | figures |
| H1. Keyboard only, Chromium then Firefox, on every new screen and state | driver, at the gates of waves 5, 7 and 8 | pass or fail per screen; a failure is fixed before the merge |
| H2. A screen reader on the same screens (O103) | a person, at stop 2; again before release | what was heard, or "not checked" in the release notes |
| H3. How many graphs are whole at 1440 × 900 and 1280 × 720, notices open and folded: about two at 1440 × 900, notices open, is accepted until then; if it annoys, ux-writer makes the graphs shorter (spec D695) | driver counts, the owner judges at stop 2 | the counts, the owner's word |

The specimens could show none of H1 to H3: they are still drawings.

## Chunks

### Chunk 1 — Cut 0: the size check in `make quality`

Status: merged (w1, 206f48f5)
Record: ea4603c5. As planned; `tools/quality/shape` set at 33 / 799 and `web/`'s own files at 11 / 302, this chunk's code in (G14).
Wave: 1
Owner: builder
Depends on: G2, G14
Architecture capture: none
Architecture doc: §8

- Goal: `make quality` fails when `sim.Game`, a Go package or a folder of
  the screens' code outgrows its plan.
- Scope: in: everything of
  [design §5.1](design.md#51-the-size-budget): the file of limits with its
  three tables, one column a cut, a current cut for Go and one for `web/`
  (G14), "today" measured again; both measures;
  `sim.Game`'s six figures at its planned ceilings, without margin;
  every row checked by both `make quality` and `make quality-chunk`; the
  printed table; the new figures kept out of the ratchet and out of reach
  of `QUALITY_ALLOW`; a committed Go file outside the measured directories
  fails; the rows of `tools/quality/shape` and of `web/`'s own files are
  measured with this chunk's code in (G14). Out: any other code.
- Creates: `tools/quality/package-sizes.txt`,
  `tools/quality/shape/sizes.go`, `tools/quality/shape/sizes_test.go`.
- Changes: `tools/quality/shape/main.go`, `tools/quality/quality.sh`,
  `tools/quality/report.mjs`, `tools/quality/report.test.mjs`,
  `web/eslint.quality.config.js`, `Makefile`, `CLAUDE.md`,
  `docs/quality.md`.
- Shared: `specs/architecture.md`.
- Interfaces: `tools/quality/type-exceptions.txt` (`Game` at 58 methods
  and 25 fields stays the per-type ceiling).
- Spec sections: [MS §15](master-spec.md#15-structure-size-and-cost); item 1.
- Atoms: `specification_quality_shared_lists`.
- Revisions: `specification_quality_shared_lists` (a third list, the
  sizes).
- Done when: each planted fault of design §5.1 fails and the small fix
  inside the margin passes, for Go and for `web/`; on the real tree,
  `make quality` and `make quality-chunk` each exit with an error on one
  package past its margin and on one new package without a row, both shown
  in the commit; the tree as it is passes; a re-measured "today" that differs from the design's is
  reported, no figure raised but the rows of `tools/quality/shape` and of
  `web/`'s own files, set with this chunk's code in (G14).
- Verification: chunk checks; `make quality` whole, once: this chunk's
  point.

### Chunk 2 — Cut 0: the guards

Status: merged (w1, dd77c61b)
Record: fba5103e. As planned; `save.MaxSnapshotSize` is a variable now, set only by tests.
Wave: 1
Owner: builder
Depends on: chunk 1
Architecture capture: none
Architecture doc: none

- Goal: tests that would catch the three silent mistakes the design found.
- Scope: in: a test that the group of tools' requests is laid out last,
  proven on a test source; a test that walks every way a figure reaches
  the player (observation, history, state, stream, rules, listing) and
  fails on one not granted; a snapshot over `MaxSnapshotSize` still
  written, and reported, never refused, by both its writers: the live
  server logs a warning, an author command prints one on stderr and exits
  as it would without it. Out: the gate itself (chunk 4); the read side,
  which already ignores such a file and replays the save.
- Creates: `internal/sim/flow_groups_test.go`,
  `internal/session/player_figures_test.go`.
- Changes: `internal/save/snapshot.go`, `internal/save/snapshot_test.go`,
  `internal/live/store.go`, `internal/live/recover_test.go`,
  `internal/cli/author.go`, `internal/cli/author_test.go`.
- Spec sections: [MS §16](master-spec.md#16-definition-of-done); item 3.
- Atoms: `entity_snapshot_file`, `rule_snapshot_is_a_load_cache`,
  `rule_server_writes_saves`, `rule_observables_granted_by_sensors`,
  `rule_two_views`.
- Revisions: `entity_snapshot_file` (the size checked when written, the
  file written all the same).
- Done when: each test fails on its planted fault, named in the commit; an
  oversized snapshot is on disk after the write and reported, in a live
  game and in an author command, which exits 0 with its save written; the
  next load ignores it and replays the save; no golden moves.
- Verification: chunk checks.

### Chunk 3 — Cut 0: the probes

Status: merged (w1, 73691bb9)
Record: 61195356. Every item in [probes.md](probes.md); no mechanism failed; two contradictions between the documents at G10, blocking chunks 11, 12 and part of 22.
Wave: 1
Owner: senior (saved state and orders of effect no test pins yet)
Depends on: chunk 1
Architecture capture: none
Architecture doc: none

- Goal: try what the design rests on and never tried, before building on
  it. The code is thrown away.
- Scope: in, on a scratch branch never merged:
  - every item of [design §10](design.md#10-checked-by-probe)'s "Not
    probed" list;
  - **a game reloaded after cancelling a tool an alert uses:** the old
    way refuses the save; the fix of
    [design §3.1](design.md#31-the-gate-a2-d669) (check that the figure
    exists, not that it is monitored) must load it and go on identically;
  - a tool across sites with real hardware, one cut off, and the outside
    check there (design §3.3: read in the code, not tried);
  - the pause of writing the largest snapshot in a live game.
- Creates: `specs/versions/v0.6/probes.md` (each result, and how it was
  tried).
- Spec sections: [MS §18](master-spec.md#18-open-and-left-to-later).
- Atoms: none.
- Done when: every item has its result in `probes.md`; one that fails is
  at G10 with the chunks it blocks; no probe code is on the wave branch.
- Verification: `doc-ids lint spec`.

### Chunk 4 — Cut 1: the gate

Status: merged (w2, e1b59539)
Record: 5209ce07. A save's rule is checked for a figure something grants, on an active segment, not for bare existence (wave log). `avail.go` needed no change.
Wave: 2
Owner: senior (one path left open leaks a hidden figure in silence)
Depends on: chunk 2, chunk 3, G4
Architecture capture: `specification_sim_figure_access` (how a figure reaches the player: `Access`, the five answers)
Architecture doc: §3.7

- Goal: one place, `monitoring`, decides how every figure reaches the
  player.
- Scope: in: [design §3.1](design.md#31-the-gate-a2-d669): each figure
  registered with its access, the five answers, the sources without their
  `player` flag, the omniscient read a method of its own; every reader for
  the player goes through it; a rule's figure checked for existence when a
  save is loaded.
  - The figures the game itself grants (customers, MRR, cash, unbilled,
    tickets, social mentions) always arrive: their access cannot be
    closed. The state's and the result's own account of customers (`won`
    and its parts, `lost_unhappy`, `lost_other`; `not_won` in the result
    alone) is not a figure and does not pass the gate (MS v0.3 §11.1
    items 2 and 8; MS §5.5). `view`'s `readInt` fails loudly when a figure
    it needs does not arrive, never 0.
  - `Session.Holds` takes the player's read for a figure in the player's
    view, the omniscient read for any other. A free figure's answers are
    [design §3.1](design.md#31-the-gate-a2-d669)'s.
  - In chunk 2's walk, a key whose value is null shows no figure. Part,
    array and power statuses are left to `internal/view/v04_test.go`: the
    player also learns them by being on site.
  - `player_figures_test.go` gains a table written by hand, never read
    from the registration: each kind of figure and who grants it (the
    game, a named sensor, nobody). Every figure of every scenario walked
    must match one row; one without a row fails.
  - Out: tools; words on a screen.
- Creates: `internal/sim/monitoring/access.go`,
  `internal/sim/monitoring/access_test.go`.
- Changes: `internal/sim/monitoring/monitoring.go`,
  `internal/sim/monitoring/observables.go`,
  `internal/sim/monitoring/alerts.go`,
  `internal/sim/monitoring/conditions.go`,
  `internal/sim/monitoring/codec.go`, `internal/sim/monitoring/view.go`,
  `internal/sim/monitoring/monitoring_test.go`,
  `internal/sim/monitoring_sources.go`,
  `internal/sim/monitoring_aliases.go`, `internal/sim/observables.go`,
  `internal/sim/conditions.go`, `internal/session/history.go`,
  `internal/session/observe.go`, `internal/session/conditions.go`,
  `internal/session/conditions_test.go`,
  `internal/view/view.go`, `internal/view/observables.go`,
  `internal/avail/avail.go`, `internal/session/player_figures_test.go`,
  `internal/sim/player_reads.go`, `internal/sim/schedule.go`,
  `internal/sim/workloads_game.go` (only if `obsBuilder.add` changes),
  `internal/sim/export_test.go`; and the tests that read hidden figures
  through the player's read: `internal/sim/alerts_test.go`,
  `internal/sim/gates_test.go`, `internal/sim/memories_test.go`,
  `internal/sim/reputation_test.go`, `internal/sim/segments_test.go`.
- Shared: `specs/architecture.md`, `tools/quality/package-sizes.txt`,
  `tools/quality/ownership/owners.txt`.
- Spec sections: [MS §8](master-spec.md#8-what-a-figure-says),
  [MS §14](master-spec.md#14-access); item 3.
- Atoms: `specification_sim_monitoring_source`,
  `rule_observables_granted_by_sensors`, `rule_absent_data_is_data`,
  `req_visibility_and_availability`, `rule_figure_states`,
  `rule_unwatched_figure_is_not_kept`.
- Revisions: `specification_sim_monitoring_source` (no `player` flag),
  `rule_observables_granted_by_sensors` (one gate grants).
- Done when: no source knows who reads it; with the gate closed on every
  figure a sensor grants, chunk 2's walk finds no value of one by any way;
  the closing is done by test code, with no switch in the product (how it
  reaches the gate from `session`'s external tests is the builder's to
  find, and to report); a wrong grant planted in a registration fails; a
  figure registered without its access refuses to build; goldens and
  reports identical.
- Verification: chunk checks.

### Chunk 5 — Cut 2: who adds up the minute

Status: merged (w2, 11d28702)
Record: cc73ef51. `flow_layout.go` and `views_test.go` needed no change.
Wave: 2
Owner: senior (the order of the minute's sums is in every saved state)
Depends on: chunk 3
Architecture capture: `module_sim_figures` (what `sim/figures` owns), `specification_sim_traffic_box_read` (`traffic`'s read per box)
Architecture doc: §2, §3.1, §3.6, §4

- Goal: a package `figures` owns the minute's sums' rule, out of the
  coordinator.
- Scope: in: `sim/figures` with `meterBox`'s rule and the command that
  feeds the fleet's sums; `Fleet.Minute` gone; `traffic`'s read of a box's
  resident memory, for every box, on a type of its own, which also fills
  the flow's input; the package in the direction, ownership and
  determinism checks. A box's memory share takes its resident memory from
  that read, where a tool's memory will be added (chunk 12), never from
  the base size read directly: otherwise the gauge of a host cut off
  drops. Nor from the flow's input: a box no class reaches has no entry
  there. Out: requests per box and the figures made of them (chunk 11).
- Creates: `internal/sim/figures/figures.go`,
  `internal/sim/figures/figures_test.go`,
  `internal/sim/traffic/box_reads.go`.
- Changes: `internal/sim/tick.go`, `internal/sim/subsystems.go`,
  `internal/sim/state.go`, `internal/sim/flow_layout.go`,
  `internal/sim/boxes/minutes.go`, `internal/sim/boxes/boxes_test.go`,
  `internal/sim/traffic/traffic.go`, `internal/sim/views_test.go`.
- Shared: `internal/deps_test.go`, `tools/quality/ownership/owners.txt`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [design §2.2](design.md#22-the-components),
  [design §3.2](design.md#32-watching-figures-and-tools).
- Atoms: `module_simulation`, `module_internal_packages`,
  `specification_package_dependencies`, `entity_flow_minute_integrals`.
- Revisions: `module_internal_packages`,
  `specification_package_dependencies` (`figures` joins).
- Done when: no rule on a box's state is left in `tick.go`; `Game` at 56
  methods; `Fleet` gains none; goldens identical.
- Verification: chunk checks; `make bench` on `first-server` and
  `api-gateway` against M0.

### Chunk 6 — Cut 2: the engine says what holds the speed

Status: merged (w2, 315a4943)
Record: f4882a3b. The read is `monitoring.View.SpeedHolds()`, `Session.SpeedHolds()` for `live`.
Wave: 2
Owner: builder
Depends on: chunk 4, chunk 5
Architecture capture: `specification_sim_speed_holds_read` (the read "these alerts hold the speed")
Architecture doc: §3.7, §4

- Goal: which alerts hold the speed is the engine's answer, not the live
  server's.
- Scope: in: the rules on a type of their own in `monitoring`; the read;
  `live` keeps only the acknowledgements accepted during the tick. The read
  uses the rule's state alone: a firing rule whose figure is not monitored
  still holds; tested in `monitoring`. Out: levels (chunk 18): every firing,
  unacknowledged alert still holds.
- Creates: `internal/sim/monitoring/rules.go`.
- Changes: `internal/sim/monitoring/alerts.go`,
  `internal/sim/monitoring/view.go`,
  `internal/sim/monitoring/monitoring_test.go`, `internal/sim/alerts.go`,
  `internal/live/game.go`, `internal/live/wait.go`,
  `internal/live/live_test.go`, `internal/session/observe.go`.
- Shared: `specs/architecture.md`, `tools/quality/ownership/owners.txt`.
- Spec sections: [design §3.4](design.md#34-alerts-the-speed-and-the-told-data-loss).
- Atoms: `module_alert_engine`, `module_live_driver`,
  `rule_held_speeds_shown_held`.
- Revisions: `module_alert_engine`, `module_live_driver` (who answers).
- Done when: `live` judges no alert's state; the held speed, the wait and
  the acknowledgement behave as before in every existing test.
- Verification: chunk checks; `make test-race`.

### Chunk 7 — Cut 3: figures describe themselves

Status: planned
Wave: 3
Owner: builder
Depends on: chunk 6, G5
Architecture capture: a figure's description; `monitoring_rev`; the window's own API document
Architecture doc: §3.1, §3.7

- Goal: the engine sends, for each figure, all a screen needs to show it.
- Scope: in: [design §3.6](design.md#36-figures-that-describe-themselves):
  the closed table of metrics, kind and id watched, label, short name,
  question, unit, the segment it belongs to if any, its words when there is
  nothing to measure ("no requests", "no answer", "no policy"), group,
  order, whether it can stop and be averaged; units for a duration and a
  rate; the box sensors apart from the boxes; the document and its revision
  number, and beside each value which of the gate's five answers it is
  (`not_monitored`, `waiting`, `stopped`, `nothing_to_measure`,
  `arriving`; spec D694), through API and stream; a frame's
  `nodata_minutes` counts stopped minutes only, not those with no requests
  or before the first reading. `Session`'s figure reads (`Observables`,
  `Streamed`, `observables`, `Active`, `Read`) move to a read type of their
  own in `internal/session/observe.go`, which also takes the new reads.
  Out: any new figure; the command line (chunk 13).
- Creates: `internal/sim/monitoring/metrics.go`,
  `internal/sim/monitoring/metrics_test.go`,
  `internal/sim/boxes/sensors.go`, `internal/view/monitoring.go`,
  `internal/view/monitoring_test.go`.
- Changes: `internal/sim/monitoring/observables.go`,
  `internal/sim/monitoring/monitoring.go`,
  `internal/sim/monitoring/view.go`,
  `internal/sim/observables.go`, `internal/sim/monitoring_aliases.go`,
  `internal/sim/boxes/boxes.go`, `internal/session/observe.go`,
  `internal/view/observables.go`, `internal/view/view.go`,
  `internal/stream/messages.go`, `internal/stream/frames.go`,
  `internal/stream/schema.go`, `internal/stream/observables_test.go`,
  `internal/httpapi/routes.go`, `internal/httpapi/guards.go`,
  `internal/httpapi/documents.go`, `internal/httpapi/listings_test.go`,
  and the other callers of the moved reads: `internal/cli/author_test.go`,
  `internal/session/conditions_test.go`,
  `internal/session/hardware_test.go`,
  `internal/session/player_figures_test.go`.
- Shared: `specs/api.md`, `internal/cli/catalog.go`,
  `tools/quality/ownership/owners.txt`,
  `internal/httpapi/schema.go`, `schema/`,
  `web/src/api/types.gen.ts`, `web/tests/golden/`,
  `.claude/skills/player-cli/reference.md`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §5.6](master-spec.md#56-names).
- Atoms: `specification_observable_names`,
  `specification_added_observable_names`, `specification_state_stream`,
  `api_http_server`, `entity_state_document`,
  `rule_figures_named_and_described`.
- Revisions: `specification_observable_names` (names that start with what
  they watch, the description, the units), `specification_state_stream`,
  `api_http_server`.
- Done when: a test sensor registered in one place shows with its words
  and moves no golden; `testdata/golden/` identical, the UI's streams
  differing by the added fields alone; `Session` ends at 53 methods or
  fewer, its ceiling staying at 57 until chunk 20; `sim/monitoring` gains
  at most 8 functions.
- Verification: chunk checks.
- Split rule: 7a the engine, 7b the API and the stream.

### Chunk 8 — Cut 3: the screens stop reading names

Status: planned
Wave: 3
Owner: builder
Depends on: chunk 7
Architecture capture: none
Architecture doc: none

- Goal: no screen works out what a figure is from its name.
- Scope: in: the rule form, the gauges, the history, the map's alert
  marks, the dialogs and the store read the description; a figure of a
  segment not yet active is recognised by its description; what the player
  sees stays as it is. Out: the new window.
- Creates: none.
- Changes: `web/src/condition.ts`, `web/src/format.ts`,
  `web/src/api/client.ts`, `web/src/stores/game.ts`,
  `web/src/components/RuleForm.vue`, `web/src/components/DialogAlerts.vue`,
  `web/src/components/ResizeDialog.vue`, `web/src/components/AlertStrip.vue`,
  `web/src/components/SpeedControl.vue`, `web/src/components/map/MapView.vue`,
  `web/src/components/map/Box.vue`,
  `web/src/components/rail/AlertsTab.vue`,
  `web/src/components/rail/box/BoxGauges.vue`,
  `web/src/components/rail/box/BoxHistory.vue`,
  `web/src/components/rail/box/context.ts`,
  `web/tests/condition.test.ts`, `web/tests/game-store.test.ts`,
  `web/tests/box-tab.test.ts`, `web/tests/components.test.ts`,
  `web/tests/conditions.ts`.
- Shared: `web/src/messages.ts`, `tools/quality/package-sizes.txt`.
- Interfaces: the figures' description — chunk 7.
- Spec sections: [MS §5.6](master-spec.md#56-names).
- Design docs: [screens/alert-rules](../../../ui_ux/screens/alert-rules/handoff.md)
  (Composing the Condition).
- Atoms: `rule_ui_holds_no_rule`, `req_ui_alert_rules`.
- Done when: no code in `web/src` cuts or compares a figure's name to
  learn its box, kind or unit; every existing browser test passes
  unchanged.
- Verification: chunk checks; `make e2e` whole, Chromium.

### Chunk 9 — Cut 4: the history

Status: planned
Wave: 3
Owner: senior (a rounded copy must never reach a rule, nor money lose a digit)
Depends on: chunk 7
Architecture capture: the history's storage and the snapshot's new format
Architecture doc: §6

- Goal: the largest game keeps 14 days of every figure it may monitor.
- Scope: in: [design §3.5](design.md#35-the-history): value and state in
  two widths, a ring only for a figure monitored once, figures matched by
  name, the limit at 128 MiB when read and written, the messages that name
  it taking it from `MaxSnapshotSize`, where two say "64 MiB" today; the
  history read gives
  each minute's state beside its value: before the first reading, stopped,
  no requests, no longer monitored (`waiting`, `stopped`,
  `nothing_to_measure`, `not_monitored`; spec D694). `History` answers for
  a figure that is or ever was monitored by the player's read; a sold one
  never monitored is refused `not_monitored`; a hidden one, or one of an
  inactive segment, `unknown_observable`. Out: figures growing in play
  (chunk 26).
- Creates: `internal/session/rings.go`, `internal/session/rings_test.go`.
- Changes: `internal/session/history.go`, `internal/session/session.go`,
  `internal/session/snapshot.go`,
  `internal/session/history_test.go`, `internal/session/snapshot_test.go`,
  `internal/session/snapshot_bench_test.go`, `internal/save/snapshot.go`,
  `internal/save/snapshot_test.go`, `internal/httpapi/documents.go`.
- Shared: `internal/httpapi/schema.go`, `schema/`,
  `web/src/api/types.gen.ts`, `specs/api.md`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §5](master-spec.md#5-the-figures),
  [MS §15](master-spec.md#15-structure-size-and-cost).
- Atoms: `entity_snapshot_file`, `specification_snapshot_validity`,
  `rule_snapshot_is_a_load_cache`, `api_session`,
  `rule_figures_read_once_a_minute`, `req_performance_budget_monitoring`,
  `specification_segment_activation`, `rule_api_errors_have_stable_codes`.
- Revisions: `entity_snapshot_file` (format 2, 128 MiB),
  `specification_snapshot_validity`, `api_session` (what is stored, which
  figures have a history), `specification_segment_activation` (which
  history reads are refused), `rule_api_errors_have_stable_codes`
  (`not_monitored`).
- Done when: M5 holds on 990 made-up figures; a snapshot in the old
  format is ignored and rebuilt; every history read gives today's values
  for today's figures; on made-up figures, one no longer monitored gives
  its past and the two refusals are told apart.
- Verification: chunk checks; M5.

### Chunk 10 — Cut 5: monitoring for sale, in a scenario

Status: planned
Wave: 4
Owner: builder
Depends on: G8
Architecture capture: the products' block and defaults
Architecture doc: §7

- Goal: a scenario may say what monitoring it sells.
- Scope: in: the optional block in the scenario's `Catalogue`: products of
  the bought kind, price, setup, load, with MS §7.2's defaults; its
  reading, checks, canonical form, schema; the validator's checks, and a
  box or line kept for monitoring no longer warned as unused. Out: the
  service, its outage (chunk 22); the hardware sensor (chunk 27).
- Creates: `internal/scenario/monitoring.go`,
  `internal/scenario/monitoring_test.go`,
  `internal/validate/monitoring.go`,
  `internal/validate/monitoring_test.go`.
- Changes: `internal/scenario/types.go`, `internal/scenario/decode.go`,
  `internal/scenario/semantics.go`, `internal/scenario/canonical.go`,
  `internal/scenario/schema.go`, `internal/validate/warnings.go`,
  `internal/validate/topology.go`, `internal/validate/report_test.go`,
  `internal/registry/catalog.go`.
- Shared: `testdata/scenarios/`, `schema/`,
  `.claude/skills/scenario-catalog/catalog.md`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §7.1](master-spec.md#71-buying),
  [MS §7.2](master-spec.md#72-starting-values-call-tuning),
  [MS §13](master-spec.md#13-scenarios-validator-playtest).
- Atoms: `entity_scenario`, `rule_old_scenarios_play_unchanged`,
  `req_validator`, `rule_monitoring_sold_by_scenario`,
  `rule_validator_monitoring_checks`,
  `rule_monitoring_changes_nothing_for_old_games`.
- Revisions: `rule_validator_more_boxes_warnings` (silent for a box that
  can host monitoring and its line, where bought monitoring is sold).
- Done when: a scenario without the block reads, hashes and validates as
  before; each check has its valid and invalid fixture; `Scenario`,
  `decoder` and `semantics` gain no field or method.
- Verification: chunk checks.

### Chunk 11 — Cut 5: request, disk and logged figures

Status: planned
Wave: 4
Owner: senior (sums that must be saved, and failures counted once)
Depends on: chunk 5, G8
Architecture capture: `figures`' sums, its watch counts, its save part
Architecture doc: §3.6, §4, §6

- Goal: `figures` adds up, for a watched box or journey alone, what MS
  §5.1 to §5.3 sell.
- Scope: in: `traffic`'s read of the requests at one box, on chunk 5's
  type; the sums and the last minute's readings; the watch counts;
  the slow share beside the Apdex in `flow`; the save part's second half,
  for the section chunk 12 registers. In
  [design §4](design.md#4-the-tick-and-the-save)'s order, `figures` closes
  the minute after the workloads and before the scenario's conditional
  events; the sums are emptied after those. Requests that cannot reach a
  box, which the flow still offers it, are not counted at it.
  One function in `sim/traffic`, no more: with chunk 12's two it reaches
  60, 58 planned and a margin of 2. Remove from `internal/deps_test.go`
  any import `figures` still does not use. Out:
  who is watching (chunk 12: a tool, or an event's condition); tests watch
  by command.
- Creates: `internal/sim/figures/sums.go`,
  `internal/sim/figures/codec.go`, `internal/sim/figures/view.go`,
  `internal/sim/figures/sums_test.go`.
- Changes: `internal/sim/figures/figures.go`, `internal/flow/integrals.go`,
  `internal/flow/flow_test.go`, `internal/sim/traffic/box_reads.go`,
  `internal/sim/tick.go`.
- Shared: `internal/deps_test.go`, `tools/quality/ownership/owners.txt`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §5.1](master-spec.md#51-on-a-box-sold),
  [MS §5.2](master-spec.md#52-on-a-journey-sold),
  [MS §5.3](master-spec.md#53-logged-errors-and-warnings-call); item 3.
- Atoms: `entity_flow_minute_integrals`, `rule_box_request_figures`,
  `rule_journey_figures`, `rule_logged_errors_and_warnings`.
- Done when: each figure equals the engine's own quantities over the
  minute, a refusal at the entry box counted once and a call failed for
  lost data counted; a box down logs nothing; a box cut off shows 0
  requests; a push's visitors count;
  with nothing watched, no sum is kept and nothing is allocated.
- Verification: chunk checks; `make bench` on `first-server` against M0.

### Chunk 12 — Cut 5: the first tool

Status: planned
Wave: 4
Owner: senior (load, money and saved state in one order)
Depends on: chunk 10, chunk 11, G10 (`sim/monitoring`'s planned size, spec O108)
Architecture capture: `sim/tools`; `MonitoringPort`; the route of an action on no particular box
Architecture doc: §2, §3.6, §4, §5, §6

- Goal: the player buys monitoring for one of their boxes, and it runs,
  goes dark, comes back and is cancelled.
- Scope: in: [design §3.2](design.md#32-watching-figures-and-tools): the
  purchase, setup, coverage along the map's lines, load and memory on the
  host, the readings that arrive, cancelling, the ledger line, the limit
  of 16; the sold figures registered through the gate; the save part,
  appended last. A cancelled tool's rules are kept and not judged.
  - **Which readings arrive** (MS §6, spec D702): the tool is working, the
    player reaches its host (`boxlife`'s `PlayerReaches`), the network
    joins host and box, asked about both ends, and the box was up for part
    of the minute. The flow's own reach asks about the called box's site
    alone: with it, a tool on a site cut off would read the others. A
    minute missed stays a gap.
  - **The best answer wins,** best first: arriving, nothing to measure,
    stopped, no reading yet, not monitored. The gate asks `tools`, never
    `figures`' watch count.
  - **The tools' requests** sit in the order of purchase, never in the
    order setups end, and are marked as coming from inside: a cut of its
    site does not stop a tool's own request. Their group is registered
    last and in every game, one that sells nothing included, and appended
    to the list in `TestToolsGroupIsLaidOutLast`; a real tool's request is
    shown laid out after a transfer started later.
  - **A condition's name** may have as many dotted parts as the names of
    MS §5 and §10 have (today one dot at most, so `box.app.requests>5` is
    refused `invalid_condition`), for rules, events and "run until" alike.
  - **An event's condition on a sold figure** (spec D703): when the game
    is built and again after loading, the coordinator tells `figures` to
    watch each box or journey a condition names, for the whole game;
    nothing more is saved, and the figure gains no history by it. In a
    scenario that sells no product giving the figure, the condition is
    refused as an unknown figure (spec D706). To the omniscient read, a
    sold figure nothing watches is "not monitored", without a value.
  - **The minute's order** is [design §4](design.md#4-the-tick-and-the-save)'s:
    `figures` closes the minute, `tools` settles what arrived, then the
    conditional events, then the sums are emptied.
  - **A tool's memory** is added in `traffic`'s resident read (chunk 5),
    nowhere else. At most two functions in `sim/traffic`, one of them on
    `Traffic`, which is then full (40 methods).
  - **`Session.Holds` is told the run's view:** in the omniscient one, a
    sold figure the player does not monitor takes the omniscient read; in
    the player's, never.
  - **When a condition is judged** (MS §9.3, design §3.1). A sold figure's
    grant is fixed at build, never its coverage. On a granted figure
    `=nodata` holds on "stopped" alone, for rules and `run until`. A rule
    on "not monitored" or "no reading yet" keeps its state. `=nodata` on a
    sold figure the player does not monitor never holds, in either view. In the player's
    view, no condition holds on a figure cancelled mid-run. The free and
    sensor figures answer "stopped" after the first minute, so no golden or
    recorded game moves: a move is a stop, chunk 18 alone may make one.
  - The sold figures' rows in the table of grants (chunk 4).
  - Out: service (chunk 22); stopped alerts (chunk 18).
- Creates: `internal/sim/tools/tools.go`, `internal/sim/tools/coverage.go`,
  `internal/sim/tools/load.go`, `internal/sim/tools/view.go`,
  `internal/sim/tools/codec.go`, `internal/sim/tools/tools_test.go`,
  `internal/sim/tools_game.go`, `internal/sim/tools_aliases.go`,
  `internal/sim/tools_test.go`, `internal/registry/monitoring.go`,
  `internal/content/buy_monitoring.go`,
  `internal/content/cancel_monitoring.go`,
  `testdata/scenarios/ui/ui-monitoring/scenario.yaml` (a small game
  selling one tool, with a spare box joined by a line no call uses, for the
  browser tests of chunks 14 to 16).
- Changes: `internal/registry/engine.go`, `internal/registry/route.go`,
  `internal/registry/route_test.go`, `internal/sim/ports.go`,
  `internal/sim/subsystems.go`, `internal/sim/state.go`,
  `internal/sim/flow_layout.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/views.go`,
  `internal/sim/observables.go`, `internal/sim/monitoring_sources.go`,
  `internal/sim/traffic/marks.go`, `internal/sim/traffic/box_reads.go`,
  `internal/session/conditions.go`, `internal/session/conditions_test.go`,
  `internal/cli/author_run.go`, `internal/sim/books/books.go`,
  `internal/ledger/journal.go`, `internal/sim/flow_groups_test.go`,
  `internal/sim/schedule.go`, `internal/sim/conditional_test.go`,
  `internal/sim/monitoring/conditions.go`,
  `internal/sim/monitoring/rules.go`, `internal/sim/monitoring/alerts.go`,
  `internal/sim/monitoring/monitoring_test.go`,
  `internal/sim/conditions_test.go`,
  `internal/session/player_figures_test.go`,
  `internal/session/history_test.go`, `internal/httpapi/httpapi_test.go`,
  `internal/cli/game_test.go`,
  `internal/content/content_test.go`.
- Shared: `internal/deps_test.go`, `tools/quality/ownership/owners.txt`,
  `internal/content/register.go`, `internal/content/ledger_entry_kinds.go`,
  `testdata/scenarios/`, `testdata/golden/` (its own new cases only),
  `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`, `specs/architecture.md`.
- Spec sections: [MS §6](master-spec.md#6-the-three-sources),
  [MS §7](master-spec.md#7-buying-running-and-stopping),
  [MS §8](master-spec.md#8-what-a-figure-says),
  [MS §13](master-spec.md#13-scenarios-validator-playtest); items 3, 4, 5.
- Atoms: `module_simulation`, `module_internal_packages`,
  `specification_package_dependencies`,
  `specification_state_optional_sections`, `entity_ledger_entry`,
  `rule_tick_processing_order`, `specification_alert_conditions`,
  `specification_author_stop_conditions`, `rule_conditional_timing`, `specification_conditional_event_state`,
  `rule_two_views`, `rule_event_condition_on_sold_figure`,
  `rule_monitoring_sources`,
  `rule_bought_monitoring_watches_connected_boxes`,
  `rule_monitoring_readable_where_reachable`, `rule_monitoring_running`,
  `rule_monitoring_money`, `entity_flow_minute_integrals`.
- Revisions: `module_internal_packages`,
  `specification_package_dependencies` (`tools` joins),
  `specification_state_optional_sections` (the new part, last),
  `entity_ledger_entry` (the purchase), `specification_alert_conditions`
  (names of several parts; `=nodata` defined by a stop, no longer by a
  missing value), `specification_author_stop_conditions` (the same
  `=nodata`), `entity_flow_minute_integrals` (a box's memory
  includes its tools'), `rule_two_views` (the omniscient view sees every
  figure the engine keeps; a sold one nothing watches is "not monitored").
- Done when: saved and reloaded in setup, in mid-minute, dark and
  cancelled with a rule on its figure, the game goes on identically, each
  a test and a golden case of its own; the host's death stops all it
  watched and no free figure of a box still up; a spare box joined by a
  line no call uses can host; existing goldens identical. Two setups
  ending in the other order than bought, reloaded, go on identically. A
  site cut off silences the tool installed there, and not while the player
  is on that site. A rule on `box.<id>.requests` is set and fires. A
  conditional event on a sold figure fires on the same tick whether or not
  the player monitors it, and after a reload, and the player's walk does
  not show that figure; the same scenario with nothing for sale is
  refused. A test shows the minute's order: `figures`, `tools`, the
  conditional events, then the sums emptied. `=nodata` stays silent in
  setup, with no requests and after cancelling, and fires when the host
  dies; on a sold figure the player does not monitor it never holds, in
  either view, tested with an event watching the figure. A tool on a host
  cut off still weighs on that host's memory: no test before this one tells
  `traffic`'s resident read from the base size. A cancelled figure's past is readable by API and command line,
  before and after reload; the player's walk allows those past minutes
  only. `ledger` has no
  planned growth: the purchase stays within its margin, booked as one
  entry kind, and is named at the wave gate.
- Verification: chunk checks; `make bench` against M0.
- Split rule: 12a the package `tools`, its coverage and save, the names in
  conditions, the events' conditions, when a condition is judged and the
  minute's order; 12b its load,
  its money, the port and the two actions.

### Chunk 13 — Cut 5: buying through the API and the command line

Status: planned
Wave: 5
Owner: builder
Depends on: chunk 12, G5
Architecture capture: the monitoring document: products, installations, coverage before buying
Architecture doc: §5

- Goal: every client can see what is for sale, buy, follow and cancel.
- Scope: in: the listing with each host's coverage, price, setup and load;
  installations and their state, each with its boxes' reading state, how
  many were read in the last minute, its ready time, its cost and the
  monthly total; in the listing, which figures nothing reads yet and what
  already reads each box; the refusals `not_monitored`, `not_sold`,
  `already_installed`, `already_watched`, `too_many_installations` and
  `price_changed` (spec D694); too little cash judged as for a hardware
  order: booked, never refused (MS §7.1, spec D696); the command line's
  equivalents, the figures' descriptions and states included; an author's
  "run until" on a sold figure nothing watches refused `not_monitored`,
  since it would never stop (MS §14). `run until <sold figure>=nodata` is
  refused `not_monitored` too when only an event's condition watches the
  figure (spec D711), and accepted during a tool's setup. Out: screens.
- Creates: `internal/avail/monitoring.go`,
  `internal/avail/monitoring_test.go`, `internal/httpapi/monitoring.go`,
  `internal/httpapi/monitoring_test.go`, `internal/cli/game_monitoring.go`.
- Changes: `internal/avail/avail.go`, `internal/session/act.go`,
  `internal/session/conditions.go`, `internal/session/conditions_test.go`,
  `internal/session/session.go`, `internal/view/monitoring.go`,
  `internal/view/monitoring_test.go`, `internal/stream/messages.go`,
  `internal/stream/live.go`, `internal/httpapi/routes.go`,
  `internal/client/client.go`, `internal/cli/game.go`,
  `internal/cli/game_test.go`, `internal/cli/author_state.go`,
  `internal/cli/commands.go`, `internal/httpapi/guards.go`.
- Shared: `specs/api.md`, `internal/httpapi/schema.go`, `schema/`,
  `web/src/api/types.gen.ts`, `web/tests/golden/`,
  `.claude/skills/player-cli/reference.md`, `specs/architecture.md`.
- Spec sections: [MS §7.1](master-spec.md#71-buying),
  [MS §8](master-spec.md#8-what-a-figure-says),
  [MS §14](master-spec.md#14-access); items 3, 7, 12.
- Design docs: [screens/monitoring](../../../ui_ux/screens/monitoring/handoff.md)
  (Components and Content), for what the documents must carry.
- Atoms: `api_http_server`, `api_player_client`, `entity_actions_listing`,
  `entity_state_document`, `rule_api_errors_have_stable_codes`,
  `req_player_cli`, `rule_preconditions_depend_on_visible_state`,
  `req_monitoring`, `rule_buying_monitoring`.
- Revisions: `api_http_server`, `api_player_client`,
  `entity_actions_listing`, `rule_api_errors_have_stable_codes` (what was
  added).
- Done when: a tool is bought, watched and cancelled from the command line
  alone; no answer says why a figure stopped; someone watching can read
  all and change nothing.
- Verification: chunk checks; `make test-race`.

### Chunk 14 — Cut 5: the window and its graphs

Status: planned
Wave: 5
Owner: builder
Depends on: chunk 12, G6
Architecture capture: the window's regions and stubs
Architecture doc: none

- Goal: a third view, Observability, shows every graph of a box, of a
  journey, or all boxes at once.
- Scope: in: the view switch, the list, the business items, the cards, one
  range and one cursor, the seven states, the not-monitored line, opening
  from links. The switch and the list offer only what is built: Monitoring
  from chunk 15, Alerts from 21, Backups from 25, Hardware from 26. Out:
  pins (chunk 16); alerts on a graph (chunk 21); buying and "See
  monitoring" (chunk 15, which has the listing). The rail's Alerts tab
  stays until chunk 21.
- Creates: `web/src/components/observability/ObservabilityWindow.vue`,
  `web/src/components/observability/WatchList.vue`,
  `web/src/components/observability/BoxGraphs.vue`,
  `web/src/components/observability/JourneyGraphs.vue`,
  `web/src/components/observability/AllBoxes.vue`,
  `web/src/components/observability/GraphCard.vue`,
  `web/src/observability/figures.ts`, `web/src/observability/window.ts`,
  `web/tests/observability.test.ts`, `web/tests/ui-monitoring.ts`,
  `web/tests/e2e/observability.spec.ts`,
  `web/tests/e2e/keyboard-v06.spec.ts`.
- Stubs: `web/src/components/observability/MonitoringSection.vue` — filled by chunk 15;
  `web/src/components/observability/PinBar.vue` — filled by chunk 16;
  `web/src/observability/pins.ts` — filled by chunk 16;
  `web/src/components/observability/AlertsSection.vue` — filled by chunk 21;
  `web/src/components/observability/BackupsSection.vue` — filled by chunk 25;
  `web/src/components/observability/SiteStatuses.vue` — filled by chunk 26.
- Changes: `web/src/views/GameView.vue`, `web/src/gameScreen.ts`,
  `web/src/components/map/MapView.vue`,
  `web/src/components/map/MapKey.vue`,
  `web/src/components/map/LanesPanel.vue`,
  `web/src/components/HistoryChart.vue`, `web/src/chart/reduce.ts`,
  `web/src/stores/game.ts`, `web/src/format.ts`,
  `web/tests/game-screen.test.ts`, `web/tests/reduce.test.ts`,
  `web/tests/format.test.ts`.
- Shared: `web/src/messages.ts`, `web/src/glossary.json`,
  `docs/lexicon.md`, `tools/quality/package-sizes.txt`.
- Interfaces: the figures' description and state — chunk 7; each minute's
  state in the history — chunk 9.
- Spec sections: [MS §12](master-spec.md#12-the-observability-window),
  [MS §8](master-spec.md#8-what-a-figure-says); items 7, 12.
- Design docs: [screens/observability](../../../ui_ux/screens/observability/handoff.md)
  (Layout Tree; Opening and Closing; Watch List; Graphs of a Box; Graphs of a Journey; All Boxes; States of a Figure; Figure Words; Focus and Keyboard; Responsive Behavior; States);
  [screens/box-details](../../../ui_ux/screens/box-details/handoff.md)
  (History Chart);
  [flows/watch-and-pin](../../../ui_ux/flows/watch-and-pin/handoff.md)
  (Looking; Routing Rules);
  [screens/game](../../../ui_ux/screens/game/handoff.md)
  (Map; Formats; Focus and Keyboard);
  [screens/lanes](../../../ui_ux/screens/lanes/handoff.md)
  (Lanes Panel);
  [screens/glossary](../../../ui_ux/screens/glossary/handoff.md)
  (Glossary Entries; Per Screen and Region).
- Atoms: `ui_game_screen_regions`, `req_ui_game_screen`,
  `rule_no_data_never_looks_like_zero`, `rule_ui_accessibility`,
  `req_observability_window`, `rule_stopped_figure_gives_no_cause`.
- Revisions: `ui_game_screen_regions`, `req_ui_game_screen` (the third
  view).
- Done when: each state of a figure is told apart with no colour, and no
  screen gives a cause; the stub `pins.ts` gives every box the default
  pins; no option leads to an empty section; closing gives the map back as
  it was; the window works by keyboard alone in both browsers.
- Verification: chunk checks; H3's counts in the browser test.
- Split rule: 14a the window, the list, a box's graphs and the stubs; 14b
  journeys, all boxes, the shared cursor.

### Chunk 15 — Cut 5: buying on screen

Status: planned
Wave: 5
Owner: builder
Depends on: chunk 13, chunk 14
Architecture capture: none
Architecture doc: none

- Goal: the player sees what they have, what is for sale, installs and
  cancels, in the window.
- Scope: in: the Monitoring section for bought monitoring and its option in
  the window's switch, "See monitoring", coverage shown before paying, the
  cancel question, refusals in words, the costs tab's lines. Out: the service (chunk 24), the sensor (chunk 27).
- Creates: `web/src/components/observability/InstallForm.vue`,
  `web/src/components/observability/ToolRow.vue`,
  `web/src/observability/tools.ts`, `web/tests/monitoring-section.test.ts`,
  `web/tests/e2e/monitoring.spec.ts`.
- Changes: `web/src/components/observability/MonitoringSection.vue`,
  `web/src/components/observability/ObservabilityWindow.vue`,
  `web/src/components/observability/BoxGraphs.vue`,
  `web/src/components/observability/JourneyGraphs.vue`,
  `web/src/components/observability/AllBoxes.vue`,
  `web/src/components/rail/CostsTab.vue`, `web/src/api/client.ts`,
  `web/src/actions.ts`, `web/src/stores/game.ts`.
- Shared: `web/src/messages.ts`, `web/src/refusals.ts`,
  `web/src/glossary.json`, `docs/lexicon.md`,
  `web/tests/ui-monitoring.ts`, `web/tests/e2e/keyboard-v06.spec.ts`.
- Interfaces: a box's pins, which the cancel question counts — chunk 14's
  stub, filled beside this chunk by chunk 16.
- Spec sections: [MS §7](master-spec.md#7-buying-running-and-stopping),
  [MS §12](master-spec.md#12-the-observability-window); items 4, 12.
- Design docs: [screens/monitoring](../../../ui_ux/screens/monitoring/handoff.md)
  (Components and Content; What Follows a Cancellation; Focus and Keyboard; States);
  [flows/get-monitoring](../../../ui_ux/flows/get-monitoring/handoff.md)
  (Buying; Losing It; Cancelling; Routing Rules);
  [flows/connection](../../../ui_ux/flows/connection/handoff.md)
  (Refusals in Words);
  [screens/observability](../../../ui_ux/screens/observability/handoff.md)
  (Monitoring Section);
  [screens/costs](../../../ui_ux/screens/costs/handoff.md)
  (Components and Content).
- Atoms: `rule_ui_offers_exactly_the_listing`,
  `rule_ui_shows_refusals_in_words`, `rule_ui_holds_no_rule`.
- Done when: bought, set up, dark and cancelled each read as designed; the
  host is named here and nowhere a figure goes dark.
- Verification: chunk checks.

### Chunk 16 — Cut 5: pinned graphs

Status: planned
Wave: 5
Owner: builder
Depends on: chunk 14
Architecture capture: none
Architecture doc: none

- Goal: up to three graphs a box, in the side column and on the map.
- Scope: in: pinning, the default, "Apply to all boxes" and its question
  (spec D690); the Box tab's pinned graphs in place of its gauges and
  history; a box on the map showing its pinned figures (spec D691); the
  map's new line for boxes no call joins, the place of the "not monitored"
  tags, the key's words; pins kept in the browser per game.
- Creates: `web/src/components/rail/box/PinnedGraphs.vue`,
  `web/tests/pins.test.ts`, `web/tests/e2e/pins.spec.ts`.
- Changes: `web/src/observability/pins.ts`,
  `web/src/components/observability/PinBar.vue`,
  `web/src/components/observability/GraphCard.vue`,
  `web/src/components/rail/BoxTab.vue`,
  `web/src/components/rail/box/BoxGauges.vue`,
  `web/src/components/rail/box/BoxHistory.vue`,
  `web/src/components/map/Box.vue`, `web/src/components/map/layout.ts`,
  `web/src/components/map/Line.vue`, `web/src/components/map/MapView.vue`,
  `web/src/components/map/MapKey.vue`, `web/src/components/Gauge.vue`,
  `web/tests/box-tab.test.ts`, `web/tests/map-box-v05.test.ts`,
  `web/tests/layout.test.ts`, `web/tests/e2e/box-v05.spec.ts`,
  `web/tests/e2e/keyboard-v05.spec.ts`,
  `web/tests/e2e/hardware-box.spec.ts`.
- Shared: `web/src/messages.ts`, `web/src/glossary.json`,
  `docs/lexicon.md`, `web/tests/e2e/keyboard-v06.spec.ts`.
- Spec sections: [MS §12](master-spec.md#12-the-observability-window); item 12.
- Design docs: [screens/observability](../../../ui_ux/screens/observability/handoff.md)
  (Pins; Focus and Keyboard);
  [screens/box-details](../../../ui_ux/screens/box-details/handoff.md)
  (Layout Tree; Components and Content; Pinned Graphs; Focus and Keyboard; Responsive Behavior; States);
  [screens/game](../../../ui_ux/screens/game/handoff.md)
  (Map; Gauge Values);
  [flows/watch-and-pin](../../../ui_ux/flows/watch-and-pin/handoff.md)
  (Pinning Graphs);
  [flows/act-on-a-box](../../../ui_ux/flows/act-on-a-box/handoff.md)
  (Reading the Box).
- Atoms: `rule_gauge_shows_last_and_band`, `rule_disk_gauge_host_metric`,
  `rule_map_nodes_and_lines`, `rule_pinned_graphs`, `req_ui_game_screen`.
- Revisions: `rule_gauge_shows_last_and_band` (a box shows its pinned
  figures; one that is not a share has no bar), `req_ui_game_screen` (a box
  on the map shows its pinned figures, no longer a gauge per metric its
  sensors grant; its details show the pinned graphs).
- Done when: a box never touched shows CPU, memory and disk usage as
  today; changing the default leaves a customised box alone; Restart stays
  in view at 1280 × 720 with three pins and a critical alert; a line no
  call uses is never drawn as a call; `components/map` stays inside its
  margin of design §5.1, or the chunk stops at G10.
- Verification: chunk checks; `map.spec.ts` and `act.spec.ts`.
- Split rule: whole by the size estimate; should its owner's context get
  heavy, 16a the pins and the Box tab, 16b the map.

### Chunk 17 — Cut 5: a game to try it, and what it costs

Status: planned
Wave: 5
Owner: builder
Depends on: chunk 13
Architecture capture: none
Architecture doc: none

- Goal: a test scenario for the owner to play at stop 2, and one that
  measures everything monitored.
- Scope: in: a short test game selling one tool, with a host that goes
  down; the largest map with everything monitored; monitored variants of
  `first-server` and `api-gateway`; M2 and M5 on them. Out: v0.6's real
  scenario (chunk 29).
- Creates: `testdata/scenarios/valid/caps-monitored/scenario.yaml`,
  `testdata/scenarios/valid/first-server-monitored/scenario.yaml`,
  `testdata/scenarios/valid/gateway-monitored/scenario.yaml`.
- Changes: `testdata/scenarios/ui/ui-monitoring/scenario.yaml` (tuned for
  stop 2), `Makefile`, `internal/sim/bench_test.go`,
  `internal/session/snapshot_bench_test.go`.
- Shared: `testdata/scenarios/`.
- Spec sections: [MS §13](master-spec.md#13-scenarios-validator-playtest),
  [MS §15](master-spec.md#15-structure-size-and-cost); item 13.
- Atoms: `specification_cap_scenario_bench`,
  `rule_topology_caps_are_performance_limits`.
- Revisions: `specification_cap_scenario_bench` (the monitored variant).
- Done when: M2's limits hold on every variant, the machine's load
  recorded beside; the test game can be bought in, and its host lost,
  within ten minutes of play.
- Verification: chunk checks; M2; M5.

### Chunk 18 — Cut 6: levels, and a figure that stops

Status: planned
Wave: 6
Owner: senior (it may move recorded games, and must prove why)
Depends on: G5, G9
Architecture capture: a rule's level and stopped mark, in the save, the log and the API
Architecture doc: §3.7, §6

- Goal: a warning leaves the speed alone, a critical alert holds it, and a
  figure that stops resolves nothing.
- Scope: in: MS §9.1 and §9.3 in the engine, the API, the stream, the
  command line and the wait; 128 rules; the log's two new entries,
  `stopped` and `read_again` (spec D694), for every rule on the figure, a
  "has no data" rule included, beside its `fired` and `resolved`. A figure
  no longer monitored logs neither. `=nodata` on a stop only is chunk
  12's; here, thresholds and the stopped mark. The level is a field of
  `view.Alert` and of `AlertChange`, as it was at the change, since the
  rule may be deleted later. `live` reads it there; `Session` and
  `live.Game` gain no method. Out:
  averages (chunk 19); the new screens (chunk 21): until then the rail's
  tab sets critical rules, and gains words for the two log entries. A
  firing warning keeps its row in the strip and the tab, but both say
  "Holds speed at x1", in the row and in the strip's announcement, only
  for a rule in the server's `held_by`, as the two dialogs already do.
- Creates: `internal/sim/monitoring/rules_test.go`.
- Changes: `internal/sim/monitoring/rules.go`,
  `internal/sim/monitoring/alerts.go`, `internal/sim/monitoring/codec.go`,
  `internal/sim/alerts.go`, `internal/sim/alerts_test.go`,
  `internal/sim/tick.go`, `internal/session/act.go`,
  `internal/session/replay.go`, `internal/save/document.go`,
  `internal/live/wait.go`, `internal/live/game.go`,
  `internal/live/live_test.go`, `internal/httpapi/documents.go`,
  `internal/httpapi/alerts_test.go`, `internal/stream/messages.go`,
  `internal/cli/game_alert.go`, `internal/cli/author_alert.go`,
  `internal/stream/journal.go`, `internal/stream/schema.go`,
  `internal/view/view.go`, `internal/client/client.go`,
  `internal/httpapi/routes.go`, `web/src/acknowledge.ts`,
  `web/src/components/AlertStrip.vue`,
  `web/src/components/rail/AlertsTab.vue`,
  `web/tests/game-screen.test.ts`.
- Shared: `internal/cli/catalog.go`,
  `testdata/golden/`, `testdata/wholegame/` (re-recorded under
  Read first's rule), `specs/api.md`, `web/src/messages.ts`,
  `internal/httpapi/schema.go`, `schema/`,
  `web/src/api/types.gen.ts`, `web/tests/golden/`,
  `.claude/skills/player-cli/reference.md`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §9.1](master-spec.md#91-levels),
  [MS §9.3](master-spec.md#93-a-figure-that-stops); items 2, 8.
- Atoms: `rule_firing_alert_drops_speed_to_x1`, `rule_alert_lifecycle`,
  `rule_absent_data_is_data`, `rule_alert_condition_forms`,
  `rule_alerts_listing_fields`, `rule_held_speeds_shown_held`,
  `rule_firing_alert_reaches_player_at_once`,
  `rule_alerts_and_notices_never_look_alike`, `req_alert_rules`,
  `req_blocking_wait`, `rule_run_stop_conditions`, `module_alert_engine`,
  `entity_alert_change`, `api_session`, `rule_run_until_bound`,
  `module_live_driver`, `rule_alert_levels`,
  `rule_alert_on_a_stopped_figure`.
- Revisions: `rule_firing_alert_drops_speed_to_x1` (critical only),
  `rule_alert_lifecycle` (a stopped figure resolves nothing),
  `rule_absent_data_is_data`, `rule_alert_condition_forms` (a crash no
  longer resolves a CPU alert), `rule_alerts_listing_fields` (level,
  stopped, 128), `rule_held_speeds_shown_held`,
  `rule_firing_alert_reaches_player_at_once`,
  `rule_alerts_and_notices_never_look_alike` (critical alerts hold),
  `req_alert_rules` (levels, 128), `req_blocking_wait` (a warning ends a
  wait), `rule_run_stop_conditions` (it does not end a "run until"),
  `module_alert_engine`, `entity_alert_change`, `api_session`,
  `rule_run_until_bound`, `module_live_driver` (critical only).
- Done when: a rule without a level acts as today; a firing critical alert
  whose figure stopped still holds the speed; a warning set from the
  command line is never shown or announced in the browser as holding it, a
  test of the strip and the tab; "has no data" still fires on a stop only; each re-recorded game is listed with its proof (Read first).
- Verification: chunk checks; the whole-game golden set
  (`go test -tags wholegame ./internal/save -run '^TestWholeGame$'`).

### Chunk 19 — Cut 6: averages

Status: planned
Wave: 6
Owner: senior (saved readings must resume in the middle of a period)
Depends on: chunk 18
Architecture capture: the condition `avg(<figure>,<period>)` and its saved readings
Architecture doc: §3.7, §6

- Goal: a rule may watch a figure's average over 5, 15 or 60 minutes.
- Scope: in: MS §9.2 whole: the syntax, which figures, the first judgement
  after a full period, minutes left out, decimals; the readings saved only
  for such rules. A reading is kept at the minute's end alone, never when
  cash moves, though rules are judged then too: it would count its minute
  twice. A rule set in mid-minute saves a mark that its first minute is
  partial and does not count.
- Creates: `internal/sim/monitoring/averages.go`,
  `internal/sim/monitoring/averages_test.go`.
- Changes: `internal/sim/monitoring/conditions.go`,
  `internal/sim/monitoring/rules.go`, `internal/sim/monitoring/codec.go`,
  `internal/sim/conditions.go`, `internal/sim/conditions_test.go`,
  `internal/httpapi/documents.go`.
- Shared: `internal/cli/catalog.go`,
  `tools/quality/ownership/owners.txt`,
  `specs/api.md`, `internal/httpapi/schema.go`, `schema/`,
  `.claude/skills/player-cli/reference.md`, `specs/architecture.md`.
- Spec sections: [MS §9.2](master-spec.md#92-averages); item 8.
- Atoms: `rule_alert_condition_forms`, `specification_alert_conditions`,
  `module_alert_engine`, `rule_alert_on_an_average`.
- Revisions: `rule_alert_condition_forms`,
  `specification_alert_conditions` (averages).
- Done when: the owner's example works as two rules,
  `avg(app.cpu,5m)>80` a warning and `>95` critical; a game saved in the
  middle of a period goes on identically; a game without averages saves
  the same bytes; averages equal the plain mean of the history's readings
  in a game where cash moves in mid-minute, and a rule set in mid-minute
  is first judged after its full period, saved and reloaded in between.
- Verification: chunk checks.

### Chunk 20 — Cut 6: a data loss the player is told about

Status: planned
Wave: 6
Owner: builder
Depends on: chunk 18, G5, G6, G15, G16, G17
Architecture capture: "a loss was told this tick", from durability to the live server
Architecture doc: §3.3, §4

- Goal: when the game tells the player data was lost, the speed drops to
  x1 once and the wait ends; the top bar that says so folds at the width
  the design gives.
- Scope: in: MS §11 whole, live; on the author's path, what G17 rules (the
  offer, its model in design §3.4, does not stop an author's run); the reason,
  for the drop and for the wait's end, is `data_loss` (spec D694); of
  several on one tick, the reason is the first of critical alert, data
  loss, offer (spec D697), with, for the wait alone, a warning between the
  last two (spec D705): `internal/live/wait.go` looks at every alert first
  today, and must tell a critical one from a warning. `Session` gains at
  most one method, for the told loss; then its ceiling falls to its count.
  The top bar's fold:
  code, stylesheet and design
  brought to the one width ux-writer settled (G6), never one the chunk
  picks. The three browser tests below other than `speed.spec.ts` press
  the unfolded bar's buttons at 1440 px: they change only if the bar is
  folded there.
- Creates: none.
- Changes: `internal/sim/durability/losses.go`,
  `internal/sim/durability/durability_view.go`, `internal/sim/tick.go`,
  `internal/sim/losses_test.go`, `internal/live/game.go`,
  `internal/live/wait.go`, `internal/live/observer.go`,
  `internal/live/livelog.go`, `internal/live/offers_test.go`,
  `internal/session/types.go`, `internal/session/observe.go`,
  `internal/cli/author_run.go`,
  `internal/stream/messages.go`, `web/src/speed.ts`,
  `web/src/components/SpeedControl.vue`, `web/tests/speed.test.ts`,
  `web/src/components/TopBar.vue`, `ui_ux/ui_common.css`,
  `ui_ux/screens/game/handoff.md`, `web/tests/e2e/speed.spec.ts`,
  `web/tests/e2e/suppliers.spec.ts`, `web/tests/e2e/connection.spec.ts`,
  `web/tests/e2e/lease-watch.spec.ts`.
- Shared: `internal/cli/catalog.go`, `tools/quality/type-exceptions.txt`,
  `specs/api.md`, `internal/httpapi/schema.go`, `schema/`,
  `web/src/api/types.gen.ts`, `web/src/messages.ts`,
  `.claude/skills/player-cli/reference.md`, `specs/architecture.md`.
- Spec sections: [MS §11](master-spec.md#11-a-data-loss-the-player-is-told-about);
  item 10.
- Design docs: [flows/control-speed](../../../ui_ux/flows/control-speed/handoff.md)
  (Drop to x1; Reason Lines);
  [screens/game](../../../ui_ux/screens/game/handoff.md)
  (Components and Content: Top Bar; Responsive Behavior).
- Atoms: `req_blocking_wait`, `rule_notices_are_not_alerts`,
  `rule_backup_notices`, `specification_offer_speed_wait_and_strides`,
  `rule_offer_drops_speed_to_x1`, `rule_offer_wakes_the_wait`,
  `module_live_driver`, `rule_told_data_loss_drops_speed`,
  `rule_run_until_bound`, `rule_run_stop_conditions`,
  `rule_stepping_runs_past_alerts`.
- Revisions: `req_blocking_wait` (one more reason),
  `rule_notices_are_not_alerts` (the one notice that comes with a drop),
  `specification_offer_speed_wait_and_strides`,
  `rule_offer_drops_speed_to_x1`, `rule_offer_wakes_the_wait`,
  `module_live_driver` (the order of the reasons, the data loss among
  them), `rule_run_until_bound` (a told data loss ends a "run until").
  `rule_run_stop_conditions` only if G17 rules that an author's run stops
  by itself.
- Done when: a told loss drops the speed once and holds nothing; several
  on one tick make one drop, and an array lost with its disks makes one
  too; a silent loss changes nothing; a told loss ends a "run until", and
  an author's run does what G17 rules; on one tick a critical alert comes before the loss and the loss
  before an offer, a test of each pair for the speed's reason and for the
  wait's; for the wait, the loss also comes before a warning and the
  warning before an offer, each tested, the alert listed in the answer;
  `TopBar.vue`, `ui_common.css` 4.18 and screens/game give one same width
  for the fold; a browser test at 1440 × 900 shows the bar folded or
  unfolded as that width says, and fitting on one line with the speed free
  and held and with the data loss's reason line.
- Verification: chunk checks; `make test-race`; the four browser tests
  above.
- Split rule: whole by the size estimate; should its owner's context get
  heavy, 20a the data loss, 20b the top bar's fold.

### Chunk 21 — Cut 6: alerts in the window

Status: planned
Wave: 7
Owner: builder
Depends on: chunk 19, chunk 20
Architecture capture: none
Architecture doc: none

- Goal: alerts are set on a graph, listed in the window, and seen from
  everywhere.
- Scope: in: the alert form with its two values, opened on a graph or, for
  a figure without one, in the Alerts section; that section, its option in
  the switch, its log and "Acknowledge all"; alerts on each graph; the
  Observability option's badge, "no alert set" included; the strip's quiet
  line for warnings, the page title, the map's marks, the held speed;
  **the rail's Alerts tab goes,** and another tab is shown first. The
  whole-game browser run follows: it opens that tab today.
- Creates: `web/src/components/observability/AlertForm.vue`,
  `web/src/components/observability/RuleRow.vue`,
  `web/src/components/observability/AlertLog.vue`,
  `web/src/observability/alerts.ts`, `web/tests/alerts-section.test.ts`.
- Changes: `web/src/components/observability/AlertsSection.vue`,
  `web/src/components/observability/GraphCard.vue`,
  `web/src/components/observability/ObservabilityWindow.vue`,
  `web/src/components/observability/JourneyGraphs.vue`,
  `web/src/components/map/MapKey.vue`,
  `web/src/components/AlertStrip.vue`, `web/src/components/DialogAlerts.vue`,
  `web/src/components/HistoryChart.vue`, `web/src/components/Rail.vue`,
  `web/src/components/RuleForm.vue`,
  `web/src/components/rail/AlertsTab.vue`, `web/src/alertsTab.ts` (the
  last three removed),
  `web/src/components/SpeedControl.vue`,
  `web/src/components/map/MapView.vue`, `web/src/components/map/Box.vue`,
  `web/src/components/rail/BoxTab.vue`, `web/src/condition.ts`,
  `web/src/acknowledge.ts`, `web/src/gameScreen.ts`,
  `web/src/views/GameView.vue`, `web/src/stores/game.ts`,
  `web/tests/condition.test.ts`, `web/tests/game-screen.test.ts`,
  `web/tests/box-tab.test.ts`, `web/tests/e2e/alerts.spec.ts`,
  `web/tests/e2e/hardware-money.spec.ts`, `web/tests/e2e/offers.spec.ts`,
  `web/tests/e2e/whole-game.spec.ts`.
- Shared: `web/src/messages.ts`, `web/src/refusals.ts`,
  `web/src/glossary.json`, `docs/lexicon.md`,
  `web/tests/ui-monitoring.ts`, `web/tests/e2e/keyboard-v06.spec.ts`,
  `tools/quality/package-sizes.txt`.
- Spec sections: [MS §9](master-spec.md#9-alerts),
  [MS §12](master-spec.md#12-the-observability-window); items 7, 8, 12.
- Design docs: [screens/alert-rules](../../../ui_ux/screens/alert-rules/handoff.md)
  (Header and View Switch; Alert Form; Rule List; Log; Composing the Condition; Opening the Section; Focus and Keyboard; States);
  [screens/observability](../../../ui_ux/screens/observability/handoff.md)
  (Alerts on a Graph);
  [screens/game](../../../ui_ux/screens/game/handoff.md)
  (Alert Strip; Rail; Tab Switching; Map; Gauge Values; Stream to Screen; Focus and Keyboard);
  [screens/box-details](../../../ui_ux/screens/box-details/handoff.md)
  (Components and Content; Resize Confirmation; History Chart; Focus and Keyboard);
  [flows/alerts](../../../ui_ux/flows/alerts/handoff.md)
  (Setting a Rule; Seeing the Rules; Deleting a Rule; An Alert Fires; A Warning Fires; The Figure Stops; Resolving by Itself; Acknowledging; The Alert Log; Refusals; Routing Rules);
  [flows/control-speed](../../../ui_ux/flows/control-speed/handoff.md)
  (Held);
  [flows/connection](../../../ui_ux/flows/connection/handoff.md)
  (Reconnecting; Refusals in Words);
  [flows/watch-and-pin](../../../ui_ux/flows/watch-and-pin/handoff.md)
  (Routing Rules); [motion](../../../ui_ux/motion.md) (Alert Attention).
- Atoms: `req_ui_alert_rules`, `ui_game_screen_regions`,
  `specification_whole_game_ui_step`,
  `rule_firing_alert_reaches_player_at_once`,
  `user_story_learner_plays_in_the_browser`.
- Revisions: `specification_whole_game_ui_step` (the Alerts section of the
  window in place of the Alerts tab, and the form's new names),
  `ui_game_screen_regions` (four tabs), `req_ui_alert_rules` (levels,
  averages, 128).
- Done when: no Alerts tab is left; one form makes a warning, a critical
  or both as two rules, and says so when one is refused; a rule whose
  figure stopped never reads "resolved"; first-server plays to its end
  through the new names, in both browsers.
- Verification: chunk checks; the whole-game UI step at the wave gate.
- Split rule: 21a the form, the section, its log, the Alerts tab's removal
  with every link and test that opened it (the strip's and the speed
  control's included), the option's badge and the whole-game run; it moves
  `web/`'s cut. 21b the strip's warnings line and the page title, the
  map's marks, the speed control's held explanation.

### Chunk 22 — Cut 7: the service and the outside check

Status: planned
Wave: 7
Owner: senior (the check must equal real requests at a cut-off site)
Depends on: chunk 20
Architecture capture: a service's list of boxes; the provider's outage; the check read from the flow
Architecture doc: §3.6, §7

- Goal: monitoring rented from a provider, which also checks the service
  from outside.
- Scope: in: the service product, its boxes, its monthly fee, a provider's
  outage as a scripted event, a cloud region's outage reaching it only if
  its product says so; the check read as
  [design §3.3](design.md#33-the-outside-check) says; the listing, which
  gives for each number of boxes the first payment and the monthly fee;
  command line, validator. A service's readings do not depend on where the
  player is, but it cannot read a box cut off from outside (MS §6). An
  event's condition on a check's figure watches it as chunk 12's do. The
  new figures' rows in the table of grants (chunk 4). Out: screens
  (chunk 24).
- Creates: `internal/sim/tools/service.go`,
  `internal/sim/tools/service_test.go`, `internal/sim/figures/check.go`,
  `internal/sim/figures/check_test.go`,
  `internal/content/monitoring_outage.go`.
- Changes: `internal/sim/tools/tools.go`,
  `internal/sim/tools/coverage.go`, `internal/sim/tools/codec.go`,
  `internal/sim/tools_game.go`, `internal/sim/tools_test.go`,
  `internal/sim/ports.go`, `internal/sim/tick.go`,
  `internal/sim/observables.go`, `internal/registry/monitoring.go`,
  `internal/scenario/monitoring.go`, `internal/scenario/monitoring_test.go`,
  `internal/validate/monitoring.go`, `internal/avail/monitoring.go`,
  `internal/view/monitoring.go`, `internal/cli/game_monitoring.go`,
  `internal/content/content_test.go`, `internal/sim/result_reads.go`,
  `internal/sim/player_reads.go`, `internal/view/view.go`,
  `internal/sim/schedule.go`, `internal/sim/conditional_test.go`,
  `internal/session/player_figures_test.go`,
  `internal/ledger/hardware.go`.
- Shared: `internal/content/register.go`, `testdata/scenarios/`,
  `internal/httpapi/schema.go`, `web/src/api/types.gen.ts`,
  `tools/quality/ownership/owners.txt`,
  `schema/`, `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §5.4](master-spec.md#54-the-outside-check),
  [MS §6](master-spec.md#6-the-three-sources),
  [MS §7.3](master-spec.md#73-money),
  [MS §7.4](master-spec.md#74-running); items 4, 6.
- Atoms: `rule_region_outage_event`,
  `rule_event_target_and_expect_by_kind`,
  `rule_player_view_costs_block`, `rule_outside_check`,
  `rule_provider_outage`; and the service's half of
  `rule_monitoring_sources`, `rule_monitoring_readable_where_reachable`,
  `rule_monitoring_money`, `rule_buying_monitoring`.
- Revisions: `rule_event_target_and_expect_by_kind` (the new event).
- Done when: the check says "no answer" when its journey fails with no
  customer online, and when a site is cut off; the provider's outage stops
  its figures and gives no notice; an outage of one product leaves the
  others working; a region's outage reaches only the product that says so;
  with a site cut off, a service still reads the other sites' boxes,
  wherever the player is, while software installed on the site cut off is
  silent unless the player is there; the fee is charged for the rest of the
  month, then on each 1st; a company without hardware sees it in its costs
  and upcoming payments, and it never counts as a hardware cost; saved and
  reloaded in every state, the game
  goes on identically.
- Verification: chunk checks.
- Split rule: 22a the service, its fee and outage; 22b the outside check.

### Chunk 23 — Cut 8: figures on backups

Status: planned
Wave: 7
Owner: builder
Depends on: chunk 22
Architecture capture: the backup figures' adapter; the 3-2-1 read
Architecture doc: §3.3, §3.7

- Goal: an alert can watch whether a backup is there.
- Scope: in: the three free figures by data, their rules, their rows in
  the table of grants (chunk 4), the overview's data and its three counts,
  by API and command line. Out: the screen (chunk 25).
- Creates: `internal/sim/durability/backup_report.go` (each figure's
  rules), `internal/sim/backup_reads.go` (the adapter and the 3-2-1 join
  alone), `internal/sim/backup_reads_test.go`.
- Changes: `internal/sim/durability/durability_view.go`,
  `internal/sim/monitoring_sources.go`, `internal/sim/observables.go`,
  `internal/session/player_figures_test.go`,
  `internal/view/durability.go`, `internal/view/durability_test.go`,
  `internal/cli/durability.go`, `internal/cli/durability_test.go`.
- Shared: `tools/quality/ownership/owners.txt`,
  `internal/httpapi/schema.go`, `schema/`,
  `web/src/api/types.gen.ts`, `.claude/skills/player-cli/reference.md`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §10](master-spec.md#10-backups); items 3, 9.
- Atoms: `rule_backup_reports_granted`, `specification_v05_durability_view`,
  `req_data_durability`, `rule_backup_figures`,
  `rule_three_two_one_counts`.
- Revisions: `rule_backup_reports_granted`,
  `specification_v05_durability_view` (what was added),
  `req_data_durability` (alerting on backups leaves its "Not here").
- Done when: a missed backup fires an alert on its age; a copy known bad
  does not count and one secretly unusable does; a company wholly in the
  cloud reads 0 off site; `durability.View` at 40 methods, no more.
- Verification: chunk checks.

### Chunk 24 — Cut 7: the service on screen

Status: planned
Wave: 8
Owner: builder
Depends on: chunk 21, chunk 22
Architecture capture: none
Architecture doc: none

- Goal: the player subscribes to a service and reads its outside check.
- Scope: in: the subscribe form and its boxes, the service's row, the
  check's answer and response time on a journey.
- Creates: `web/src/components/observability/SubscribeForm.vue`,
  `web/tests/subscribe-form.test.ts`.
- Changes: `web/src/components/observability/MonitoringSection.vue`,
  `web/src/components/observability/ToolRow.vue`,
  `web/src/components/observability/JourneyGraphs.vue`,
  `web/src/observability/tools.ts`, `web/tests/e2e/monitoring.spec.ts`.
- Shared: `web/src/messages.ts`, `web/src/refusals.ts`,
  `web/src/glossary.json`, `docs/lexicon.md`,
  `web/tests/ui-monitoring.ts`, `web/tests/e2e/keyboard-v06.spec.ts`,
  `tools/quality/package-sizes.txt`.
- Spec sections: [MS §6](master-spec.md#6-the-three-sources),
  [MS §12](master-spec.md#12-the-observability-window); items 6, 12.
- Design docs: [screens/monitoring](../../../ui_ux/screens/monitoring/handoff.md)
  (Components and Content; Focus and Keyboard; States);
  [flows/get-monitoring](../../../ui_ux/flows/get-monitoring/handoff.md)
  (Buying; Losing It; Cancelling);
  [screens/costs](../../../ui_ux/screens/costs/handoff.md)
  (Components and Content);
  [flows/connection](../../../ui_ux/flows/connection/handoff.md)
  (Refusals in Words);
  [screens/observability](../../../ui_ux/screens/observability/handoff.md)
  (Graphs of a Journey).
- Atoms: `rule_ui_offers_exactly_the_listing`.
- Done when: the total follows each box chosen, as the server prices it;
  "no answer" is never drawn as a missing figure.
- Verification: chunk checks.

### Chunk 25 — Cut 8: the backup overview

Status: planned
Wave: 8
Owner: builder
Depends on: chunk 21, chunk 23
Architecture capture: none
Architecture doc: none

- Goal: every data and its backups on one screen, with the three counts
  beside 3, 2 and 1.
- Scope: in: the Backups section and its option in the switch, alerts on a
  data; the words of the two recovery objectives (`rpo_met`, `rto_met`),
  which `web/src/objectives.ts` lacks; **the missing words
  for a restore that failed because of ransomware**: the engine already
  sends that reason, `web/src/notices.ts` has no words for it.
- Creates: `web/src/observability/backups.ts`,
  `web/tests/backup-overview.test.ts`,
  `web/tests/e2e/backup-overview.spec.ts`.
- Changes: `web/src/components/observability/BackupsSection.vue`,
  `web/src/components/observability/ObservabilityWindow.vue`,
  `web/src/durability/words.ts`, `web/src/notices.ts`,
  `web/src/objectives.ts`, `web/tests/notices.test.ts`,
  `web/tests/objectives.test.ts`.
- Shared: `web/src/messages.ts`, `web/src/glossary.json`,
  `docs/lexicon.md`, `web/tests/ui-monitoring.ts`,
  `web/tests/e2e/keyboard-v06.spec.ts`, `tools/quality/package-sizes.txt`.
- Spec sections: [MS §10](master-spec.md#10-backups); items 9, 12.
- Design docs: [screens/backup-overview](../../../ui_ux/screens/backup-overview/handoff.md)
  (Components and Content; Focus and Keyboard; States);
  [screens/game](../../../ui_ux/screens/game/handoff.md)
  (Notice Wording);
  [screens/briefing](../../../ui_ux/screens/briefing/handoff.md)
  (Objective Wording);
  [screens/alert-rules](../../../ui_ux/screens/alert-rules/handoff.md)
  (Composing the Condition; Opening the Section).
- Atoms: `specification_ui_notice_wording`, `rule_backup_notices`,
  `rule_backup_overview`, `rule_three_two_one_counts` (as shown).
- Revisions: `specification_ui_notice_wording` (the reason added).
- Done when: the counts carry no verdict and no colour; a failing test
  first shows the ransomware notice unworded, then passes with the
  design's words.
- Verification: chunk checks.

### Chunk 26 — Cut 9: figures that appear during a game

Status: planned
Wave: 8
Owner: senior (rules, history and saves all index this list)
Depends on: chunk 21, chunk 23
Architecture capture: the list that only grows at its end
Architecture doc: §3.2, §3.7, §6

- Goal: a part ordered in play gets its status, and can carry an alert.
- Scope: in: the list growing at its end, a figure hidden and never
  erased, in the rules, the history, the stream and the screens; the
  status rows of a site in the window and the list's Hardware items; `site`
  reports a part installed on a site as a fact, which the coordinator hands
  on ([growth.md](../../growth.md) §3). On loading, the list is grown
  before the snapshot's figures are matched, or the snapshot is refused
  and the game replayed whole. Out: figures of anything else that appears.
- Creates: `internal/sim/growing_figures_test.go`,
  `web/tests/site-statuses.test.ts`.
- Changes: `internal/sim/monitoring/monitoring.go`,
  `internal/sim/monitoring/monitoring_test.go`,
  `internal/sim/monitoring/observables.go`, `internal/sim/observables.go`,
  `internal/sim/monitoring_sources.go`, `internal/sim/decode.go`,
  `internal/sim/facts.go`, `internal/sim/site/facts.go`,
  `internal/sim/site/parts.go`,
  `internal/sim/site/view.go`, `internal/session/history.go`,
  `internal/session/rings.go`, `internal/session/snapshot.go`,
  `internal/stream/frames.go`, `internal/stream/live.go`,
  `web/src/components/observability/SiteStatuses.vue`,
  `web/src/components/observability/WatchList.vue`,
  `web/src/stores/game.ts`.
- Shared: `web/src/messages.ts`, `web/tests/e2e/keyboard-v06.spec.ts`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §5.6](master-spec.md#56-names); item 11.
- Design docs: [screens/observability](../../../ui_ux/screens/observability/handoff.md)
  (Hardware of a Site);
  [screens/alert-rules](../../../ui_ux/screens/alert-rules/handoff.md)
  (Composing the Condition; Opening the Section).
- Atoms: `rule_hardware_health_sensor`,
  `specification_known_hardware_projection`,
  `specification_sim_site_facts`, `specification_sim_fact_routing`.
- Revisions: `rule_hardware_health_sensor` (a part installed in play has
  its status), `specification_sim_site_facts` (the new fact),
  `specification_sim_fact_routing` (its row).
- Done when: a UPS bought in play on a watched site has a status and an
  alert, through save and reload, its snapshot accepted; two parts ordered
  in one game each have theirs; a part on a site without the sensor brings
  no figure; a part replaced keeps its name and its figure; hiding is
  tested in `monitoring` alone, until something in the game can remove a
  part; existing goldens identical.
- Verification: chunk checks.

### Chunk 27 — Cut 10: the hardware sensor for sale

Status: planned
Wave: 9
Owner: senior (`site` must hear again, after loading, what is covered)
Depends on: chunk 24, chunk 26, G11
Architecture capture: `site`'s command "this site is covered or not"; its statuses registered wherever the sensor is granted or sold
Architecture doc: §3.2

- Goal: a player buys, for one site, what a scenario can grant today.
- **First to drop** (spec D677). No other chunk needs it: chunks 28 and
  29 must not mention or sell it.
- Scope: in: [design §3.8](design.md#38-the-hardware-sensor-for-sale), the
  product, its place on screen, its lines in the references and the game
  master's skill. In a scenario that sells the sensor, the statuses of
  each site it is sold for are registered when the game is built, not
  monitored until the sensor is bought and ready; without that, a bought
  sensor would have no figure, history or alert. A part ordered in play on
  such a site joins the list as in chunk 26, sensor bought or not. The
  figures' access and `site`'s "covered" change together. The figures'
  rows in the table of grants (chunk 4).
- Creates: `internal/sim/tools/sensor.go`,
  `internal/sim/tools/sensor_test.go`.
- Changes: `internal/sim/tools/tools.go`, `internal/sim/tools/codec.go`,
  `internal/sim/site/front.go`, `internal/sim/site/known.go`,
  `internal/sim/tools_game.go`, `internal/scenario/monitoring.go`,
  `internal/validate/monitoring.go`, `internal/avail/monitoring.go`,
  `internal/content/buy_monitoring.go`, `internal/sim/observables.go`,
  `internal/sim/monitoring_sources.go`, `internal/sim/known_test.go`,
  `internal/sim/growing_figures_test.go`, `internal/view/v04_test.go`,
  `internal/session/player_figures_test.go`,
  `web/src/components/observability/InstallForm.vue`,
  `web/src/components/observability/ToolRow.vue`,
  `.claude/skills/scenario-writing/tuning-hardware.md`.
- Shared: `tools/quality/ownership/owners.txt`,
  `testdata/scenarios/`, `schema/`, `web/src/messages.ts`,
  `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`,
  `web/tests/e2e/keyboard-v06.spec.ts`,
  `tools/quality/package-sizes.txt`, `specs/architecture.md`.
- Spec sections: [MS §6](master-spec.md#6-the-three-sources).
- Design docs: [screens/monitoring](../../../ui_ux/screens/monitoring/handoff.md)
  (Components and Content; Focus and Keyboard);
  [flows/get-monitoring](../../../ui_ux/flows/get-monitoring/handoff.md)
  (Buying).
- Atoms: `rule_hardware_health_sensor`,
  `rule_observables_granted_by_sensors`, `rule_hardware_sensor_for_sale`.
- Revisions: `rule_hardware_health_sensor`,
  `rule_observables_granted_by_sensors` (the sensor may be bought).
- Done when: bought, it shows exactly what a granted one shows, through
  save and reload, a part ordered before the purchase included; not
  bought, nothing moves; a test compares the document's statuses and the
  figures' answers on a site: not bought, in setup, working, cut off,
  stopped, reloaded, each with the player away and on site. On site
  without a working sensor, the document shows the statuses and the
  figures stay unmonitored.
- Verification: chunk checks.

### Chunk 28 — The game master's, the player's and the playtester's skills

Status: planned
Wave: 9
Owner: builder
Depends on: chunk 22, chunk 23
Architecture capture: none
Architecture doc: none

- Goal: the agents that write and play scenarios know v0.6.
- Scope: in: selling monitoring, the outage event, tuning notes on MS
  §7.2's values and an example; for the player, figures, states, levels,
  averages, buying, and the advice to set "has no data" on what one buys.
- Creates: `.claude/skills/scenario-writing/tuning-monitoring.md`,
  `.claude/skills/scenario-writing/example-v06.yaml`.
- Changes: `.claude/skills/scenario-writing/SKILL.md`,
  `.claude/skills/scenario-writing/tuning.md`,
  `.claude/skills/player-cli/SKILL.md`,
  `.claude/skills/playtest/SKILL.md`.
- Shared: `internal/cli/catalog.go`,
  `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`.
- Spec sections: [MS §13](master-spec.md#13-scenarios-validator-playtest);
  item 15.
- Atoms: `req_generated_references`,
  `rule_player_reference_names_no_scenario`.
- Done when: the example validates; every new command, figure and state is
  in the player's reference, which names no scenario.
- Verification: chunk checks; `archgm validate` on the example.

### Chunk 29 — v0.6's scenario

Status: planned
Wave: 9
Owner: leader (it runs the `game-master` agent and `bin/playtest`)
Depends on: chunk 25, chunk 28, G12
Architecture capture: none
Architecture doc: none

- Goal: one new game that teaches what v0.6 is for.
- Scope: in: the scenario of MS §13 from G12's brief, written by the game
  master, validated, played on the author's path both ways and by the
  playtester. The chunk owner never writes or plays it itself. Its id is
  the brief's; `watchtower` stands for it here.
- Creates: `scenarios/watchtower/scenario.yaml`,
  `scenarios/watchtower/brief.md`, `scenarios/watchtower/validation.json`,
  `scenarios/watchtower/playtest/report.md`,
  `scenarios/watchtower/playtest/solution.save.json`,
  `scenarios/watchtower/playtest/summary.json`.
- Changes: `README.md`.
- Spec sections: [MS §13](master-spec.md#13-scenarios-validator-playtest);
  item 14.
- Atoms: `req_scenario_authoring`, `req_monitoring_scenario`,
  `domain_monitoring_lessons`.
- Done when: the five points of MS §13 are each shown in the author's
  record: without monitoring it costs clearly more than its price, and
  both bought and service can win; a playtest is on record.
- Verification: chunk checks; `archgm validate`; `bin/playtest`.

### Chunk 30 — The manuals and the records

Status: planned
Wave: 9
Owner: builder
Depends on: chunk 26
Architecture capture: none
Architecture doc: §3.7, §7

- Goal: the next version finds how to add a figure or a monitoring
  product, and no record says what is no longer true.
- Scope: in: the manual [growth.md §8](../../growth.md#8-the-manuals) asks
  for once a new kind of growth is built (a figure and its source, a
  command on a port, an event); the subsystem manual's corrections and the
  wrong records design §6 and [map §9](map.md#9-records-that-are-wrong)
  list; the lexicon's "(later)" marks of what is now in the game. The new
  row in `growth.md` is the architect's, at the wave gate.
- Creates: `docs/adding-a-figure.md`.
- Changes: `docs/adding-a-subsystem.md`,
  `specs/visibility-and-availability.md`, `specs/extension-points.md`,
  `CLAUDE.md`.
- Shared: `docs/lexicon.md`, `web/src/glossary.json`,
  `specs/architecture.md`.
- Spec sections: item 15.
- Atoms: `rule_on_screen_definitions_from_lexicon`.
- Done when: the manual's steps, followed on a scratch figure, need no
  file it does not name; each record of map §9 is corrected.
- Verification: chunk checks; the glossary's lexicon test.

### Chunk 31 — Cut 0: the ways round the size check

Status: merged (w2, 8dce09ab)
Record: 08bd2272. Also creates `tools/quality/files.mjs`, the helpers both Node tools use.
Wave: 2
Owner: builder
Depends on: chunk 1
Architecture capture: none
Architecture doc: §8

- Goal: code cannot escape the size check, and nobody raises a planned
  figure unseen (spec D701).
- Scope: in: first the size part of `report.mjs`, which is at 600 lines,
  moves to a file of its own, its tests with it. Then the ways round of
  [design §5.1](design.md#51-the-size-budget), each found to pass today:
  - `shape`: a measured file, tests apart, that imports a path containing
    `/testdata/` fails;
  - a committed Go file marked `Code generated` fails unless a named list
    in the tool holds it; the list starts empty, none is committed today;
  - `size/measure` reports any relative import that leaves `web/`, beside
    those from `tests/`, and reads the `src` of a `.vue` script block the
    same way (`styles.css`'s import of `ui_ux/ui_common.css` is not one);
  - a `size/measure` message suppressed by an ESLint comment fails;
  - the count of types that hold `Game` looks through nested structs,
    slices and maps, and the count of functions handed it through
    `...*Game`; the holders were tried and still count 43;
  - both quality commands print each planned figure raised, each row added
    or removed and each "current" line moved, against the merge base with
    `main`, or say that nothing was. They print and do not fail: the tool
    cannot know who approved. Without a `main` to compare with, they say so.

  Out: any figure of the plan; code outside the tools.
- Creates: `tools/quality/sizes.mjs`, `tools/quality/sizes.test.mjs`.
- Changes: `tools/quality/report.mjs`, `tools/quality/report.test.mjs`,
  `tools/quality/quality.sh`, `tools/quality/shape/main.go`,
  `tools/quality/shape/sizes.go`, `tools/quality/shape/sizes_test.go`,
  `web/eslint.quality.config.js`, `docs/quality.md`.
- Shared: `specs/architecture.md`.
- Interfaces: the plan's file and its format — `tools/quality/package-sizes.txt`.
- Spec sections: [MS §15](master-spec.md#15-structure-size-and-cost); item 1.
- Atoms: none: tooling, no link tags.
- Done when: each way round above, planted, fails in a test, the import
  by `testdata/` once under `internal/` and once under `tools/`; a figure
  raised, a row added, a row removed and a "current" line moved are each
  printed by both commands, shown in the commit; `report.mjs` holds nothing
  of the size check; the tree as it is passes, no planned figure moved.
  **`tools/quality/shape` (planned 33 functions / 799 lines) and `web/`'s
  own files (11 / 302) have a margin of 2 functions and 60 lines only:** if
  either row, or one of `Game`'s six figures, does not fit, the chunk stops
  and reports (G10). Raising it is the owner's decision.
- Verification: chunk checks; `make quality` whole, once: this chunk's
  point.

## Release gate

After G13, on `v0.6-rg`:

- every item of the [definition of done](master-spec.md#16-definition-of-done)
  on the merged code, item 14 on the scenario's record; if chunk 27 was
  dropped, the master spec says so first (spec-writer);
- `make whole-game`, `make e2e`, M1 to M5; H1 once more on what changed
  since its last run; H2, or its absence written in the release notes;
- `architecture.md` checked against the code by the architect, the sizes'
  final table kept for v0.6.1;
- the version commit, the release notes, `doc-ids lint spec`.
