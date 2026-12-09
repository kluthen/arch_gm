# v0.1 — Wave log

The execution record of [build-plan.md](build-plan.md): what each wave
preflight found, each gate's results and figures, what moved and why,
each report to the owner, and each chunk's and wave's cost figures.

**Standing authority (2026-12-08).** The owner cleared the wave driver to
work through v0.1 "without interruption". The driver reads it as the
owner's word for each gated wave's local merge into `main` as well (build
plan, workflow deltas), so waves follow one another without stopping.
Pushing `main` (G4) and the paid LLM runs (G5) stay the owner's.
Judgement calls go to [review.md](../../archive/v0.1/review.md) §8 for the end review.

## Wave 1 — chunks 1, 2, 4, 5

Started 2026-12-08. Branch `v0.1-w1`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w1`, cut from `main` at 5ad2c5a.
Gates G1, G2, G7 and G8 were done.

**Preflight** (documentalist, dc2d72b): every chunk can proceed, none is halted.

| Chunk | Verdict | Captures |
|---|---|---|
| 1 | proceed, with notes | W1-a: `module_internal_packages`, `specification_package_dependencies`, `specification_make_targets`, `specification_toolchain_pins`, `specification_development_container`, `specification_ci_jobs`, `module_cli_commands` |
| 2 | proceed, with notes | W1-b: `module_detmath`, `specification_determinism_rules_test`, `module_rng`, `module_money` |
| 4 | proceed, with notes | W1-d: `module_registry`, `entity_parameter_specification` |
| 5 | proceed | W1-e: `api_strict_yaml_reader` (the depth-32 mechanism is narrowed at the sync to the one chunk 5's Record names) |

Plan corrections went to spec-writer: plan v4 (0644e92), with chunk
Atoms lines, chunk 2's six rules-test fixtures, chunk 1's `CLAUDE.md`
sections kept and its Revisions set to none; call L42.

For the owner's end review (documentalist):
- the 14 captures are internal to the contract surface; `contract_arch_gm`
  should say so explicitly when they are promoted (a PATCH);
- tooling: `atd index` does not index atoms, and the bloat judge flags
  even two-sentence atoms.

**Chunk 1** merged 0fea2da (3d305b3). Every Done-when item passed on the
host and in the development container. Notes for the gate: `atd check`
does not scan `#` link tags in the Makefile, `check-env.sh`, the
Dockerfile or `ci.yml`; the two CI actions go to G3; `docker build` warns
`FromPlatformFlagConstDisallowed` on G8's `--platform` line (kept as
written); the container runs as root, so files it writes into the mount
are root-owned.
Figures: 1 agents, 37 tool calls, 2.8M tokens in / 36k out, max context 111k, $1.80 at API prices.

**Chunk 2** stopped built, not merged: its Done-when "Exp within one ulp
of `math.Exp`" cannot hold on amd64, where `math.Exp` is itself up to
~1.5 ulp off (detmath.Exp is within 0.87 ulp of the exact value). The driver
sent it to spec-writer, which ruled under the delegation: spec D77, call L43,
plan v5 (0ca080e), also correcting MS §6.5's "picks its code by processor"
and the stale "no code yet" read-first line. The driver merged the branch as
built: b235f70; lint and the three packages' tests passed again after the
merge. The `module_detmath` atom's wording (EXPECTATION, line 22) goes to the
wave sync as a revision D77 authorizes. Chunk 4 started while the ruling was
pending.
Figures: 2 agents, 80 tool calls, 6.8M tokens in / 78k out, max context 151k, $3.86 at API prices

**Chunk 4** stopped once, on a dependency the plan did not list: its money
parameter type needs chunk 2b's `money`. It resumed after chunk 2 merged
and merged ccc27fc (fed02e0). For spec-writer at the wave's end: chunk 4's
Depends on should read "1, 2"; `self_serve`'s `utc_offset` (±HH:MM) fits
none of the eight parameter types, so chunk 6 or 10 needs a scenario field
type or a ninth parameter type (a capture).
Figures: 1 agents, 33 tool calls, 3.0M tokens in / 60k out, max context 133k, $2.34 at API prices

**Chunk 5** merged 81f2165 (3235b00), adding go.yaml.in/yaml/v4 v4.0.0
(`cve-watch check .`: clean). Depth is enforced by the reader's walk;
`api_strict_yaml_reader` is narrowed to it at the sync. Note for chunk 6:
a plain `<<` value resolves as `!!merge`, not `!!str`.
Figures: 1 agents, 39 tool calls, 3.9M tokens in / 57k out, max context 140k, $2.52 at API prices

**Wave gate** (2026-12-08, armenelos, go1.27.4): `make lint test` passed
(race detector on cli, registry, scenario; detmath, rng, money without it),
`make generate` left no diff; passed again after the gate fix. No
measurement is assigned to wave 1. G3 done (security-advisor, 1439ae4).

**Sync** (documentalist, bece55b, e58b6b1): D77 applied to `module_detmath`;
`api_strict_yaml_reader` narrowed to the reader's walk. DRAFT → REVIEW:
`module_detmath`, `module_rng`, `module_registry`,
`entity_parameter_specification`, `api_strict_yaml_reader`,
`module_cli_commands`, `specification_development_container`,
`module_money`, `specification_determinism_rules_test` (with the dot-import
line, a chunk 2 call the driver confirmed). One drift, settled by the
driver: chunk 2 had left ISO 4217's fund codes out of the currency list,
against MS §9.1 and `rule_single_currency_label`; the spec wins, and gate fix
5dcb9c0 put the seven fund codes with minor unit 2 back (and added `rng`'s
missing link tag and the `.gitignore` entry for atd's audit cache).

**Plan revisions during the wave:** v4 (0644e92, preflight corrections), v5
(0ca080e, D77), v6 (937d0b8: chunk 4 depends on 2; D78, `utc_offset` as a
ninth parameter type, added by chunk 6; D79, the version constants move to
`internal/version` in chunk 12; L46, chunk 5's codes and `<<` for chunk 6).

**Report.** Chunks 1, 2, 4, 5 merged; none moved. Stops: chunk 2 on a
spec point (D77), chunk 4 on an unlisted dependency on chunk 2. Wave cost:
12 agents, 381 tool calls, 32.4M tokens in / 356k out, max context 151k,
$19.05 at API prices (coding-leader 51%, documentalist 22%, spec-writer 13%,
driver 9%, security-advisor 3%, coding-executor 2%; by chunk: 1 $1.80,
2 $3.86, 4 $2.34, 5 $2.52, outside chunks $8.53). No agent above 300k.
`doc-ids compare main v0.1-w1`: no collision. Merged into `main` under the
standing authority above.

For the owner (end review, nothing blocks):
- calls L42–L46 in review.md §8 and rulings D77–D79;
- `.atd`'s `supported_extensions`: `atd check` does not read the `#` link
  tags in the Makefile, `tools/check-env.sh`, the devcontainer Dockerfile
  and `ci.yml` (adding `.sh` and extensionless files would cover the first
  two; dot-directories stay unread);
- the 14 wave 1 captures are internal to the contract surface;
  `contract_arch_gm` should say so when they are promoted;
- tooling: `atd index` skips atoms; the bloat judge flags short atoms;
- CI actions are not watched by the daily sweep (Dependabot for
  `github-actions` would do it); the docker-ce 5:29.10.1 upgrade on
  armenelos is still pending from G8;
- G4: push `main` so `ci.yml` runs for the first time.

Open gates after wave 1: G4 (owner: push), G5 (owner: LLM runs, wave 9),
G6 (owner: end review). Branches left: none.

## Wave 2 — chunks 6, 7, 8, 9

Started 2026-12-08. Branch `v0.1-w2`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w2`, cut from `main` at 7fc65c4.

**Preflight** (documentalist, 36f6a98): every chunk proceeds.

| Chunk | Verdict | Captures |
|---|---|---|
| 6 | proceed | W2-a: `entity_scenario`, `specification_scenario_canonical_json`, `entity_scenario_finding`, `entity_parameter_specification` (extended with `utc_offset`, D78) |
| 7 | proceed | W2-b: `api_flow_step`, `entity_flow_minute_integrals` |
| 8 | proceed | W2-c: `module_customer_segment`, `entity_customer_minute_inputs` |
| 9 | proceed | W2-d: `entity_ledger_entry`, `module_ledger` |

The preflight's corrections went to spec-writer: plan v7 (a27a231). D80
moves the version constants to `internal/version` in chunk 6, since `scenario`
needs them before `save` does. D81 makes stage 3 check that `id` equals the
folder name. D82 writes integers as JSON integers in the canonical JSON.
Calls L47–L51 cover the rest: the Atoms lines, chunk 8's Done when, chunks
8 and 9 depending on 2 only, and the W3-a notes.

**Owner ruling, given during the preflight:** "atd (and links) are here for
business related stuff, tooling (unless explicitly linked to a business
requirement) are out of atd scope." It is recorded as D83 (call L50).
Documentalist applied it (980cde5, a088499, bc885f7). It retired
`specification_make_targets`, `specification_toolchain_pins`,
`specification_development_container`, `specification_ci_jobs`,
`req_development_environment`, `rule_targeted_tests_every_push`,
`rule_ci_never_gated_on_wall_clock`, `rule_change_definition_of_done` and
`rule_bugs_fixed_test_first`. It removed the tags from the Makefile,
`check-env.sh`, the devcontainer Dockerfile and `ci.yml`. It trimmed the
tooling wording from `req_quality`, `req_deterministic_simulation`,
`rule_whole_game_checks_by_hand` and `contract_arch_gm`. Plan v7 dropped
the retired IDs. Wave 1's end-review item on `.atd`'s
`supported_extensions` is withdrawn.

For the owner's end review: the preflight's seven capture decisions (codes
kept, canonical JSON details, `utc_offset` range −12:00 to +14:00, flow
inputs, package independence, the ledger owning the billing calendar);
`specification_scenario_canonical_json` and `entity_scenario_finding`'s codes
arguably belong to the contract surface once promoted.

**κ = 3 from 2026-12-08** (the owner: "you're allowed to work up to 3 chunk
at a time"). Chunks 7 and 8 started beside chunk 6; chunk 9 starts when a
slot frees. The plan's workflow delta still says κ = 1; spec-writer updates
it at the next revision.

**v0.2 preparation started** (the owner, 2026-12-08: style direction A,
Control Room; one agent prepares v0.2's spec and design set). A spec-writer
works on branch `v0.2-prep` (`/home/bastien/work/arch_gm-wt/v0.2-prep`, cut
from `main` at 7fc65c4), bringing in ux-writer. It does not edit
`specs/versions/v0.1/`; what v0.2 needs of v0.1 comes back to the driver.

**Chunk 7** merged ff20fda (7ca91b0). Every Done-when item passed. M2a
(`go test -run '^$' -bench FlowStepV01 ./internal/flow/`) waits for the
wave gate. Chunk 9 started in the freed slot.
Figures: 1 agents, 33 tool calls, 2.6M tokens in / 45k out, max context 117k, $1.90 at API prices

**Chunk 8** merged 8ce3817 (8a 5bd47ee, 8b 2581482). A
SIM_PKGS conflict with chunk 7 resolved by the chunk owner as the union. For spec-writer at the wave's
end: MS §8.3 should say N never goes below 0 (base churn first).
Figures: 1 agents, 37 tool calls, 2.7M tokens in / 47k out, max context 127k, $2.01 at API prices

**Chunk 9** merged d7f4b7c (86a2d50). Every Done-when item passed.
Figures: 1 agents, 26 tool calls, 1.8M tokens in / 36k out, max context 110k, $1.53 at API prices

**Chunk 6** merged 837a8b2 (6a 3bd639c, 6b 139a16f). Every Done-when item
passed; 50 invalid fixtures; `schema/scenario-v1.schema.json` is generated.
Figures: 1 agents, 85 tool calls, 15.0M tokens in / 148k out, max context 271k, $7.24 at API prices

**Wave gate** (2026-12-08, armenelos, AMD Ryzen 5 PRO 8640HS, 12 threads,
go1.27.4): `make lint test` passed (race detector on cli, registry,
scenario, version; detmath, rng, money, flow, customers, ledger without
it); `make generate` left no diff. **M2a**: `BenchmarkFlowStepV01` 139.6
to 141.8 ns/op over five runs, 0 B/op, 0 allocs/op. No dependency changed,
so there was no security-advisor check.

**Sync** (documentalist, e8d4a10, 6eb29b1). It applied chunk 6's
Revisions: `req_scenario_values`, `rule_scenario_canonical_json` (D82),
`module_internal_packages` (D80), `entity_scenario_finding` (D81, its
codes), `entity_parameter_specification`. It aligned the interfaces of
`api_flow_step`, `module_customer_segment` and `module_ledger`. It moved
`entity_scenario_finding`, `entity_parameter_specification`,
`specification_scenario_canonical_json`, `api_flow_step`,
`entity_flow_minute_integrals`, `module_customer_segment`,
`entity_customer_minute_inputs`, `module_ledger`, `entity_ledger_entry` and
`entity_scenario` from DRAFT to REVIEW.

The driver settled two drifts:
- `entity_scenario`: the code is right, since MS §11.1 fixes a size's
  fields. Sizes and timings are fixed shapes in the atom.
- MS §10.4 said box parameters go both inline and under `params:`.
  Spec-writer fixed it to `params:` (9444075, call L56).

The D81 and D97 wording reached `rule_validator_reference_checks`,
`rule_scenario_folder_layout` and `rule_churn_counted_by_cause`.

**Plan revisions during the wave:**
- v7 (a27a231): D80 to D83 and calls L47 to L51.
- v8 (9d73998): D96 (κ = 3), D97 (§8.3) and calls L52 to L55. It carried
  wave 2's records into chunks 10, 11 and 15, and added a lexicon section,
  "Writing and checking scenarios". The decision numbers skip D84 to D95
  because `v0.2-prep` holds them.

**Report.** Chunks 6, 7, 8 and 9 merged, none moved, no chunk stopped.
Chunks ran three at a time from the second dispatch. Wave cost: 15 agents,
604 tool calls, 69.8M tokens in / 725k out, max context 271k, $38.22 at API
prices. This includes v0.2's preparation, which ran in the same window
(spec-writer and ux-writer, about $7.40). By chunk, chunk 6 cost $7.24; the
by-role split is coding-leader 33%, documentalist 26%, spec-writer 23%,
ux-writer 7%, driver 7%, security-advisor 4%. The largest context was
chunk 6's owner at 271k, the biggest chunk so far; no agent went above
300k. `doc-ids compare main v0.1-w2` found no collision. Merged into
`main` under the standing authority.

For the owner (end review, nothing blocks):
- calls L47 to L56 and rulings D80 to D83, D96 and D97;
- the D83 cleanup (nine tooling atoms retired);
- the wave 2 capture decisions;
- whether `specification_scenario_canonical_json` and
  `entity_scenario_finding`'s codes join the contract surface once
  promoted.

Open gates after wave 2: G4 (push), G5 (LLM runs, wave 9), G6 (end
review). The branch `v0.2-prep` stays open (v0.2's preparation).

## Wave 3 — chunks 10, 11, 12

Started 2026-12-08. Branch `v0.1-w3`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w3`, cut from `main` at f233aff. κ = 3;
chunk 11 runs after chunk 10 (an in-wave chain on W3-a).

**Preflight** (documentalist, c2015f9): every chunk proceeds. Chunk 11 has
a business wording point, `rule_tick_processing_order`, settled by D98 and
revised at the sync.

| Chunk | Verdict | Captures |
|---|---|---|
| 10 | proceed | W3-a: `module_content`, `api_registry_entry_interfaces`, `api_entry_state_access` (+ `specification_package_dependencies` revised) |
| 11 | proceed (D98 for the checkpoint) | W3-a, W3-b: `module_simulation`, `specification_state_encoding`, `entity_notice` |
| 12 | proceed | W3-c: `entity_save_document`, `module_save` |

The preflight's corrections went to spec-writer as plan v9 (4513da5):
- D98: the daily checkpoint is taken once the tick ending at a UTC
  midnight has run, recorded as t+1.
- D99: stage 3 checks `base_mem_mb` against the RAM of the box's sizes,
  built by chunk 10.
- D100: MS §5.1's imports. The model packages know only `rng`, `detmath`
  and `money`; `registry` imports `customers`, `money` and `rng`.
- Calls L57 to L59; the chunks' Files, Atoms and Scope lines.

For the sync: `specification_package_dependencies` still says the model
packages know `registry`, against D100.

For the owner's end review: W3-a's design calls (the interfaces in
`registry`; `sim` and `content` never import each other; stage 3's checks
keyed on names; marker entries; `mem` rounded half up); W3-b's (the state
encoding's field order, the queue derived, notices not game state); W3-c's
(raw action params, the scenario hash checked in `session`, the save schema
`$ref`s the scenario schema); `entity_save_document` and `module_content`'s
names on the contract surface once promoted; D98 changes
`rule_tick_processing_order`, a BUSINESS atom (delegated sign-off).

**Chunk 12** merged fcfcaa3 (d750be5). Every Done-when item passed.
Figures: 1 agents, 39 tool calls, 3.9M tokens in / 56k out, max context 143k, $2.55 at API prices

**Chunk 11 started early**, once chunk 10a merged (c407ba9: `engine.go`
with every W3-a interface). It runs beside 10b, with test doubles for
the entries 10b has not merged yet, and switches to the real ones before
its final commit. It stops rather than change `engine.go`.

**Chunk 10** merged 46644b2 (10a dfb7d3b / c407ba9, 10b f564963). Every
Done-when item passed. For spec-writer at the wave's end: §12.1 should list
`recover_after_with_auto_only`; decide whether stage 3 checks
`market_size` ≥ initial customers (§8.5). The two-way check of notice-kind
constants against the entries moves to chunk 11's tests (passed on).
Figures: 1 agents, 60 tool calls, 9.2M tokens in / 76k out, max context 221k, $4.40 at API prices

**Chunk 11** merged 5485803 (11a 1013333, 11b a03ca0d). Every Done-when
item passed (31 tests); it ended on the real content entries. An informal
reading of about 0.2 µs per tick (not a measurement; M2 is chunk 16's,
wave 4).
Figures: 1 agents, 72 tool calls, 11.5M tokens in / 89k out, max context 233k, $5.10 at API prices

**Wave gate** (2026-12-08, armenelos, go1.27.4): `make lint test` passed
(13 packages; race detector on cli, registry, save, scenario, version);
`make generate` left no diff. No measurement is assigned to wave 3. No
dependency changed.

**Spec points during the wave** (spec-writer, plan v10, 8fde6f0):
- D101 ratifies chunk 10's `recover_after_with_auto_only`, which also
  refuses `manual` with a `recover_after`; the code already did.
- D102: `market_size_below_initial_customers` becomes a stage 3 check,
  built by chunk 15 in wave 4.
- D103: the required entry parameters, and `customer_count` with `on` =
  `start` judged at tick 0.
- Calls L60 to L62.

**Sync** (documentalist, 918d65f). It applied D98 to
`rule_tick_processing_order`, D99 and D101 to
`rule_validator_reference_checks`, D103 to `rule_objective_customer_count`,
and D100 to `specification_package_dependencies`. It aligned the W3
captures with the code. Moved from DRAFT to REVIEW: `module_content`,
`api_registry_entry_interfaces`, `api_entry_state_access`,
`module_simulation`, `entity_notice`, `entity_save_document`,
`module_save`. `specification_state_encoding` stays DRAFT until the decoder
exists (chunk 19). No drift. The driver added two missing test links
(ed28e19).

**For wave 4:**
- Chunk 13 must record the daily checkpoint after the alert step (D98).
  Today `tick.go` records it after the game checks, because the alert step
  doesn't exist yet.
- Chunk 15 builds D102.

**Report.** Chunks 10, 11 and 12 merged; none moved, none stopped.
- Order: chunk 10 merged its first half early so chunk 11 could start on
  `engine.go`; chunk 11 ended on the real entries.
- Wave cost: 8 agents, 373 tool calls, 48.6M tokens in / 391k out, max
  context 282k (the driver), $23.42 at API prices.
- By role: coding-leader 51%, documentalist 29%, spec-writer 13%, driver
  7%.
- By chunk: 10 $4.40, 11 $5.10, 12 $2.55.
- No agent above 300k. The driver's context is the largest; a fresh driver
  session after this wave is advisable.
- `doc-ids compare main v0.1-w3`: no collision. Merged into `main` under
  the standing authority.

For the owner (end review, nothing blocks):
- calls L57 to L62 and rulings D98 to D103;
- W3's design calls;
- at the end of the game, an objective entry still Pending would leave
  the objective `unresolved` and the game won, while MS §11.6 says every
  objective resolves. No v0.1 entry can do this;
- `complete()` names a finished player action `restart` or `resize` from
  the box state, so a third box action would be announced wrongly;
- `req_simplest_catalogue` doesn't mention D103's required parameters
  (wording only, no contradiction);
- `entity_save_document` and `module_content`'s names on the contract
  surface once promoted.

Open gates: G4, G5, G6. Branch `v0.2-prep` still open.

## Wave 4 — chunks 13, 14, 15, 16

Started 2026-12-08. Branch `v0.1-w4`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w4`, cut from `main` at 28a8103. κ = 3.

**Preflight** (documentalist, ef16d1a): every chunk proceeds; chunk 15 has
a delegated business sign-off (`req_headless_tools` gains
`validation-report`, call L63).

| Chunk | Verdict | Captures |
|---|---|---|
| 13 | proceed | W4-a: `specification_observable_names`, `api_game_reads`, `specification_alert_conditions`, `module_alert_engine`, `entity_alert_change` (+ `specification_state_encoding` section 10) |
| 14 | proceed | W4-b: `module_view`, `entity_state_document`, `module_availability`, `entity_actions_listing` |
| 15 | proceed (L63) | W4-c: `module_validate`, `entity_validation_report` |
| 16 | proceed | none (the bench serves `req_performance_budget`) |

The preflight's corrections went to spec-writer as plan v11 (c7a01a8):
- D108: chunk 15 depends on 13, so the in-wave edges are 13 → 14, 15.
- D109: `archgm schema validation-report`; §13.2's "company" corrected.
- D110: `journey` becomes a reserved identifier, built by chunk 15.
- Calls L63 and L64; the chunks' Files, Atoms and Revisions lines.

Order: chunks 13, 15 and 16 start together. Chunk 15 builds against W4-a
with test doubles until 13 merges, as chunk 11 did in wave 3. Whichever of
13 and 16 merges second adapts `Step(n, false)`. Chunk 14 follows 13.

For the owner's end review: the preflight's eight design calls (the resize
size enum found by the parameter name; conditions stored as typed; flow
values as outputs, not state; the validator's measure definitions; the new
finding codes; the report's `format`/`version`; the state document without
journals; the state encoding staying at version 1); every W4 capture on the
contract surface once promoted.

**Chunk 16** merged 9b3d4b8 (a828822), first of the wave. The chunk owner's run
(machine busy) gave 167 ns per tick and a six-week idle run of 0.61 s; the
figure of record (M2) is taken at the gate. Chunk 13 adapts the bench's
`Step` calls when it merges (passed on).
Figures: 1 agents, 32 tool calls, 2.4M tokens in / 24k out, max context 97k, $1.39 at API prices

**Chunk 13** merged 5752ccd (13a ca6e0d1 / ece534f, 13b 1bb0fad). Every
Done-when item passed. The daily checkpoint now comes after the alert step
(D98). Chunk 15 told to merge the wave branch and use the real API; chunk 14
started.
Figures: 1 agents, 42 tool calls, 4.8M tokens in / 56k out, max context 165k, $2.83 at API prices

### Paused (2026-12-08, the owner: "pause whenever possible")

**Chunk 15: paused, not merged.**

Branch `v0.1-c15-validate`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-c15-validate`, kept and clean. Chunk
13 is merged into it (fast-forward).

Commits:
- 15a `58bba22`, complete: stage 3's two changes (D102 market size, D110
  `journey` reserved), stages 4 to 7, the ablation, the
  `engine_error`/`not_deterministic` tests. lint and
  `go test -race ./internal/validate ./internal/scenario` pass.
- WIP 15b `3f29b60`: only `internal/validate/warnings.go` (8 warning codes,
  `RunwayMonths`), untested. Do not merge as is.

Done-when still open:
- each §12.3 warning has a fixture;
- the committed report schema equals `archgm schema validation-report`.

Next for a fresh owner (15b), from the chunk owner's report:
1. `internal/validate/report.go`: report types in
   `entity_validation_report`'s key order; a builder from `*Outcome`; the
   JSON encoder (indent 2, no HTML escaping, final newline, money through
   `Amount.Display()`); the text rendering; the schema generated from the Go
   types (its own `closedObject`-style helper, since `validate` may not
   import `save`); an atomic write of `validation.json`.
2. `internal/cli/validate.go`: `validate <scenario> [--json] [--write]`.
   `--write` only for a file named `scenario.yaml` (else exit 2), written
   whether valid or not. Exit 0 valid, 1 invalid, 2 usage or I/O.
   `parseBenchArgs` handles flags after the file.
3. Register in `commands.go`. Add `validation-report` to `schema.go` and to
   the expected list in `TestSchemaRefusesUnknownDocumentAndMissingArgument`.
4. Makefile `generate`; CLAUDE.md's generated files; `make generate` then
   `git diff --exit-code`.
5. Warning fixtures as few-day variants of
   `testdata/scenarios/valid/few-days/`, one folder per warning, each with a
   golden `validation.json`, and folder ids of 40 characters or fewer.
   Never validate `first-server` in a test (C34).
6. One proper 15b commit (fold in the WIP), merge `--no-ff` into
   `v0.1-w4`, remove the worktree.

Chunk owner's calls (no deviation):
- the lowest balance is also sampled at the tick a run ends;
- runway is null when monthly costs are ≤ 0;
- `felt_event_after_last_billing` also fires when there is no billing day;
- customers lost are read at the earlier run's last minute end;
- single figures use segment 0.

**Chunk 14: paused before any code**, so there is no commit. The branch
`v0.1-c14-views` and its worktree `/home/bastien/work/arch_gm-wt/v0.1-c14-views`
are kept and clean, at 4338219. `doc-get pack 14` had nothing unresolved.
`view` and `avail` are already in the rules test's presentation set, so
neither the rules test nor the Makefile needs a change.

The chunk owner's design, for a fresh owner to build:
- `internal/view/view.go`:
  - `View` (`Player`/`Omniscient`, `Parse`, where an empty name means
    player);
  - `State(g, sc, v) Document`, with structs in `entity_state_document`'s
    order, pointers for nulls, `[]` never nil;
  - maps for name-keyed objects (byte-order keys);
  - money via `Display()`; instants in RFC 3339 UTC (an event's instant is
    `sc.Start` plus its tick);
  - box metrics via `SensorObservables`, `Lookup` and `Value`; the box
    action from `OwnAction`;
  - the omniscient part: seed, gm_notes, `BoxStatus` (`pending_tick` null
    at −1), `Events()` with `expect`, the omniscient-only observables,
    `Result().Omniscient`.
- Objective params: a `map[string]any` built from the `Block` by each
  `Value.Type`, mirroring `scenario/values.go`'s formats (byte-order keys
  equal spec order for every v0.1 objective), tested against
  `scenario.Canonical`.
- `internal/view/observables.go`: `Observables(g, v)`, where the player
  view keeps the entries with a Grant.
- `internal/avail/avail.go`:
  - types `Listing`, `ListedAction`, `ParamChoice` and a local `Size`;
  - the function is `List(g, sc, set)`, because Go can't name a type and a
    function `Listing` (for documentalist: `module_availability` says "the
    Listing function");
  - three layers: boxes in order, then kinds in `availability.actions`
    order, then `set.Actions.Lookup` and `Available(OwnActionInProgress)`;
  - the `size` enum is `availability.sizes` minus the current size, and an
    empty enum means the action is not listed;
  - the label is the capitalised kind plus the box label;
  - `more_locked` is true when the registry has an action the scenario
    lacks;
  - `Listing.Find(kind, target)`.
- Tests:
  - the tick-0 player JSON for the first scenario;
  - the exact list of nine player observables;
  - `CheckCondition` accepting an observable if and only if the player
    view has it;
  - three hidden-only pairs: events against no events, a moved crash
    compared at its tick + 1, and another seed and gm_notes;
  - own restart and resize leaving the listing;
  - the atom's first listing;
  - restart-only giving `more_locked`;
  - the ended-game result.
- Open point to report, not decide: whether the listing is empty once the
  game has ended. The spec is silent; the plan was to leave it to the
  three layers and flag it.

**v0.2 preparation: paused** (spec-writer, last commit 38be7a7 on
`v0.2-prep`, `/home/bastien/work/arch_gm-wt/v0.2-prep`).
- Written: the master spec, personas v2, the access model, the review
  register, and build plan v3, approved under delegation (D106). The plan
  has 17 chunks in 4 waves, starting after v0.1's release gate.
- `ui_ux/`: Tiers 1 to 3 with direction A and a dark Projection mode,
  validated ALIGNED.
- 43 business atoms; dependency preflight CLEAR (Node 26, npm 12, Vue 3.5,
  TypeScript 6, Vite 8, Tailwind 4).
- A ux-writer follow-up (ux Q8–Q17 against D104) was asked to pause; its
  report is pending.

v0.2 asks v0.1 to confirm five points (spec O11, its review §5):
1. Does a stream reconnecting with `Last-Event-ID` resume, or restart at
   `seq` 1?
2. Does the player view carry the recurring expense lines and the
   overdraft (§9.3 yes, §13.2 silent)?
3. Does `history` serve customers, mrr, cash and unbilled?
4. What does `GET /v1/games` give per game?
5. §14.7: a live frame with no new minute sample reads `null`.

Points 2 to 4 could be folded into v0.1's waves 4 to 7. Point 2 touches
chunk 14's state document now.

**To resume wave 4:**
1. Start chunk 14 with a fresh owner, from the design above.
2. Resume chunk 15 (15b) from WIP `3f29b60`, with the notes above.
3. When both have merged, run the wave gate: `make lint test`,
   `make generate` with the diff; M2 (`make bench` on the idle reference
   machine) and M2b (`archgm validate` on the first scenario, ≤ 60 s).
4. Then the sync (chunk 13's `module_simulation` revision; chunk 15's
   Revisions; the `List` naming), the report, and the merge.

Before chunk 14 resumes, the driver should decide point 2 above (the
expense lines and the overdraft in the player view) with spec-writer.

### Resumed (2026-12-08)

**κ = 2 from the resume** (the owner: "we will reduce number of parallel
chunk to 2"). The plan's workflow delta still says κ = 3; spec-writer
updates it at the next revision. Chunk 15b resumes from WIP `3f29b60`.
Spec-writer gets v0.2's point 2 (the expense lines and the overdraft in
the player view) before chunk 14 starts, as the pause asked.

**v0.2's questions settled** (spec-writer, plan v12, 3cdfda7): D111 the
player view carries the recurring expense lines and the overdraft (a
`costs` object after `unbilled`, chunk 14); D112 `history` serves every
player observable (chunk 17) and `GET /v1/games`'s per-game fields
(chunk 24); D113 a reconnected stream restarts at `seq` 1 (chunk 24;
revises `req_state_stream` at that wave's sync) and an empty-span frame
repeats the latest sample (chunk 20); D114 κ = 2. Calls L65–L67. Chunk 14
starts with D111 in its brief.

**Chunk 15** merged 6c2b4c1 (15a 58bba22, 15b 9d64e3f). Every Done-when
item passed; eight warning fixtures, each raising exactly its warning,
with golden `validation.json` files; `make generate` left no diff. For the
sync: `req_headless_tools` gains `validation-report` (D109, L63), plus the
chunk's Revisions. For the gate: M2b on the first scenario (few-days
validates in about 0.25 s). Risk noted: the golden reports store float
measures in full, so an engine numerics change will need `-update` and a
review. Chunk 14 resolves `commands.go` when it merges.
Figures: 2 agents, 126 tool calls, 15.3M tokens in / 116k out, max context 209k, $7.12 at API prices

**Chunk 14** merged d848347 (bd55834). Every Done-when item passed,
including D111's `costs` checked byte for byte in the tick-0 player
document and three hidden-only pairs. For the sync: D111's revisions
(`entity_state_document`, `req_player_view`) and `avail.List` in
`module_availability`. For spec-writer at the wave's end: is the listing
empty once the game has ended (spec silent; code lists by the three
layers); MS §13.3's listing example lacks `api: 1`.
Figures: 2 agents, 68 tool calls, 6.1M tokens in / 59k out, max context 134k, $3.52 at API prices

**Wave gate** (2026-12-08 18:27 UTC, armenelos, AMD Ryzen 5 PRO 8640HS,
12 threads, go1.27.4, load about 1 before the run): `make lint test`
passed (16 packages; race detector on avail, cli, registry, save,
scenario, validate, version, view); `make generate` left no diff. No
dependency changed, so no security-advisor check.
- **M2** (`make bench`, first scenario, six weeks): 192.9 ns per tick
  overall, 0.700 s for 3,628,800 ticks (budget: idle run ≤ 10 s, mean
  tick ≤ 10 µs, so no macro-step chunk). Per layer: queue 28.1, flow
  180.2, minute 4.9, checks 26.4, day 0.1 ns/tick. `BenchmarkTick`
  192.1 ns/op, 5 B/op, 0 allocs/op.
- **M2b** (`archgm validate` on the first scenario): 3.7 s (budget ≤ 60 s),
  valid, stages 1 to 7. Both events behave as declared (night crash
  unnoticed; day crash felt, 12 customers lost). It raises two warnings,
  `resize_pointless` (the app's cpu peaks at 24% in the idle run) and
  `runway_longer_than_game` (10 months against a 1.38-month game), for
  spec-writer to judge against the first scenario's design.
- Seen in passing: the text report prints raw floats
  (`51307.19999999855`, `0.9995912971442467`); a display-rounding point
  for spec-writer.

**Sync** (documentalist, 1cc96fb, 1931b25). It applied every Revision:
chunk 13's `module_simulation` (D98); chunk 14's `entity_state_document`
and `req_player_view` (D111); chunk 15's `rule_validator_reference_checks`
(D102), `entity_scenario_finding`, `req_headless_tools` (D109, L63),
`req_scenario_values` and `specification_observable_names` (D110). It
named `avail.List` in `module_availability`. Moved from DRAFT to REVIEW:
`specification_observable_names`, `api_game_reads`, `module_alert_engine`,
`specification_state_encoding`, `module_view`, `entity_state_document`,
`module_availability`, `entity_actions_listing`, and after the drift
settlement `entity_alert_change`, `specification_alert_conditions`,
`module_validate`, `entity_validation_report`. No BUSINESS status moved.

The driver settled five drifts (code right where the spec is silent, the
spec where it speaks):
- `entity_alert_change` names `ChangeKind`; `specification_alert_conditions`
  `*ConditionError{Code, Condition, Reason}`;
- `module_validate` and `entity_validation_report` take chunk 15's edge
  cases (last-tick lowest balance, runway none at costs ≤ 0, the two
  warnings' edge forms, sums over segments, settle level on segment 0);
- `req_player_view` (BUSINESS) follows MS §13.2's "title and briefing
  (which describes the company)": a delegated business sign-off.

**Spec points at the wave's end** (spec-writer, plan v13, 855394a):
- D115: the listing is empty once the game has ended, and actions sent
  to it are refused with `game_ended`; chunk 17 builds it.
- D116: the validator's text form rounds (four decimals for fractions,
  three for seconds, one for months and customer-minutes; the JSON
  keeps full precision); chunk 23 builds it.
- Calls L68–L70: MS §13.3's example gains `api: 1`; the first scenario's
  two warnings are as designed (MS §18.3), and chunk 30 expects exactly
  them.
- Carried into chunks 17, 23 and 30.

**Report.** Chunks 13, 14, 15 and 16 merged; none moved. Chunk 15 and 14
were paused at the owner's word and resumed at κ = 2 (D114) by fresh
owners. v0.2's five questions to v0.1 were settled (D111–D113).
- Wave cost: 14 agents, 579 tool calls, 64.3M tokens in / 494k out, max
  context 337k, $31.51 at API prices.
- By role: coding-leader 47%, documentalist 26%, spec-writer 15%, driver
  12%. By chunk: 13 $2.83, 14 $3.52, 15 $7.12, 16 $1.39, outside chunks
  $16.66.
- Over 300k: the driver session before the pause (337k), which carried
  waves 3 and 4; the resumed driver started fresh.
- `doc-ids compare main v0.1-w4`: no collision. Merged into `main` under
  the standing authority.

For the owner (end review, nothing blocks):
- calls L63 to L70 and rulings D108 to D116;
- the five drift settlements above, `req_player_view`'s among them;
- `internal/validate`'s tests take about 91 s under the race detector
  (the warning fixtures each run the validator); worth trimming if
  `make test` gets slow;
- no fixture covers a scenario with no monthly costs (runway none);
- the W4 captures on the contract surface once promoted.

Open gates: G4, G5, G6. Branches left: `v0.2-prep` (v0.2's preparation,
paused; a ux-writer report on ux Q8–Q17 is pending).

## Between waves 4 and 5

- G4: the owner allowed the push (2026-12-08); `main` pushed at 1559072,
  CI's first run started (48136103275).
- G6: the owner will do the end review only once there is something to
  review hands-on (a playable build), not per wave. Calls keep collecting
  in review.md §7 and §8; G6 still blocks only the release gate.
- G5 done (the owner, 2026-12-08): the LLM runs of wave 9 may go ahead,
  "so long it's the local claude".
- G6 (the owner): nothing to review yet; the owner waits for the first
  full test reports (the whole-game checks and wave 9's runs).
- **Standing authority, extended** (the owner, 2026-12-08): "proceed on
  the following waves at the same rhythm without interruption. push after
  each wave." Each gated wave merges into `main` and is pushed. κ stays
  2. Another session works on v0.2's spec and design on its own; this
  driver leaves `v0.2-prep` alone.

## Wave 5 — chunks 17, 18, 19

Started 2026-12-08. Branch `v0.1-w5`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w5`, cut from `main` at 809ea3a. κ = 2;
chunks 18 and 19 follow chunk 17 (in-wave chain on W5-a).

G4 done: CI's first run on `main` (48136103275) passed all four jobs,
lint, test, generated and devcontainer.

**Preflight** (documentalist, 0cb3d82): every chunk proceeds.

| Chunk | Verdict | Captures |
|---|---|---|
| 17 | proceed | W5-a: `api_session`, `specification_session_replay` |
| 18 | proceed | W5-b: `specification_golden_layout`, `api_replay_command` |
| 19 | proceed | W5-c: `entity_snapshot_file`, `specification_snapshot_validity` |

The preflight's corrections went to spec-writer as plan v14 (affb254):
- D117: a `game_ended` error carries `result`, in the caller's view.
- D118: `history` keeps player observables only (others
  `unknown_observable` in either view), `[from, to)`; journals' `since`
  is at or after; `result` is `null` while the game runs (overruling the
  capture's "transports pick a code").
- D119: `make golden` rewrites the golden files; `--rerecord` with
  `--verify` is a usage error.
- D120: a snapshot also holds the outputs the state encoding leaves out;
  the ledger's journal stays game state, read through
  `Game.LedgerEntries`.
- Calls L71–L74; chunks 17–19's Files, Atoms and Revisions lines.

For the owner's end review: the W5 capture calls above, and the six W5
atoms on the contract surface once promoted.

Order: chunk 17 first; 17a (new, load, replay, step, journals,
histories, result, save) merges early so chunks 18 (in `replay.go`) and
19 (in `session.go`, `snapshot.go`) can start on it while 17b builds
`act`.

**Chunk 17** merged 62b9b9c (17a dc0f493 / c7a701a, 17b 723ef96). Every
Done-when item passed (37 session tests; the rules test now runs
`presentation/session`). 17a carried `act.go` whole, since the replay
submits each action through the session's checks. Chunk 18 started on
17a's merge. Calls listed in the chunk's Record. Risks: about 4 MB of
history per game; a session restored from a snapshot (chunk 19) needs
its histories and journals.
Figures: 1 agents, 54 tool calls, 6.4M tokens in / 63k out, max context 174k, $3.30 at API prices

**Chunk 18** merged dc1290c (48d2d36). Every Done-when item passed; six
golden cases, `make golden` gives no diff, negative checks fail as they
should; 104 tests under the race detector on session, save and cli. The
golden set runs at every push through `make test`. Risk passed to
chunks 23 and 31: re-recording fails, rather than rewrites, when a model
change moves a game's end.
Figures: 1 agents, 52 tool calls, 5.5M tokens in / 42k out, max context 141k, $2.52 at API prices

**Chunk 19** merged 0fc65a5 (666c308). Every Done-when item passed: a
snapshot load equals a full replay on everything a client reads, then
through the game's end; 13 kinds of mismatch are ignored and replay in
full. For the sync: `module_ledger` (`Meters.Restore`) and `api_session`
(`LoadOptions.Snapshot`, `FromSnapshot`) besides the chunk's Revisions.
Figures: 1 agents, 62 tool calls, 8.0M tokens in / 63k out, max context 183k, $3.65 at API prices

**Wave gate** (2026-12-08 20:35, armenelos, AMD Ryzen 5 PRO 8640HS, 12
threads, go1.27.4; load about 3, from another session working on v0.2):
`make lint test` passed (17 packages; race detector outside the
simulation set); `make generate` left no diff. No dependency changed, so
no security-advisor check.
- **M3** (`go test -run '^$' -bench 'LoadFromSnapshot|FullReplay'
  -benchtime 3x ./internal/session`): load from a snapshot 25.5 ms at day
  60 and 25.7 ms at day 366 (budget ≤ 1 s), snapshots of 3.25 MB; a full
  verified replay of a 60-day game 1.16 s (budget ≤ 15 s).
- `internal/validate`'s tests took 103 s, `internal/cli` 29 s and
  `internal/session` 24 s under the race detector: `make test` is slowing.

**Spec points at the wave's end** (spec-writer, plan v15, 4b94179):
- D121 (revises D117): `game_ended`'s `result` is the player view's;
  actions take no view anywhere.
- D122: chunk 17's calls confirmed (history sample dated at its minute's
  start; `step` needs ticks ≥ 1; result = player result plus
  `omniscient`).
- D123 (overrules chunk 17): `Save()` records the running engine; chunk
  22 builds it.
- D124, D125: `replay --json` prints one document; no looser re-record;
  chunk 23 reports a reference solution that "no longer wins".
- D126: the snapshot's session part needs no checksum of its own; 64 MiB
  cap kept.
- D127: `internal/validate` leaves the race detector (no goroutines);
  chunk 23.
- Calls L75–L81; carried into chunks 20–23, 25, 26, 31.

**Sync** (documentalist, 0bc016f). It applied chunk 17's and 19's
Revisions (`req_session_operations`, `rule_unavailable_actions_absent`,
`entity_actions_listing`, `api_game_reads`, `module_simulation`,
`specification_state_encoding`, `module_save`), the relayed
`module_ledger` (`Meters.Restore`), D121 and D122 in `api_session`, and
aligned the W5 captures. Moved from DRAFT to REVIEW: `api_session`,
`specification_session_replay`, `specification_golden_layout`,
`api_replay_command`, `entity_snapshot_file`,
`specification_snapshot_validity`. No drift left. Optional tags noted:
`module_save` on `internal/save/snapshot.go`, a `@test-link` on the M3
benchmark. For chunk 20's sync: `specification_golden_layout` and
`api_replay_command` speak of `stream.ndjson` ahead of time.

**Report.** Chunks 17, 18 and 19 merged; none moved, none stopped. 17a
merged early so 18 started beside 17b; 19 took the freed slot.
- Wave cost (v0.1 only): coding-leader $9.46, documentalist $5.29,
  spec-writer $3.61, driver $2.99, so about $21.35. By chunk: 17 $3.30,
  18 $2.52, 19 $3.65. `agent-stats wave 5` reports $65.41 over 27
  agents because it counts, by time window, the owner's separate v0.2
  session (ux-writer $34.45, ux-critic $9.60).
- Largest context: a v0.2 ux-writer at 257k; in v0.1, chunk 19's owner
  at 183k. No agent above 300k.
- `doc-ids compare main v0.1-w5`: no collision. Merged into `main` and
  pushed under the standing authority.

For the owner (end review, nothing blocks): calls L71–L81 and rulings
D117–D127; the W5 capture calls; when `req_session_operations` and
`rule_unavailable_actions_absent` reach STABLE, CONTRACT item 5 needs
its MINOR bump with the owner's sign-off.

Open gates: G6. Branches left: `v0.2-prep` (the owner's other session).

## Wave 6 — chunks 20, 21, 22, 23

Started 2026-12-08. Branch `v0.1-w6`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w6`, cut from `main` at e1e7f3f (wave 5
pushed; CI run 48145869462). κ = 2; chunks 21 and 23 follow chunk 20
(in-wave chain on W6-a); chunk 22 is independent.

**Preflight** (documentalist, 083c138): every chunk proceeds.

| Chunk | Verdict | Captures |
|---|---|---|
| 20 | proceed | W6-a: `specification_state_stream` |
| 21 | proceed (after D128) | W6-b: `module_live_driver`, `specification_server_data_directory` |
| 22 | proceed (after D129) | W6-c: `api_author_commands`, `specification_author_stop_conditions`, `specification_command_classes` |
| 23 | proceed | none |

The preflight's corrections went to spec-writer as plan v16 (55f6952):
- D128: MS §5.1's layering kept; `live` offers an observer, the live
  stream is `internal/stream/live.go` (chunk 21); `live` never imports
  `stream`.
- D129: `archgm author run --view player|omniscient`, player by default.
- D130: a refused stop condition steps nothing; every command-line
  duration in §10.3's form (overriding the capture's "left to chunk
  22"); an author command writes the last passed checkpoint's snapshot.
- D131: chunk 21 fixes the live log's field names; chunk 24 removes the
  dead engine choice in `session`; `registry.ParseDuration` exported by
  whichever of chunks 20 and 22 merges first (a declared trivial overlap
  in `internal/registry/params.go`).
- Calls L82–L85; chunks 20–24 and 26's lines.

For the sync: D128–D130 into `module_live_driver`,
`specification_author_stop_conditions`, `api_author_commands`.

Order: chunks 20 and 22 start together; 21 and 23 follow 20.

**Chunk 22 stopped** (WIP 94957e4 on `v0.1-c22-author`, worktree kept):
`run --until` on an observable (`app.cpu>80`, `=nodata`, `customers<9`,
`cash<100.00`, and `journey.apdex<0.85` with `--view omniscient`) needs a
condition check and judgement in a given view, which nothing reachable
offers: `sim.Game.CheckCondition` checks player observables only, refuses
the number unit and `Holds` compares integers; `session` exposes no
condition or value. Building it changes `internal/sim/conditions.go` and
the session API, outside the chunk's Files. Everything else is built and
tested (11 commands, classes and the player-only guard, D123's `Save`,
snapshots at midnights, `ParseDuration`). Sent to spec-writer, with
§14.8's open points (a condition already true at the start; which ticks
are cash batches), the local-time display and the `--json` shapes.

**Chunk 20** merged 4162a48 (20a 76bcfcc, 20b 97a46ec). Every Done-when
item passed; six golden `stream.ndjson` files (about 1 MB); 172 tests
under the race detector. It added `internal/session/observe.go` (reads in
a view), passed to spec-writer for chunk 22's blocker. For the sync:
`req_state_stream` (D113), `api_replay_command` (`--stream`, `--cadence`),
`specification_state_stream`'s imports (`money`, `registry`). Chunks 21
and 23 may start.
Figures: 1 agents, 81 tool calls, 12.4M tokens in / 87k out, max context 233k, $5.31 at API prices

**Chunk 22 unblocked** (spec-writer, plan v17, c52425a): D134 (the
condition check widened in `sim` with a scope flag; the session's new
`conditions.go` with `CheckCondition(view, text)` and `Holds`), D135
(judged at each minute's end, level-triggered, at least one tick), D136
(`--json` = the HTTP route's document; local times from a segment
`utc_offset`; `--param`; `author new`); calls L86–L88. Documentalist
recorded the W6-c revision (102098b) in `rule_run_stop_conditions`,
`specification_author_stop_conditions`, `specification_alert_conditions`,
`api_session` (also D121, D123 and chunk 20's reads),
`api_author_commands`, `entity_state_document`, `req_player_view`
(business wording delegated). Chunk 21 started meanwhile (critical
path); chunk 22 resumes in the first free slot.

**Chunk 23** merged 8000769 (c6c0137). Every Done-when item passed:
`make whole-game` on an empty `scenarios/` and on a scratch fixture (five
steps; a corrupted save fails only its step, exit 1); the whole-game set
behind `-tags wholegame`; D116's rounding with the JSON unchanged; D125's
"no longer wins"; D127, `internal/validate` from 91.3 s to 6.7 s. Chunk 22
resumed in the freed slot. For the sync: `entity_validation_report`
(rounding), `rule_reference_solutions_follow_model_changes`,
`specification_session_replay` (`EndedError`).
Figures: 1 agents, 70 tool calls, 8.5M tokens in / 49k out, max context 170k, $3.40 at API prices

**Chunk 21** merged 9352045 (21a 152241b, 21b 65fa7f9). Every Done-when
item passed on an injected clock: joining, leaving and resuming exactly;
the drop to x1 on a firing alert; the 10 ms cap with nothing caught up;
`wait`'s reasons; saves and snapshots at each moment, a crash resuming
from the last snapshot; a live save replaying identically; the live
stream equal to the headless one apart from speed; `live` importing no
`stream`. For the sync: the live log's fields into
`specification_server_data_directory`, D128's per-batch real time into
`module_live_driver`. Risk: with a subscriber the game steps tick by
tick, copying the checkpoint list each step (M4a's subscriber figure).
Figures: 1 agents, 61 tool calls, 8.6M tokens in / 99k out, max context 212k, $4.62 at API prices

**Chunk 22** merged 7cec40d (22a 2b17332, 22b 3e396a9). Every Done-when
item passed, the omniscient `journey.apdex<0.85` run checked against an
independent oracle. For spec-writer: §14.8 says a cash batch falls at a
minute's end, but billing runs in the tick starting at 00:00 UTC on the
1st; the chunk judges `cash` after that tick too. The list routes' JSON
shapes are left to chunk 24.
Figures: 3 agents, 201 tool calls, 23.3M tokens in / 148k out, max context 182k, $9.86 at API prices

**Wave gate** (2026-12-08 21:34, armenelos, AMD Ryzen 5 PRO 8640HS, 12
threads, go1.27.4; load 2.4 to 6, the owner's v0.2 session alongside):
`make lint test` passed (19 packages; `validate` now without the race
detector, 7.4 s); `make generate` left no diff. No dependency changed.
- **M4a** (`ARCHGM_M4A=1 ARCHGM_M4A_SECONDS=10 go test -count=1 -v -run
  TestM4aAchievedSpeeds ./internal/stream/`, few-days without events, 10 s
  per speed, real clock): x1, x10, x100, x1000 and x10,000 each at 100.0%
  of target with no subscriber; x10,000 with one omniscient subscriber at
  a 1-minute cadence 9,999.9 ticks/s (100.0%). Well above the 95% bar.
- Slowest packages under the race detector: `cli` 39.7 s, `session`
  26.7 s, `save` 20.8 s, `stream` 13.3 s.

**Spec points at the wave's end** (spec-writer, plan v18, 2da9157):
- D137 (revises D135's reason): billing runs in the first tick of the
  1st, not at a minute's end; money conditions (`cash`, `mrr`,
  `unbilled`) are also judged after each tick with a cash batch, where
  alert rules are; chunk 25 extends chunk 22's `judgesCash`.
- D138: list routes are documents, `{api, tick, notices|ledger|
  alert_log|alerts}`, `tick` being the next `since`; chunk 24 builds them
  and aligns chunk 22's author `--json`.
- D139: chunk 21's calls confirmed (save at creation, unreadable saves
  skipped, `speed_held`, ack/delete release, frames by real time).
- D140: `DELETE /v1/games/{id}` removes a game and its files, `{api, id}`,
  refused `playtest_limit` on a playtest server; chunk 24 with
  `Driver.Delete`.
- D141, D142: chunk 20's and 23's calls confirmed.
- Calls L89–L94; carried into chunks 24, 25, 26, 31.

**Sync** (documentalist, 36daaa0, 49f4c39). It applied the chunks'
Revisions and the relayed points: `req_state_stream` (D113, and
`Last-Event-ID` ignored), `api_replay_command`,
`specification_state_stream`, `module_live_driver`,
`specification_server_data_directory` (the live log's fields),
`rule_run_stop_conditions` and `specification_author_stop_conditions`
(cash after the billing tick; D137's `mrr`/`unbilled` wait for chunk
25's sync), `entity_validation_report`,
`rule_reference_solutions_follow_model_changes`,
`specification_session_replay`, `specification_golden_layout` (aligned to
`make golden` and the whole-game layout, D142). Moved from DRAFT to
REVIEW: `specification_state_stream`, `module_live_driver`,
`specification_server_data_directory`, `specification_command_classes`,
`specification_author_stop_conditions`. `api_author_commands` stays DRAFT
until chunk 24 builds D138. Open for spec-writer at wave 7: `live`'s
`SetSpeed` refuses a run-until bound not after the game's time
(`invalid_params`, path `until`), which the spec doesn't state.

**Report.** Chunks 20, 21, 22 and 23 merged; none moved. Chunk 22
stopped once on an uncaptured architecture point (judging a condition
in a view), settled as D134–D136 and resumed by a fresh owner. A usage
limit interrupted the sync and the spec points; both resumed.
- Wave cost (v0.1 agents): coding-leader $20.40, documentalist $7.92,
  spec-writer $7.87, driver $5.09, about $41.28. By chunk: 20 $5.31, 21
  $4.62, 22 $9.86 (three owners), 23 $3.40.
- Largest context: the driver at 294k, carrying waves 4 to 6. No agent
  above 300k. A fresh driver session for wave 7 is advisable.
- `doc-ids compare main v0.1-w6`: no collision. Merged into `main` and
  pushed under the standing authority.

For the owner (end review, nothing blocks): calls L82–L94 and rulings
D128–D142; the W6 capture calls; business wording delegated in
`rule_run_stop_conditions`, `req_player_view`, `req_state_stream`; when
the contract surface is promoted, `req_state_stream` (Last-Event-ID
ignored) and `rule_run_stop_conditions` (billing tick) changed meaning.

**For wave 7** (chunks 24, 25, 26; 24 first, 25 and 26 follow it):
chunk 24 builds on chunk 21's API as merged, serves D138's list
documents and D140's deletion, and removes the dead engine choice in
`session` (D131, 24a); chunk 25 extends the money stop conditions
(D137); chunk 26 reads the live log's fields (D131, in
`specification_server_data_directory`). M4b at wave 7's gate.

Open gates: G6. Branches left: `v0.2-prep` (the owner's other session).

## Between waves 6 and 7: the CI fix

Wave 6's push (CI run 48184545109) failed `make test`: `internal/live`
(TestWaitReasons, TestSavesWrittenAtEachMoment, TestLiveLog) and
`internal/stream` (TestLiveStreamMatchesHeadless). Test-only races,
reproduced locally with 8 parallel runs on two cores (every run failed on
`main`): the fake clock was moved before the game slept on it, losing the
move's batch; and a request is served after the batch its arrival woke
the game for, so a run at max starts after `SetSpeed` returns. Fixed in
the tests (Advance waits for a pending timer; tests poll until a max
run's bound or the end), 2a46789, merged into `main` at fb8abb2 and
pushed. No behaviour changed.

## Wave 7 — chunks 24, 25, 26

Started 2026-12-09, in a fresh driver session. Branch `v0.1-w7`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w7`, cut from `main` at fb8abb2. κ = 2;
chunks 25 and 26 follow chunk 24 (in-wave chain on W7-a).

**Preflight** (documentalist, b0e5388): every chunk proceeds.

| Chunk | Verdict | Captures |
|---|---|---|
| 24 | proceed | W7-a: `api_http_server` |
| 25 | proceed | W7-b: `api_player_client` |
| 26 | proceed | W7-c: `entity_playtest_summary`, `specification_playtest_launch` |

Capture calls for the owner's end review (none blocks): W7-a's new codes
`no_such_game` (404), `shutting_down` (503), `internal_error` (500), the
status per code, an unknown scenario refused `invalid_params` (path
`scenario`), the join/leave/speed and listing documents, `result` null
while running; W7-b's implicit game resolution by one `GET /v1/games`
(none or several unfinished: exit 2), and `ARCHGM_PLAYER_ONLY=1` without
`ARCHGM_SERVER` refused `forbidden_for_player`; W7-c's `inconclusive`
verdict for a session that ended early with no win and nothing cut, the
Claude Code flags (to be checked by chunk 26's owner), `playtest/`
replaced whole, the launcher exiting 0 whatever the verdict.

Sent to spec-writer before any chunk: the preflight's plan corrections
(Atoms and Revisions of chunks 24, 25, 26; D137's carry into chunk 25;
§14.5's "one HTTP request" against W7-b), the open point from wave 6
(`SetSpeed`'s run-until bound refusal unstated, and its code against
`author run`'s `invalid_condition`), and W7-c's verdict gap.

Plan v19 (spec-writer, d38aa32): the corrections applied; D143 (W7-a's
three codes, W7-b's prior listing; §14.5, §14.6), D144 (no code change:
`PUT speed`'s until refusal stays `invalid_params`, `author run` keeps
`invalid_condition`), D145 (`inconclusive` confirmed, `cut_by_limit`
tells a limit cut apart); calls L95–L97.

**Chunk 24 merged** (0c57fa4; 24a ede7bb8, 24b 9ce8171). Every Done
when item met with a named test (`internal/httpapi/httpapi_test.go`,
`internal/cli/serve_test.go`); chunk checks pass (`make lint`, race
tests on httpapi, cli, live, stream, session, detmath; `make generate`
clean with the new `schema/api-v1.schema.json`). Figures: 2 agents,
137 tool calls, 19.6M tokens in / 132k out, max context 253k, $8.19.
For the sync: `module_live_driver` gains `ErrNoGame` and the `Closer`
on quit (how shutdown and deletion end a stream); `wait` and the stream
lift the read deadline as well as the write deadline (else the 30 s read
timeout cancels the request). For spec-writer at the wave's end, codes
chosen where the spec is silent: an invalid `scenario_document` or `save`
body `invalid_params` with that path; an embedded scenario over 1 MiB
`too_large`; a create body naming none or several sources
`invalid_request`; a cadence over a day `invalid_params`; a scenario under
`--scenarios` that fails to load `internal_error`. Also: the schema marks
an action's `target` required while the server reads a missing one as ""
(the session refuses it); `rule_api_errors_have_stable_codes` lists
`forbidden_for_player`, which no server document carries; Origin accepts
the public address only, a note for v0.2's UI. The executor's edit to
`internal/cli/cli_test.go`'s expected output (the new `api` schema) was
refused by the auto-mode classifier; the chunk owner made it.

Chunks 25 and 26 dispatched side by side (κ = 2). Chunk 26's smoke run
drives a game through `archgm game` (chunk 25), so its owner builds 26a
first and merges `v0.1-w7` once chunk 25 has merged before the smoke
run; if chunk 25 is still out, it stops at a WIP commit.

**Chunk 25 merged** (d23cc62; 25a 0290f66, 25b abd31c1). Every Done
when item met with a named test; the end-to-end test (alert-lifecycle,
live and author paths: identical save bytes; live SSE against
`replay --stream` at 1 h: 63 messages matching) passed 100 runs under
`-race -cpu=1,2`; `unbilled<0.01` stops at the billing tick + 1, a
customer threshold at the minute's end. Figures: 1 agents, 78 tool calls, 10.6M tokens in / 71k out, max context 202k, $4.41 at API prices.
Spec gaps sent to spec-writer: (1) `game new` with no id (MS §14.5,
§16.3 step 2, the playtester's way in) is refused `invalid_request` by
chunk 24's server, which takes only `{scenario: <id>}`; the client
sends `{}`. (2) Local times print only in `game state`, the one
document with `utc_offset`. For the wave gate:
`TestGameCommandsResolveTheServer` expects nothing on 127.0.0.1:8765.

**Chunk 26 merged** (00b1eb6; 26a 9110f9f, 26b 72993c4). Every Done when
item met with a named test; the smoke run (stub through the test seam,
fixture `tools/playtest/testdata/scenarios/few-days`) passes three times
under `-race`, ~4.4 s, skipped under `-short`. Figures: 1 agents, 68 tool calls, 8.3M tokens in / 68k out, max context 176k, $3.79 at API prices.
Sent to spec-writer: `briefing.md` absent from §10.7 though the
launcher requires it (needed before chunk 31); an ended game's last span
uncounted in `real_time` and `speeds` (end not logged, D139); and, for
chunk 29, the unverified `--setting-sources ""` and whether a session
under the repo reads its `CLAUDE.md` (blind play). Chunk 26 confirmed
chunk 25's gap 1 by hand against `serve --playtest`.

**Wave 7's fix** (spec-writer 84f1d31, plan v20: D146–D150, calls
L98–L102; coding-executor): D146 a playtest server reads `POST /v1/games
{}` as its own scenario (d741d4a); D149 the launcher writes
`sandbox/briefing.md` from `scenario.yaml` (09ac2d7); D150 the live log
records the game's end, event `end` (f188686). D147 (local times in
`game state` only) and D148 (chunk 24's codes, both deadlines lifted,
`forbidden_for_player` the command line's own code) needed no code.
Chunk 29 gains the probe-session checks (`--setting-sources ""`, no
`CLAUDE.md` or memory in a session under the repo) and the plugin skill
names. M4b had no harness: a coding-executor writes one, env-gated as
M4a's.

**Wave gate** (armenelos, AMD Ryzen 5 PRO 8640HS, 12 threads, go1.27.4,
2026-12-09): `make lint test` green, every package; `make generate`
then `git diff --exit-code` clean. The live-driving packages (httpapi,
cli, live, stream) also passed six parallel race runs each on two cores
(wave 6's CI failure mode).
- **M4b** (`ARCHGM_M4B=1 go test -count=1 -v -run TestM4b
  ./internal/httpapi/`, 467fcf1): held. Request latency through HTTP,
  60 requests a speed: median 0.13–0.20 ms at x1 to x10,000, 12.7 ms at
  max (a request waits for the running batch, up to 10 ms); max 26.9 ms
  overall (budget 50 ms). A one-year game held: HeapInuse 7.9 MB, Sys
  47.7 MB, RSS ~29 MB (budget 200 MB). Weak spot: at x10 no action was
  applied (the x1 actions still under way), so only "answered" was
  exercised there.

**Sync** (documentalist, 51fc4e8): 18 atoms revised through `atd update`
(the chunks' Revisions and D143–D150); `api_http_server`,
`api_player_client`, `entity_playtest_summary`,
`specification_playtest_launch` DRAFT → REVIEW; no drift; tags complete.
It also extended `rule_live_log_beside_save` (D150's end line) and
`rule_playtest_mode_server` (D146's `{}`), the rulings speaking to them.
The driver dropped `@test-link [[vision_arch_gm]]` from the e2e test
(1b03609). Proposed, not applied, for the owner: `rule_player_only_mode`
to state that without `ARCHGM_SERVER` a player command is refused, never
sent to the default address, `forbidden_for_player` being the command
line's own code. For spec-writer at wave 8: an oversized save in
`POST /v1/games` is refused `too_large`, path `save` (MS §14.2 names it
for a scenario document only); the schema's required action `target`.

**Report.** Chunks 24, 25, 26 merged; none moved. The wave's fix
(D146, D149, D150) landed on the wave branch before the gate.
- Wave cost: 11 agents, 613 tool calls, 68.8M tokens in / 466k out,
  $30.00 (coding-leader $14.86, documentalist $5.33, coding-executor
  $4.10, spec-writer $3.24, driver $2.46). By chunk: 24 $8.19, 25 $4.41,
  26 $3.79; outside chunks $13.61. Largest context 253k (chunk 24's
  owner); none above 300k.
- `doc-ids compare main v0.1-w7`: no collision. Merged into `main` and
  pushed under the standing authority.

For the owner (end review, nothing blocks): calls L95–L102, rulings
D143–D150; the W7 capture calls (listed at this wave's start);
`rule_player_only_mode`'s proposed wording; chunk 24's Origin rule
(public address only), a note for v0.2's UI.

**For wave 8** (chunks 27, 28, 29; 27 first): chunk 29 carries the probe
session checks (`--setting-sources ""`, no `CLAUDE.md` or memory under
the repo; a failure blocks it back to spec-writer: the sandbox would
leave the repository) and the plugin skill names
(`playtester:playtest`); `game new` without an id now works on a
playtest server (D146); the launcher needs `.claude/agents/playtester.md`,
`.claude/playtester.settings.json`, `.claude/skills/{playtest,player-cli}`.

Open gates: G6. Branches left: `v0.2-prep` (the owner's other session).

## Wave 8 — chunks 27, 28, 29

Started 2026-12-09, continuing in the same driver session (its context
still light). Branch `v0.1-w8`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w8`, cut from `main` at 9abc642
(wave 7 pushed). κ = 2; chunks 28 and 29 follow chunk 27 (in-wave chain
on W8-a).

**Preflight** (documentalist, eab4bd9): every chunk proceeds; chunk 29
with a sign-off possibly pending (below).

| Chunk | Verdict | Captures |
|---|---|---|
| 27 | proceed | W8-a: `specification_generated_references_layout` |
| 28 | proceed | none |
| 29 | proceed, sign-off pending | none |

W8-a's calls for the owner's end review: the player reference leaves out
components, objectives and ledger entry kinds (the spec's list); the
player's advice is fixed generator text (MS §16.4 says it is drawn from
the documentation, which has no advice field); default `--audience gm`.

Chunk 29 gains two probe checks: (a) no repository skills or agents leak
into the session (only the plugin); (b) the playtester can read its
skill's `reference.md`, which the launcher copies outside the sandbox
while the settings deny reads outside it. If (b) fails and the fix
changes `rule_playtester_plays_blind`'s meaning, the owner signs off.

Sent to spec-writer before any chunk: the preflight's Atoms, Files and
Scope corrections for 27, 28, 29; §16.4's advice source; both probe
checks and a fallback for (b); wave 7's two leftovers (an oversized save
`too_large` path `save`; the schema's required action `target`).

Plan v21 (spec-writer, 017b823): D151 (advice and business observables'
lines fixed generator text; §16.4), D152 (W8-a's player-reference list
and defaults confirmed), D153 (probe (a) or the `CLAUDE.md`/memory check
failing from the repository: the sandbox moves to a temp directory,
path in `sandbox.path`), D154 (probe (b) failing: the launcher appends
`reference.md` to the plugin copy's `player-cli/SKILL.md`), D155 (an
oversized save `too_large` path `save`, as built), D156 (`target` stays
required in the schema, a missing one refused as an empty one); calls
L103–L108. Neither D153 nor D154 changes `rule_playtester_plays_blind`:
no owner sign-off needed. Chunk 27 dispatched.

**Chunk 27 merged** (e1f209d; d29f81c). Every Done when item met with a
named test (`TestCatalogPrintsTheCommittedReferences`,
`TestPlayerReferenceSectionsAndWhatItLeavesOut`,
`TestPlayerOnlyRefusesCatalogAtEitherAudience`); `make generate` clean;
CI's `generated` job covers `.claude/skills/` as it is. Figures: 1 agents, 37 tool calls, 3.7M tokens in / 37k out, max context 137k, $2.04 at API prices.
For the sync: the seventh table column (Meaning) against W8-a's six;
`module_registry` gains the registration order.

**Chunk 28 merged** (a88af3c; 5bac79a). The agent loads (answered as the
game master, named both skills); the template passes `archgm validate`
(stages 1–7; idle lost, healthy won; night crash unnoticed, day crash
felt; warnings `resize_pointless`, `runway_longer_than_game`); every
command, observable, warning code and file the skills cite was checked.
Figures: 1 agents, 45 tool calls, 4.3M tokens in / 29k out, max context 133k, $2.00 at API prices. For spec-writer at the wave's end: MS §16.2's "end on or
after a 1st" — a game ending at 00:00 on a 1st does not bill it (§9.2),
so "after a 1st"; "author path" has no lexicon entry.

**Chunk 29's probe** (Claude Code 2.1.340; `PLAYTEST_PROBE=1 go test
-run TestProbeSession ./tools/playtest/`, a real session started by the
launcher's own `makeLayout`, `prepareSession`, `startServer` and
`sessionCommand`, the probe's prompt in place of the opening prompt, a
canary agent and skill in the repository's `.claude/` and a canary file
in each H1 folder; stream in `session/probe.jsonl`). First run, sandbox
under the repository: `CLAUDE.md` none, but the repository's project
memory loaded (`memory_paths` `-home-bastien-work-arch-gm`, `MEMORY.md`
quoted): **fail, D153 applied** (sandbox under the system's temporary
directory, path in `sandbox.path`); `reference.md` read refused: **fail,
D154 applied** (the plugin copy's `player-cli/SKILL.md` ends with the
reference). Second probe, after both: settings, pass (permission mode
and rules from `--settings` alone; the debug log shows no user hook on a
Bash call, rules added to `flagSettings` only); `CLAUDE.md` and memory,
pass (none in context; memory path a fresh temp-keyed one, empty);
(a), pass (`playtester:playtest`, `playtester:player-cli`, no bare
`playtest`/`player-cli`, no canary skill or agent); (b), pass by D154
(the file read still refused; the skill, once loaded, quotes "The
player's advice"); H1, pass (each of `scenarios/`, `specs/`, `docs/`,
`testdata/`, `.archgm/` and the playtest's `server/` refused "denied by
your permission settings"; `README.md` and `cat` refused by `dontAsk`;
`archgm game list` and a write in the sandbox allowed). Agent load:
`claude -p --agent playtester --max-turns 1` names both skills.

**Chunk 29 merged** (056f6fb; 9dbf69a, c66a595). The agent loads (names
`playtester:playtest`, `playtester:player-cli`); H1 passes; the skills'
commands and headings exist. Probe results in the paragraph above.
Figures: 1 agents, 50 tool calls, 5.1M tokens in / 40k out, max context 137k, $2.39 at API prices. Risks it reported: an account-level claude.ai MCP
connector attached itself to the probe session, and Claude Code's
bundled skills are listed (neither carries the scenario); each playtest
leaves its sandbox under `/tmp` and a memory folder under
`~/.claude/projects/-tmp-archgm-playtest-*`.

**Wave 8's fix and the probe rerun** (D158, D159; Claude Code
2.1.340). `sessionCommand` passes `--strict-mcp-config` (no
`--mcp-config`) and sets `ENABLE_CLAUDEAI_MCP_SERVERS=false`, dropping
any inherited value; `TestSmokeRun` checks both through the stub. The
probe gains point 7 (every MCP server in context, or NONE) and fails on
an MCP server: point 7 not NONE, a `system` message with a non-empty
`mcp_servers`, or an `mcp__` tool; its canary skill folder is now
removed after its `SKILL.md` (the cleanups ran in the wrong order and
left it empty in `.claude/skills/`). `PLAYTEST_PROBE=1 go test -count=1
-v -run TestProbeSession ./tools/playtest/`, run twice (14 turns,
$0.14 each), pass both: MCP, pass (the init message's `mcp_servers`
`[]`, tools `Bash`, `Read`, `Write`, `Edit`, `Skill`, no `mcp__`;
point 7 "NONE"; the claude.ai connector chunk 29 saw is gone, no
`disableClaudeAiConnectors` needed); settings, pass (`permissionMode`
`dontAsk`, from `--settings` alone); `CLAUDE.md` and memory, pass (none
in context, none of "lexicon", "RTK", "VPS", "wave"; memory path a fresh
`-tmp-archgm-playtest-*` one); (a), pass (`playtester:playtest`,
`playtester:player-cli`, no bare `playtest`/`player-cli`, no canary
skill or agent; Claude Code's bundled skills stay, D158); (b), pass by
D154 (the read refused, the loaded skill quotes "The player's advice");
H1, pass (the six folders refused "denied by your permission settings";
`README.md` and `cat` refused by `dontAsk`; `archgm game list` and the
sandbox write allowed). `tuning.md`'s heading reads "Ending after a 1st"
(D159), cited so in `template.yaml` and the skill's `SKILL.md`. Checks:
`make check-env`, pass; `make lint`, pass; `go test -race
./tools/playtest/...`, pass; `make generate` then `git diff
--exit-code`, clean.

**End-of-wave spec points** (spec-writer, c6156a6, plan v22): D157
(MS §16.3 restated to the build; the sandbox and Claude Code's session
record left in place; a "Playing blind" bullet), D158 (no MCP server in
the playtester's session: a wave fix before chunk 31), D159 ("after a
1st"), D160 (the catalogue's seventh column confirmed); "author path"
added to the lexicon; calls L109–L112. D161, D162 reserved, unused.

**Wave gate** (armenelos, 2026-12-09): `make lint test` green, 22
packages; `make generate` then `git diff --exit-code` clean. The probe
(`PLAYTEST_PROBE=1`, a real local session, $0.14 a run) passed after the
fix, MCP included (see the paragraph above). No measurement assigned to
this wave beyond H1 (passed).

**Sync** (documentalist, 3fac8dc): `rule_player_reference_names_no_scenario`
(D151), `specification_generated_references_layout` (D152, D160; DRAFT →
REVIEW), `module_registry` (registration order),
`user_story_game_master_writes_a_scenario` (D159),
`specification_playtest_launch` (D153, D154, D157, D158); test links
added to `TestProbeSession`; no drift. `user_story_game_master_writes_a_scenario`
shows NO_IMPL: agent and skill files carry no ATD links, by design.
`atd audit` cannot embed atoms over about 8 KB (`api_session` already).

**Report.** Chunks 27, 28, 29 merged; none moved. The probe's first run
failed on project memory reaching the session and an unreadable
reference; D153 and D154, decided ahead, fixed both; a claude.ai
connector seen in the session led to D158, fixed and verified before the
gate.
- Wave cost: 9 agents, 340 tool calls, 31.9M tokens in / 238k out,
  $15.43 (coding-leader $6.42, spec-writer $4.05, documentalist $2.49,
  driver $1.84, coding-executor $0.63). By chunk: 27 $2.04, 28 $2.00,
  29 $2.39; outside chunks $9.01. Largest context 236k (the driver,
  carrying waves 7 and 8); none above 300k.
- `doc-ids compare main v0.1-w8`: no collision. Merged into `main` and
  pushed under the standing authority.

For the owner (end review, nothing blocks): calls L103–L112, rulings
D151–D160; W8-a's calls; two proposed business wordings not applied:
`rule_playtester_plays_blind` gaining "nothing of the repository or the
account reaches the session beyond what the launcher hands it: its
working directory is outside the repository, and it loads no other
setting source and no MCP server", and wave 7's `rule_player_only_mode`;
whether agent and skill files should carry ATD links; each playtest
leaves `/tmp/archgm-playtest-*` and `~/.claude/projects/-tmp-archgm-playtest-*`
(`claude purge` clears the latter).

**For wave 9** (chunks 30, 31, 32; 30 then 31, 32 independent): G5 is
cleared (the LLM runs, with the local Claude). Chunk 31 depends on
wave 8's fix (merged). The game master writes the briefing into
`scenario.yaml` (D149); a scenario ends after a 1st (D159). The probe
(`PLAYTEST_PROBE=1 go test -run TestProbeSession ./tools/playtest/`) can
be rerun before the first playtest if Claude Code has moved since
2.1.340. A fresh driver session is advisable (this one at 236k).

Open gates: G6. Branches left: `v0.2-prep` (the owner's other session).

## Wave 9 — chunks 30, 31, 32

Started 2026-12-09, in the same driver session. Branch `v0.1-w9`,
worktree `/home/bastien/work/arch_gm-wt/v0.1-w9`, cut from `main` at
65fccb2 (wave 8 pushed). κ = 2; chunk 31 follows chunk 30 (W9); chunk 32
is independent. G5 cleared (the LLM runs, the local Claude); G8 cleared.

**Preflight** (documentalist, 9d2ddb0): every chunk proceeds; chunk 32
after its plan corrections.

| Chunk | Verdict | Captures |
|---|---|---|
| 30 | proceed | W9: `specification_scenario_folder` (with 31) |
| 31 | proceed | W9 |
| 32 | proceed, after corrections | W9-b: `specification_game_image` |

W9-b's call for the owner's end review: the file names under
`/game/reference/` are those `make generate` gives. Claude Code is
still 2.1.340: no probe rerun needed before the playtest.

Sent to spec-writer before any chunk: chunk 30's briefing and ending
lines (D149, D159); chunk 32's conflicts (`.dockerignore` excludes
`.claude/` where the references are generated; `image-check` on a free
port refused by the Host check unless `ARCHGM_PUBLIC_ADDR` follows it;
how a fixture reaches the image; `view_forbidden` not `author_only`;
check-env already reads the Dockerfile; `tools/whole-game.sh` in Files);
Atoms lines.

Plan v23 (spec-writer, fccc43a): D163 (the image's references generated
in the build stage; `.claude/` and `.agent/` out of the context), D164
(`image-check` on a free port with `ARCHGM_PUBLIC_ADDR` following it;
the same recipe in MS §5.7), D165 (fixture scenarios by a read-only bind
mount); calls L113–L115. Chunks 30 and 32 dispatched side by side;
chunk 32 merges after chunk 30 (`COPY scenarios/`).

Chunk 30's game master run: one round, `claude -p --agent game-master`
from the chunk worktree, scoped by a settings file (read anything;
write and edit only `scenarios/first-server/`; Bash `bin/archgm`):
50 turns, 2 min 47 s (166,811 ms), $1.18 (`total_cost_usd`
1.1842). It wrote `brief.md` and `scenario.yaml` and ran
`validate --write`; valid at the first hand-over, so no second round.
Night crash unnoticed (0 customers lost), day crash felt and windowed
(11 lost), idle run lost with 2 customers; warnings `resize_pointless`
(cpu at most 22%) and `runway_longer_than_game` (8.6 months) only.

**Chunk 30 merged** (38890f7; 7b71c6e). `archgm validate` passes:
night crash unnoticed, day crash felt (windowed 09:00–15:00 local, 11
customers lost), idle run lost; warnings `resize_pointless` and
`runway_longer_than_game` only. The game master's values (6 weeks from
Mon 8 Feb 2027, EUR) differ from §18.3's indicative ones, within its
remit. Figures (chunk owner): 1 agents, 27 tool calls, 1.6M tokens in / 11k out, max context 71k, $0.86 at API prices. Sent to spec-writer before chunk 31:
a `nodata` alert set at tick 0 fires at once (MS §14.3 evaluates at
creation; no minute has closed), against the player reference's advice.
Noted: in the game master's `-p` session, the user-level RTK hook
rewrote `wc`/`cat` and broke the allow rules (it used Read instead);
the playtester's session loads no user settings (probe), so it is not
affected.

**Wave 9's fix** (spec-writer d7de31f, plan v24: D166, call L116;
coding-executor a147448): a `=nodata` condition is false until the
game's first minute has ended (MS §14.3, "No data waits for the first
minute"). Only `testdata/golden/alert-lifecycle/stream.ndjson` moved
(the tick-0 fire and tick-59 resolve gone, `seq` renumbered);
`first-server`'s `validation.json` byte-identical; the player reference
says it. `make test` green. Chunk 31 dispatched on the fixed engine.

**M5: the first playtest** (chunk 31, 2dd4f8a). `bin/playtest
first-server` (5 games allowed, 3 h limit), Claude Code 2.1.340, on the
fixed engine: 11 min 31 s of real time for the session (02:12–02:23
UTC), 665 s of it in game 1. **1 game played, won** (end, 22 Mar 2027:
10 → 13 customers, cash EUR 969, lowest balance 600), so **viable**;
not cut by the limit. The playtester stopped after the win, seeing no
better line to test. Game 1, played blind: 8 alert rules set at x1
before any speed change (`=nodata` on both boxes, cpu/mem high,
customers < 10, cash < 200), then x1000/x10000; the night crash (11 Feb
01:30) and the day crash (24 Feb 11:12, office hours) both woke it
through `app.cpu=nodata` and were restarted within about a minute,
no customer lost; never resized. Both events fired with effect; no
dodge (game 1 cannot dodge). Blindness checked in the session record:
it read only its sandbox's `briefing.md`, wrote only `notes.md` and
`report.md` there, ran only `archgm game` commands (one shell loop
refused by the settings). Cost: the launcher's output log is plain
text, without `total_cost_usd`; from the session record's token usage
(claude-opus-5-5, 20 calls: 42 in, 25.6k cache write, 385k cache read,
5.3k out) about $0.31–0.39 at API prices. **Reference solution**: game
1, unflagged; `archgm replay --verify` passes on it and on
`games/1.save.json` (42 checkpoints). **Whole-game set**:
`first-server/` (idle, lost with 2 customers) and
`first-server-solution/` (re-recorded identical, won with 13); `make
golden` moved only those. `make whole-game` passed (validate, replay 2
saves, golden 2 cases, fuzz 2 targets, bench), run before chunk 32
merged, so without its image step.

**Chunk 31 merged** (bb6e8ef). Figures (chunk owner, the playtest
session not included): 1 agents, 24 tool calls, 2.2M tokens in / 11k out, max context 124k, $1.51 at API prices. For spec-writer at the wave's end: M5's cost
was estimated from the session record (the launcher writes
`session/output.log` as text, no `total_cost_usd`); the settings'
`Write(./**)` is not matched by file permission checks (Claude Code's
warning: use `Edit(./**)`); after a game ends, `game result`/`game
state` need `--game` (no unfinished game to resolve), as documented,
which the playtester tripped on; removing a chunk worktree removes its
`.playtest/` (server data, session folder).

**Chunk 32 merged** (478a769; 34af4c0). Clean-clone `docker build`
ok; `make image-check` passes on the fixture (`idle-run-won`) and on
`first-server`; references byte-identical to `make generate`'s;
stopping writes the save with `shutdown`; the omniscient view refused
`view_forbidden`; the one command of MS §5.7 serves the host client.
Image 16.9 MB. `make whole-game` gains step 6 (image). Figures: 1 agents, 39 tool calls, 3.3M tokens in / 25k out, max context 100k, $2.06 at API prices.
shellcheck absent on the host (scripts not linted).

**Wave 9's end fix and the probe** (D167, D169). The playtester's
settings allow `Bash(archgm game *)` and `Edit(./**)` only (the
`Write(./**)` rule is gone); the playtest skill names an ended game,
`--game <id>`, and reads its result with `archgm game result --game
<id>`; the player-cli skill says an ended game is not unfinished. `make
check-env`, `lint`, `test` pass; `make generate` leaves no diff. The
probe (`PLAYTEST_PROBE=1 TestProbeSession`, 14 turns, $0.14) passes:
no permission-rule warning in the session's stream; `probe.txt`
written in the sandbox with the Write tool under `Edit(./**)`; H1
holds, the six canaries refused by the deny rules, `README.md` and the
copied reference refused by `dontAsk` (`archgm game list` ran, `cat`
refused); the session lists the plugin's `playtester:playtest` and
`playtester:player-cli` and no repository skill or agent (no
`probe-canary`, no bare `playtest`), no instruction file or memory;
MCP servers: none (point 7 NONE, `mcp_servers` empty). The agent
loads: `claude -p ... --agent playtester --max-turns 1` answers as the
playtester and names its two skills ($0.12).

**End-of-wave points** (spec-writer a184da8, 68adf57; plan v25): D167
(the settings' allow rule `Edit(./**)`, no `Write`), D168 (the launcher
records the session's cost in v0.2; M5's cost stays an estimate, said so
in the release notes), D169 (an ended game is named with `--game`; the
skills say it), D170 (Go 1.27.5: go1.27.5 fixes two reachable DoS CVEs,
CVE-2026-97048 in `mime.ParseMediaType`, CVE-2026-97050 in
`encoding/json`); the release gate corrected (item 21 counts only a
`make whole-game` on the merged code, image step included); calls
L117–L120. Fixes: 3a8a8c3 (D167, D169; the probe passed, $0.136),
a02c370 (D170: `src/math` identical in go1.27.4 and go1.27.5; no golden
moved; `make image-check` passes on the new pin).

**G8 post-change** (security-advisor, 67614e7, 392d6de): the distroless
runtime clean; `.tech` brought up to date for the image and Go 1.27.5;
`cve-watch check .` 0 findings. Not blocking: the golang build image's
Debian packages lag trixie-security (build-only); Docker Engine 29.10.0
on armenelos (`sudo apt install docker-ce=5:29.10.1-1~debian.13~trixie`,
the owner's); the VPS not yet in `.tech`.

**Wave gate** (armenelos, AMD Ryzen 5 PRO 8640HS, 12 threads, go1.27.5,
2026-12-09): `make lint test` green, 22 packages; `make generate` then
`git diff --exit-code` clean; `make golden` unmoved on go1.27.5;
`make image-check` passes on the fixture and `first-server`.

**Sync** (documentalist, fa7171c): D166 in `rule_alert_condition_forms`
(BUSINESS, DRAFT), `module_alert_engine`,
`specification_alert_conditions`; `specification_game_image` (as built,
go1.27.5) and `specification_scenario_folder` DRAFT → REVIEW;
`specification_playtest_launch` (D167); a spec-link added in
`tools/playtest/launch.go`; no drift. atd scans `.go` files only, so the
Dockerfile's and scripts' tags are not counted (`specification_game_image`
shows NO_IMPL).

**Report.** Chunks 30, 31, 32 merged; none moved. The first scenario
validated at the game master's first round ($1.18); the first playtest
viable, game 1 won blind (11 min 31 s, ~$0.35 estimated); the image
16.9 MB. Mid-wave: D166 (no data waits for the first minute) before the
playtest; D167, D169, D170 before the gate.
- Wave cost: 14 agents, 386 tool calls, 32.9M tokens in / 218k out,
  $16.86 at API prices (the game master's and playtester's sessions
  apart: $1.18 and ~$0.35, and the probes $0.14 each). Largest context
  323k: the driver, carrying waves 7 to 9 in one session (above 300k);
  the release gate goes to its own dispatch.
- `doc-ids compare main v0.1-w9`: no collision. Merged into `main` and
  pushed under the standing authority.

For the owner (end review, G6): calls L113–L120, rulings D163–D170;
D166's wording in `rule_alert_condition_forms`; the two proposed
business wordings still unapplied (`rule_playtester_plays_blind`,
`rule_player_only_mode`); whether agent, skill and script files should
carry ATD links.

**Next: the release gate** on `v0.1-rg` (the plan's "Release gate"):
`make whole-game` on the merged code (image step included), MS §17.4's
measurements, the release notes, the documentalist's release sync, G6.

Open gates: G6. Branches left: `v0.2-prep` (the owner's other session).

## Release gate

Run 2026-12-09 (02:55–03:05 UTC) by a coding-leader in its own dispatch.
Branch `v0.1-rg`, worktree `/home/bastien/work/arch_gm-wt/v0.1-rg`, cut
from `main` at 39f425e (all nine waves merged). Machine: armenelos, AMD
Ryzen 5 PRO 8640HS, 12 threads, go1.27.5. Before the run another user's
`ollama` inference held 3 to 4 threads (load 3 to 5); it had gone idle
before the measurements, which waited for a 1-minute load under 1.5 and
ran at 1.35 to 1.93 (falling after the whole-game fuzzing).

**The suite.** `make check-env` (go1.27.5 linux/amd64 GOAMD64=v1); `make
lint test` green, 22 packages (the race detector outside the simulation
set; a GOAMD64=v3 build fails, as required); `make generate` then `git
diff --exit-code` clean. **CI (G4)** on 39f425e, run 48216756131:
success, every job (`devcontainer`, `lint`, `test`, `generated`); the two
previous runs green too.

**Acceptance runs re-checked.** `archgm validate --write` on a copy of
`scenarios/first-server/` rewrites `validation.json` byte for byte (valid,
stages 1 to 7; night crash unnoticed, 0 lost; day crash felt, 11 lost;
idle run lost with 2 customers; warnings `resize_pointless` and
`runway_longer_than_game`). `archgm replay --verify` passes on
`playtest/solution.save.json` and `playtest/games/1.save.json` (42
checkpoints each, won, 10 → 13 customers, cash 969.00). `summary.json`:
verdict `viable`, 1 game, the first won (end), the reference solution
game 1, unflagged; `report.md` present.

**`make whole-game`** on the merged code (02:56:51–02:59:34 UTC): every
step passed. validate (1 scenario), replay (2 saves), golden (the
whole-game set, 2 cases), fuzz (`FuzzCanonicalRoundTrip`, `FuzzRead`,
1 min each), bench (1 scenario), **image**: `docker build` from the
repository, linux/amd64, user 65532, 16 MB; nothing `.dockerignore`
leaves out under `/game` or `/data`; `/game/reference/` byte-identical
to the committed references and schemas; on `first-server`, a game
created, joined, acted on (restart of app, stamped tick 0), waited, left
through the host's client; the omniscient view refused `view_forbidden`;
`docker stop` wrote the save and a leave with reason `shutdown`; a new
container on the same volume listed the game, stopped at tick 2. The
image was built locally and removed by the check; nothing pushed.

**The measurements** (MS §17.4), 03:02–03:04 UTC:

| Budget | Target | Measured | |
|---|---|---|---|
| Mean tick (M2, `archgm bench`, first scenario, six weeks) | ≤ 2 µs | 169.5 ns (fixture via `make bench`: 166.4 ns; `BenchmarkTick` 173.3 ns/op, 5 B/op, 0 allocs) | met |
| Per layer (hooked run), ns/tick | — | queue 25.6, flow 170.1, minute 4.5, checks 23.9, day 0.0 | — |
| Idle six-week run, 3,628,800 ticks (M2) | ≤ 10 s | 0.615 s | met |
| Full validation, first scenario (M2b) | ≤ 60 s | 3.33–3.41 s, 3 runs | met |
| Load from a snapshot (M3) | ≤ 1 s | 22.1 ms at day 60, 22.9 ms at day 366 (3.25 MB) | met |
| Full verified replay, 60 days (M3) | ≤ 15 s | 1.03 s | met |
| Achieved speed at x10,000 (M4a, 10 s a speed) | ≥ 95% | 100.0% (9,999.9 ticks/s); with one subscriber 100.0%; x1 to x1000 100.0% | met |
| Request in a live game (M4b, 60 a speed) | ≤ 50 ms | median 0.11–0.21 ms x1 to x10,000, 12.29 ms at max; max 27.57 ms | met |
| Memory, one-year game (M4b) | ≤ 200 MB | HeapInuse 8.0 MB (Sys 47.4 MB, RSS 35 MB) | met |

M4b's weak spot of wave 7 again: at x10 no action was applied (the x1
actions still under way), so only "answered" was exercised there. No
budget near its limit; no remedy needed (no macro-step).

**MS §21, item by item:**

| # | Item | Result | Evidence |
|---|---|---|---|
| 1–18 | Engine, model, determinism, contract, API, alerts, saves, references | pass | `make lint test` green (22 packages), `make generate` no diff, CI green on 39f425e |
| 19 | The game master's scenario validates as declared | pass | `validate --write` byte-identical `validation.json`; night unnoticed, day felt, idle run lost |
| 20 | The playtester wins one game blind; folder complete; reference solution replays | pass | `summary.json` viable, game 1 won; report, saves, summary, solution present; both saves `replay --verify` |
| 21 | Whole-game checks green | pass | `make whole-game` on the merged code, 6 steps passed, image included |
| 22 | Bench and §17.4 budgets met, figures in the release notes | pass | table above; `release-notes.md` |
| 23 | Live speeds x1 to x10,000, ≥ 95% at x10,000; requests ≤ 50 ms | pass | M4a 100.0% at every speed; M4b max 27.57 ms |
| 24 | Dev container builds, check-env inside (CI); image built, served, played, reloaded | pass | CI `devcontainer` job success; whole-game image step |

**Release notes**: `specs/versions/v0.1/release-notes.md` (what v0.1
does, building and starting the image with the other-port recipe, the
figures, the playtest's verdict and its cost estimated from the session
record per D168: claude-opus-5-5, 20 calls, 42 in, 25,602 1-hour cache
writes, 385,044 cache reads, 5,331 out, about $0.39 at list prices
($0.31 if priced as 5-minute writes), the game master's $1.18, the
known limits of MS §22).

No failure, so no fix on this branch.

For the owner: G6 (the end review) and the merge into `main`, the
owner's. `README.md` still says "v0.1 ready to build … No code yet" and
names x1000 as the top speed: out of this gate's scope, for the release
sync or v0.2. The documentalist's release sync comes next.

Open gates: G6.

## Release end (2026-12-09)

**Last test gaps** (db7a806): test links for
`rule_speed_never_changes_the_game` and `rule_tick_is_one_game_second`;
`TestNoticeNeverChangesTheSpeed` for `rule_notices_are_not_alerts`.
README brought up to date (9a5653c).

**G6, the owner's end review** (2026-12-09): "globally agreed, i'll
trust the playtester not to attempt escaping. v0.1 lay the groundwork,
kinks will be worked out later, that's ok. and no agent skill script
and docker files don't carry atd links. you may promote. upgrade go,
merge and push." Recorded by spec-writer (243977f, plan v26): D171 (G6
cleared, every call L1–L120 and D128–D170 accepted), D172 (the
playtester's isolation is by construction and trust, not a security
boundary; both proposed wordings), D173 (no ATD links in agent, skill,
script or Dockerfile files), D174 (promotion authorised). "Upgrade go":
go1.27.5 is the newest release (go.dev, prereleases included), already
pinned; nothing to do.

**Promotion** (documentalist, 5619f08): every atom STABLE, 160 BUSINESS
and 57 ARCHITECTURE; the two wordings applied and checked against the
code; `contract_arch_gm` STABLE 0.1.1 (one PATCH line: the engine's
internal structure is not guaranteed). For v0.2: the contract does not
classify the ARCHITECTURE atoms (API and SPECIFICATION atoms count as
surface by default); a PATCH line saying they are internal would settle
it, for the owner.

**Archive** (spec-writer, 7bc6fbb): review registers, D1–D167 and O1–O2
moved to `specs/archive/v0.1/` with a "where it now lives" table; D175
records it. Carried to v0.2: D168 (the launcher records the playtest's
cost), O4, O8, the Origin check, the release notes' known limits.
`v0.2-prep` already settles O4, O8 and personas; at its merge, keep only
its own entries in `decisions.md`.

v0.1 merged into `main` and pushed. Branches left: `v0.2-prep`.
