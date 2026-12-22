# v0.5.1 — Build plan

Status: v16 (2026-12-22): closed; the owner waived the release gate
(spec D654) and closed O87 (G5, spec D655). Building ended with chunk
22b, 22a dropped (spec D576); its debt went to v0.5.2 (spec D577).
Approved by the owner (spec D563), earlier revisions in git and
`decisions.md`.

The model is `~/.local/share/dev_team/references/build-plan-model.md`;
this plan states only its deltas. It adds no behaviour: where it
disagrees with the master spec (MS), the master spec wins and the plan
is corrected.

## Read first

- **This release is a refactor.** Every chunk but chunk 4 leaves every
  check of [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked)
  byte-identical. **Never `make golden`**, and never `--update` on a
  validator report: a chunk that would need either has changed
  behaviour; it stops and reports. Chunk 4 (the alerts fix, MS §5) is
  the one exception, marked as such.
- **Move, don't restructure.** A method moves with its body unchanged;
  loops are not split or merged (float sums keep their order);
  cross-subsystem effects stay on the coordinator in today's order
  (MS §7.1).
- **The tests' private-field reads move mechanically** (`gofmt -r`,
  then the compiler); no test changes what it asserts (MS §7.4).
- **The architecture document** (MS §17) is written by chunk 22b at
  the end, from the code as built. Each chunk's **Architecture doc**
  line names the section its work lands in. Chunks before 22b do not
  edit it (it does not exist yet); an extraction chunk records its
  subsystem's owned state and ports in its commit message and the wave
  log, which 22b writes from. From v0.5.2 on, plans start from the
  document and chunks keep it current (`specs/README.md`, "How build
  plans use the architecture document").
- **Chunk owners** (the driver dispatches accordingly): *builder* is a
  `chunk-builder`; *senior* is a `senior-executor`, for chunks whose
  invariants need deep reasoning; *leader* is a `coding-leader` in
  chunk mode, for a chunk that reads across the whole engine (22b).
  Each chunk's line says which.
- **No new declared intent is expected** (ATD holds business intent
  only here): the chunks' **Architecture capture** lines are "none";
  the interfaces an in-wave chain needs are fixed in this plan. Four
  existing architecture atoms are revised where a chunk changes what
  they list (chunks 2, 6, 7, 22's **Revisions**). The wave preflights
  confirm per wave.
- **No data preflight:** the project has no data register, and v0.5.1
  adds no data.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | The owner approves the master spec (its §12 coding rules text included), this plan and the [review register](review.md) | owner | every chunk | done (2026-12-15, spec D563) |
| G2 | `v0.5.1-prep` merged into `main` | owner | wave 1's branch | done (2026-12-15, spec D563) |
| G3 | Merging each gated wave into `main`, and every push | owner | the next wave's branch | standing |
| G4 | If chunk 19 meets MS §7.2's trigger (more than about fifteen ports, or a cycle): spec-writer records durability staying embedded, and chunks 20 and 22 are revised | spec-writer | chunks 20, 22 | done (2026-12-15, spec D572) |
| G5 | The owner rules on O87: definition of done item 11's halving of the game object's excess methods, with durability left embedded (spec D572) | owner | the release gate | done (2026-12-22, spec D655: closed on v0.5.2's result) |
| G6 | The owner rules on O88: chunk 22a's fate (rebuilt later in v0.5.1, moved to a later release, or dropped), and with it definition of done item 1 (spec D575) | owner | chunk 22a; the release gate | done (2026-12-15, spec D576: dropped) |

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 3, 4, 5, 6 | G1, G2 | merged |
| 2 | 7, 8, 10, 11, 12 | wave 1 | merged |
| 3 | 9, 13, 14, 15 | wave 2 | merged |
| — | 24 | wave 3 | merged — one chunk outside a wave (spec D571): the guards chunk 16 relies on, built on its own branch `v0.5.1-guards`, gated at wave-gate depth for the suites it touches, merged on the owner's word (G3) before wave 4's branch is cut |
| 4 | 16, 17, 18 | wave 3; chunk 24 | merged |
| 5 | 21, 23 (19 dropped) | wave 4 | merged — two chunks: chunk 19 stopped at G4 and was dropped (spec D572) after the wave's preflight ran, so no chunk moves in; 22a needs chunk 21, of this wave |
| 6 | 22b (22a dropped) | wave 5; G4 | merged — one chunk: the owner dropped 22a (spec D575, D576); the architecture document is written from the code as it stands; v0.5.1's last chunk |

```
1 ─────────────────────────────▶ 23
2 ──▶ 10
3 ──▶ 7 ─┬─▶ 8
4        └─▶ 9
5 ──▶ 11 ─┬─▶ 13 ──▶ 17 ──┐
6         ├─▶ 14 ──▶ 16   │
          └─▶ 21 ─────────┴─▶ 22b
12 ──▶ 15 ──▶ 18
24 (before wave 4) ──▶ 16
19, 20: dropped (spec D572); 22a: dropped (spec D576)
```

Chunks placed later than their earliest wave to fill thin waves:
9 (by file: `internal/view/view.go` with chunk 7), 21 and 23 (wave 5).
In-wave edge: 7 → 8 (wave 2; the interface is chunk 7's text
functions, named in chunk 7); a chain of two chunks.

## Workflow deltas

- **κ = 2** (the owner's standing setting).
- **Branches and worktrees:** waves `v0.5.1-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.5.1-w<n>`, cut from `main`; chunks
  `v0.5.1-c<id>-<slug>` in `/home/bastien/work/arch_gm-wt/v0.5.1-c<id>-<slug>`;
  the release gate `v0.5.1-rg`. Never the main checkout. Nobody pushes
  (G3).
- **Shared lists:** `Makefile`'s targets; `internal/sim/state.go`'s
  `Game` field list and `build`; `internal/sim/tick.go`'s phase calls;
  `internal/sim/encode.go` and `internal/sim/decode.go` (each section's
  body made a delegation; the order of `optionalSections` never
  changes); `internal/sim/sim_test.go` and `internal/sim/export_test.go`;
  `quality-baseline.json` (moved only by chunk 1 and the wave gates);
  the generated files (regenerated with `make generate` at each merge,
  never merged by hand); `docs/quality.md`.
- **Chunk checks,** beyond the model's: `make check-env`; `make lint` or
  its half; `go test` on the packages touched, and always
  `./internal/sim ./internal/save`; the golden replays in check mode
  (`go test ./internal/save -run '^TestGolden$'`), with chunk 2's
  snapshot sweep once it has merged; `make generate` then `git diff
  --exit-code`; `make quality-chunk BASE=v0.5.1-w<n>`; `doc-ids lint
  spec` and `doc-get lint plan` when `specs/` is touched; a `web/`
  change: `npm --prefix web run lint`, its unit tests and the E2E specs
  of the screens it touches (`make e2e E2E_SPEC=<spec>`); a chunk that
  touches `internal/sim`, `internal/flow` or `internal/ledger`: `make
  bench` on `first-server` against M0, best of three.
- **Wave gate** (spec D568): `make lint`; the Go tests once, inside
  `make quality QUALITY_ALLOW="go.shape.methods_per_type
  go.shape.fields_per_struct"` against the committed baseline (`go
  test -cover ./...`: the golden replays and chunk 2's snapshot sweep
  run in it, and a failed test fails it); `make test-race` (the race
  detector on the packages that start goroutines: `internal/cli`,
  `httpapi`, `live`, `stream`); `make test-web`; `make e2e`; `make
  generate` and `git diff --exit-code`; M1 (one run), M2; then the
  baseline moved to the gate's figures when one improved (`make
  quality-baseline`, said in the wave log: an improvement, not a
  regression, needs no decision); `doc-ids lint spec`; then the
  documentalist sync, after the tests. No `make test` and no separate
  golden step. While the rework splits `sim.Game` (MS §12, §15), the
  two figures QUALITY_ALLOW names may be worse than the baseline:
  they print as "worse, allowed" and do not fail; the driver records
  them and their offenders in the wave log, and the baseline is never
  moved for them (a move at that gate keeps their committed values).
  QUALITY_ALLOW covers only those two figures: any other figure worse
  than the baseline still fails the gate.
- **The sweep** (`make whole-game`): at the release gate only.
- **Performance figures** on the reference machine, processor and
  versions recorded; a virtual machine's figure never gates.
- **Escalation:** a chunk owner who finds the move would change a
  golden byte, a report or a schema stops and reports; nothing is
  re-recorded to make a refactor pass.

## Measurements and hand checks

| Measurement or check | Who runs it | Records |
|---|---|---|
| M0. `make bench` on `main` before wave 1, best of three: every bench scenario's mean tick and the Go benchmarks (`BenchmarkTickCaps` among them) | the driver, at wave 1's start | figures, machine |
| M1. `make bench` against M0: each mean within 5 % (MS §4, item 8) | every wave gate: one run, best of three only when a mean is past 5 %; the release gate: best of three | figures, machine |
| M2. The eight committed scenarios' `validation.json` unchanged (`make check-reports`, chunk 2) | every wave gate from wave 1; the release gate | pass, or the diff |
| M3. The size figures of MS §12 against their values at chunk 1; the game object's excess methods (MS §15, item 11) | the release gate | figures |
| M4. The architecture document against the merged code: each statement checked (an independent `reviewer` or `codebase-explorer` pass, not chunk 22b's owner) | the release gate | statements checked, any false one and its fix |

## Chunks

### Chunk 1 — Coding rules: the section, the checks, the baseline moved

Status: merged (w1, 871233f)
Record: 7a3000e; as planned. Baseline at v0.5.0's figures with the shape figures (go methods_per_type 688, file_lines 6619; web file_lines 6378); `node --test tools/quality/` joins `make test-web`.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: §2 (the dependency test), §8 (MS §17)

- Goal: the project's coding rules in `CLAUDE.md` and their checked
  figures in `make quality`, the baseline moved to v0.5.0's figures.
- Scope: in: MS §12's section text copied into `CLAUDE.md` as
  approved; a Go shape checker (stdlib `go/ast`, no new dependency)
  reporting each offender and the total excess over each limit:
  function lines, nesting, file lines, methods per type, fields per
  struct; a dependency-direction test listing the allowed imports
  between `internal/` packages (MS §12; `registry` → `customers` its
  one known offender); ESLint's `max-lines`, `max-lines-per-function`
  and `max-depth` in the quality config, counted the same way; the
  figures joining `quality-report.json` and `report.mjs compare`; the
  baseline recorded on the chunk's start (main at v0.5.0) with the new
  figures. Out: fixing any offender.
- Creates: `tools/quality/shape/main.go`, `tools/quality/shape/shape_test.go`,
  `internal/deps_test.go`.
- Changes: `CLAUDE.md`, `tools/quality/quality.sh`,
  `tools/quality/report.mjs`, `web/eslint.quality.config.js`,
  `quality-baseline.json`.
- Shared: `Makefile`, `docs/quality.md`.
- Interfaces: the report's `figures` and `compare` —
  `tools/quality/report.mjs`.
- Spec sections: [MS §12](master-spec.md#12-coding-rules),
  [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked)
  item 7.
- Atoms: `specification_package_dependencies` (the test checks it).
- Done when: `make quality` prints each new figure and its offenders;
  a figure worse than the baseline fails the gate (tested on a fixture);
  splitting an offending function in the fixture lowers its figure; the
  dependency test passes on `main` and fails on a fixture import of
  `sim` from `httpapi`; the baseline holds v0.5.0's figures.
- Verification: chunk checks; `make quality` in full once.

### Chunk 2 — Guards: the snapshot sweep, the same-tick order, the reports' check, the determinism rules

Status: merged (w1, 029cd69)
Record: 1405652; `registry` and `scenario` joined the simulation set (MS §4 item 6 named no set; confirm at the sync) and `NO_RACE_PKGS`; `TestGolden` ~40 s with the sweep.
Wave: 1
Owner: senior
Depends on: G1
Architecture capture: none
Architecture doc: §6 (MS §17)

- Goal: make "behaviour unchanged" checkable where the golden replays
  are blind (MS §4, items 2, 3, 4, 6).
- Scope: in: in `TestGolden`, each case also restored from a snapshot
  at its middle daily checkpoint and run to its end, the same save and
  hash required; a table test of the queue's order on crafted same-tick
  collisions (a box's completion with a hardware instant; an event, its
  announcement and an offer's push; the contract step with the daily
  batch), written against today's code so it pins today's order; `make
  check-reports`: each `scenarios/*/` validated into a scratch
  directory and its `validation.json` compared with the committed one;
  `registry` and `scenario` added to the determinism rules' sets. Out:
  fuzz targets.
- Creates: `internal/sim/queue_order_test.go`, `tools/check-reports.sh`.
- Changes: `internal/save/golden_test.go`, `internal/detmath/rules_test.go`.
- Shared: `Makefile`, `docs/quality.md`.
- Interfaces: snapshot capture and restore — `internal/session/snapshot.go`;
  the queue — `internal/sim/queue.go`.
- Spec sections: [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked)
  items 2, 3, 4, 6; [MS §14](master-spec.md#14-existing-code-at-risk).
- Atoms: `rule_daily_state_checkpoints`, `specification_determinism_rules_test`.
- Revisions: `specification_determinism_rules_test`: `registry` and
  `scenario` in its sets.
- Done when: the sweep passes on all golden cases and fails when one
  section's decode is deliberately broken (shown once, not committed);
  the same-tick test passes and fails if two entries' ranks are
  swapped; `make check-reports` passes on `main` and names the
  scenario whose report differs; `registry` and `scenario` pass the
  rules (or each violation is reported, not fixed silently).
- Verification: chunk checks; the golden test's duration recorded
  (the sweep must stay within a minute more).
- Split rule: none expected; if the sweep's cost is over a minute, it
  runs the middle checkpoint of each case only in `-short` mode.

### Chunk 3 — A panic ends its game, not the server; a Boolean in the view

Status: merged (w1, 297845f)
Record: 83a9f6f; the every-type test spread per package (registry, view, sim) over one list, `registry.Types()`; Boolean cases also added in `sim/location.go` (encode and decode) and `cli/catalog.go` (untested); `store.go` unchanged.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none

- Goal: fix ISS-009 and ISS-008 (MS §6).
- Scope: in: `recover` in a live game's loop, shaped so no schema, API
  document or status value changes (spec D564): the game is held by
  the driver as failed (a `live.ErrFailed` sentinel, not a status), its
  observers closed, nothing written after the panic (its save,
  snapshot and live log stay as last written), the panic and its stack
  logged with the game's id and tick; it leaves the games listing;
  every request on it, the one that was running included, answers an
  error wrapping `live.ErrFailed`, which `writeError`'s default branch
  already gives as `500 internal_error`, logged; `DELETE` still removes
  it and its files; on a restart its save is reloaded as today
  (`rule_server_reloads_unfinished_games` unchanged, spec D565). In
  each validator parallel run, a recovered panic is that run's
  existing `engine_error` finding at its stage, the panic's message in
  its text. In `Server.ServeHTTP`, a recovered panic answers the
  existing `500 internal_error`, logged with its stack. A `registry.Boolean`
  case in `paramValue`; one table test passing every `registry.Type`
  through every parameter-type switch (the eleven of the inventory: in
  `registry`, `scenario`, `view`, `cli`, `sim/location.go`), failing
  when a case is missing; each missing Boolean case found added. Out:
  turning invariant panics into errors; the money overflow.
- Creates: `internal/live/recover_test.go`, `internal/httpapi/recover_test.go`,
  `internal/registry/types_test.go`.
- Changes: `internal/live/game.go`, `internal/live/driver.go`,
  `internal/live/store.go`, `internal/validate/validate.go`,
  `internal/validate/ablation.go`, `internal/validate/validate_test.go`,
  `internal/httpapi/server.go`,
  `internal/view/view.go`, `internal/view/view_test.go`,
  `issues/ISS-008_20261215_view_param_value_panics_on_boolean.md`,
  `issues/ISS-009_20261215_panic_in_one_game_stops_the_server.md`.
- Interfaces: `registry.Type` — `internal/registry/params.go`; the
  error codes — `internal/httpapi/server.go` (`writeError`); the
  `engine_error` finding — `internal/validate/ablation.go`.
- Spec sections: [MS §6](master-spec.md#6-robustness-fixes-no-behaviour-change-for-a-game-that-works);
  definition of done items 8, 9.
- Atoms: `rule_server_reloads_unfinished_games`, `req_live_play`,
  `api_http_server`, `entity_state_document`,
  `entity_parameter_specification`, `module_view`.
- Done when: a live-driver test with an injected panicking game keeps
  the server and another game running; the failed game is out of the
  listing, a request on it (the panicking one included) answers
  `500 internal_error` without hanging, `DELETE` removes it and its
  files, and a new driver on the same data reloads its save; a
  validator run that panics gives an `engine_error` finding; a handler
  that panics answers `500 internal_error`; `make generate` leaves
  every schema and `types.gen.ts` unchanged; a Boolean objective
  parameter passes through the state view; the every-type test passes;
  both issues closed with the commit named.
- Verification: chunk checks; `go test -race ./internal/live`.

### Chunk 4 — BEHAVIOUR FIX: the alerts listing reads in the request's view

Status: merged (w1, 364c233)
Record: dc09a35; behaviour change ISS-006: no existing expected output changed (no golden, schema or fixture held an unreachable box's value).
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none

- Goal: fix ISS-006 (MS §5). **The one chunk of v0.5.1 that changes
  behaviour;** placed first so every later chunk is checked against
  outputs that already hold it.
- Scope: in: `Alerts` looks each rule's observable up in the request's
  view and reads its value there, no value when the name is not in
  that view; conditions still parsed as today; a test with a site box
  out of reach; the outputs that hold an alerts listing regenerated
  (tests' expected documents; any golden or fixture), each named in the
  commit message under "behaviour change: ISS-006". Out: anything else
  in the alerts listing.
- Creates: `internal/httpapi/alerts_test.go`.
- Changes: `internal/httpapi/documents.go`,
  `issues/ISS-006_20261215_alerts_listing_reads_omniscient_values.md`.
- Interfaces: `session.Observables`, `session.Read` —
  `internal/session/observe.go`; `view.Player` — `internal/view/view.go`.
- Spec sections: [MS §5](master-spec.md#5-the-behaviour-fix-the-alerts-listing-reads-in-the-requests-view);
  definition of done item 7.
- Atoms: `rule_player_reaches_site_box`, `rule_hardware_health_sensor`,
  `rule_two_views`, `rule_alerts_listing_fields`.
- Done when: with a site box out of reach, the player's listing has no
  `observed` for its cpu rule and the omniscient listing has it; every
  regenerated output is named in the commit; the golden replays are
  otherwise byte-identical; ISS-006 closed.
- Verification: chunk checks; the alerts E2E spec
  (`make e2e E2E_SPEC=alerts`).

### Chunk 5 — One route per action

Status: merged (w1, 0312b35)
Record: aaffcee; also `internal/sim/durability.go` (`policyActionReachable`) and `queue_order_test.go`; sub-capabilities inside a route (trip, policy run, restore, array, recovery-excluded) stay assertions.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: §5 (MS §17)

- Goal: decide an action's route once (MS §8).
- Scope: in: `registry.Route` (box, offer, policy, hardware) and
  `registry.RouteOf(Action)`, from today's precedence in `sim.Queue`
  (offer, policy, hardware, box); a test that every registered action
  has a route; `sim.queuedAction` a tagged union (`route`, `target`,
  `targetKind` for hardware, the alert's fields), the simulation's own
  alert route beside the registry's four; `apply`, `Queue` and the
  other readers of the flags switching on it; `avail.List` and the
  scenario's answer check using `RouteOf` in place of their predicates,
  the listing's order untouched. Out: the capability checks
  (`RefusingAction`, `ModelAction`) that are not routing.
- Creates: `internal/registry/route.go`, `internal/registry/route_test.go`.
- Changes: `internal/sim/boxes.go`, `internal/sim/alerts.go`,
  `internal/sim/location.go`, `internal/sim/orders.go`,
  `internal/avail/avail.go`, `internal/scenario/semantics.go`.
- Shared: `internal/sim/state.go`.
- Interfaces: `registry.Action` and its capability interfaces —
  `internal/registry/engine.go`.
- Spec sections: [MS §8](master-spec.md#8-one-route-per-action);
  definition of done item 2.
- Atoms: `module_availability`, `rule_listing_target_kind`,
  `api_registry_entry_interfaces`.
- Done when: no type assertion deciding a route remains outside
  `RouteOf`; no Boolean route flag remains on `queuedAction`; the
  listings' and the stream's bytes unchanged.
- Verification: chunk checks.

### Chunk 6 — One JSON-Schema builder

Status: merged (w1, 918dc62)
Record: aed4c25; stopped once on `module_save`'s import rule, settled by D566, D567 (plan v4); resumed from WIP 4860216 by a fresh owner.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: §2 (MS §17)

- Goal: one schema builder for the five generators (MS §10).
- Scope: in: `internal/jsonschema` with the ordered object, `describe`,
  the reflection walker (`schemaOf`, `closedObject`, `addFields`) and
  the field-driven closed object, with options for each difference the
  copies have today (an empty `required` as `[]` or `null`; fields
  marked `-` skipped; an optional-fields map; extra keys before or
  after `additionalProperties`); the notice kinds' alternatives built
  from a list of a neutral `jsonschema.Alternative` (a name and its
  `Fields`, `Optional`, `Variant`), which owns no domain type (spec
  D567): `view.NoticeKind` stays `view`'s own struct, no alias, and one
  function in `view`, `NoticeAlternatives() []jsonschema.Alternative`,
  converts `view.NoticeKinds` for `httpapi` and `stream`; the five
  generators keeping only their documents. `jsonschema` imports only
  the standard library; `save` may import it (spec D566): the rule of
  `module_save` and `TestImportsOnlyVersionAndStandardLibrary` widened
  to "version, jsonschema and the standard library". Out: changing any
  schema.
- Revisions: `module_internal_packages`: `jsonschema` in its list;
  `module_save` and `entity_snapshot_file`: `save` imports `version`,
  `jsonschema` (a leaf, standard library only) and the standard
  library; `specification_package_dependencies`: `jsonschema` a leaf
  that `save`, `scenario`, `validate`, `view`, `httpapi` and `stream`
  may import.
- Creates: `internal/jsonschema/jsonschema.go`,
  `internal/jsonschema/jsonschema_test.go`.
- Changes: `internal/httpapi/schema.go`, `internal/stream/schema.go`,
  `internal/scenario/schema.go`, `internal/validate/schema.go`,
  `internal/save/document.go`, `internal/save/document_test.go`,
  `internal/view/notices.go`, `internal/deps_test.go`.
- Interfaces: `view.NoticeKinds` — `internal/view/notices.go`.
- Spec sections: [MS §10](master-spec.md#10-one-implementation-each);
  definition of done item 5.
- Atoms: `module_save`, `entity_snapshot_file`,
  `specification_package_dependencies`, `module_internal_packages`.
- Done when: the five copies of the ordered object and the two walkers
  are gone; `make generate` leaves every `schema/*.schema.json`
  byte-identical.
- Verification: chunk checks.

### Chunk 7 — One text per value; one time package

Status: merged (w2, fc10894)
Wave: 2
Owner: builder
Depends on: chunk 3
Architecture capture: none
Architecture doc: §2 (MS §17)

- Goal: canonical value texts and time once each (MS §10).
- Scope: in: in `registry`, exported `MoneyText`, `DurationText`,
  `InstantText`, `DecimalText` (the canonical forms, today
  `scenario/values.go`'s); `scenario` and `view` using them
  (`exactMoney`, `duration`, the instant layouts gone); a new package
  `internal/calendar` (seconds per minute, hour, day, year; `MaxTicks`'s
  day count; `Instant(start, tick)`, `Tick(start, instant)`,
  `NextMidnight`), added to the determinism rules' simulation set; the
  constants and conversions of `cli`, `validate`, `hardware`, `ledger`,
  `sim/clock.go`, `customers`, `session`, `live`, `httpapi`, `stream`
  replaced; the daily-checkpoint stride written once and used by
  `cli/author.go` and `live/game.go`. Out: `sim/notices.go`'s texts
  (chunk 8); texts that differ on purpose (`hwDuration`,
  `durationText`), each left with a comment saying why.
- Creates: `internal/calendar/calendar.go`,
  `internal/calendar/calendar_test.go`, `internal/registry/text.go`,
  `internal/registry/text_test.go`.
- Changes: `internal/scenario/values.go`, `internal/view/view.go`,
  `internal/sim/clock.go`, `internal/cli/bench.go`,
  `internal/cli/author.go`, `internal/cli/author_run.go`,
  `internal/validate/ablation.go`, `internal/validate/report.go`,
  `internal/validate/durability.go`, `internal/hardware/clock.go`,
  `internal/ledger/storage.go`, `internal/ledger/billing.go`,
  `internal/live/game.go`, `internal/live/pacing.go`,
  `internal/httpapi/documents.go`, `internal/avail/avail.go`,
  `internal/detmath/rules_test.go`.
- Interfaces: `money.Amount` — `internal/money/money.go`.
- Spec sections: [MS §10](master-spec.md#10-one-implementation-each);
  definition of done item 5.
- Atoms: `rule_daily_state_checkpoints`, `module_internal_packages`,
  `specification_determinism_rules_test`, `entity_scenario` and
  `module_simulation` (wording).
- Revisions: `module_internal_packages`: `calendar` in its list;
  `specification_determinism_rules_test`: `calendar` in the simulation
  set; `entity_scenario`: `values.go` keeps the value syntaxes' reading,
  their canonical texts now `registry/text.go`'s (`MoneyText`,
  `DurationText`, `InstantText`, `DecimalText`); `module_simulation`:
  `MaxTicks`'s day count and the seconds per minute and day come from
  `calendar`, `clock.go` keeping the game's clock on them; `calendar`
  in `sim`'s imports.
- Done when: each canonical text has one implementation; each time
  constant one definition; the stride one; goldens, reports and
  generated files unchanged.
- Verification: chunk checks.
- Split rule: if over the threshold, 7a the texts, 7b the time package
  and the stride.

Record: dd17d88 and a27c4a2 (`calendar` in `deps_test.go`'s allowed
imports), merged fc10894; not split. Beyond the plan: `ParseInstant` in
`registry/text.go` (the instant layout once), `content.decimalText`
folded into `DecimalText`, `calendar` in `Makefile`'s `NO_RACE_PKGS`;
the other callers listed in the wave log. No deviation from the spec.

### Chunk 8 — Notice kinds declared once

Status: merged (w2, 65e44d3)
Wave: 2
Owner: builder
Depends on: chunk 7
Architecture capture: none
Architecture doc: §7 (MS §17)

- Goal: each notice kind declared once (MS §10), typed (MS §9).
- Scope: in: `sim.NoticeKind`, a named string type, its constants the
  existing names; the registry's notice-kind entries carrying their
  fields; `view`'s field lists derived from the registry set
  (`view.NoticeKind` stays `view`'s own struct and
  `view.NoticeAlternatives` keeps converting it for the schemas, chunk
  6, spec D567); a test
  that the simulation's constants and the registry's names are the same
  set; `sim/notices.go`'s money and instant texts replaced by chunk 7's
  `registry.MoneyText` and `registry.InstantText`. Out: the UI's lists.
- Creates: none.
- Changes: `internal/sim/notices.go`, `internal/content/notice_kinds.go`,
  `internal/view/notices.go`, `internal/registry/registry.go`,
  `internal/sim/restore.go`.
- Interfaces: `registry.MoneyText`, `registry.InstantText` — chunk 7.
- Spec sections: [MS §9](master-spec.md#9-kinds-enums-and-names),
  [MS §10](master-spec.md#10-one-implementation-each).
- Atoms: `rule_notice_kinds` (behaviour unchanged), `entity_notice`,
  `module_view`, `api_registry_entry_interfaces`.
- Revisions: `entity_notice`: `Notice` has `Kind NoticeKind`, the
  constants are `NoticeKind`s and `NoticeKinds` is a `[]NoticeKind`;
  `module_view`: the notice kinds' fields are declared on the
  registry's notice-kind entries (`content/notice_kinds.go`),
  `view/notices.go` deriving its field lists from the registry set;
  `api_registry_entry_interfaces`: NoticeKind entries carry their
  fields, as data, and still no method; LedgerEntryKind carries no
  method. That atom is STABLE: the rewording goes to the owner's
  review.
- Done when: adding a notice kind touches its declaration and the
  simulation's constant only; the stream and the schemas unchanged.
- Verification: chunk checks.

Record: 0fd2ba3 and 8331ffa (the entries split by version, under the
function limit), merged 65e44d3. Beyond the plan: `httpapi.Schema`
and `stream.Schema` take the `*registry.Set` (the field lists reach
them only through it); `view.NoticeKinds` replaced by
`view.NoticeKindsOf(set)`; boundary conversions in
`session/snapshot.go`, `stream/journal.go`, `httpapi/routes.go`. The
entries need no method: `api_registry_entry_interfaces`'s Revision
holds as written.

### Chunk 9 — Closed vocabularies typed; object storage by its profile

Status: merged (w3, 777751b6)
Wave: 3
Owner: builder
Depends on: chunk 7
Architecture capture: none
Architecture doc: §7 (MS §17)

- Goal: MS §9's closed vocabularies as named types.
- Scope: in: restore modes and phases, run outcomes, copy test states,
  transfer phases, recovery kinds, failure kinds, ledger entry kinds
  (`ledger.EntryKind`, a named string type), and any other closed
  vocabulary internal to the engine compared as a string in `sim`,
  `ledger` or `view`, each a named type keeping its values; object
  storage recognised by its component's profile in
  `sim/observables.go` and `view/lanes.go` where every object-storage
  component has no processor (checked against `content` first; if not,
  the comparison stays and the chunk reports it). Out: registry names
  (part, component, site, event, effect, objective kinds); queue
  entries (chunk 10); notice kinds (chunk 8).
- Creates: none.
- Changes: `internal/sim/restore.go`, `internal/sim/transfers.go`,
  `internal/sim/recovery.go`, `internal/sim/validator_reads.go`,
  `internal/sim/observables.go`, `internal/ledger/journal.go`,
  `internal/ledger/hardware.go`, `internal/view/lanes.go`,
  `internal/view/view.go`.
- Interfaces: `registry.Profile` — `internal/registry/engine.go`.
- Spec sections: [MS §9](master-spec.md#9-kinds-enums-and-names);
  definition of done item 4.
- Atoms: `entity_ledger_entry`.
- Revisions: `entity_ledger_entry`: its "string constants equal to
  their registry names" reworded to name `EntryKind` (the constants
  are `EntryKind`s, equal to their registry names); meaning
  unchanged; the wave sync checks its status.
- Done when: each vocabulary named is a type with constants and no
  bare literal of it is compared outside its declaration; the wire,
  saves and reports unchanged.
- Verification: chunk checks.
Record: 777751b6, merged 98baf894. Created `internal/sim/vocab.go` (the plan said none); also typed `brokenPhase`, `lineKind`, `sim.FailureEffect`; object storage by `prof.CPU` via `Game.BoxProfile`, no comparison left; the `reason*` strings left untyped (mixed with registry strings). Wave log, wave 3.

### Chunk 10 — Queue entry kinds made explicit

Status: merged (w2, 6ced88c)
Wave: 2
Owner: senior
Depends on: chunk 2
Architecture capture: none
Architecture doc: §4 (MS §17)

- Goal: MS §7.3: the queue's kinds explicit, ranked within each class.
- Scope: in: an entry `kind` ranked inside its class replacing the
  sequence offsets (`seqContract`, `hardwareSeq`, an offer's push past
  the events) and the `announce`/`offerPush` flags; the hardware ranks
  typed; the order reproduced exactly (class, then rank, then sequence,
  then generation, announcements first). Out: anything that moves an
  entry's position.
- Creates: none.
- Changes: `internal/sim/queue.go`, `internal/sim/hardware.go`,
  `internal/sim/accounts.go`, `internal/sim/effects.go`.
- Shared: `internal/sim/tick.go`.
- Interfaces: the same-tick test — chunk 2.
- Spec sections: [MS §7.3](master-spec.md#73-queue-entries).
- Atoms: `module_simulation` (the queue's order),
  `rule_tick_processing_order` (order unchanged),
  `specification_hardware_instants_queue`,
  `specification_contract_renewal_step`,
  `specification_daily_batch_queue_entry` (order unchanged).
- Revisions: `module_simulation`'s queue paragraph,
  `specification_hardware_instants_queue` and
  `specification_contract_renewal_step` stop describing the order as
  sequence offsets ("-1 for the contract step", "the number of boxes
  plus its kind's rank"): an entry has a kind ranked within its class,
  and the order is class, then rank within the class, then sequence,
  then generation, announcements first; no offset encodes a kind.
- Done when: no entry kind is encoded in a sequence number; chunk 2's
  same-tick test and the golden replays pass unchanged.
- Verification: chunk checks.

Record: 75906c6, merged 6ced88c. Beyond the Changes line, one entry
literal each in `location.go`, `orders.go`, `power.go`, `rebuild.go`,
`tickets.go`, `push.go`. The ranks now live in `queue.go`'s
`entryKinds`; `hardware.go`'s table keeps its rows in rank order, keyed
by entry kind (for `specification_hardware_instants_queue`'s Revision).

### Chunk 11 — The game's fields grouped into embedded subsystems

Status: merged (w2, 3f2cdf7)
Wave: 2
Owner: builder
Depends on: chunk 5
Architecture capture: none
Architecture doc: §3 (MS §17)

- Goal: MS §7.2 step 2: every subsystem's fields in its own struct,
  embedded in `Game`, nothing else changed.
- Scope: in: the seven structs of MS §7.1 (`fleet`, `siteHardware`,
  `durability`, `market`, `books`, `flowPlan`, `monitoring`; names checked
  against the lexicon), each field moved as MS §7.1's table assigns it;
  composite literals that named a promoted field turned into
  assignments. Out: moving any method.
- Creates: `internal/sim/subsystems.go`.
- Changes: none beyond the shared list.
- Shared: `internal/sim/state.go`.
- Interfaces: none.
- Spec sections: [MS §7.1](master-spec.md#71-the-subsystems),
  [MS §7.2](master-spec.md#72-the-order-of-extraction).
- Atoms: none expected.
- Done when: `Game`'s own fields are the coordinator's of MS §7.1; no
  other file changed except composite literals; everything passes.
- Verification: chunk checks.

Record: 5cace1f, merged 3f2cdf7. No composite literal needed a change;
the fields where MS §7.1's table is ambiguous are listed in the wave
log (chunk 11's entry).

### Chunk 12 — The UI's copies

Status: merged (w2, 4b55dbb)
Wave: 2
Owner: builder
Depends on: G1
Architecture capture: none

- Goal: MS §11's copies gone.
- Scope: in: one helper each for seconds into days, hours and minutes;
  a site's label (on `hardware.ts`'s `siteOf`); a box's label and its
  lookup by id (a map built once per state, not `boxes.find`);
  acknowledging an alert, and the "acknowledged" test; every copy
  replaced. Out: `durability.ts`'s split (chunk 15).
- Creates: `web/src/time.ts`, `web/src/boxes.ts`, `web/src/acknowledge.ts`,
  `web/tests/helpers.test.ts`.
- Changes: `web/src/durability.ts`, `web/src/format.ts`,
  `web/src/notices.ts`, `web/src/condition.ts`, `web/src/lanes.ts`,
  `web/src/suppliers.ts`, `web/src/partRow.ts`, `web/src/stores/game.ts`,
  `web/src/components/AlertStrip.vue`, `web/src/components/SpeedControl.vue`,
  `web/src/components/DialogAlerts.vue`, `web/src/components/ResizeDialog.vue`,
  `web/src/components/RestoreDialog.vue`, `web/src/components/RuleForm.vue`,
  `web/src/components/SupplierCard.vue`, `web/src/components/Rail.vue`,
  `web/src/components/rail/AlertsTab.vue`, `web/src/components/rail/BoxTab.vue`,
  `web/src/components/rail/ShopSection.vue`, `web/src/components/rail/RepairForm.vue`,
  `web/src/components/rail/BackupsPart.vue`, `web/src/components/rail/CostsTab.vue`,
  `web/src/views/GameView.vue`.
- Interfaces: `siteOf` — `web/src/hardware.ts`; `api.ackAlert` —
  `web/src/api/client.ts`.
- Spec sections: [MS §11](master-spec.md#11-the-ui); definition of
  done item 6.
- Atoms: `rule_ui_holds_no_rule`.
- Done when: each copy has one implementation; the UI's unit tests,
  golden streams and the E2E specs of the alerts, sites and box screens
  pass unchanged.
- Verification: chunk checks; `make e2e` for `alerts`, `sites`,
  `box-v05`.
- Split rule: 12a the time and label helpers, 12b acknowledgement and
  box lookup.

Record: a33aca8, merged 4b55dbb; not split. Beyond the listed files:
`web/src/lostAck.ts` folded into `acknowledge.ts` (an import cycle
otherwise), `BackupPolicyDialog.vue`, `PolicyRow.vue`, `SiteTab.vue`
import the shared helpers; `MapView.vue`'s acknowledged test kept (it
differs slightly). Reported in the chunk's report, wave log.

### Chunk 13 — The books extracted

Status: merged (w3, 2cc1a4d5)
Wave: 3
Owner: builder
Depends on: chunk 11
Architecture capture: none
Architecture doc: §3.5 (MS §17)

- Goal: MS §7.2 step 3 for the books.
- Scope: in: the books' methods moved onto `*books`; the struct made a
  named field; each dependency turned into a port (monthly bills,
  service fees and storage bills stay inputs the coordinator computes);
  the billing batch's entry-kind classification written once (`bill`,
  `batch`); the tests' reads moved. Out: other subsystems.
- Creates: `internal/sim/books.go`.
- Changes: `internal/sim/accounts.go`,
  `internal/sim/batch_test.go`, `internal/sim/invoices_test.go`,
  `internal/sim/money_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: `ledger.Ledger` — `internal/ledger/journal.go`.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split).
- Atoms: none expected.
- Done when: `books` holds no `*Game`; the books' fields are reached
  only through it; everything passes; M1 holds.
- Verification: chunk checks.
Record: 2cc1a4d5, merged 8f71f7fe. The ledger's encode/decode section stays on the coordinator (needs a box-id/`sizeID` port); short of MS §7.1; placed in chunk 17 (17a) by plan v9. Wave log, wave 3.

### Chunk 14 — The boxes extracted

Status: merged (w3, 2f98869e)
Wave: 3
Owner: senior
Depends on: chunk 11
Architecture capture: none
Architecture doc: §3.1 (MS §17)

- Goal: MS §7.2 step 3 for the boxes; a box's change of state
  orchestrated by the coordinator.
- Scope: in: the boxes' methods onto `*fleet`; `Game.changeBox`
  calling the hardware's end of boot, the box's change, the disk's I/O
  drop in today's order (from `boxes.go`'s `change`); `complete` and
  `oom` likewise; every read of a box's site through one accessor
  (MS §13); the tests' reads moved. Out: the hardware's and
  durability's own methods.
- Creates: `internal/sim/fleet.go`.
- Changes: `internal/sim/boxes.go`, `internal/sim/calls.go`,
  `internal/sim/layout_index.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: `registry.Profile` — `internal/registry/engine.go`.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split),
  [MS §13](master-spec.md#13-seams-kept-for-v052-to-v054).
- Atoms: none expected.
- Done when: `fleet` holds no `*Game`; a box's site is read in one
  place; everything passes; M1 holds.
- Verification: chunk checks.
Record: 2f98869e, merged bae425e5. `place(i)` on `siteHardware`; `dropIO` after the box's whole change (no read in between). Wave log, wave 3.

### Chunk 15 — `durability.ts` split

Status: merged (w3, 39a6d73f)
Wave: 3
Owner: builder
Depends on: chunk 12
Architecture capture: none

- Goal: MS §11: `durability.ts` split along its concerns.
- Scope: in: words and formatting, the policy editor's choices and
  draft, the estimate, restores, copies and carried media, requests,
  each its own module under `web/src/durability/`; `durability.ts`
  kept as the store slice and its re-exports, or removed with its
  importers updated. Out: behaviour; the policy editor's client-side
  defaults (a spec question, MS §2).
- Creates: `web/src/durability/words.ts`, `web/src/durability/editor.ts`,
  `web/src/durability/estimate.ts`, `web/src/durability/restores.ts`,
  `web/src/durability/requests.ts`.
- Changes: `web/src/durability.ts`, `web/src/components/BackupPolicyDialog.vue`,
  `web/src/components/PolicyEstimate.vue`, `web/src/components/RestoreDialog.vue`,
  `web/src/components/rail/BackupsPart.vue`, `web/src/components/rail/BackupTables.vue`,
  `web/src/components/rail/PolicyRow.vue`.
- Interfaces: the game store's durability slice — `web/src/stores/game.ts`.
- Spec sections: [MS §11](master-spec.md#11-the-ui).
- Atoms: `rule_ui_holds_no_rule`,
  `specification_ui_v05_durability_slices` (REVIEW).
- Revisions: `specification_ui_v05_durability_slices`: its interface
  line names `web/src/durability.ts` as "the selectors"; the sync
  updates that path to the module that holds them after the split.
- Done when: no module over 600 lines; the policy editor, restore
  dialog and backups unit tests and the `policies`, `policy-marks`,
  `restores` E2E specs pass unchanged.
- Verification: chunk checks; `make e2e` for `policies`, `policy-marks`,
  `restores`.
Record: 39a6d73f, merged 3a5c72f8. Four importers outside Changes repointed; `durability.ts` file coverage 94.63 → 92.53. Wave log, wave 3.

### Chunk 16 — The site hardware extracted

Status: merged (w4, da07bcf4)
Record: merge cf159a6b. No spec or design deviation. `runs`,
`reachedByCallers` and `PlayerReaches` each split in two (the game
checks durability first, then asks the hardware; pure reads); the
player's on-site-or-wait branch moved into `siteHardware.awaitArrival`.
`siteHardware` has 132 methods (+92 over the soft limit; ratchet
passes, `Game` 666 → 566), raised in the wave log for the owner.
Wave: 4
Owner: senior
Depends on: chunk 14, chunk 24
Architecture capture: none
Architecture doc: §3.2 (MS §17)

- Goal: MS §7.2 step 3 for the site hardware.
- Scope: in: the hardware's methods onto `*siteHardware` (absent
  without a hardware block, as today); the hardware kinds' table's
  functions taking ports instead of `*Game` (kept a table, MS §13); its
  ports to the boxes (`runs`, the box's change) and the books (orders,
  fees), the random streams and the outbox handed in; the tests' reads
  moved. Out: durability's reads of the hardware (chunk 19 uses the
  ports this chunk exposes).
- Creates: `internal/sim/site_hardware.go`.
- Changes: `internal/sim/hardware.go`, `internal/sim/location.go`,
  `internal/sim/tickets.go`, `internal/sim/orders.go`,
  `internal/sim/power.go`, `internal/sim/shop.go`, `internal/sim/known.go`,
  `internal/sim/rebuild.go`, `internal/sim/reach.go`,
  `internal/sim/hardware_view.go`, `internal/sim/hardware_test.go`,
  `internal/sim/power_test.go`, `internal/sim/reach_test.go`,
  `internal/sim/rebuild_test.go`, `internal/sim/tickets_test.go`,
  `internal/sim/orders_test.go`, `internal/sim/location_test.go`,
  `internal/sim/known_test.go`, `internal/sim/shop_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: `fleet` — chunk 14; `books` — chunk 13.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split),
  [MS §13](master-spec.md#13-seams-kept-for-v052-to-v054).
- Atoms: none expected.
- Done when: `siteHardware` holds no `*Game`; no new switch on a part
  kind's name; everything passes; M1 holds.
- Verification: chunk checks.
- Split rule: 16a the parts, failures, power and reach; 16b location,
  tickets, orders and the shop.

### Chunk 17 — The market extracted

Status: merged (w4, 5336883b, 1d85594a)
Record: merge 6cc876c6 (after 980dad61, chunk 16's conflicts in
`reach.go`, `subsystems.go`, `state.go`, `tick.go`, resolved by renames).
No spec or design deviation. Cross-subsystem methods split into a market
part and a coordinator orchestration, order unchanged; four decoders
split into helpers, same statements in order; files beyond the Changes
line (listed in 5336883b's message). A `push.journeys` accessor
(1d85594a) removes a clone the `g.market.` prefixes pushed over jscpd's
threshold.
Wave: 4
Owner: senior
Depends on: chunk 13
Architecture capture: none
Architecture doc: §3.4 (MS §17)

- Goal: MS §7.2 step 3 for the market.
- Scope: in: the segments', signals', accounts', contracts', offers'
  and pushes' methods onto `*market`; offers' runtime additions
  (objectives, expenses, pushes) handed back to the coordinator in
  today's order; its ports to the flow plan (journeys' outputs), the
  books and the outbox; the tests' reads moved; chunk 13's remainder:
  the ledger's save section (6: the next billing, the meters, the
  journal) written and read by `*books`, handed the fleet (a concrete
  pointer, a cold boundary) for the box count, ids and `sizeID`, its
  body moved unchanged so no save byte changes (MS §7.1). Out: the
  flow plan's own extraction.
- Creates: `internal/sim/market.go`.
- Changes: `internal/sim/segments.go`, `internal/sim/signals.go`,
  `internal/sim/accounts.go`, `internal/sim/offers.go`,
  `internal/sim/push.go`, `internal/sim/push_objective.go`,
  `internal/sim/effects.go`, `internal/sim/continuous.go`,
  `internal/sim/books.go`,
  `internal/sim/segments_test.go`, `internal/sim/signals_test.go`,
  `internal/sim/accounts_test.go`, `internal/sim/offers_test.go`,
  `internal/sim/push_test.go`, `internal/sim/renewal_test.go`,
  `internal/sim/reputation_test.go`, `internal/sim/effects_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: `books` — chunk 13; `fleet` (`ids`, `sizeID`) — chunk 14.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split).
- Atoms: none expected.
- Done when: `market` holds no `*Game`; the ledger's section is encoded
  and decoded by `books`' own methods; everything passes; M1 holds.
- Verification: chunk checks.
- Split rule: 17a segments, signals, accounts and contracts, and the
  ledger's section; 17b offers and pushes.

### Chunk 18 — `BoxTab.vue` split

Status: merged (w4, f59e86cc)
Record: merge 8d8be60e. A seventh file, `web/src/components/rail/box/context.ts`
(the parts' shared state, provided by `BoxTab.vue`). The resize dialog
moved into `BoxResize` and unmounted with the Actions panel on a failed
listing, a behaviour change: put back by a wave fix (wave log).
Wave: 4
Owner: builder
Depends on: chunk 15
Architecture capture: none

- Goal: MS §11: `BoxTab.vue` composed of components along its sections.
- Scope: in: progress, gauges, actions, resize, size/share/history,
  hardware, chart ranges, each its own component under
  `web/src/components/rail/box/`; test hooks keep their names. Out:
  behaviour, the design.
- Creates: `web/src/components/rail/box/BoxProgress.vue`,
  `web/src/components/rail/box/BoxGauges.vue`,
  `web/src/components/rail/box/BoxActions.vue`,
  `web/src/components/rail/box/BoxResize.vue`,
  `web/src/components/rail/box/BoxHistory.vue`,
  `web/src/components/rail/box/BoxHardware.vue`.
- Changes: `web/src/components/rail/BoxTab.vue`, `web/tests/box-tab.test.ts`.
- Interfaces: the game store — `web/src/stores/game.ts`.
- Spec sections: [MS §11](master-spec.md#11-the-ui).
- Atoms: `rule_ui_holds_no_rule`, `ui_game_screen_regions`,
  `specification_ui_v04_screen_slots`.
- Done when: no component over 600 lines; the box-tab unit tests (with
  only their mount points adjusted) and the `box-v05`, `hardware-box`,
  `keyboard-v05` E2E specs pass; the accessibility scans unchanged.
- Verification: chunk checks; `make e2e` for `box-v05`,
  `hardware-box`, `keyboard-v05`.
- Split rule: none; it stays whole over `new>5`: the six components
  are cut from one file (`BoxTab.vue`, 29k tokens), projected peak
  about 209k; halves would both change `BoxTab.vue` and its test, a
  chain for no saving.

### Chunk 19 — Durability extracted, first half: disks, policies, copies

Status: dropped (spec D572: G4 met, durability stays embedded)
Wave: 5
Owner: leader
Depends on: chunks 14, 16
Architecture capture: none
Architecture doc: §3.3 (MS §17)

- Goal: MS §7.2 step 3 for durability's disks, policies and copies;
  durability's port list designed and counted.
- Scope: in: the disks' state and the backups' state merged into
  `durability`; the disk's, the policies' and the copies' methods onto
  it; the full port list (from the boxes, the hardware, the market, the
  books, the outbox) written in the chunk's commit message and the wave
  log, counted against MS §7.2's trigger (more than about fifteen, or a
  cycle: stop and report, G4); the tests' reads moved. Out: transfers,
  restores, recovery and losses (chunk 20).
- Creates: `internal/sim/durability_ports.go`.
- Changes: `internal/sim/durability.go`, `internal/sim/disk.go`,
  `internal/sim/estimate.go`, `internal/sim/durability_view.go`,
  `internal/sim/durability_test.go`, `internal/sim/disk_test.go`,
  `internal/sim/estimate_test.go`, `internal/sim/durability_view_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: `fleet` — chunk 14; `siteHardware` — chunk 16; `books` —
  chunk 13; `market` — chunk 17.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split).
- Atoms: `module_simulation`.
- Revisions: `module_simulation`: its file list gains
  `durability_ports.go`, its subsystems `durability`.
- Done when: the port list is recorded and under the trigger; the
  moved methods take no `*Game`; everything passes; M1 holds.
- Verification: chunk checks.

### Chunk 20 — Durability extracted, second half: transfers, restores, recovery, losses

Status: dropped (spec D572: G4 met, durability stays embedded)
Wave: 6
Owner: senior
Depends on: chunk 19, G4
Architecture capture: none
Architecture doc: §3.3, §3.6 (the slots) (MS §17)

- Goal: MS §7.2 step 3 finished for durability; the flow plan's slots.
- Scope: in: on the game's flow fields (still embedded), the slots
  durability writes through: `transferArrivals(k int, rate float64)`
  and `transferAdmitted(k int) float64` (names fixed here for chunk
  22); transfers, couriers, restores, recovery and losses moved onto
  `durability` through chunk 19's ports and the slots; the struct made
  a named field; the tests' reads moved. Out: the flow plan's own
  extraction (chunk 22).
- Creates: none.
- Changes: `internal/sim/transfers.go`, `internal/sim/couriers.go`,
  `internal/sim/restore.go`, `internal/sim/recovery.go`,
  `internal/sim/losses.go`, `internal/sim/durability_ports.go`,
  `internal/sim/transfers_test.go`, `internal/sim/restore_test.go`,
  `internal/sim/recovery_test.go`, `internal/sim/losses_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: durability's ports — chunk 19.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split),
  [MS §13](master-spec.md#13-seams-kept-for-v052-to-v054).
- Atoms: none expected.
- Done when: durability holds no `*Game` and writes the flow's input
  only through the slots; everything passes, the snapshot sweep among
  it; M1 holds (`BenchmarkTickCapsRestoring` included).
- Verification: chunk checks; `go test -bench TickCapsRestoring ./internal/sim`.
- Split rule: 20a transfers and couriers with the slots; 20b restores,
  recovery and losses.

### Chunk 21 — Monitoring extracted

Status: merged (w5, da573b1d)
Record: f2b8d36b, merge da573b1d. No departure from the spec; `boxes.go`, `validator_reads.go`, `workloads.go` changed beyond the lists (field paths only).
Wave: 5
Owner: builder
Depends on: chunk 11
Architecture capture: none
Architecture doc: §3.7 (MS §17)

- Goal: MS §7.2 step 3 for the observables and alert rules.
- Scope: in: the observables' and alert rules' methods onto `*monitoring`,
  reading the other subsystems through ports the coordinator hands it
  (the game's existing read methods where a subsystem is not yet
  extracted); the tests' reads moved. Out: the observables' list being
  recomputable (v0.5.3).
- Creates: `internal/sim/monitoring.go`.
- Changes: `internal/sim/observables.go`, `internal/sim/alerts.go`,
  `internal/sim/conditions.go`, `internal/sim/alerts_test.go`,
  `internal/sim/conditions_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: the game's read methods — `internal/sim/state.go`; `fleet` —
  chunk 14; `siteHardware` — chunk 16; `market` — chunk 17.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split).
- Atoms: `module_simulation`.
- Revisions: `module_simulation`: its file list gains `monitoring.go`,
  its subsystems `monitoring`.
- Done when: `monitoring` holds no `*Game`; everything passes.
- Verification: chunk checks.

### Chunk 22a — The flow plan extracted; the game trimmed

Chunk 22's two halves, each its own owner and commit: 22a is code, 22b
the release's architecture document. The owner stopped 22a (spec
D575), then dropped it (spec D576): the flow plan stays embedded; 22b
does not wait for it.

Status: dropped (spec D576)
Wave: none (was 6)
Owner: senior
Depends on: chunks 17, 21
Architecture capture: none
Architecture doc: §3, §3.6 (MS §17)

- Goal: MS §7.2's last step, durability left embedded (spec D572);
  definition of done item 1, its embedded-durability form.
- Scope: in: the flow's input and outputs, orders, indexes, back edges,
  gates, workloads and third parties onto `*flowPlan`; its slots
  `transferArrivals(k int, rate float64)` and `transferAdmitted(k int)
  float64`, the only way the embedded durability code
  (`askTransfers`' write of a journey's arrivals, `moveTransfers`'
  read of what was admitted, `internal/sim/transfers.go`) reaches the
  flow's input and outputs (MS §7.1); the per-tick fill of the flow's
  boxes kept apart from the layout (MS §13); `Game` left with the
  coordinator's fields, delegations and durability's embedded struct
  and methods; `internal/sim/subsystems.go` keeps only durability's
  struct. Out: durability's other reads of the flow plan (orders,
  indexes, journeys' paths: v0.5.3's port design); splitting the
  flow's input (v0.5.4); the architecture document (22b).
- Creates: `internal/sim/flow_plan.go`.
- Changes: `internal/sim/gates.go`, `internal/sim/workloads.go`,
  `internal/sim/layout_index.go`, `internal/sim/calls.go`,
  `internal/sim/transfers.go`, `internal/sim/subsystems.go`,
  `internal/sim/gates_test.go`, `internal/sim/workloads_test.go`,
  `internal/sim/layout_index_test.go`, `internal/sim/cycles_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/sim_test.go`.
- Interfaces: `monitoring` — chunk 21; `market` — chunk 17; the slots —
  named in this chunk's scope.
- Spec sections: [MS §7](master-spec.md#7-the-engines-structure-the-game-split),
  [MS §13](master-spec.md#13-seams-kept-for-v052-to-v054);
  definition of done item 1.
- Atoms: `module_simulation`, `module_internal_packages`.
- Revisions: `module_simulation`: its file list and the subsystems.
- Done when: `Game` composes six subsystems with durability embedded
  (spec D572); the embedded durability code touches the flow's input
  and outputs only through the slots; the game object's methods
  counted, durability's apart, in the commit message and the wave log
  (for G5); everything passes; M1 holds
  (`BenchmarkTickCapsRestoring` included).
- Verification: chunk checks.
- Split rule: none; ten listed files, but `transfers.go` and
  `subsystems.go` are small touches (two slot calls, the struct
  moved out), and its projected peak is about 200k.

### Chunk 22b — The architecture document

Status: merged (w6, 54b00465)
Wave: 6
Owner: leader
Depends on: chunks 17, 21 (no longer 22a, spec D575)
Architecture capture: none
Architecture doc: every section (MS §17)

- Goal: MS §17: the short, current-state architecture document,
  `specs/architecture.md`, the standing reference future build plans
  start from.
- Scope: in: the document in MS §17's eight sections, written from the
  code as it stands on the wave branch (wave 5's merge plus main's
  roadmap commits; chunk 22a dropped, spec D575, D576) and from what each
  extraction chunk recorded (its subsystem's owned state and ports, in
  its commit message and the wave log), stated as current state; its
  §3.3 says durability is still embedded in the game, known debt whose
  ports are designed in v0.5.2 (spec D572, D577): what it owns
  (continuous shipping among it), the ports and the cycle chunk 19
  counted (wave log, wave 5), and that it reaches the flow's input and
  outputs directly (no slots exist); its §3.6 says the flow plan is
  still embedded in the game too, the struct `flowPlan` in
  `internal/sim/subsystems.go` beside durability's: what it owns
  (MS §7.1's row) and who reads and writes it, with no claim of an
  extraction or slots; current state only, decisions cited by
  identifier, about 150 to 250 lines; wherever it names a later
  release (MS §13's seams in its §7 among them) it uses the current
  numbering (spec D573, D574, D577: the old v0.5.2 is v0.7.2, v0.5.3
  v0.7.1, v0.5.4 v0.6.1; v0.5.2 now names the engine reorganized, where
  durability's ports and the flow's seams land); it points to `specs/repository-and-build.md` for the
  repository and tooling and to `CLAUDE.md` for the coding rules; each
  statement checked against the code (the owner may use
  `codebase-explorer`), the check's list kept in the wave log. Out:
  code changes (a statement that cannot be made true without one is
  reported, not fixed here); chunk 22a's work (dropped, spec D576).
- Creates: `specs/architecture.md`.
- Changes: `specs/repository-and-build.md` (its pointer to the new
  document made a link, its §1 marked superseded), `specs/README.md`
  (the index's row and the build-plan rule's mention made links).
- Interfaces: the code as it stands on the wave branch —
  `internal/sim/state.go`, `internal/sim/subsystems.go` (durability's
  and the flow plan's embedded structs), `internal/sim/tick.go`,
  `internal/sim/queue.go`, `internal/sim/encode.go`,
  `internal/registry/route.go`, `internal/deps_test.go`; durability's
  port count and cycle — the wave log's wave 5 entry; the release
  numbering — `docs/roadmap.md` "Renumbered after v0.5.1".
- Spec sections: [MS §17](master-spec.md#17-the-architecture-document-owners-ruling),
  [MS §13](master-spec.md#13-seams-kept-for-v052-to-v054);
  definition of done item 12.
- Atoms: `module_internal_packages`, `specification_package_dependencies`.
- Done when: the document has MS §17's sections, each subsystem's
  owned state and ports (durability's as embedded debt, the flow
  plan's as embedded), the tick and
  queue order, the route, the
  extension points; it fits one sitting; the statement-by-statement
  check found none false; `doc-get lint` finds no broken link.
- Verification: chunk checks (link lint); the release gate's M4.

Record: b58ed600, merged 54b00465; 279 lines (242 non-blank); 60
statements checked by an independent pass, none false, five corrected
before the commit (wave log, wave 6); the driver then brought §3.3,
§3.6 and §7 to spec D576, D577 (release numbering, 22a dropped).

### Chunk 23 — The simulation's types reached through `session`

Status: merged (w5, 060e0a6a)
Record: e7231cab, merge 060e0a6a. Departs from the plan: `cli/author.go` also changed; `cli` keeps `sim` in `bench.go` (builds a game) and in `catalog.go` (units, `DiskMetric`) and `replay.go` (`sim.EventLeftOut`), which build none (wave log, wave 5).
Wave: 5
Owner: builder
Depends on: chunk 1
Architecture capture: none
Architecture doc: §2 (MS §17)

- Goal: "`live` sits above `session`" true in the imports
  (MS §12's dependency rule).
- Scope: in: the `sim` types `live` and `cli` use (`StopReason`,
  `AlertChange`, `Notice`, `Stop`, `Severity`, `Condition`,
  `ParseCondition`) re-exported from `session` as aliases; `live` and
  `cli` importing `session` only; the dependency test's allowed list
  narrowed accordingly. Out: `client`'s wire types.
- Creates: `internal/session/types.go`.
- Changes: `internal/live/game.go`, `internal/live/wait.go`,
  `internal/cli/author_run.go`, `internal/deps_test.go`.
- Interfaces: the `sim` types — `internal/sim/notices.go`,
  `internal/sim/conditions.go`, `internal/sim/alerts.go`.
- Spec sections: [MS §12](master-spec.md#12-coding-rules).
- Atoms: `specification_package_dependencies` (unchanged: the imports
  come to match it).
- Done when: `live` imports no `sim`; `cli` imports `sim` only where it
  builds a game (or not at all); everything passes.
- Verification: chunk checks.

### Chunk 24 — Guards tightened: every hardware rank, the sweep's reach, the reports' engine line

Status: merged (v0.5.1-guards, fa4e5857)
Wave: before 4, own branch v0.5.1-guards
Owner: senior
Depends on: wave 3
Architecture capture: none
Architecture doc: §6 (MS §17)

- Goal: close the three gaps found in chunk 2's guards (ISS-010,
  ISS-011, ISS-012) before the extraction chunks of wave 4 move the
  hardware's queue entries and the decoders (spec D571; MS §4 items
  1–4).
- Scope: in: (a) ISS-011: a `TestSameTickOrder` case with an instant of
  every hardware kind (power, ticket, delivery, arrival, rebuild,
  failure) and a box's completion due on one tick, written against
  today's code so it pins today's order; (b) ISS-012: the snapshot
  sweep's reach: at swept ticks (every daily checkpoint, and ticks
  chosen where a box's backlog, a journey's `errE` and the disk's
  `ioBacklog` are non-zero), the state decoded from its snapshot must
  encode to the same bytes as the original state at that tick; the
  middle-checkpoint resume to the end stays; a value no golden case
  holds non-zero at any tick is swept on the restore test's state that
  does (`TestDataAndIOBacklogResumeAcrossASave` and kin), said in
  `docs/quality.md`; the cost bound: `TestGolden` within 20 s of its
  ~40 s today on the reference machine, recorded; (c) ISS-010: the
  reports still compared byte for byte; when a scenario's report
  differs only on its `engine` line, `tools/check-reports.sh` says so
  ("only the engine version differs: the version's commit did not
  rewrite it", MS §4 item 1); `docs/quality.md`'s sweep and reports
  paragraphs; the three issues closed. Out: any engine behaviour; any
  golden replay, save or validation report re-recorded; the release
  gate's version bump itself.
- Creates: none.
- Changes: `internal/sim/queue_order_test.go`,
  `internal/save/golden_test.go`, `tools/check-reports.sh`,
  `docs/quality.md`, `internal/sim/export_test.go` (only if the sweep
  needs a test-only hook into the encoder); only for a value no golden
  case reaches, the restore test that does: `internal/sim/disk_test.go`,
  `internal/sim/push_test.go` or `internal/sim/restore_test.go`;
  `issues/ISS-010_20261215_check_reports_fails_on_engine_bump.md`,
  `issues/ISS-011_20261215_same_tick_test_misses_hardware_ranks.md`,
  `issues/ISS-012_20261215_snapshot_sweep_misses_some_decode_losses.md`.
- Shared: `internal/sim/export_test.go`, `docs/quality.md`.
- Interfaces: snapshot capture and restore — `internal/session/snapshot.go`;
  the queue's kinds and ranks — `internal/sim/queue.go` (`entryKinds`);
  the save sections — `internal/sim/encode.go`, `internal/sim/decode.go`;
  the engine version — `archgm version` (`internal/version/version.go`).
- Spec sections: [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked)
  items 1, 2, 3, 4.
- Atoms: `rule_tick_processing_order`, `specification_hardware_instants_queue`,
  `rule_hardware_instants_order_in_a_tick`, `rule_daily_state_checkpoints`,
  `specification_snapshot_validity`.
- Revisions: none expected.
- Done when: the new same-tick case passes, and fails when the ticket
  and delivery ranks are swapped in `entryKinds` (shown, then
  reverted); the sweep passes on every golden case, and each of the
  three planted losses fails it, one at a time (`b.backlog`, `j.errE`
  in `decode.go`, `g.disk.ioBacklog[i]` in `disk.go`, discarded; shown,
  then reverted); `TestGolden`'s duration recorded within its bound;
  `make check-reports` passes, and with `EngineVersion` moved to 0.5.1
  (shown, then reverted) names every scenario with the engine-only
  message; no golden or report byte changed.
- Verification: chunk checks, plus `go test ./internal/sim
  ./internal/save` and `make check-reports`; the driver gates it at
  wave-gate depth for the suites it touches (spec D571).
Record: fa4e5857, merged ed19f459. The sweep reads the snapshot payload's first two sections in `golden_test.go` (`payloadSim`), a second reader beside `session.splitPayload` (test side; save_test cannot reach the session's game). `ioBacklog`: no golden case holds one; `TestDataAndIOBacklogResumeAcrossASave` catches its loss (`docs/quality.md`). TestGolden 35.5 → 47.1 s. Wave log, chunk 24.
- Split rule: none expected.

## Release gate

**Waived by the owner (2026-12-22, spec D654); no record of a run.**
What it would have checked:

Every item of the [definition of done](master-spec.md#15-definition-of-done)
on the merged code, with the full checks (spec D568): `make lint test
e2e` (`make test` is the Go tests under the race detector, and the
UI's); `make generate` and `git diff --exit-code`; `make quality`
without QUALITY_ALLOW, so `go.shape.methods_per_type` and
`go.shape.fields_per_struct` are held to the committed baseline: the
rework leaves them no worse than at chunk 1 (M3; definition of done
item 11); M1 best of three, M2, M3; M4, the architecture document matching
the code as built (checked, not assumed); the sweep (`make whole-game`); the
engine reports 0.5.1, the `engine` field of the saves and of the
validation reports (fixtures' and scenarios') the only bytes rewritten,
in the version's commit (said in it; MS §4 item 1); the release notes
(`release-notes.md`).
