# v0.6 — Wave log

The execution record of [the build plan](build-plan.md): what each
preflight found, each gate's results, what moved and why, the figures.

## Wave 1 — chunks 1, 2, 3 (cut 0)

- **2026-12-24, start.** `v0.6-prep` merged into `main` at 898cdd1e and
  pushed on the owner's word (G2). The player sessions no longer block
  (spec D699). Branch `v0.6-w1` from 898cdd1e; κ = 1.
- **M0.** The comparison build is `main` at 898cdd1e, whose Go code and
  `web/` are those of 4ee5aff7: the binary is kept in
  `/home/bastien/work/arch_gm-wt/v0.6-m0/archgm`, and is rebuilt from that
  commit if lost. Its bench figures are taken when the machine is quiet
  (load 41 on 12 cores at the start), before chunk 1 merges.
- **Before the wave:** `make lint-web`, `make test-web` and
  `go test ./internal` passed on the merged content.
- **Wave preflight** (documentalist, 2026-12-24): chunks 1, 2, 3 all
  PROCEED, no captures, nothing for the owner. Governing: 1,
  `specification_quality_shared_lists`; 2, `entity_snapshot_file`,
  `rule_snapshot_is_a_load_cache`, `rule_server_writes_saves`; 3, none.
  Chunk 2's plan corrected through spec-writer: `internal/cli/author.go`
  also writes snapshots, and an oversized one is written and reported,
  never refused. At the sync: two older file-wide tags to report,
  `internal/live/store.go:3` and `internal/sim/flow_layout.go:6`.
- **ux-writer:** spec D699 and D697 written into `ui_ux/` (4e100db1).
- **M0 figures** (2026-12-24, 11:35 to 11:53 local; AMD Ryzen 5 PRO
  8640HS, 12 threads, go1.27.5, `GOAMD64=v1`). **Busy machine** (load 4
  to 15), the runs of one scenario up to 2.3 times apart: a rough mark,
  not a baseline. M1 compares the kept binary with the wave's, alternated
  in the same minutes, and G13 decides on an idle machine.

  | Bench scenario | ns a tick, three runs | Best |
  |---|---|---|
  | first-server | 496, 562, 1117 | 496 (419 in an earlier run) |
  | v03-reference | 1167, 1756, 1694 | 1167 |
  | v04-reference | 1170, 2051, 1467 | 1170 |
  | api-gateway | 1779, 3178, 1907 | 1779 |
  | caps | 99546, 121662, 134070 | 99546 |

  Go benchmarks, best of three: Tick 402, V03Reference 1456, V04Reference
  1222, V05Reference 2231, SixBoxes 1742, Caps 83687, CapsRestoring 74612.
- **Chunk 1 merged** (206f48f5; ea4603c5, chunk-builder). Both quality commands
  shown failing on a package past its margin and on a new package without
  a row. "Today" measured again: every row as the design has it, so every
  package but `Game` has its margin and nothing more. `Game`: 58 methods,
  25 fields, 31 fields opened, 196 view methods, 73 functions, 43 methods
  on holders, each at its plan.
  - **`make quality` still exits with an error, on an older figure:**
    `web.shape.file_lines` 4894 against 4877. The driver checked it: `main`
    at 4ee5aff7 gives 4894, 4903 at ecb752d5 (link tags moved) and 4894
    at a2dfe777; the chunk touches no file of `web/src`. Moving the
    baseline is the owner's: asked, due at the wave gate.
  - For the gate's architect: `web/src` importing code from outside
    `web/`, and Go code in a `testdata/` real code imports, would not be
    measured; `report.mjs` is at 600 lines, split at its next addition.
  - Figures: 1 agents, 66 tool calls, 7.5M tokens in / 71k out, max context 179k, $2.72 at API prices
- **Chunk 2 started.**
- **Chunk 2 merged** (dd77c61b; fba5103e, chunk-builder). Twelve planted
  faults, each caught; no fault found in today's code; no golden moved.
  `make quality-chunk` fails on `web.shape.file_lines` alone. Over plan,
  inside the margin: `save` 814 lines (+10), `cli` 4417 (+5), `live`
  1870 (+5).
  - To the architect, then spec-writer, before chunks 4 and 12: a
    segment's `won`, `lost_unhappy`, `lost_other` (and `not_won` in the
    result) reach the player as document fields while the observables of
    those names have no grant (MS v0.3 §11.1), so chunk 4's gate would not
    cover them; the tools chunk appends its group to
    `TestToolsGroupIsLaidOutLast`'s list.
  - For the gate's architect: `save.MaxSnapshotSize` is an exported
    variable; the figure test trusts each observable's own grant.
  - Figures: 1 agents, 58 tool calls, 5.3M tokens in / 40k out, max context 179k, $1.35 at API prices
- **Chunk 3 started** (senior-executor).
- **Architect on chunk 2's findings:** chunk 2 stands. Corrections due in
  chunks 4, 9, 12 and 27 and in design §3.1, §3.8, §9, before wave 2; two
  gaps found on the way: no chunk lets a rule name a sold figure
  (`box.app.requests` has two dots), and a bought hardware sensor would
  have no figures. They go to spec-writer with chunk 3's results. MS §16
  item 3 is an acceptance item the owner approved: its new wording is
  asked of them.
- **Chunk 3 merged** (73691bb9; 61195356, senior-executor; the code on
  `v0.6-c3-scratch`, tip 7cb24149, never merged). No mechanism failed.
  Two contradictions for the owner (G10): what a tool on a cut-off site
  shows (MS §5.4 against §6), and whether a scenario condition reads a sold
  figure nobody monitors (design §2.1 against §3.1 and MS §14). Notes for
  chunks 5, 9, 11, 12, 18, 19 go to spec-writer with chunk 2's.
  - Figures: 1 agents, 93 tool calls, 12.9M tokens in / 115k out, max context 364k, $7.83 at API prices
- **Wave gate started.**
- **Wave gate, 2026-12-24.** Lint, `make generate` without a diff, the
  reports, `doc-ids lint` and `make test-race` pass. `make quality` fails
  on `web.shape.file_lines` alone (4894 against 4877, older than the
  wave). Its two "new entries" (`(*objectives).judge`, `(*Work).check`)
  are in files the wave does not touch.
  - **M1**, old and new binaries alternated, best of three, ns a tick:
    first-server 358 / 359, v03 1115 / 1112, api-gateway 1751 / 1749,
    caps (first 3 days only) 78504 / 80253; v04, taken again over six
    runs, 1154 / 1165. No slower beyond the noise; no engine code changed.
  - **M3.** `Game` at its plan on every figure (58 / 25 / 31 / 196 / 73 /
    43). Over plan inside the margin: `save` +10 lines, `cli` +5, `live`
    +5, chunk 2's oversize warning.
  - **Architect: ON COURSE.** The size check can be got round (code under
    `testdata/`, a hand-typed "generated" header, `web/` importing from
    outside, a figure raised without a word): one fix chunk recommended
    at wave 2's start; until then the driver runs `git diff main --
    tools/quality/package-sizes.txt` at each gate. Design §4's minute row
    has an order to correct. Both reach spec-writer with the notes of
    chunks 2 and 3, before wave 2.
  - **With the owner:** the baseline's 17 lines; MS §16 item 3's wording;
    the two contradictions of probes.md §2; spec O107; the merge.
- **Sync** (documentalist, d4480b22): both Revisions applied, no drift.
  The driver took back its three tags on tooling (tooling takes no link
  tags) and corrected `CLAUDE.md`: `Game` has six planned figures, not
  five. Tags older than the wave and still file-wide:
  `internal/live/store.go:3`, `internal/sim/flow_layout.go:6`.
- **Reported to the owner, 2026-12-24;** six rulings and the merge asked.
- **The owner agreed to all six and to the merge and push, 2026-12-24**
  (D700–D705). spec-writer: plan v8 (bae65878), with everything the
  architect's two reports and the probe notes ask of later chunks.
  architect: `design.md` corrected (ae8bc6ec). The baseline's one figure
  moved under D700.
- **Wave 1 cost, sync and closing included:** 12 agents, 423 tool calls,
  42.8M tokens in / 390k out, $24.15 at API prices.

### For the driver of wave 2

- **Order:** 31, 4, 5, 6, κ=1. First G4: documentalist ingests the master
  spec as it now stands; then the wave preflight, which must include
  chunk 31 (added after the plan's approval).
- **Chunk 31** may not fit its size rows (`tools/quality/shape` 33 / 799,
  `web/`'s own files 11 / 302): it stops and reports, raising a row is the
  owner's decision. Until it is merged, run `git diff main --
  tools/quality/package-sizes.txt` at the gate.
- **To tell the owner:** D706 is the architect's call, for their review.
  At stop 1, show the save's brief memory need (about 234 MB, calculated,
  against the 200 MB limit on what a game keeps) and its 0.3 s pause.
- **Open with the owner:** O103 (someone to listen with a screen reader at
  stop 2). G5's list of figure names is shown to them before chunk 7.
- **Left open:** `save.MaxSnapshotSize` stays a variable tests set; the
  architect's reports differ on making it a constant again.
- **Branch kept:** `v0.6-c3-scratch` (probe code, tip 7cb24149), never
  merged, to consult until its mechanisms are built. M0's binary, if
  still there: `arch_gm-wt/v0.6-m0/archgm`.

## Wave 2 — chunks 31, 4, 5, 6 (cuts 0, 1, 2)

- **2026-12-24, start.** Branch `v0.6-w2` from `main` at eda0ed2b; κ = 1,
  in the order 31, 4, 5, 6. G4 (the master spec ingested) goes first, then
  the wave preflight, chunk 31 included.
- **G4 done** (documentalist, 87a2e550): 34 business atoms, all DRAFT,
  their confirmation the owner's. No unsettled contradiction with a STABLE
  one.
- **Wave preflight** (0cf556c8): 31, 4, 5, 6 all PROCEED. Governing: 31,
  none (tooling); 4, `rule_observables_granted_by_sensors`,
  `specification_sim_monitoring_source`, `rule_absent_data_is_data`,
  `req_visibility_and_availability`; 5, `module_simulation`,
  `module_internal_packages`, `specification_package_dependencies`,
  `entity_flow_minute_integrals`; 6, `module_alert_engine`,
  `module_live_driver`, `rule_held_speeds_shown_held`. Captures: 4,
  `specification_sim_figure_access`; 5, `module_sim_figures`,
  `specification_sim_traffic_box_read`; 6,
  `specification_sim_speed_holds_read`.
  - To the architect, before chunk 4: the answer a free or sensor figure
    with no data gives; `session.Holds` through the gate; what traffic's
    box read returns; the memory of a box no class reaches. Then to
    spec-writer: those, the missing files of chunk 4, the new atoms on
    the chunks' lines, the Revisions missing from 10, 11, 12, 14, 18, 20,
    23.
  - For the owner: D706, theirs to review before chunk 10.
- **Chunk 31 started** (chunk-builder).
- **Architect on the preflight's open points** (0f05bc75, `design.md`
  §2.2, §3.1, §3.2, §9): all settled, nothing for the owner. A free or
  sensor figure without data says "no reading yet" in the game's first
  minute, "stopped" after. `Session.Holds` keeps the omniscient read for a
  figure outside the player's view (tried in a scratch copy: without it
  `journey.apdex<0.85` never stops an author's run). Resident memory comes
  from a read of `traffic` for every box; the request read moves from
  chunk 5 to 11. Watch `sim/traffic` at cut 5: 59 or 60 functions
  estimated, 58 planned. Sent to spec-writer (plan v9) and documentalist
  (three captures).
- **Captures corrected** (documentalist, bec3261e). Drift older than the
  wave, **for the owner in the wave's report**:
  `specification_author_stop_conditions` (STABLE) says an author run's
  conditions are judged in the run's view; the code always takes the
  player's read. Proposed: "checked in the run's view; judged, in either
  view, on the player's read for a player-view observable, the omniscient
  read otherwise", its first bullet the same.
- **Plan v9** (spec-writer, 69210d5c): the settlement, the new atoms on
  the chunks' lines, and Revisions added to chunks 10, 11/12, 14, 18, 20
  and 23. **For the owner in the wave's report**, since these STABLE atoms
  were not named when they approved the plan:
  `rule_validator_more_boxes_warnings` (10), `rule_two_views` and
  `entity_flow_minute_integrals` (12), `req_ui_game_screen` (14),
  `rule_run_until_bound` and `module_live_driver` (18),
  `rule_offer_drops_speed_to_x1`, `rule_offer_wakes_the_wait` and
  `module_live_driver` (20), `req_data_durability` (23). Two more found,
  not written: `rule_run_until_bound` with `rule_run_stop_conditions` (20,
  MS §11 ends a "run until" on a told data loss) and `req_ui_game_screen`
  (16, MS §12 shows the pinned figures).
- **Chunk 31 merged** (8dce09ab; 08bd2272, chunk-builder). Every way round
  fails in a test; both commands print the plan's changes; `make quality`
  passes whole. One more way round found and closed: an HTML
  `eslint-disable` comment in a `.vue` file. Over plan, inside the
  margin: `tools/quality/shape` 35 / 33 functions (no room left), 839 /
  799 lines; `web/`'s own files 12 / 11, 319 / 302. `Game` at its plan.
  - For the sync: `specification_quality_shared_lists` still names
    `report.mjs` for the sizes, now `sizes.mjs`.
  - For the gate's architect: still open, a `new URL` asset or a
    `<template src>` / `<style src>` leaving `web/`; a function taking
    `[]*Game`; a raise already on `main`, an edit to the margin or to the
    generated-file list are not announced.
  - The wave worktree needs `npm ci` in `web/` before the gate.
  - Figures: 1 agents, 32 tool calls, 2.6M tokens in / 39k out, max context 134k, $0.98 at API prices
- **Chunk 4 started** (senior-executor).
- **Chunk 4 merged** (e1b59539; 5209ce07, senior-executor). Every Done
  when met; the closed gate is walked on every scenario, two ways, and
  each reader broken on purpose fails the walk. Goldens and reports
  identical. Over plan, inside the margin: `sim/monitoring` 890 / 860
  lines (52 / 52 functions). `Game` at its plan.
  - To the architect, then spec-writer: (1) a save's rule is refused when
    nothing grants its figure or its segment is inactive, where the design
    says "exists"; (2) chunk 9, `History` refuses a figure not monitored
    now; (3) before chunks 7 and 11, whether `=nodata` holds on "nothing
    to measure", as it does now; (4) chunk 12, `Holds` and a figure
    cancelled mid-run.
  - For the sync: `specification_state_encoding` (rules checked "as when a
    rule is set", but for being monitored now), `api_game_reads`
    (`InPlayerView` moved to `playerReads`), `module_view`.
  - For M1 at the gate: a sensor figure's source is read twice per player
    read.
  - Figures: 1 agents, 54 tool calls, 7.9M tokens in / 79k out, max context 290k, $4.56 at API prices
- **Chunk 5 started** (senior-executor).
- **Architect on chunk 4** (af404e4b, `design.md` §3.1, §3.4, §3.5):
  chunk 4 stands, nothing to fix in this wave. A save's rule is checked as
  the builder did; `History` opens to a cancelled figure in chunk 9;
  `=nodata` fires on "stopped" alone (MS §9.3, D678), built in chunk 12
  rather than 18. Sent to spec-writer (plan v10).
  **For the owner in the wave's report:** two more STABLE atoms chunk 12
  revises, `specification_alert_conditions` and
  `specification_author_stop_conditions`; two readings of the spec: an
  alert firing when its tool was cancelled stays firing until a new
  tool's first reading, and the history of a sold figure never monitored
  is refused, not empty.
- **Plan v10** (spec-writer, 08ce8563): the lines above, in chunks 6, 9,
  12, 18. Chunk 9 now also revises `rule_api_errors_have_stable_codes`
  (STABLE; **for the owner**).
  - For the gate's architect, due before chunk 12: an author's omniscient
    `run until <sold figure>=nodata`, when only an event's condition
    watches the figure: the omniscient read never answers "stopped", so
    the run would never stop.
- **Chunk 5 merged** (11d28702; cc73ef51, senior-executor). Every Done
  when met; `Game` at 56 methods; goldens and reports identical; no
  package it touched over plan. `sim/traffic` 57 functions, 58 planned at
  cut 5: chunks 11 and 12 have three between them, margin included.
  - **M1, to look into at the gate:** first-server 351.5–360.7 ns a tick on
    M0, 366.2–374.4 on the wave branch before chunk 5, 359.4–365.6 after.
    About 2 % slower, from chunk 4 it seems (the only engine change
    before); cause not looked for. api-gateway unchanged.
  - For the sync: `entity_flow_minute_integrals` names `tick.go`, now
    `sim/figures/figures.go`. For the gate: `Game`'s ceiling in
    `type-exceptions.txt` can fall from 58 to 56, with
    `docs/adding-a-subsystem.md` line 81.
  - For chunk 12: test a cut-off host that has a tool on it; until then no
    test tells `Resident` from the base size.
  - Figures: 1 agents, 46 tool calls, 4.6M tokens in / 35k out, max context 229k, $2.67 at API prices
- **Chunk 6 started** (chunk-builder).
- **Chunk 6 merged** (315a4943; f4882a3b, chunk-builder). Every Done when
  met; `make test-race` and the full Go suite pass; goldens and reports
  identical; `Game` at its plan. Over plan, inside the margin:
  `sim/monitoring` 56 / 54 functions (no room left), 938 / 890 lines;
  `live` 82 / 81, 1864 / 1860; `session` 1866 / 1864 lines.
  - For the gate's architect: `session.Session` is at its ceiling of 57
    methods; a one-line method was inlined to make room. Chunk 18's or 20's
    wait needs an alert's level to reach `live`.
  - Figures: 1 agents, 27 tool calls, 1.8M tokens in / 25k out, max context 103k, $0.68 at API prices
- **Wave gate started.**
- **Wave gate, 2026-12-24.** `make lint`, `make generate` without a diff,
  `make check-reports` and the spec lints pass. `Game`'s ceiling in
  `type-exceptions.txt` lowered from 58 to 56.
  - **M1**, M0's binary and the wave's alternated, full scenarios (caps:
    first 3 days), load 1.5 to 3.5, best run, ns a tick: first-server
    347.9 / 347.6 (eight runs each), v03 1086.5 / 1103.0, v04 1100.0 /
    1118.8, api-gateway 1693.2 / 1697.3 (four each), caps 76646 / 76560
    (three each). v03 and v04 are 1.5 and 1.7 % slower, on every run.
  - Traced on builds after each chunk, five runs of 5 days, best, v03 /
    v04: M0's commit 1097.8 / 1097.3, chunk 31 1098.5 / 1095.6, chunk 4
    1114.7 / 1122.7, chunk 5 1087.5 / 1108.1, chunk 6 1102.7 / 1113.7.
    It comes and goes between builds (chunk 5, with the gate in it, is
    under M0 on v03): no single chunk's lasting cost shown, and none ruled
    out. G13 decides on an idle machine.
  - **Architect: ON COURSE** (8acb0345). Dependencies point down, no
    cycle, the gate is the player's only read. Chunk 31's remaining ways
    round are left open on purpose (design §5.1). `=nodata` on a figure
    only an event watches never holds and is refused at the start of a
    `run until`: an extension of MS §14, for the owner's review. Plan
    lines for M3, 7, 11, 12, 13, 18, 20 sent to spec-writer (v11).
  - **For the owner, before chunk 12:** `sim/monitoring` will likely pass
    its planned size; proposed +4 functions and +60 lines from cut 5 on.
  - `make test-race` passes.
  - **Plan v11** (spec-writer, 35717a64): the architect's lines; D711
    (`=nodata` refused on a figure only an event watches, the architect's
    call, for review); O108 (the `sim/monitoring` raise, before chunk 12);
    O109 and its gate G17 (does `archgm author run` stop by itself on a
    told data loss; spec-writer recommends only when asked; blocks that
    part of chunk 20 alone). STABLE revisions written, **for the owner's
    approval:** `rule_run_until_bound` (20), `req_ui_game_screen` (16).
  - **`make quality` passes**, no figure worse than the baseline.
  - **M3.** `Game` at its plan: 56 / 25 / 32 / 198 / 73 / 43. No planned
    figure raised, no row added; "current go" moved 0 → 2. Over plan
    inside the margin (functions, lines):

    | Package | Functions | Lines | Why |
    |---|---|---|---|
    | `sim/monitoring` | 56 / 54 | 936 / 890 | the gate, the rules' own type |
    | `tools/quality/shape` | 35 / 33 | 839 / 799 | chunk 31's checks |
    | `save` | 30 / 30 | 815 / 804 | wave 1's oversize warning |
    | `view` | 70 / 70 | 2784 / 2778 | the gate's answers |
    | `cli` | 157 / 157 | 4417 / 4412 | wave 1 |
    | `live` | 82 / 81 | 1864 / 1860 | wave 1 (+5), chunk 6 |
    | `session` | 98 / 98 | 1866 / 1864 | the engine's read passed on |
    | `web/`'s own files | 12 / 11 | 319 / 302 | chunk 31's checks |

    All Go: 3800 / 3801 functions, 74009 / 74040 lines.
- **Wave sync started** (documentalist).
- **Sync** (documentalist, abc1ce69): the six Revisions applied, the
  captures brought to what was built (still DRAFT), six more atoms
  corrected where they name where code lives. No visible change stated.
  Four Go files gained comment lines only; their tests and lint pass.
- **Drift for the owner**, `specification_author_stop_conditions`
  (STABLE, untouched). Proposed: (1) first bullet, last sentence: "Its
  conditions on observables are checked in the view --view names, player
  or omniscient, the player view by default; how one is judged does not
  depend on it." (2) The paragraph "A condition on an observable is
  written, checked and judged by…": "A condition on an observable is
  written, checked and judged by the alert condition code
  (specification_alert_conditions): the same operators, limits, refusals
  and judgment. It is checked in the run's view: the player view accepts
  exactly what an alert rule may watch, the omniscient view any
  observable. It is judged, in either view, on the player's read for an
  observable of the player view (no data for a box or site the player
  cannot reach), and on the omniscient read for any other." The `--view`
  help and a comment in `internal/cli/author_run.go` (lines 121 and 145)
  say the same as the atom: for chunk 12, which revises both.
- **Reported to the owner, 2026-12-24.** Asked: the merge (and the push);
  O108; the STABLE revisions added after the plan's approval; the drift's
  wording. For review: D706, D711, the two readings of the spec.
- **Wave 2 figures** (`agent-stats`, to the sync):

- Time: 2026-12-24 17:03 → 2026-12-24 19:01 (1h58)
- Agents: 14 · tool calls: 400 · model turns: 246
- Tokens in: 32.7M (fresh 498, cache write 2.1M, cache read 30.6M) · out: 368k
- Max context: 290k (senior-executor: Build chunk 4)
- Cost: $20.57 at API list prices (checked 2026-12-21)
- Ends: at its last tagged agent (not merged yet)

#### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| senior-executor | 2 | 100 | 12.5M | 114k | $7.24 | 35% | 290k |
| architect | 3 | 72 | 3.1M | 49k | $3.91 | 19% | 189k |
| spec-writer | 3 | 45 | 2.1M | 39k | $2.87 | 14% | 135k |
| driver (top level) | 1 | 35 | 5.3M | 42k | $2.64 | 13% | 176k |
| documentalist | 3 | 89 | 5.2M | 60k | $2.26 | 11% | 236k |
| chunk-builder | 2 | 59 | 4.5M | 64k | $1.66 | 8% | 134k |

#### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 4 | 1 | 54 | 7.9M | 79k | $4.56 | 22% | 290k |
| 5 | 1 | 46 | 4.6M | 35k | $2.67 | 13% | 229k |
| 6 | 1 | 27 | 1.8M | 25k | $0.68 | 3% | 103k |
| 31 | 1 | 32 | 2.6M | 39k | $0.98 | 5% | 134k |
| outside chunks |  |  |  |  | $11.68 | 57% |  |

- **The owner agreed to the merge and the push, 2026-12-24.** The other
  questions of the report (O108, O109, the STABLE revisions, the drift's
  wording, the reviews) are not answered yet: ask again before wave 3.

### For the driver of wave 3

- **Order:** 7, 8, 9, κ=1. **G5 first:** chunk 7's list of figures' short
  names, units and groups is shown to the owner with its capture, before
  chunk 7 is built. After the wave: stop 1 (G8).
- **At stop 1**, show the save's brief memory need (about 234 MB,
  calculated, against the 200 MB limit on what a game keeps) and its 0.3 s
  pause.
- **Room left:** `sim/monitoring` has none at cut 2; at cut 3 its limit is
  64 functions, 8 more, exactly chunk 7's plan. `tools/quality/shape` has
  none. `session.Session` is at 57 methods: chunk 7 must make room.
- **Open with the owner:** O108 (before chunk 12), O109 (chunk 20's author
  part, G17), O103 (a screen reader at stop 2), the 34 DRAFT business atoms
  of G4, and whatever of this wave's report is unanswered.
- **G13:** v03 and v04 1.5 to 1.7 % slower than M0 here, cause not found.
- **Branches kept:** `v0.6-c3-scratch`; M0's binary in
  `arch_gm-wt/v0.6-m0/`. The chunk branches `v0.6-c31-*`, `v0.6-c4-gate`,
  `v0.6-c5-figures`, `v0.6-c6-speed-holds` go with the wave's merge.
