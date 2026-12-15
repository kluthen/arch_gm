# v0.5.1 — Wave log

The wave driver's record of v0.5.1's build: one entry per wave (start,
preflight verdicts, chunks and their figures, the gate, the sync, the
merge). Plan: [build-plan.md](build-plan.md). Authoritative for what
happened; the plan holds what is to be built.

Each gated wave merges into `main` on the owner's word (G3); nothing is
pushed. κ = 2. Extraction chunks record here their subsystem's owned
state and ports, for chunk 22b's architecture document.

## Wave 1 — chunks 1, 2, 3, 4, 5, 6

- **Start (2026-12-15):** the owner approved the plan and said to start
  (D563: G1 done; G2 done, `v0.5.1-prep` merged into `main` as
  8cac60f, not pushed). Branch `v0.5.1-w1` from `main` 8cac60f,
  worktree `/home/bastien/work/arch_gm-wt/v0.5.1-w1`. `chunk-cost
  plan`: wave 1 peaks 185k–207k; no split.
- **Preflight** (documentalist, nothing recorded): chunks 1, 2, 4, 5, 6
  PROCEED; chunk 3 PROCEED on its recover, 500 and Boolean parts, its
  "game marked failed" under-specified against `entity_state_document`
  (status "running or ended") and `rule_server_reloads_unfinished_games`.
  No captures. Revisions for the sync: chunk 2
  (`specification_determinism_rules_test`, for what passes), chunk 6
  (`module_internal_packages`); to check there:
  `specification_package_dependencies` (chunks 1, 6),
  `api_registry_entry_interfaces` (chunk 5).
- **Sent:** spec-writer to settle chunk 3's failed-game shape and the
  reload, preferring no schema change and the rule unchanged; chunk 3
  waits for it.
- **Plan v3** (spec-writer, 8c0e4e9): chunk 3 settled with no schema,
  status or code change: a panicking game is held failed by the
  driver (`live.ErrFailed`, out of the listing, requests answer
  `500 internal_error`, files as last written, `DELETE` works), its
  save reloaded on restart as today (D564, D565; owner review, register
  row 13). Chunk 3 cleared to start.
- **κ = 3** from wave 1 on, by the owner's word (2026-12-15).
- **M0** (driver, `main` 8cac60f, best of three `make bench`, AMD Ryzen 5
  PRO 8640HS, 12 threads, bare metal, Go 1.27.5, 2026-12-15): mean tick
  first-server 358.3 ns, v03-reference 1082.8 ns, v04-reference
  1087.1 ns, api-gateway 1647.4 ns, caps 76172.6 ns. Go benchmarks
  (best): Tick 344.9, TickV03Reference 1061, TickV04Reference 1064,
  TickHardware 353.5, TickSixBoxes 1606, TickV05Reference 1681,
  TickCaps 74986, TickCapsRestoring 67285 ns/op. M1's 5 % bound is
  against these.
- **Chunk 1 merged** (871233f; chunk-builder): coding rules in
  `CLAUDE.md` (MS §12 verbatim), size and import-direction checks,
  baseline at v0.5.0's figures. Driver checked the methods figure:
  `sim.Game` 674 methods, the largest offender. Figures: 1 agent, 32
  tool calls, max context 66k, $0.57.
- **Chunk 2 merged** (029cd69; senior-executor): snapshot sweep in
  `TestGolden` (30 cases), `TestSameTickOrder`, `make check-reports`,
  `registry`/`scenario` in the simulation determinism set and
  `NO_RACE_PKGS` (its call; for the sync, with `hardware` missing from
  the atom's list). Each guard shown failing on a planted bug. For the
  gate: M2 is `make check-reports` (~2 min); `CLAUDE.md`'s make list
  lacks `check-reports`. Figures: 1 agent, 70 tool calls, max context
  159k, $3.07.
- **Dispatched:** chunks 4 and 5 (chunk-builders), chunk 3 still running.
- **Chunk 3 merged** (297845f; chunk-builder): ISS-009 (a panicking game
  held failed per D564, the handler's 500, the validator's
  `engine_error`) and ISS-008 closed; Boolean cases added in
  `sim/location.go` and `cli/catalog.go` beyond the listed files.
  Notes for the gate: the Boolean action-param decode has no round-trip
  test; `go test -race ./internal/validate` runs over 10 min. Figures:
  1 agents, 55 tool calls, 3.7M tokens in / 32k out, max context 102k, $0.94 at API prices.
- **Dispatched:** chunk 6 (chunk-builder); 4 and 5 running.
- **Chunk 4 merged** (364c233; chunk-builder, resumed once after an
  early hand-back): ISS-006 closed; the player's alerts listing reads
  in the request's view; no existing expected output changed. Figures:
  1 agents, 25 tool calls, 962k tokens in / 11k out, max context 57k, $0.33 at API prices.
- **Chunk 5 merged** (0312b35; chunk-builder): `registry.Route` and
  `RouteOf`, `queuedAction` carries a route (plus the sim's alert
  route); `TestEveryActionHasARoute`. Bench on first-server equal
  within noise under load (not gating). For the sync:
  `api_registry_entry_interfaces` (new `Route`, `RouteOf`). Figures:
  1 agents, 33 tool calls, 1.6M tokens in / 15k out, max context 65k, $0.45 at API prices.
- **Chunk 6 stopped** (WIP 4860216 on `v0.5.1-c6-jsonschema`, worktree
  kept): built, every schema byte-identical, but `module_save` (and
  `entity_snapshot_file`) say `save` imports only `version` and the
  standard library, enforced by a test; the shared builder needs
  `save` → `jsonschema`. Also its call: `view.NoticeKind` an alias of
  `jsonschema.NoticeKind`. Sent to spec-writer to settle both
  (owner review), then a fresh owner resumes from the WIP.
- **Plan v4** (spec-writer, a015fc1): D566 (`save` may import the
  stdlib-only leaf `jsonschema`; `module_save`, `entity_snapshot_file`,
  `specification_package_dependencies` revised at the sync), D567
  (`jsonschema` owns no domain type: `jsonschema.Alternative`,
  `view.NoticeAlternatives`; chunk 8's scope says so). Owner review,
  register row 14. Chunk 6 resumed by a fresh chunk-builder from WIP
  4860216.
- **Chunk 6 merged** (918dc62; two chunk-builders): `internal/jsonschema`
  (stdlib-only leaf), the five copies gone, schemas byte-identical,
  D566/D567 applied. Figures: 2 agents, 54 tool calls, 2.4M tokens in / 33k out, max context 79k, $0.81 at API prices.
- **Wave gate** (2026-12-15, on 998447f, the full gate as planned
  before D568; ~33 min): `make lint` pass; `make test` pass; `make e2e`
  pass; `make generate` no diff; goldens with the snapshot sweep pass;
  M2 `make check-reports` pass; `doc-ids lint spec`, `doc-get lint
  plan` clean. `make quality` failed on one figure only:
  `go.shape.methods_per_type` 689, baseline 688 (offenders `sim.Game`
  673, `scenario.semantics` 67, `session.Session` 57, `live.Game` 46,
  `scenario.decoder` 46). It also lists the new entry
  `go.complexity_over_15: internal/jsonschema/jsonschema.go
  (*Walker).SchemaOf`, chunk 6's `schemaOf` moved out of its copies,
  with no count risen. `fields_per_struct` offenders: `sim.Game` 65,
  `view.Document` 35, `validate.Run` 32, `hardwareState` 27,
  `restoreState` 24, `live.Game` 23.
- **D568 merged** (566a80b, the owner's `v0.5.1-gate-light` branch,
  3c4953e, into w1): the wave gate lightened; the two shape figures are
  allowed worse at a wave gate (QUALITY_ALLOW) and held at the release
  gate. Conflicts resolved keeping both sides; plan now v5. Fixed on the
  way: in `report.mjs`'s `compare`, the local `allowed` shadowed the
  `allowed()` helper (a ReferenceError on every `make quality`). Under
  D568 the same report compares clean: `methods_per_type` 689 "worse,
  allowed", no other figure worse; `node --test tools/quality/` passes.
  Wave 1's gate therefore passes. No figure improved: baseline not
  moved.
- **M1** (best of three; AMD Ryzen 5 PRO 8640HS, bare metal, Go
  1.27.5): first-server 346.0 ns/tick (M0 358.3, -3.4 %),
  v03-reference 1070.1 (-1.2 %), v04-reference 1073.3 (-1.3 %),
  api-gateway 1637.6 (-0.6 %), caps 75601.1 (-0.7 %). Go benchmarks:
  Tick 352.3 ns/op (M0 344.9, +2.1 %), TickV03Reference 1047,
  TickV04Reference 1063, TickHardware 338.9, TickSixBoxes 1540,
  TickV05Reference 1619, TickCaps 73626, TickCapsRestoring 67011, all
  at or under M0. Within 5 %: pass.
