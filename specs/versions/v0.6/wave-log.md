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
