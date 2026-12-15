# v0.5.2 — Wave log

The execution record of the [build plan](build-plan.md): each wave's
preflight, chunks, gate figures, reports to the owner and costs. Model:
`~/.local/share/dev_team/references/build-plan-model.md`.

## M0 — the bench before wave 1 (2026-12-15)

`make bench` three times on `main` at a227d13a (in the wave 1 worktree,
before any change), best of three. Machine: AMD Ryzen 5 PRO 8640HS w/
Radeon 760M Graphics, 12 threads, host (not a VM); go1.27.5 linux/amd64,
`GOAMD64=v1`; 2026-12-15 21:33 UTC. Never re-measured.

| Bench scenario | Mean tick, best of three |
|---|---|
| first-server | 343.9 ns |
| v03-reference | 1060.7 ns |
| v04-reference | 1076.9 ns |
| api-gateway | 1638.9 ns |
| caps | 74361.0 ns |

| Go benchmark (`./internal/sim`) | ns/op, best of three |
|---|---|
| BenchmarkTick | 346.8 |
| BenchmarkTickV03Reference | 1057 |
| BenchmarkTickV04Reference | 1079 |
| BenchmarkTickHardware | 350.8 |
| BenchmarkTickHardwareLeftOut | 351.6 |
| BenchmarkTickSixBoxes | 1592 |
| BenchmarkTickLayers | 517.1 |
| BenchmarkTickLayersV03Reference | 1219 |
| BenchmarkTickLayersV04Reference | 1225 |
| BenchmarkTickV05Reference | 1667 |
| BenchmarkTickCaps | 74134 |
| BenchmarkTickCapsRestoring | 66624 |
| BenchmarkTickLayersV05Reference | 1811 |
| BenchmarkTickLayersCaps | 73506 |

The owner's stop line (standing orders, 2026-12-15): the bench over
5 % of M0 stops the run for the owner.

## Wave 1 — chunks 1, 2, 3, 4, 5 (2026-12-15)

- **Driver:** the top-level session, under the owner's standing orders
  for the night of 2026-12-15 (merge each wave when its gate is green
  and the architect says ON COURSE; stop on DRIFT, an unmet Done when or
  cut condition, an owner gate, a costly-to-reverse call, a chunk
  blocked twice, the bench over 5 % of M0, a golden or check-reports
  difference; never narrow, drop or defer by a log entry).
- **κ = 1** (the plan's default; the owner set no other figure for this
  wave).
- Branch `v0.5.2-w1` in `/home/bastien/work/arch_gm-wt/v0.5.2-w1`, cut
  from `main` at a227d13a.
- `chunk-cost plan`: every chunk under the split threshold (chunk 1's
  projected peak 218k); no split.
- **Wave preflight** (documentalist, b81b4f05; `atd lint` passes):
  chunk 1 PROCEED (`req_quality`, nearest parent; the capture below);
  chunk 2 PROCEED, its Revisions pre-authorized by the plan
  (`specification_package_dependencies`,
  `specification_determinism_rules_test`, applied at the wave sync);
  chunk 3 PROCEED (`rule_failures_on_one_tick_ordered`,
  `rule_hardware_instants_order_in_a_tick`, `rule_order_part_action`);
  chunk 4 PROCEED (none; nearest `rule_tick_processing_order`,
  `req_deterministic_simulation`); chunk 5 PROCEED
  (`rule_tick_processing_order`, `rule_segment_minute_order`). No plan
  correction; nothing for the owner.
- **Capture:** `specification_quality_shared_lists` (ARCHITECTURE
  SPECIFICATION, DRAFT, parent `req_quality`): the exceptions list at
  `tools/quality/type-exceptions.txt` and the ownership table at
  `tools/quality/ownership/owners.txt`, both shared lists; their exact
  text format is chunk 1's owner's to fix, the atom completed after.
- **Chunk 1 merged** (fd04a9c0, merge 752a0aa8; chunk-builder). Done
  when: the shape tool reads `tools/quality/type-exceptions.txt` in
  `make quality` and `quality-chunk`, and a Go test runs it again; the
  ownership test (`TestTheEngineKeepsItsOwnersApart`) runs in `make
  test-go`; planted faults fail (a 41st method; a foreign field read in a
  split owner, fixture `tools/quality/ownership/testdata/leak`, plus
  writes, keyed literals, a stale table line); `go.shape.methods_per_type`
  and `fields_per_struct` are gone from the ratchet (baseline: 111
  deletions, nothing else); `CLAUDE.md` Size and `docs/quality.md` say
  per type. No owner marked split (a hand trial marking `durability`
  split gave about 1100 violations, removed). Chunk checks pass;
  `make bench` not run (no engine code changed; the wave gate's M1
  measures).
  - **Formats** (for the capture's completion at the sync): the list,
    `<package dir> <type> <methods|fields> <ceiling> <reason...>`, `#`
    comments; a line under its limit fails. The table, records
    `owner NAME`, `type NAME PKGDIR TYPE...`, `files NAME FILE...`,
    `split NAME`, `done NAME`; a function's owner is its receiver type's
    or its file's; the rule binds when either side is split or done;
    covers `internal/sim/...`, tests excluded.
  - **For the owner (no stop):** `Game` counts 485 methods by the shape
    tool, the spec's MS §13.1 says 497 (likely counting another way);
    the ceiling is 485, the current count as MS §13.1 rules. The other
    counts match the spec.
  - Risks: the ownership test type-checks `internal/sim` from source
    (about 1 s per `make test-go`); a later chunk that renames an
    owner's types or files updates `owners.txt` in the same commit.
  - Figures: 1 agents, 39 tool calls, 2.4M tokens in / 37k out, max context 87k, $0.82 at API prices.
- **Chunk 2 merged** (94e07a89, merge 3405b268; chunk-builder, whose
  first hand-back said only "pending" and was asked again; the safety
  classifier was unavailable during its run, so the driver checked the
  branch: three files, all on the chunk's lines). Done when:
  `deps_test.go` walks `internal/` by full path, 13 inert entries for
  MS §5.3's packages to come, transports, `save`, `live` refused any
  `internal/sim/...` import; `rules_test.go` adds every directory under
  `internal/sim` to the simulation set; planted faults as fixtures the
  tests expect reported (upward import, a sideways-up import, an
  unlisted nested package; `time.Now` in a nested package, ignored
  under `testdata`). Chunk checks pass; the builder skipped
  `check-reports` and `generate`, which the driver ran on the wave
  branch after the merge: reports identical, no diff.
  - Spec silent, builder's reading of MS §5.3 for the nested packages'
    imports outside `sim`: calendar, detmath, money, registry; plus
    hardware for `site`, flow for `traffic`, customers for `market`,
    ledger for `books`. A chunk needing more adds it (shared list).
  - For later briefs: `NO_RACE_PKGS` in the Makefile names top-level
    packages only; a chunk creating a nested package adds it there.
  - For the sync (the Revisions): `specification_package_dependencies`
    — keyed by full path; a package under `internal/sim` imports only
    those below it in MS §5.3 plus the leaves; transports, `save`,
    `live` never import any `internal/sim/...`; an entry for a package
    not yet created is inert. `specification_determinism_rules_test` —
    the set is the listed packages plus every package under
    `internal/sim/`, found in the tree.
  - Figures: 1 agents, 14 tool calls, 465k tokens in / 15k out, max context 43k, $0.29 at API prices.
- **Chunk 3 merged, Done when partly met** (90496329, merge d118912a;
  chunk-builder). `internal/sim/order_hardware_test.go`: the probe's ten
  points (notice kinds, box states, hash, the hardware's next instant)
  recorded from today's code, plus a two-point test of a power cut under
  a reinstall's boot; helpers `HardwareNext()`, `ForceRebuildHit(i)`.
  Shown to fail on a reversal: row 2 (`arrayLostData` at once: kinds
  `data_lost,restore_failed`); row 3 power off (boxes settled before the
  power: `app=up`); row 4 (array remade after the check; work's end read
  before the change); row 1's `endBoot` before `fleet.change`.
  **Not met:** row 1's box change against `dropIO` and row 3's power
  return against the boxes ("each seeing the new power": `changeBox`
  reads no site power) showed no reversal; the failed rebuild is pinned
  by recorded values, not by a reversal. Chunk checks pass; bench
  first-server best 343.4 ns/tick (M0 343.9).
  - Driver: a `senior-executor` resumes on the three items (find a
    reversal an order test catches, or prove the order unobservable,
    as evidence for the owner; no edit to the map, plan or spec).
  - Figures (so far, the builder and the senior just started): 2 agents, 42 tool calls, 2.4M tokens in / 25k out, max context 84k, $0.85 at API prices; the final line after the senior.
