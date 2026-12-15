# v0.5 — Wave log

The wave driver's record of v0.5's build: one entry per wave (start,
preflight verdicts, chunks and their figures, the gate, the sync, the
merge). Plan: [build-plan.md](build-plan.md). Authoritative for what
happened; the plan holds what is to be built.

Each gated wave merges into `main` on the owner's word (G7); nothing is
pushed. κ = 2.

## Wave 1 — chunks 1, 2, 3

- **Start (2026-12-14):** the owner's word to start wave 1, at most two
  chunks in flight. G2 found done (ingestion 5cfbcee, sign-offs
  23a8367), G5 done (`v0.5-prep` merged in da56ecc). Branch `v0.5-w1`
  from `main` e53d217, worktree `/home/bastien/work/arch_gm-wt/v0.5-w1`.
  `chunk-cost plan`: peaks 205k (1), 201k (2), 220k (3); no split.
- **Preflight** (documentalist, 46b15b2): chunks 1, 2, 3 proceed, the
  v0.5 business atoms still DRAFT (owner confirmation pending, end
  review). Captures W1-a (chunk 1): specification_scenario_call_tree_types,
  _journey_requires, _third_parties, _workloads, _step_costs, _box_data,
  _caps, specification_component_resource_profile,
  specification_object_storage_component,
  specification_scenario_canonical_v05_defaults; W1-b (chunk 2):
  specification_flow_call_tree, _io_queue, _memory_per_class,
  _object_storage_response. Nine plan corrections found.
- **Plan v3** (spec-writer, 8d05da6): the nine corrections applied;
  D489 (NAS models are a new `enclosure` part kind; owner review),
  D490 (object storage's offer shape, `latency_ms` on the box; owner
  review, corrects W1-a), D491 (catalogue requirements revised), D492
  (confirms the `from`/`id` defaults). Chunk 3 gains capture W1-c;
  chunks 6 and 10 gain the enclosure and the removable disks' place.
- **Sent:** documentalist to correct W1-a for D490/D492 and record W1-c
  before chunks 1 and 3 start; chunk 2 dispatched (W1-b unchanged).
- **Captures after v3** (documentalist, 7de7f8c): W1-a corrected
  (specification_object_storage_component per D490,
  specification_scenario_canonical_v05_defaults per D492); W1-c
  recorded (chunk 3): specification_hardware_rate_fields,
  specification_part_kind_removable_disk,
  specification_part_kind_enclosure. For the sync: chunk 3's
  Revisions (module_hardware_catalogue, specification_hardware_kind_registries,
  req_hardware_catalogue, req_starting_hardware_catalogue per D491).
- **Chunk 1 dispatched** after 7de7f8c (chunk 3 waits for a slot).
- **Owner sign-off (2026-12-14):** "decisions agreed, v0.5 intent ok,
  ok to update the contract." spec-writer recorded D489/D490 approved
  as D493 (e234796). documentalist (e358144): 89 business atoms DRAFT →
  STABLE (the 80 new v0.5 atoms and the 9 v0.4 atoms 5cfbcee revised),
  Contract 0.2.0 → 0.2.1 with 12 atoms added to its surface (areas 2
  and 5, chosen by documentalist: object storage, policy kinds, three
  loss events, the disk gauge; set_policy, the backup and restore
  buttons, restore test, granted backup reports, backup notices).
  W1-a/b/c and chunks 1–3's Revisions wait for the sync.
- **Chunk 2 merged** (65ae748, merge 62c8d28): every Done when met
  (chain bit-identical incl. a 200-seed × 300-tick reference diff;
  siblings stop after a down subtree; the I/O queue waits and rejects,
  M/M/1 exact to 1e-9). Chunk checks pass; goldens and first-server's
  report unchanged; quality-chunk no figure worse. Calls the spec left
  open: `Class.Caller` (path index + 1, 0 = previous; chunk 4 sets
  it), a class's box after its caller's in index order, the full-disk
  cause wired, `Reached`/`Down`/`Share` outputs. For chunk 4/6's
  briefs: object storage has RAM 0 (the sim's memory integrals must
  skip it); an I/O backlog at a box with no I/O class that tick is
  dropped silently; the tree walk's O(n²) per path unmeasured (M1 at
  the gate). Figures: 1 agents, 48 tool calls, 4.4M tokens in / 71k
  out, max context 126k, $2.90 at API prices.
- **Chunk 3 dispatched** after chunk 2's merge.
- **Chunk 3 stopped** (WIP c448bfb on `v0.5-c3-hardware-rates`,
  worktree kept): W1-c contradicts itself. The seven starting models
  get sourced rates, yet "left out at their defaults" cannot keep v0.4
  canonical JSON unchanged: canonical JSON writes each named model in
  full, and `hdd-4tb-nas`/`ssd-1tb` need different `iops` (office-server,
  power-cut, coworking-space, the hw-* goldens and the wholegame saves
  name them). Built so far: the `removable_disk` and `enclosure` kinds,
  the three new model files, tests, the regenerated references, the
  lexicon entry. Its proposal (a): rate fields optional in the kind
  spec, required of catalogue files by `hardware check`, and kept in a
  resolved scenario only when it uses them (chunks 6, 10). Sent to
  spec-writer to rule, then documentalist to correct W1-c.
- **Chunk 3 ruling** (spec-writer, 16988b3): the owner said re-recorded
  replays are acceptable; D494 (option c: a model resolved in full,
  rates included; the v0.4 hardware replays and three wholegame saves
  re-recorded once, only rates and derived hashes moving) and D495
  (rate values, sourced or stated assumptions; removable disk calls
  accepted; enclosure and removable disk placement limits added to
  chunks 6, 10); MS §5 and §14.3 amended; plan v4. Both for the
  owner's review. documentalist sent to correct W1-c.
- **Chunk 1 merged** (4deed07, merge f3cdd74): every Done when met
  (six-box fixture loads and round-trips; an invalid fixture per code;
  every committed hash unchanged, `TestHashesUnchangedWithoutHardware`).
  Chunk checks pass; goldens and first-server's report unchanged;
  quality-chunk no figure worse. Outside its lists: `registry/engine.go`
  (`Component.Profile()`, `BoxSpec.LatencyMs`, `JourneyStep` fields,
  `StepFields`/`ReadSteps`), `content/journey_mix.go`,
  `scenario/values.go`, `validate/report_test.go` (six-box report
  skipped until chunks 4–6 play it). Deviations: workload drivers not
  yet registry entries (chunk 5 to move them; plan note owed); the
  site `latency_ms` of 1 left to chunk 6; `topology_not_supported`
  gone; zero segments refused as `no_active_segment`. Figures: 1 agents,
  138 tool calls, 23.5M tokens in / 115k out, max context 269k, $8.26
  at API prices (over the ~250k mark: the chunk ran 138 calls in one
  context, near its split line).
- **Owner on D494 (2026-12-14):** "indeed i expect the engine to evolve
  with version, so it stand to reason that replays will get to evolve
  as time goes on as well." Sent to spec-writer to record (with chunk
  1's notes for chunks 5, 6: drivers into registry entries, the site
  `latency_ms` of 1, the six-box report skip).
- **W1-c corrected** (documentalist, f21bb6d): five atoms per D494/D495.
  Flagged: `rule_more_boxes_changes_nothing_for_old_games` (STABLE)
  says old scenarios "hash as before"; its proposed one-sentence
  exception put to the owner.
- **Chunk 3 resumed** from WIP c448bfb with D494/D495 in its brief.
- **D496** (spec-writer, c6eb140): D494 owner-approved; MS §5 now
  states the general rule, golden replays evolve with the engine,
  re-recorded with a reason and logged, byte-identical where nothing
  calls for a change; Read first follows. Chunk 5 moves the workload
  drivers into registry entries; chunk 6 sets the site `latency_ms`
  of 1; the second of chunks 5, 6 to merge lifts the six-box report
  skip.
- **Owner (2026-12-14):** "replays can't be blocking engine
  evolution." documentalist revised, STABLE kept:
  `rule_more_boxes_changes_nothing_for_old_games` and
  `specification_scenario_canonical_v05_defaults`' interface (464516b),
  `req_more_boxes` lines 56, 63 (fff807f): old scenarios play as
  before; hash, saves and replays change only for a logged engine
  change. Then: "golden replays are here to validate drift within a
  known version. Note though: we should still be somewhat smart about
  trashing old replays." spec-writer recorded D497 (19655e7): a replay
  guards drift within a version; a changed one that still exercises
  something is re-recorded, dropped only when its coverage is gone or
  duplicated, said and logged (MS §5, Read first).
- **Owner (2026-12-14):** "old test scenario may need to be upgraded
  as the engine evolve". D498 (spec-writer, d70fdfa): committed
  scenarios and fixtures are upgraded rather than the engine bent,
  re-validated, replays re-recorded, reason logged; MS §5, §29 item 1,
  Read first (which reads every "unchanged" in chunks 4, 7, 12, 13,
  15, 17, 19 and the chunk checks as "or upgraded with its reason
  logged"); a `scenarios/` change goes through the game master.
  documentalist (c9df6ed): `req_more_boxes`,
  `rule_more_boxes_changes_nothing_for_old_games`, `rule_golden_replays`,
  `rule_old_scenarios_play_unchanged` aligned. Contract's "format 1
  loads in every later engine under this MINOR" kept: loading is not
  playing; the owner expects scenario upgrades "especially ... when we
  add the software layer", which the driver proposes as a contract
  MAJOR and scenario format 2 with an upgrade path in that version's
  spec (owner's answer pending).
- **Owner (2026-12-14):** "old records/replay may be kept to ensure
  comparison and checks (should it prove necessary). We won't keep
  them forever." D499 (spec-writer, c570e94): kept beside the new one,
  marked with its version, pruned at the latest at the upgrading
  version's milestone archive (spec-writer's default timing).
- **Chunk 3 merged** (dec9183, merge f97323b): every Done when met.
  `archgm hardware check` passes (13 models) and refuses a disk or
  line without its rates; every other replay, save and web golden
  byte-identical; first-server's report unchanged; `go test ./...`
  1,859 passed; quality-chunk no figure worse. **Re-recorded (D494),
  each save's diff only the models' `iops`/`mb_s`/`mbps`,
  `sources`/`assumption` and the scenario sha256 (scripted check),
  every checkpoint state hash unchanged:**
  `testdata/golden/hw-{doers,line-ticket,order,power-cut,power-cut-ups,rebuild,rebuild-ure,shortage,switch}/game.save.json`
  (streams and results byte-identical);
  `testdata/wholegame/{office-server,power-cut,coworking-space}-solution/game.save.json`
  (embedded scenario replaced by the shipped one first; streams,
  results byte-identical, each still wins); `validation.json` (sha256
  line only) under `testdata/scenarios/valid/{first-server-hardware,hardware-minimal,hw-cuts-no-ups,hw-hidden-model,hw-past-retirement,hw-priced-size,hw-unrepairable,v04-reference}`
  and `scenarios/{coworking-space,office-server,power-cut}/` (the
  latter outside Scope's list, sha256 only). No old copies kept (D499
  allows it). Calls: rate ranges, a switch always written with its
  rate, no change needed in `hardware.go`/`catalogue.go`. For the
  gate: five source URLs (HW-33 to HW-37) left as "exact page to
  confirm" though D495's researcher found them. Figures: 4 agents,
  198 tool calls, 14.7M tokens in / 112k out, max context 140k, $6.85
  at API prices (both owners of chunk 3).
- **Wave gate** (coding-executor, 2026-12-14, on 2ca8bf8): all pass, no
  fix. `make lint test` (web 722 tests), `make generate` clean, goldens
  check mode, `doc-ids lint spec`, `doc-get lint plan` (23 chunks, 0
  unresolved), first-server report identical (`validate --write` takes
  the scenario.yaml path), `archgm hardware check`, `make quality` (no
  figure worse). **M1** (AMD Ryzen 5 PRO 8640HS, Go 1.27.5 amd64
  GOAMD64=v1, idle, ~14:00 UTC): first-server 296 ns/tick (main 218;
  ≤ 2 µs), v03-reference 1,513 ns (main 1,200; ≤ 5 µs), v04-reference
  1,534 ns (main 1,227); allocations unchanged. Chunk 2's tree walk
  costs ~+30% a tick, within budget. Source URLs HW-33 to HW-37 filled
  in, HW-08 confirmed (f666c6e; no model file touched).
- **For the owner (end review):** the Contract's 12-atom list; D495.
- **Wave sync** (documentalist, 15cebfc, 4a33fe9): chunks 1–3's
  Revisions applied (`entity_scenario`, `module_content`,
  `specification_scenario_canonical_json`; `api_flow_step`, the two
  flow-call atoms, `Class.Caller` ratified; the four hardware catalogue
  atoms). 14 captures DRAFT → REVIEW; kept DRAFT:
  `specification_scenario_workloads` (chunk 5),
  `specification_object_storage_component` (chunk 6),
  `specification_part_kind_removable_disk` (D495). No tags missing.
  `entity_scenario_finding`'s stage-3 codes fixed to chunk 1's code
  (driver-approved record-to-code fix). No dependency changed: no
  security check. `doc-ids compare main v0.5-w1`: 0 collisions.
- **Figures** (`agent-stats wave 1`): 1h05, 21 agents, 683 tool calls,
  68.7M tokens in / 501k out, $29.20 at API prices. By role:
  chunk-builder $16.11 (55%), driver $4.84, spec-writer $4.62,
  documentalist $2.90, web-researcher $0.50, coding-executor $0.23. By
  chunk: 1 $8.26 (max context 269k, the only agent over 250k: 138
  calls in one context, near its split line), 2 $2.90, 3 $6.85; outside
  chunks $11.18 (38%: the preflight corrections and six owner rulings
  mid-wave).
- **Merged** into `main` on the owner's word ("yes", 2026-12-14):
  adfe073. Wave worktree, `v0.5-w1` and the chunk branches removed;
  nothing pushed.
- **State for the next driver:** wave 2 branches `v0.5-w2` from `main`
  (adfe073 or later). Wave 2's briefs carry: chunk 4 sets `Class.Caller`; object
  storage has RAM 0 (memory integrals skip it); an I/O backlog at a box
  with no I/O class is dropped silently; chunk 5 moves the workload
  drivers into registry entries; chunk 6 sets the site `latency_ms` of
  1 and restricts the enclosure's placement (D495); the second of 5, 6
  lifts the six-box report skip (all now in the plan's chunk text).
  Nothing open with the owner from wave 1: on 2026-12-14 the owner
  said "agreed for the contract and d495": D500 (D495 approved), D501
  (contract unchanged for v0.5; the software layer, v0.8, brings a
  contract MAJOR, scenario format 2 and an upgrade path; spec 224fcaa,
  roadmap note in `docs/roadmap.md`); documentalist f392ab4 (the 12
  Contract atoms confirmed, the two hardware catalogue requirements
  STABLE, `specification_part_kind_removable_disk` REVIEW). Still open
  for later: G6 (spec-writer's reference-scenario brief, before chunk
  17). Wave 2 is cleared by the owner; start it in a fresh session.

## Wave 2 — chunks 4, 5, 6

- **Start (2026-12-14):** the owner's word ("start wave 2"; at most two
  chunks in flight). Branch `v0.5-w2` from `main` dc30d7e, worktree
  `/home/bastien/work/arch_gm-wt/v0.5-w2`. `chunk-cost plan`: peaks
  212k (4), 195k (5), 211k (6); no split. Order: chunk 4 alone, then
  5 and 6 side by side (both depend on 4).
- **Preflight** (documentalist, 38b5aea): chunk 4 go with corrections
  (C1), chunk 5 go with corrections (C2, C3), chunk 6 go (C4 is chunk
  10's). Captures W2-a: `specification_sim_box_order`,
  `specification_sim_class_index`, `specification_state_gates_section`,
  `specification_state_back_edges_section`,
  `specification_state_io_backlog_section`,
  `specification_state_data_section`. Its own calls, for spec-writer's
  check: workloads last in the class index; the gates section's
  fixed length (a push not running holds 1); the new sections' layouts.
  Drift expected at the sync: `specification_site_reachability`,
  `specification_flow_call_classes_from_journeys`,
  `specification_scenario_workloads`,
  `specification_object_storage_component`.
- **Plan v5** (spec-writer, 54f94e3): D502 (`.blocked`'s minute
  integral in the gates section, per journey that `requires` another;
  the fixed-length push copies confirmed), D503 (a `workloads` section
  between `back_edges` and `io_backlog`; chunk 5 gains
  `encode.go`/`decode.go`), D504 (the I/O backlog section also present
  when a backup can run; its backup half is chunk 10's, W3-a). Layout
  calls, no behaviour change; none needs the owner.
- **Sent:** documentalist to revise the gates and io_backlog captures
  and record `specification_state_workloads_section` before chunk 4.
- **Captures after v5** (documentalist, a35d8f2): the gates section
  gains the blocked minute integrals (D502);
  `specification_state_workloads_section` recorded (D503, DRAFT); the
  io_backlog section follows it. Optional-section order: hardware,
  gates, back_edges, workloads, io_backlog, data, then durability
  (W3-a).
- **Chunk 4 built, stopped before merge** (2d38b09 on
  `v0.5-c4-layout`, worktree kept): every Done when met and every
  chunk check green (goldens 22 unchanged, first-server report
  identical, quality-chunk no figure worse). Stopped on an uncaptured
  layout gap: D502's per-push-event slots in the gates (and, by the
  builder's choice, back_edges) sections leave offer-started pushes
  without a slot and make overlapping occurrences of one push event
  share one; a save resumed while such a push runs differs. Builder
  proposes a length-prefixed list over the running pushes. **Sent to
  spec-writer** for a ruling. M2 (laptop, Ryzen 5 PRO 8640HS, go1.27.5,
  2026-12-14): first-server chain tick ~349 ns before and after (no
  measurable cost); v0.3/v0.4 references ~1,580/1,600 → ~1,220 ns, 7 →
  0 allocs; new six-box bench ~1,270 ns. Files outside its lists:
  `internal/flow/{flow,tree}.go` and tests (class index, back edges),
  `internal/scenario/types.go` (`CallTrees()`, `Requires()`). Expected
  drift at the sync, added: `api_flow_step` (`Back`, `Prev`, `ByBox`,
  `ClassRef`). Slip: one `sed -i` and one python splice in
  `internal/flow/flow.go`, covered by tests.
- **D505** (spec-writer, 95eb8a3; plan v6): the gates and back_edges
  sections save the running pushes' copies as a count then one entry
  per running push in list order, whatever its origin; supersedes
  D502's per-push-event slots (D502's blocked integrals stand). A
  layout call restoring save/resume equivalence; not the owner's.
  Chunk 4 gains a Done when (an offer's push and two overlapping
  occurrences saved mid-run resume to the same hash). Captures revised
  (documentalist, 1aa55dc).
- **Sent:** a fresh chunk-builder to resume chunk 4 from 2d38b09 with
  D505.
- **Chunk 4 merged** (2d38b09, e338990; merge 156da9f): every Done
  when met, D505's included (`TestRunningPushesResumeAcrossASave`:
  an offer's push and two overlapping background occurrences saved
  mid-run resume to the same hash; fails on the old encoding).
  Goldens 22 unchanged, first-server report identical, `go test` on
  sim/flow/scenario/save 1,216 passed, quality-chunk no figure worse.
  Calls: a shared `pushCount` helper and its refusal message. Risk: the
  new test relies on the fixed seed's draws putting two occurrences in
  two days (fails loudly otherwise).
  Figures: 3 agents, 170 tool calls, 21.1M tokens in / 130k out, max context 254k, $8.54 at API prices (both owners).
- **Sent:** chunks 5 and 6 side by side (κ = 2).
- **Chunk 5 merged** (9df79c8, merge bfad7c3), first of 5 and 6, so
  the six-box skip stays for chunk 6. Every Done when met (nightly
  window, webhook lost events under saturation, no workload no change,
  mid-minute save, the drivers in the catalogue and `WorkloadDrivers`
  gone). Goldens unchanged, first-server report identical, generate
  clean, quality-chunk no figure worse. Beyond its lists: the
  `WorkloadDrivers` registry (sixteen registries) in
  `internal/registry/`, the scenario's decode/schema/canonical reading
  it, `internal/sim/{state,segments,reach,layout_index}.go`.
  **Decided without stopping** (layout, merged; sent to spec-writer to
  rule): a workload's back edges saved in `back_edges` after the
  running pushes' part; "workload" a reserved identifier; its silent
  calls (success = λ1·p_admit, minute observables, 1 s threshold and
  timeout, internal first step makes no call, 0 on an inactive
  segment, outputs appended). Risk, pre-existing: a push on an inactive
  segment leaves boxes only its copies reach without their own fields.
  Relayed to chunk 6: it merges second, workload classes need its
  per-class resources. Figures: 1 agents, 109 tool calls, 14.2M tokens in / 66k out, max context 203k, $5.11 at API prices.
- **D506** (spec-writer, 3ee132c; plan v7): chunk 5's calls ratified
  as built, no fix: a workload's back edges in `back_edges` after the
  running pushes' part; `workload` reserved (MS §10,
  `specs/scenario-format.md` §3, which also gains the missing
  `social`); the observables' definitions written into MS §10. **For
  the owner (information):** a new reserved name tightens D501 (a
  format-1 file with a segment or box named `workload` is now
  refused), as `social` did in v0.3; no committed scenario uses it.
  For the wave sync: `specification_state_back_edges_section`,
  `req_scenario_values`, `specification_observable_names`,
  `rule_workloads_beyond_customers`, `rule_workload_drivers`,
  `rule_third_party_events_lost_when_rejected` (and
  `specification_state_workloads_section` if it describes outputs).
- **Chunk 6 merged** (7c9567e, merge febe7da), second: the six-box
  fixture's `notYetPlayed` skip removed and its `validation.json`
  committed. Every Done when met (50 GB read holds the disk 6.8 min and
  slows the queries' I/O; a full disk rejects writes and serves reads;
  `disk_too_small`; storage billed on the 1st, across a save; the
  enclosure refused out of place; NAS 1 ms, cloud 20 ms). On the merged
  result: go test 1,414 + 90 passed, goldens 22 unchanged, generate
  clean, first-server identical, hardware check, quality-chunk no
  figure worse. Slip caught by the builder: its squashed commit first
  reverted D506's spec edits; restored (`specs/` identical to
  f1e8e40, checked). Beyond its lists: `internal/scenario/{hardware,schema}.go`
  (the box's `enclosure`), `internal/sim/{state,segments,workloads,tick,orders}.go`,
  `internal/session/act.go` (`checkRefused`), `internal/content/part_kinds.go`,
  new registry surfaces (`RefusingAction`, `StateView`, `Refusal`,
  `Profile.Housed`, `SiteDefaults`, `Installation.Housing`).
  **Open, sent to spec-writer:** `writes_kb` at an object-storage step
  grows nothing (no stored-size slot; cloud storage lines $0 until
  chunk 10's copies); a NAS's size still needs `price_gb_month`
  against D490; refusal path `params.size` vs the spec's `size`; an
  object-storage step without `io_ops` may fail the flow (validator
  unchecked). Figures: 1 agents, 191 tool calls, 37.4M tokens in / 122k out, max context 328k, $11.46 at API prices. **Over 300k context (332k):** one owner,
  190 calls, the chunk at its projected peak plus chunk 5's merge.
- **D507** (spec-writer, d7d25b6; plan v8): chunk 6's four points
  and its silent calls. Object storage holds only copies in v0.5:
  `writes_kb` refused where a box declares no `data`
  (`cost_not_for_kind` at object storage, new `writes_without_data`
  at a database), chunk 7; a NAS's size ratified as built,
  `hw_priced_size` warns on a NAS price ≠ 0 (chunk 7); path
  `params.size` ratified (chunks 8, 18; ux-writer to correct
  `ui_ux/flows/connection/handoff.md` and `ui_ux/specimens/box-v05.html`);
  `io_ops` required at object storage, `cost_required` (chunk 7).
  Silent calls ratified into MS §11, §20–§23. Two follow-ups into
  chunk 10: `<box>.disk` on every database when a backup can run;
  **the data cap must never shrink data** (chunk 6's `growData` cuts
  data when copies plus a capacity drop exceed it; unreachable before
  chunk 10's copies). **For the owner (information):** two new
  stage-3 refusals tighten format 1 as `workload` did (no committed
  scenario affected); a NAS keeps an unused size rather than change the
  format mid-wave. Atom changes for the sync listed in D507.
- **Sent:** ux-writer for the two `params.size` corrections.
- **ux D493** (ux-writer, de11c65): the resize refusal's path `params.size` in `ui_ux/flows/connection/handoff.md` and `ui_ux/specimens/box-v05.html` (D507).
- **Wave gate** (coding-executor, 2026-12-14, on 8b89232 → fdf958f):
  all pass, no fix. `make lint test` (24 Go packages, web 722 tests),
  `make generate` clean, goldens check mode, `doc-ids lint spec`,
  `doc-get lint plan` (23 chunks, 0 unresolved), first-server report
  identical, `archgm hardware check`, `make quality` (no figure
  worse). **M1** (Ryzen 5 PRO 8640HS, go1.27.5 amd64 GOAMD64=v1,
  ~15:30 UTC, load 2.5, not fully idle): first-server 382 ns (≤ 2 µs),
  v03-reference 1,247 ns (≤ 5 µs), v04-reference 1,292 ns; met.
  **M2 failed:** first-server against dc30d7e, alternating pairs,
  ~308 → ~405 ns. Driver's bisect (same machine, warm medians):
  dc30d7e ~308, chunk 4 ~348 (+40), chunk 5 ~360 (+10), chunk 6 ~435
  (+75). v03/v04 references faster than base (~1,600 → ~1,250). The
  six-box map can't be compared (the base refuses it). **Sent:**
  coding-executor to remove the chain map's cost without changing
  behaviour (gate fixes on `v0.5-w2`).
- **M2 gate fixes** (coding-executor, 2026-12-14): c6583ec, aba6716,
  83042d8 (chunk 6: disk capacity, backlog and latency only for boxes
  an I/O class reaches or object storage; sizes read by pointer;
  `DiskFull` only for boxes a write class calls), e0727c6 (chunk 4:
  `checkOutput` on bare arrays, names only on failure; `finite` as
  `v-v == 0`). No behaviour change: goldens byte-identical,
  first-server report identical, `make lint test` (web 722), generate
  clean, `make quality` no figure worse, 0 allocs a tick. **M2 after**
  (Ryzen 5 PRO 8640HS, 5 alternating pairs): first-server base dc30d7e
  median 298.7 ns, head 311.8 ns (+13 ns, ~4%); `BenchmarkTick` base
  308–316, head 311–313 (within noise); v03-reference ~1,490 → ~1,000,
  v04-reference ~1,520 → ~1,010. The remaining ~8 ns is the flow's
  per-tick `checkIndex`; skipping it would change the flow's contract,
  so it is left. Driver accepts M2 as met within noise (logged for the
  owner's end review).
- **Wave sync** (documentalist, dac7838): no Revisions lines on chunks
  4–6. Nine atoms DRAFT → REVIEW (the W2-a captures,
  `specification_object_storage_component`,
  `specification_scenario_workloads`); D506/D507 text into the
  SPECIFICATION atoms; expected drift aligned
  (`specification_site_reachability`,
  `specification_flow_call_classes_from_journeys`, `api_flow_step`,
  `api_registry_entry_interfaces`, `module_registry`,
  `specification_component_resource_profile`); one tag added
  (`internal/registry/engine.go`). **Held back for the owner:** the
  STABLE BUSINESS atoms D506/D507 touch (`req_scenario_values`,
  `rule_workloads_beyond_customers`, `rule_workload_drivers`,
  `rule_third_party_events_lost_when_rejected`,
  `rule_kind_gives_resources_step_gives_costs`,
  `rule_object_storage_kind`, `rule_resize_action`,
  `rule_disk_full_rejects_writes`, `rule_disk_gauge_host_metric`,
  `rule_cloud_storage_billing`); four are on the Contract's list. Open
  for later: `<box>.disk` and `.blocked` not named in
  `specification_observable_names`; the never-shrink data cap
  (chunk 10). Slip: one `sed -i` on an atom's version line. No
  dependency changed: no security check. `doc-ids compare main
  v0.5-w2`: 0 collisions.
- **Figures** (`agent-stats wave 2`): 2h24, 14 agents, 769 tool calls,
  98.5M tokens in / 497k out, $35.58 at API prices. By role:
  chunk-builder $24.50 (69%), spec-writer $4.70, driver $2.99,
  documentalist $1.88, coding-executor $1.20, ux-writer $0.31. By
  chunk: 4 $8.54 (two owners, the D505 stop), 5 $5.11, 6 $11.46 (max
  context 328k, the only agent over 300k: 191 calls in one context
  plus chunk 5's merge); outside chunks $10.47 (29%: four rulings, the
  gate, the M2 fix, the sync).
- **Owner (2026-12-14):** "Approve, no Contract bump" for the ten
  STABLE BUSINESS changes of D506/D507; the tightening treated like
  `social` in v0.3, the Contract as D501 says. Applied (documentalist,
  18d74fe): chunk 7's refusals "not yet enforced", chunk 10's
  never-shrink cap and every-database gauge "not yet built".
- **Merged** into `main` on the owner's word ("ok commit merge push",
  "once everything's done"), `--no-ff`, and pushed; wave worktree,
  `v0.5-w2` and the chunk branches removed.
- **State for the next driver:** wave 3 (chunks 7, 8, 9, 10) branches
  `v0.5-w3` from `main` after this merge. Its briefs carry: chunk 7
  builds D507's step-cost refusals (`cost_required` for `io_ops` at
  object storage, `writes_kb` refused at object storage
  `cost_not_for_kind` and at a database without `data`
  `writes_without_data`) and `hw_priced_size`'s NAS warning; chunk 8
  writes `params.size` and its fixture's NAS size priced 0; chunk 10
  builds the I/O backlog's backup half (D504, W3-a revises
  `specification_state_io_backlog_section`), the `<box>.disk` gauge on
  every database when a backup can run, and the data cap that never
  shrinks data (chunk 6's `growData` cuts it today; D507), and keeps
  `g.disk.writes` built through `layoutPath`. All in the plan's chunk
  text (v8). Open, not blocking: whether
  `specification_observable_names` lists `<box>.disk` and `.blocked`;
  the flow's per-tick `checkIndex` (~8 ns, a contract change to skip);
  a push on an inactive segment leaves boxes only its copies reach
  without their own fields (pre-existing). G6 (reference-scenario
  brief) still open before chunk 17. The owner said wave 2 could merge
  and push; wave 3 starts in a fresh session.

## Wave 3 — chunks 7, 8, 9, 10

- **Started** 2026-12-14 (fresh driver session): `v0.5-w3` cut from
  `main` at fe9a8cd, worktree `/home/bastien/work/arch_gm-wt/v0.5-w3`.
- **Wave preflight** (documentalist, cd3d08a): 7 PROCEED; 8, 9, 10
  PROCEED with notes. Captures (DRAFT, ARCHITECTURE): W3-a
  `specification_state_durability_section`,
  `specification_scenario_policies`, `specification_sim_transfers`,
  `specification_state_io_backlog_section` revised (present when a
  backup can run, then every I/O box, D504); W3-b
  `specification_v05_view_documents`,
  `specification_omniscient_lanes_block`. No Vision or Contract
  change. Chunk 7's step-cost refusals and chunk 10's never-shrink cap
  and every-database gauge lose their "not yet" caveats at the sync.
- **Sent to spec-writer** (plan corrections, before chunks 8–10): the
  durability section's order (transfer sequence number after copies,
  MS §22); `method` missing from MS §13's `policies:` example;
  `set_policy`'s delete shape undecided (to rule and log for the
  owner's end review); `internal` lane source covering workloads;
  chunk 8's owner choosing the JSON key names; the durability
  presence rule built per chunk as its fields land.
- **Chunk 7** dispatched beside the corrections (none touches its
  text), on `v0.5-c7-validator`.
- **For the owner:** `specification_observable_names` (STABLE v0.1)
  names neither `<box>.disk` nor `<journey>.blocked`, both built;
  documentalist proposes one bullet each, applied at the wave sync
  with the owner's sign-off. Chunk 8 is where the names reach hello
  and the stream.
- **Corrections applied** (spec-writer, ee3991c; plan v9): D508
  (`set_policy`'s target is the policy's id, settings replaced whole,
  a delete `params: {delete: true}` alone; `policy_exists` and
  `too_many_policies` path `target`, not D487's `id`), D509 (MS §13's
  `method`; `internal` = a workload with no `source`, `third_party` =
  a workload sourced by that third party; chunk 8's owner chooses the
  JSON keys; the durability presence rule grows per chunk: 9, 10, 11,
  13). Follow-up D510 (8ddef2a; plan v10): a creation sends
  `create: true`, refused `policy_exists` on an id that has a policy,
  so a new policy never overwrites one. **D508, D510 are calls for the
  owner's end review.**
- **Aligned:** documentalist b444aba, e20cfb0 (the four W3 captures to
  D508–D510); ux-writer 48e15ac (ux D494: path `target` in the
  backup-policy handoff and specimen), 4f056f8 (ux D495: New's Save
  sends `create: true`, Edit's doesn't).
- **Chunk 8** dispatched after b444aba, on `v0.5-c8-view`; chunk 9
  waits for a free slot (κ = 2).
- **Chunk 7 merged** (590ffb0, merge 8422ed1). Done when met: fixtures
  `circular-dependency`, `unused-box`, `unused-line`, `heavy-hitter`;
  invalid `cost-required-io-ops`, `cost-not-for-kind-writes` (a
  workload's step), `writes-without-data`; NAS priced 0.023 warned;
  first-server report identical; goldens untouched; quality no figure
  worse. Beyond its lists: `internal/sim/validator_reads.go`
  (`ClassLoads`, `BoxLoads`, read-only), `flow.IODemand` exported,
  the validator's `game` interface and ablation run. **Silent calls,
  to ratify:** one cycle warning per strongly connected group; heavy
  hitters on the healthy run, a source's share at the box's own peak,
  judged only at boxes with two or more sources, one warning per
  source and box; the report's optional per-run `map` block and
  top-level `loads` block; an "I/O box" is one where a step gives
  `io_ops`. Valid fixture reports re-recorded (`gateway-six-boxes`
  now warns an unused line and a heavy hitter, `two-segments`,
  `ends-on-renewal`, `account-not-renewed-in-healthy-run`). **For the
  gate:** `scenarios/launch-week` and `two-time-zones` committed
  `validation.json` now differ (a new `loads` block, warnings
  unchanged): re-validated through `game-master` (D498). Figures: 1 agents, 110 tool calls, 15.3M tokens in / 77k out, max context 220k, $5.66 at API prices.
- **Chunk 9** dispatched on `v0.5-c9-policies`.
- **Chunk 8 merged** (8c75abd, merge 7562c3c). Done when met
  (`TestMoreBoxesPlayerView`, `TestResizeOfferMarksSizesTooSmall`,
  `TestOmniscientStreamCarriesLanes`, `TestMoreBoxesFramesValidate`);
  goldens and first-server report unchanged; web 723 tests; quality no
  figure worse. **Wave-2 bugs the fixture exposed, fixed in the
  chunk:** a workload on a map with hardware crashed
  (`markWorkloadReach`, index −1; `TestWorkloadOnAMapWithHardware`);
  a box only a workload calls read NaN as `<box>.response`
  (`boxClassValue` now counts workload classes, moving
  `.calls`/`.admitted_calls`/`.response` where workloads call a box;
  `TestBoxOnlyAWorkloadCalls`). Beyond its lists: `internal/sim/calls.go`,
  `internal/session/observe.go`, `internal/stream/lanes.go`,
  `internal/cli/author_*.go`, `web/src/refusals.ts` and
  `messages.ts` (`disk_too_small` worded from the design, context
  `size`, `disk`). **Open, sent to spec-writer:** a box's data has no
  label in the format (MS §21.1 and the design name one); the player
  view's `lanes` on every map, the omniscient `lanes` only on a
  "more boxes" map (`view.moreBoxes`); the lanes block's minute means
  (the last whole minute, null before); the key names; the resize
  mark from the gauge's rounded percent. **For the gate:** e2e home
  listing with a new `ui-` scenario; bench (per-tick call rates).
  Figures: 1 agents, 152 tool calls, 27.3M tokens in / 101k out, max context 293k, $8.85 at API prices
- **Rulings on chunks 7, 8** (spec-writer, 9bd4d16; plan v11): D511
  ratifies chunk 7's calls (MS §8, §11.6, §23; the "I/O box" widens to
  every box whose kind has I/O when a backup can run, and the unused
  check counts a policy's source and targets: both in chunk 15). D512
  ratifies chunk 8's (lanes on every player map, omniscient `lanes`
  only on a v0.5 map, the latest whole minute's means, the key names
  in MS §21.5 "The names, as built", the resize mark's rounding,
  `<box>.calls`/`.admitted_calls`/`.response` over every class, MS
  §10). **D513, a call for the owner's end review:** the data block
  gains an optional `label` (default the id), the view's
  `boxes[].data[]` `{id, name, label}`, built in chunk 13 (wave 4).
  **For the wave sync (documentalist):** `specification_v05_view_documents`
  (key names, data `label`), `specification_omniscient_lanes_block`
  (presence, minute means), chunk 7's validator atoms (D511), the
  data block's atom (D513).
- **Owner (2026-12-14):** "ok agreed for both the new and old changes
  you wanted me to review": signs off adding `<box>.disk` and
  `<journey>.blocked` to `specification_observable_names` (applied at
  the wave sync), and approves this wave's end-review calls D508
  (`set_policy`'s shape, path `target`), D510 (`create: true`,
  `policy_exists`) and D513 (the data's optional `label`).
- **Chunk 9 merged** (d4acd35, merge 294f60e; one test-list conflict in
  `internal/avail/avail_test.go`, both kept). Done when met
  (`TestSetPolicyThroughTheSession`, `TestSetPolicyRefusals`,
  `TestSetPolicyCreatesChangesDeletes`,
  `TestEstimateMatchesAHandComputation`, `TestDurabilitySectionPresence`);
  goldens and first-server report unchanged; `go test ./internal/...`
  1979; quality no figure worse. Beyond its lists: registry `Boolean`
  parameter type, `PolicyAction`, `internal/registry/policy.go`
  (the policy's one format), session submission refusals and a policy
  pending namespace. **Silent calls, sent to spec-writer:** starting
  copies `copies: [{at, target, gb?}]` (≤ 400 per policy);
  `set_policy` listed once with `target_kind: policy`; `more_locked`
  ignores policy actions without the durability section (revises
  `module_availability`); a copy's `expires` and `what`, chain ids
  (negative for starting copies); the estimate's ways, counts,
  continuous figures, egress $0.09/GB without the free 100 GB, and new
  stage-3 rules. Atoms for the sync: `module_availability`,
  `specification_state_durability_section` (`expires`).
  Figures: 1 agents, 172 tool calls, 28.0M tokens in / 125k out, max context 286k, $9.43 at API prices
- **Chunk 10** dispatched on `v0.5-c10-runs`.
- **Chunk 10 split** by the driver, per its own split rule (five new
  source files; `chunk-cost` projected 220k, flags new>5, listed>8;
  chunks 8 and 9 ran 286–293k). 10a (runs, transfers, the button,
  egress, the backlog's backup half, the gauge, the never-shrink cap,
  `backup_failed`) dispatched on `v0.5-c10a-runs`; 10b (continuous,
  removable disks, couriers, the shipping notices, M5's map) after
  its merge. Chunk 9's calls sent to spec-writer meanwhile.
- **Rulings on chunk 9** (spec-writer, 46c0497; plan v12): D514
  ratifies its five calls (MS §13, §13.1, §13.2, §21.3, §22); **a call
  for the owner's end review:** a changed policy recomputes its
  copies' expiry, so a shorter retention removes older copies sooner
  (locked ones excepted). D515: a later incremental may extend a
  starting copy's chain; a run's way is the estimate's; one egress
  constant shared by the ledger and the estimate (the estimate per run
  without the free 100 GB). Chunk 11 gains `restore`'s `more_locked`
  exception. Passed to 10a's owner (running). No design change (the
  specimen's "about 2 min" RPO is an example; the server says 60 s).
  **For the wave sync:** `module_availability`,
  `specification_scenario_policies`,
  `specification_state_durability_section`, the estimate's atom.
- **Owner (2026-12-14):** "agreed": approves D514 (a changed policy
  recomputes its copies' expiry).
- **Chunk 10a merged** (da18071, merge b4c27a0; branch fast-forwarded
  to 46c0497 first). Done when met: `TestBackupAtPeakTakesLonger`,
  `TestTwoTransfersOnOneLineEachGetHalf`, `TestEgressCountsTheFreeHundredGB`
  and `TestEgressCountsTheFreeGB` (−$2.70 for 130 GB),
  `TestSaveMidTransferResumesIdentically`,
  `TestDatalessDatabaseShowsItsCopies` (with the D504 backlog),
  `TestCopiesStopGrowthNeverCut` (60 GB stays 60; chunk 6's cut gone).
  D514/D515 built (`ledger.EgressPerGB` shared; `expireCopies`).
  `go test ./...` 2054, web 723, goldens 22 unchanged, first-server
  identical, quality no figure worse (`flowPhase`/`addMinute` split).
  Beyond its lists: `sim/segments.go`, `sim/boxes.go`,
  `session/act.go`, `view/notices.go`, registry `PolicyRun`. **Gap,
  sent to spec-writer:** run reports have no place in the state
  (in-progress runs via `Game.Runs()` only). **Calls, sent to
  spec-writer:** the schedule from the epoch, the incremental size,
  database-target CPU, unqueued ends, a changed policy stopping its
  run, the button's refusals and skipped overlaps, egress booking, the
  failure order, layout groups 4 and 9, line identity; risk: an
  uncapped run fills a database's I/O queue even at night. Figures:
  1 agents, 102 tool calls, 15.2M tokens in / 90k out, max context
  231k, $5.92 at API prices.
- **Rulings on 10a** (spec-writer, 0dda3f9; plan v13): **D516**, run
  reports kept in the state: each policy's last 32 (start, end, size,
  `succeeded` | `failed` reason and target | `skipped` | `stopped`) in
  the durability section's policies group, built by 10b, shown by
  chunk 14; the W3-a capture names them. **D517** ratifies 10a's
  calls; a skipped scheduled run is a `skipped` report, a changed
  policy's stopped run `stopped`. **Calls for the owner's end review:**
  D516; D517's weekly runs falling on Thursdays (schedule from the
  Unix epoch), CPU charged at a database target (2,000 ms/GB), and
  the unthrottled default taking I/O from customers (the throttle and
  the hour are the player's answer).
- **Chunk 10b** dispatched on `v0.5-c10b-continuous`. Meanwhile:
  documentalist aligns `specification_state_durability_section` and
  `specification_sim_transfers` (D514–D517) for 10b; ux-writer words
  `stopped` in the box-details Runs table and Last run line (D516).
  **For the wave sync:** `rule_backup_run`, egress booking's atom.
- **Aligned for 10b:** documentalist 1b4759a (durability section's run
  reports and copy fields, transfers' chains, lines, failure order).
  ux-writer 6910346 (ux D496): `stopped` reads "stopped: the policy was
  changed" on the Last run line and in the Runs table; the
  owner-approved specimen `ui_ux/specimens/backups-v05.html` (D492)
  changed: its Thu run is now the stopped one, Thu's copy swapped for
  a Mon copy. **For the owner:** a glance at that specimen.
- **Chunk 10b merged** (3479b0e, merge a6353dd). Done when met:
  `TestContinuousWindowStopsAndPilesUp` (`shipping_stopped` once,
  29+ segments piling on the source disk, `shipping_caught_up`),
  `TestCarriedDiskReachesItsSite` (vault at arrival, courier $30.00,
  rotation, one copy per disk), `TestNinthOrCloudRemovableDiskRefused`
  and `invalid/out-of-range-removable-disks.yaml`, `TestRunReports`,
  `TestRunFailingLaterReportsItsFirstFailure`; saves with backlog,
  disks, trips and reports resume identically; 10a's tests pass;
  goldens and first-server unchanged; web 723 (types.gen +1.3k lines,
  `removable_disks` in every box variant); quality no figure worse.
  **10a defect fixed in 10b:** a save in the tick a run's transfer
  ended would not load (flow outputs saved against a changed layout);
  a finished transfer now ends in the next tick's run phase, so a run
  ends, copies and starts its next leg one tick later. Beyond its
  lists: `scenario/{hardware,schema,canonical}.go` (the box's
  `hardware.removable_disks`), `sim/hardware.go`, the M5 map
  `testdata/scenarios/valid/v05-backups/` (run: `make bench
  BENCH_SCENARIO=…` against the same file without `policies:`).
  **Silent calls, sent to spec-writer:** the field name; disk rotation
  and couriers bringing the oldest disk home; continuous to
  `where[0]` only; the log counted per UTC day (kept up to a day too
  long), the window's start computed from copies; a changed or deleted
  continuous policy drops its log; any way failure stops shipping; a
  skipped run's end = its start; a changed policy keeps its reports;
  no report for a button run refused at apply. Figures: 10b 1 agents,
  138 tool calls, 21.4M tokens in / 117k out, max context 246k, $7.78;
  chunk 10 whole: 2 agents, 240 tool calls, 36.6M in / 207k out, max
  context 246k, $13.70 at API prices.
- **Every chunk merged.** Before the gate: game-master re-validates
  `scenarios/launch-week` and `two-time-zones` (chunk 7's `loads`
  block, D498).
- **Rulings on 10b** (spec-writer, e79c8fe; plan v14): **D518**
  ratifies the timing fix, the field, rotation and the courier's
  return, the per-day log and computed window, a delete dropping the
  log, any way failure stopping shipping, the smaller calls, disks in
  transit landing. **D519** corrects three, built in chunk 11 (its
  scope, Changes and Done when revised): a continuous policy refused
  with more than one target; a change keeps the continuous log unless
  it changes `what` or the target (re-saving unchanged no longer wipes
  the window); the courier leaves at the run's end, not when its disk
  is written. **Calls for the owner's end review:** rotation and the
  single-disk failure; a delete dropping the log; one target for
  continuous; the log kept across a change; the courier at the run's
  end. Sent to ux-writer: the delete confirmation (the log and window
  go) and one destination for continuous. **For the wave sync:**
  `rule_backup_run`, `specification_sim_transfers`,
  `specification_scenario_policies`, the continuous and removable
  atoms.
- **Re-validation** (game-master): `two-time-zones` gains only
  `loads`; the five others identical. `launch-week` also gains a
  `heavy_hitter` (shops.report: 3.2% of app's calls, 57.1% of its
  processor at peak). Driver's call, logged for the owner: a true
  positive of D511's warning, accepted, explained in its `brief.md`.
- **ux D497** (ux-writer, 7e4fcde): a continuous policy shows one
  destination; its delete confirmation says the log and restorable
  window go; **its own addition, for the owner:** an edit changing
  What or the destination warns before Save that the log is dropped.
- **Wave gate** (coding-executor, 2026-12-14 ~19:35–19:55, on 7e4fcde):
  all pass, no fix. `make lint test` (web 723), `make generate` clean,
  goldens 22 in check mode, `doc-ids lint spec`, `doc-get lint plan`
  (23 chunks, 0 unresolved), all seven `scenarios/` reports identical
  (first-server included), `archgm hardware check`, `make quality`
  (no figure worse, baseline unmoved). **M1** (Ryzen 5 PRO 8640HS,
  go1.27.5 amd64 GOAMD64=v1, load 1.3–2): first-server ~329 ns
  (≤ 2 µs), v03-reference ~1,033 ns (≤ 5 µs), v04-reference ~1,058 ns;
  met. first-server across the merges: fe9a8cd 312, 8422ed1 287,
  7562c3c 305, 294f60e 295, b4c27a0 327, a6353dd 324, head 321–328
  (+4–5% on wave 2, the step at 10a; drift, far inside budget). **M5**
  (`v05-backups`, 7 alternating pairs): four policies running median
  1,128 ns/tick, idle 396 ns/tick (2.85×; no threshold set, no
  pathology).
- **Wave sync** (documentalist, 98869cf): no Revisions lines on chunks
  7–10. 13 atoms updated: `specification_omniscient_lanes_block`,
  `specification_scenario_step_costs` (caveat lifted),
  `specification_part_kind_removable_disk`,
  `specification_scenario_box_data` (D513 label, not yet built),
  `specification_state_io_backlog_section` → REVIEW;
  `specification_observable_names` (STABLE, owner-approved:
  `<box>.disk`, `.blocked`; D512's classes), `entity_validation_report`
  (D511), `module_availability`, `rule_retention_and_lock` (forced on
  the owner's D514 approval) updated, no Contract bump;
  `specification_v05_view_documents`, `specification_scenario_policies`,
  `specification_state_durability_section`, `specification_sim_transfers`
  stay DRAFT (each holds a not-yet item: chunks 11, 13). No tag
  missing (189 resolve). Drift checked by the driver: the player
  state document gains `lanes` on every map (chunk 8; D512), streams
  and goldens unchanged: the atom's amendment holds. **Held for the
  owner (STABLE BUSINESS, guard refused, no Contract bump):** caveat
  lifts on `rule_disk_gauge_host_metric` (Contract surface 5, no
  guarantee changed) and `rule_disk_full_rejects_writes`; D511–D519's
  refinements to `rule_circular_dependencies`,
  `rule_heavy_hitter_warning`, `rule_backup_run`,
  `rule_continuous_backup`, `rule_removable_media_and_courier`,
  `rule_cloud_storage_billing`, `rule_egress_charged`,
  `rule_policy_estimate`, `rule_data_named_apart_from_box` (once chunk
  13 builds the label). Chunks 11 and 13 lift the remaining not-yet
  marks. No dependency changed: no security check. `doc-ids compare
  main v0.5-w3`: 0 collisions.
- **Figures** (`agent-stats wave 3`): 2h21, 13 agents, 994 tool calls,
  138.5M tokens in / 728k out, max context 293k, $52.73 at API prices.
  By role: chunk-builder $37.64 (71%), spec-writer $6.45, driver $3.87,
  documentalist $2.63, ux-writer $1.57, game-master $0.37,
  coding-executor $0.20. By chunk: 7 $5.66, 8 $8.85, 9 $9.43, 10a
  $5.92, 10b $7.78; outside chunks $15.09 (29%: six rulings D508–D519,
  their alignments, the re-validation, the gate, the sync). No agent
  over 300k (chunk 8 293k, chunk 9 286k: both near; chunk 10's split
  kept its halves at 231k and 246k).
- **Owner (2026-12-14):** "approved, merge and push": signs off the
  STABLE BUSINESS edits held at the sync. **Not applied:** auto mode
  refused documentalist's `atd update --force` (the approval reached
  it relayed, not from the owner); the driver did not work around it.
  The edits stay pending for the owner to run or allow (see "State
  for the next driver").
- **Merged** into `main` (a6c37a6, `--no-ff`) on the owner's word and
  pushed; wave worktree, `v0.5-w3` and the chunk branches removed.
- **State for the next driver:** wave 4 (chunks 11, 12, 13, 18, 19)
  branches `v0.5-w4` from `main` at this merge. Open: (1) the eleven
  owner-approved STABLE BUSINESS atom edits, as documentalist proposed
  in the wave 3 sync (caveat lifts on `rule_disk_gauge_host_metric`,
  `rule_disk_full_rejects_writes`; D511–D519 into
  `rule_circular_dependencies`, `rule_heavy_hitter_warning`,
  `rule_backup_run`, `rule_continuous_backup`,
  `rule_removable_media_and_courier`, `rule_cloud_storage_billing`,
  `rule_egress_charged`, `rule_policy_estimate`,
  `rule_data_named_apart_from_box`, D519's items and the label marked
  not yet built): need `atd update --force`, which auto mode blocks
  for an agent; the owner runs it or allows it, then documentalist
  applies them (wave 4's preflight is a natural place). (2) Chunk 11
  builds D519's three corrections (one target for continuous, the log
  kept across a change, the courier at the run's end), reuses
  `sendCourier` for a restore's fetch, and adds `restore`'s
  `more_locked` exception; chunk 13 builds D513's data `label` and
  completes the durability presence rule; both lift their atoms'
  not-yet marks. (3) Still awaiting the owner's end review: D516,
  D517, D518, D519, the driver's `launch-week` heavy-hitter call, ux
  D497's added warning, and the edited specimen
  `ui_ux/specimens/backups-v05.html` (ux D496). (4) G6 (the reference
  scenario's brief) still open before chunk 17. (5) Not blocking: the
  flow's per-tick `checkIndex` (~8 ns); first-server drift +4–5% on
  wave 2.

## Wave 4 — chunks 11, 12, 13, 18, 19

- **Started** 2026-12-14: `v0.5-w4` cut from `main` at b48ec0b, in
  `/home/bastien/work/arch_gm-wt/v0.5-w4`.
- **Preflight** (documentalist, 32ed73d): no halt. 11, 12, 13 go with
  corrections; 18, 19 go. Captures, all DRAFT ARCHITECTURE: W4-a
  `specification_sim_restore` (11), `specification_sim_recovery_record`
  (12); W4-c `specification_sim_losses` (13); W4-b
  `specification_ui_v05_store_slices` (18),
  `specification_ui_map_layout_inputs` (19: call direction read from
  the lanes' routes, the chunk 19 owner to confirm). No wave 4 chunk
  depends on wave 3's eleven held STABLE BUSINESS edits.
- **Sent to spec-writer** (before chunk 11): seven plan corrections
  (chunk 11's `avail.go` and Revisions and Atoms; `durability.go` in
  chunks 12 and 13 and their in-wave clash; chunk 13's files for D513's
  label and its Revisions; chunk 19's Revisions done by G2), and a new
  owner gate for chunk 13: STABLE `rule_no_traffic_no_satisfaction_change`
  against MS §19's loss read with no traffic.
- **For the wave sync:** `entity_customer_minute_inputs` gains `b`
  (chunk 13); `module_availability`'s `more_locked` gains `restore`
  (chunk 11).
- **Chunk 18** dispatched (no corrections to wait for).
- **Plan v15** (spec-writer, 72b7024): the seven corrections applied
  (D520); chunk 13 ordered after chunk 12, an accepted three-chunk
  chain 11 → 12 → 13, all its interfaces captured by this wave's one
  preflight (D521); G8 opened for O78; O79 opened (the restore
  refusals' path `box` vs `target`, MS §21.3; chunks 11, 12 build `box`
  until the owner rules).
- **Owner (2026-12-14), O78:** "Spec wins": MS §19 holds;
  `rule_no_traffic_no_satisfaction_change` gains an exception for a
  settled loss, applied at the wave sync. Recorded D523, G8 done, plan
  v16 (7a3a8ae). The owner is handling wave 3's held STABLE edits in
  another session: the driver leaves them alone.
- **Chunk 11** dispatched after 72b7024 (κ = 2 with chunk 18).
- **Paused on the owner's word** ("ok stop", 2026-12-14). Both chunk
  worktrees kept; nothing merged.
  - **Chunk 18:** WIP 0136a41 on `v0.5-c18-ui-data-layer` (from
    32ed73d). Built and green: lint, 743 web unit tests, generate
    clean. Left: the golden check, `make quality-chunk`, squash to one
    commit, merge, remove the worktree. Done when met (store holds
    `ui-more-boxes`' view, fixture `web/tests/ui-more-boxes.ts`;
    `disk_too_small` in words via `diskTooSmallContext`). Its calls:
    `label?` read locally, not in the API (chunk 13 builds it);
    `laneOf` keyed by kind and id; `log segment` left to chunk 22's
    durability terms; lexicon's **(later)** marks lifted on eight
    terms. For the wave gate: ux-writer to reword the glossary's
    "disk" (still says capacity only).
  - **Chunk 11:** WIP 67eaede on `v0.5-c11-restore` (from 7a3a8ae),
    an empty commit: reading done, no code. Its proposed design (for
    the resumer to take or change): `BoxRestoring` after
    `BoxResizing`; a `restores` list in the durability section's group
    4, one record per box, kinds in one field for chunk 12; the copy
    phase as a `transfer` not tied to a policy's targets (relaxing
    `decodeTransfer`'s checks), rate capped 15 GB/h for a dump and
    /1.5 untested; a line failing pauses, not fails; fetch via
    `sendCourier(part, -1, t)`; serving only the restore's classes
    through `markReach` (touches `reach.go`, `tick.go`,
    `segments.go`, outside its lists: to report); `registry.Refusal`
    gains `Path`, `box` in one constant (O79); params `what`, `mode`,
    `policy`, `at`, `from`, `into`. Spec-silent points it raised: how
    a restore names a copy (proposed `policy` + `at` + `from`; chunks
    14, 21 read it), RPO in GB (share × size), partial mode before
    chunk 13 (refused in play, tested internally), a crash on a
    restoring box (chunk 12). It suggests splitting the chunk (the
    restore engine; D519's three 10b corrections).
- **State for the next driver:** κ = 2. Resume chunk 18 (short) and
  chunk 11 from their WIPs; before chunk 11 resumes, settle its
  spec-silent points with spec-writer (and its split, per the model's
  split rule) and its files outside the lists. Then 12 → 13
  (D521), and 19 after 18. O79 open (refusal path `box` vs `target`).
  Wave 3's held STABLE edits: the owner is handling them elsewhere.
- **Owner (2026-12-14): drop both chunks' work, keep the preflight.**
  `v0.5-c18-ui-data-layer` (0136a41) and `v0.5-c11-restore` (67eaede)
  deleted with their worktrees; nothing of theirs was merged. The wave
  branch keeps the preflight and captures (32ed73d), plans v15/v16
  (D520, D521, D523) and this log. Chunks 11 and 18 start fresh from
  `v0.5-w4`; the notes above on each (chunk 18's calls, chunk 11's
  proposed design and spec-silent points) stay as input, not as work
  to resume.
- **Wave 3's held STABLE edits applied (2026-12-14).** Documentalist
  redrafted the eleven (the sync's text was not kept) against D511–D519
  and this branch's code; the owner reviewed and approved them in the
  top-level session, which ran `atd update --force` itself:
  `rule_disk_gauge_host_metric`, `rule_disk_full_rejects_writes`
  (caveats lifted), `rule_circular_dependencies`,
  `rule_heavy_hitter_warning`, `rule_backup_run`,
  `rule_continuous_backup`, `rule_removable_media_and_courier`,
  `rule_cloud_storage_billing` (a §20 alignment: no decision in
  D511–D519 touches it; the owner kept it), `rule_egress_charged`,
  `rule_policy_estimate`, `rule_data_named_apart_from_box`. No Contract
  bump. Not-yet marks stand for chunk 11 (D519: one continuous target,
  the log kept across a re-save, the courier at the run's end) and
  chunk 13 (D513's data label, also in the disk gauge atom); their
  syncs lift them. `atd lint` clean, `atd check` 11/11.
- **Resumed (2026-12-14, fresh driver).** κ = 2. Chunk 18 dispatched
  fresh from 1ec3daa; chunk 11's spec-silent points, its files outside
  the lists and its split sent to spec-writer first.
- **Owner (2026-12-14), O79:** "target". Recorded D524.
- **Chunk 18 merged** (64fac06, merge 55c42a8). Done when met: the
  store holds `ui-more-boxes`' view through `web/src/lanes.ts`'s
  selectors (no new store slice: `state` and `actions` already hold
  the documents), fixture `web/tests/ui-more-boxes.ts` from the real
  `author state`/`author actions`; `disk_too_small` in words via
  `diskTooSmallContext`. Nine glossary terms; eight lexicon
  **(later)** marks lifted. `notices.ts` unchanged (v0.5's §21.4
  notices are all durability, chunk 22's). Checks: lint, 743 web unit
  tests, generate clean, 22 golden replays, quality-chunk no worse.
  **For the wave gate:** ux-writer to reword the glossary's "disk"
  (capacity only; the lexicon says it shows use from v0.5).
  Figures: 2 agents, 110 tool calls, 8.4M tokens in / 61k out, max
  context 140k, $3.34 at API prices.
- **Chunk 19** dispatched after 55c42a8.
- **Owner (2026-12-14): cleared to run through every wave without
  interruption.** The driver merges each gated wave into `main`, never
  pushes (G7 stands for pushes), and logs owner-level calls for the
  end review instead of asking.
- **Plan v17** (spec-writer, 2d7ed9c): D524 (O79: refusals on the
  restore's box carry path `target`; extended by spec-writer to
  `no_room` on the box itself, `no_room` on a test keeps
  `params.into`), D525 (the restore's params `what`, `mode`, `policy`,
  `at`, `from`, `into`; new reason `copy_gone`), D526 (RPO GB = share ×
  size at start; untested divides the dump cap by 1.5;
  `restore_paused` reasons `line_down`, `unreachable`), D527 (partial
  refused in play until chunk 13, which fills its loss read in
  `restore.go`; a crash leaves a `restoring` box alone; interim
  `power_lost` guard until chunk 12; chunk 11 gains `reach.go`,
  `segments.go`, `tick.go`; not split: projected 214.5k, 3 files).
  Chunk 13 projected 247.5k (has its split rule).
  **For the owner's end review:** D525's parameter names (player API),
  D526's readings, `copy_gone`, `no_room` on path `target`.
- **Promised to the owner (2026-12-14): a global review at v0.5's
  end**, after the release gate: code quality, adherence to the
  objectives (master spec, vision), capacity to expand (more hardware,
  more setups and the like), and anything else worth saying. A
  report to the owner, not a fix.
- **Peek on chunk 11 after v17** (documentalist, ff0bf22): go with
  corrections, no STABLE entry contradicted; capture
  `specification_sim_restore` brought in line with D524–D527 (still
  DRAFT). **Held for the owner's end review:** `rule_restore_button`
  (STABLE BUSINESS)'s interface line to D525's parameters, applied at
  the wave sync only on the owner's word. Sync items: `module_availability`
  gains `restore` (D514); the capture checked against the code, its
  "partial refused in play" sentence dropped once chunk 13 lands.
- **Chunk 11** dispatched after ff0bf22 (κ = 2 with chunk 19).
- **Chunk 19 merged** (6fb067b, merge e4ff536). Done when met: the
  six-box map as the specimen (`layout-v05.test.ts`, 20 tests;
  `map-v05.spec.ts` on `ui-more-boxes`; screenshots of full and compact
  forms); every v0.4 map as before (`layout.test.ts` passes, its
  snapshot only gaining the new metric fields and `"thirds": []`;
  `map.spec.ts`, `sites.spec.ts` unchanged, 18 E2E on Chromium).
  Checks: lint, vue-tsc, 770 web unit tests, generate clean, 22 golden
  replays, quality-chunk no worse. Beyond its lists: `messages.ts`,
  `Gauge.vue` (a `mini` prop), two new unit test files;
  `SiteFrame.vue` untouched (needed no change).
  Its calls: W4-b's capture holds with one widening, the layout reads
  `state.lines` (the only source of segment, third-party and plain
  lines) plus the routes' calls, deduplicated; the back call found by
  a depth-first search (segments, third parties, boxes in state order),
  not by the boxes' index; back calls do not count for depth; a line
  between adjacent columns of different heights turns once.
  **For the wave gate (ux-writer):** the back arc enters the callee's
  left edge (the handoff) where the specimen draws its top; cloud
  object storage shows "⊘ not monitored" although the state sends cpu
  and mem for it (the design says always); a back arc rising from the
  caller's top can cross a box stacked above it (the design is
  silent); at 1440×900 the six-box map fits compact.
  **For the wave sync:** `specification_ui_map_layout_inputs` gains
  `state.lines` as an input.
  Figures: 1 agent, 113 tool calls, 21.4M tokens in / 140k out, max
  context 297k, $4.24 at API prices.
- **Chunk 11 merged** (629a540, merge b16040e). Done when met, each
  with its test: the full restore's 3315 s untested (2700 s start +
  51,200 MB at 125/1.5 MB/s) against 2210 s proved; point in time's
  phases and 1.00 h RPO; a test proving a copy and measuring it;
  `restoring` = 4, earlier codes kept, saves byte-identical across
  phases; a continuous policy's log kept on a retention change,
  restarted on a target change; the courier leaving at the run's end
  (and on a stopped run); `policy`/`at`/`from` and `copy_gone`;
  `target` paths, `no_room` on a test `params.into`; a down copy
  target pausing (`unreachable`) and resuming (the `line_down` reason
  shares the path, no test drives a real line outage); a crash leaving
  `restoring` alone; RPO 0.2 × 50 = 10 GB. D519's three corrections
  in. Checks: check-env, lint-go, generate clean, `go test
  ./internal/... ./cmd/...`, golden replays unchanged, first-server's
  report identical, quality-chunk no worse (after splitting 7 complex
  functions), the registry documentation test.
  Beyond its lists: `internal/view/notices.go` (the view's notice
  table), `internal/registry/restore.go` (new: shared param and mode
  names), `internal/content/rebuild_array.go`, `internal/sim/rebuild.go`
  (`actionFailed` text), tests in session, avail, content, scenario,
  sim.
  **Its spec-silent calls (sent to spec-writer for ratification):**
  the restore listed per box holding data, `mode` optional, default
  `full`; `at` an instant; for a test, `box_down` and
  `restore_running` on path `target` though the box they describe is
  `into`; an incremental copy's size is its chain's; a point-in-time
  log sized by spreading each UTC day's shipped KB evenly (a log with
  no shipped days replays 0, no log phase); a full restore sets the
  data's size to the copy's at its end; a test marks a copy proved,
  a test or restore finding it unusable marks it failed; the fetch's
  courier sent when the start phase ends, travelling the box's own
  site's time; the restore's box must be up, room checked at the start
  only; restores and their last 64 outcomes in group 4 after
  `nextTransfer`, before the transfers; outcomes (`RestoreOutcomes()`)
  not wired into `result.go` or the validator report; the interim
  guard fails `array_lost` too.
  **Left:** restart and resize still listed on a restoring box and
  ending it `power_lost` (chunk 12's); image restores and reinstalls
  refused `invalid_params` on `params.what` (chunk 12); the broken
  backup's reveal not hooked (chunk 13); `restoring` counts as up in
  host metrics; point-in-time log sizing approximate until chunk 13.
  Figures: 2 agents, 145 tool calls, 23.2M tokens in / 132k out, max
  context 283k, $5.32 at API prices.
- Chunk branches 11, 18, 19 deleted (merged).
- **Design points settled** (ux-writer, 314e298; ux D498–D501, none
  for the owner): the glossary's "disk" shows use (D498); the back
  line enters the callee's left edge, the specimen corrected (D499);
  a back line never crosses a box: it leaves the caller's right side
  below the middle, rises in the gap after its column, enters the
  callee's left below the middle, labels drawn in a layer above all
  lines (D500); object storage has no `cpu`/`mem` (MS §21.1, §11.5):
  cloud object storage "⊘ not monitored", a NAS shows DISK alone
  (D501). The 1440×900 compact fit is expected (the fixture has eight
  boxes and a site row). Not yet checked by ux-critic (small
  corrections; at the end review if wanted).
  Engine gap found: `internal/view/view.go` sends `cpu: 0`, `mem: 0`
  for object-storage boxes, against MS §21.1.
- **Fix dispatched** (coding-executor, own branch from v0.5-w4,
  beside chunk 12): the glossary's "disk", `arcPoints()` and the
  label layer, a NAS's gauges, the view's object-storage metrics and
  observables.
- **Chunk 11's calls ratified** (spec-writer, plan v18, db985f6; spec
  D528). Ratified as built, MS §15.1–§15.3, §21.3, §22 now saying each;
  a data restore's box counts as up in host metrics. Corrected, all in
  chunk 13 (its 13a half): a test's `box_down`, `restore_running`,
  `hardware_work` on `params.into` (D524 read as "the restore's box",
  `into` for a test); a point-in-time restore's size = copy + log
  replayed; each day's log KB spread only over the hours it covers;
  an image restore's or reinstall's box reads "no data" in host
  metrics. Restore outcomes: into `sim.Result` by chunk 14, into the
  validator's report by chunk 15. Chunk 12 unchanged (running).
  **For the owner's end review (D528):** a test's refusals on
  `params.into`; host metrics up for a data restore, "no data" for an
  image restore or reinstall; the per-day log approximation; `mode`
  defaulting to `full`.
- **Design fix merged** (coding-executor, 4327afe, merge 4bfc7ec): the
  glossary's "disk" (D498); `arcPoints()`'s six points, the drawing
  widened to the back line's reach, labels in their own layer after
  every line (D500); a NAS shows DISK alone on the map, no cpu/mem in
  the Box tab for any object storage (D501); the view sends no `cpu`/
  `mem` for `object_storage` (D501), fixture `ui-more-boxes.ts` edited
  to match. Checks: lint, 610 Go tests in view/sim, 776 web unit tests,
  generate clean (golden streams unmoved), golden replays, first-server
  identical, quality-chunk no worse, E2E map-v05/map/sites on Chromium.
  Two gaps it found, sent to spec-writer: the `<box>.cpu`/`<box>.mem`
  observables still exist for object storage (an alert can name them;
  the spec does not say); the Box tab has no DISK gauge at all, so a
  NAS's gauges panel is empty (ux "NAS gauge" item).
- **Plan v19** (spec-writer, 21e88d2): spec D529, object storage has
  no `<box>.cpu`/`<box>.mem` observables (refused `unknown_observable`
  in `alert_set` and `history`, refused at stage 3 in a conditional
  event; MS §21.1, §23, `specs/api.md` v14), carried by chunk 14
  (wave 5); D530, chunk 21's Box tab DISK gauge names the NAS case
  (DISK alone, never an empty panel). **For the owner's end review:**
  D529 (player API: those rules and history now refused).
- **Chunk 12 merged** (8edebb6, merge 0e9b962). Done when met: an
  encrypted box stays down through a restart and a power return
  (`runs()` reads encryption first; a queued restart fails
  `encrypted`); an image restore on a lost array ends with the array
  in sync (`endReinstall`'s effect extracted as `remakeArray`; a member
  failed beyond tolerance meanwhile fails it `array_lost`); a power cut
  fails a restore, `power_lost`, the box back down; a save with an
  encrypted box up refused (also: restoring with no restore, a
  reinstall on an up box); v0.4's rebuild tests unchanged, `hwWork`
  untouched. Built: `internal/sim/recovery.go`, the durability
  section's last group; an image restore reuses chunk 11's restore
  record, a reinstall only the recovery record; cloud `reinstall_time`
  a server/database param (default 4h); restart and resize marked
  `registry.RecoveryExcluded`; `rebuild_array` refused
  `restore_running` during a reinstall; the interim guard now a panic.
  Checks: lint-go, generate, golden replays unchanged, first-server
  identical, quality-chunk no worse; the full `go test ./...` not
  re-run after its last regenerate (packages cli, save, content,
  registry, scenario re-run): the wave gate covers it.
  **Its spec-silent calls (to spec-writer):** an image restore or
  reinstall on a box not down for a lost array or encryption refused
  `invalid_params` on `what`, `array_ok` if that changes in the queue;
  a failed member left fails it `no_replacement` at apply; no console
  reach needed from afar; a reinstall makes no outcome record; the
  recovery record's fields; the before state always down.
  **Risks:** `change()` on a restoring box panics: any event changing
  a box's state must check `restoring` (chunk 13's events told so).
  The restore offer's copy detail is not built (the listing shows
  `restore` on a recoverable box only): to place.
  Figures: 1 agent, 120 tool calls, 17.7M tokens in / 87k out, max
  context 229k, $3.17 at API prices.
- **Chunk 13 split by the driver per its rule** (`chunk-cost plan`:
  6 new files, flag new>5; projected peak 233k): 13a (the events, the
  broken backup, the tier objectives, chunk 11's four corrections),
  then 13b (settling, the customers' shock), each its own owner, in
  that order. 13a dispatched after 0e9b962.
- **Plan v20** (spec-writer, 8f57577). D531, chunk 12's calls: six
  ratified as built (MS §15.3, §15.4, §15.5, §22); corrected in 13b: an
  image restore or reinstall of a site box asked from afar needs its
  console (`consoleAnswers`), else `action_failed` `unreachable` (as
  v0.4's `rebuild_array`); `actionFailed`'s text names the action and
  its reason (today "Could not reach X." for every restore reason).
  Chunk 14 names the restore offer's choices in full (copies,
  windows, modes, test boxes, image copies and the reinstall). D532,
  ransomware during a restore: the restore or test fails
  `restore_failed` `ransomware`, the box left down and encrypted; in
  13a, relayed to its running owner.
  **For the owner's end review:** D531's console-from-afar rule and the
  reuse of `array_ok`/`no_replacement`; D532's `ransomware` reason and
  the box left encrypted.
- **Chunk 13a merged** (b0e5b9c, merge 06dab58). Done when met, each
  with its test: ransomware spares locked copies and carried disks
  (every server and database encrypted and down, `box_encrypted`);
  D532 (a data restore and an image restore fail `ransomware`, box left
  down and encrypted, no panic; no case for a copy deleted under a
  restore on a box not encrypted); a broken backup revealed (by a
  restore of the unusable copy) and ended by a re-save; golden replays
  and web golden streams unchanged; a test into a down box refused
  `box_down` on `params.into`; a point-in-time restore to midday of the
  current day over the hours shipped, the data ending copy + log; an
  image restore's box "no data" for `cpu`; a told deletion restored
  by `partial`, a slow corruption silent; a lost share failing its
  share of calls, the disk gauge unmoved. Checks: `go test
  ./internal/...` all, lint-go, generate clean, web lint and 776 unit
  tests, quality-chunk no worse, first-server unchanged.
  **Interface for 13b:** each data's `losses []lossState` {tick, share,
  noticed, covered, settled, restored, rpo, rto, b} and `rpoFailed`,
  `rtoFailed`, saved in group 5; `settleLoss(k, &loss, restored, rpo,
  rto)` settles once, computes `b` (= min(1, rpo h / 24 × share), or
  the share with no restore) and calls `judgeLoss`, run only at a
  usable covering restore's end (`coverLosses`); `b` not applied to
  customers; `Scenario.SettleAfter` read, saved, canonicalised, unread
  (13b re-adds `settleAfter()`, 72 h default).
  **Its calls (to spec-writer):** the region outage's end tick saved
  after group 8, outside MS §22's groups, and the section present for
  any `region_outage`; event targets `data.<id>` (`data_deleted`) and
  `data.<id>`/`image.<box>` (`backup_broken`), registry target kinds
  `TargetData`, `TargetBackup`; `settle_after` top-level, default 72 h;
  `data.targets` {rpo, rto} optional; `noticed` absent = true,
  `data_lost` absent = false (no Boolean defaults in the registry);
  `rpo_met`/`rto_met` with an optional `data`, in the whole-game mode, a
  settled failure failing at the next judging point, an unsettled loss
  at the last tick; group 5 also keeping settled-unrestored losses,
  `covered`, the settling record, `rpoFailed`/`rtoFailed`; notice docs
  worded without event-kind names (the player reference test).
  **Risks:** a broken backup revealed from any unusable copy in the
  chain (a broken log segment on a target with an active event could
  reveal it wrongly); ransomware does not delete shipped logs; a
  region outage adds no "no data" readings beyond `PlayerReaches`; a
  lost array's loss notice comes after the part-failure effects.
  Figures: 1 agent, 166 tool calls, 35.4M tokens in / 114k out, max
  context **332k** (over 300k: one owner for the events, the broken
  backup, the objectives and four corrections, plus D532 relayed
  mid-chunk), $5.47 at API prices.
- **13b** dispatched after 06dab58; 13a's calls to spec-writer in
  parallel.
- **Plan v21** (spec-writer, f25ff36; spec D534): chunk 13a's calls
  ratified (MS §17, §18, §19, §22: the region outage's end tick at the
  end of the broken-backup item, the section present for any
  `region_outage`; group 5's wider content; events' defaults;
  `rpo_met`/`rto_met` whole-game; `settle_after` top-level, 72 h; the
  reveal from any unusable copy of the target; a region outage's
  "no data" through `PlayerReaches`). Corrected in chunk 15 (wave 5):
  ransomware loses shipped logs except segments closed under the
  policy's `object_lock`, a region outage with `data_lost` loses cloud
  logs; a broken backup breaks a continuous policy's log
  (`shipState.broken` never appended); `Window` runs over broken ranges
  (a broken backup must look healthy), crossing one fails
  `copy_unusable` and reveals it. Nothing to relay to 13b.
  **For the owner's end review (D534):** the reveal rule; only locked
  log segments survive ransomware; a region outage with `data_lost`
  loses locked copies and logs too.
- **Chunk 13b merged** (ab9ad18, merge 4ddeaf3). Done when met: a
  restored deletion settles with its RPO's shock (b = hours/24 ×
  share, the segment's satisfaction drops at the minute's end, a 1 h
  RPO objective fails); an RPO of 0 keeps no shock, b = 0 changes
  nothing in either model with or without traffic; settling at the
  deadline, held by a running restore, once, a restore after settling
  adding nothing, a save keeping a pending shock; golden replays (22)
  and web goldens unchanged; first-server identical; D531: an image
  restore or reinstall from afar fails `unreachable` without the
  console, starts on site; `actionFailed` names the action and its
  reason. Checks: check-env, lint-go, generate, quality-chunk no
  worse, `go test` on sim, customers, content, registry, scenario,
  httpapi, validate, cli, view (1633).
  **Its calls (to spec-writer):** b per loss (own share × RPO h / 24),
  applied in loss order, MS §19's "shares add up, capped at 1" read as
  the lost share, not b; tickets `n·b·TicketsPerHour` arriving one
  ticket delay later, no mentions; a shock skips an inactive segment.
  A test sets `SettleAfter` to 300 s, below the 1 h floor.
  **For the wave sync:** `entity_customer_minute_inputs` gains `b`;
  D523's exception on `rule_no_traffic_no_satisfaction_change`.
  Figures: 1 agent, 46 tool calls, 3.3M tokens in / 30k out, max
  context 111k, $0.89 at API prices.
- **Every chunk merged.** Wave gate dispatched (coding-executor) on
  4ddeaf3; 13b's calls to spec-writer in parallel.
- **Plan v22** (spec-writer, ae438c4; spec D535): 13b's calls
  ratified (MS §19: "shares add up, capped at 1" is the share a
  restore puts back; tickets `n·b·tickets_per_hour` one ticket delay
  later, no mentions; shocks in loss order; only active segments).
  Corrected in chunk 15: `b` takes its share from the achieved RPO (1
  for `full` and `point_in_time`, the covered shares for `partial`),
  one shock per restore; a loss settled without a restore keeps its own
  share (built: each loss's own share, so a full restore 12 h after its
  copy following a 10 % deletion gave b = 0.05, not 0.5). D533 never
  issued (reserved, unused), noted in decisions.md's header.
  **For the wave sync:** `specification_sim_losses` says the minute's
  `b` "is the sum"; the code applies shocks in turn; D535's rule.
  **For the owner's end review (D535):** the whole-data rollback felt
  after a full or point-in-time restore; tickets and no mentions; no
  shock on an inactive segment.
- **Wave gate** (coding-executor, 2026-12-14, on 4e08eab → db6a463):
  passes after one fix. `make lint test` (24 Go packages, vitest 34
  files / 776), `make generate` clean, goldens in check mode,
  `doc-ids lint spec` (0/0), `doc-get lint plan` (23 chunks, 0
  unresolved), all seven `scenarios/` reports identical (first-server
  included), `archgm hardware check`, `make quality` (no figure worse,
  baseline unmoved), `make check-lockfile` (368 packages), `make e2e`
  Chromium and Firefox: 204 passed, 8 skipped. **Fix** db6a463
  (e2e only, no product code): `harness.spec.ts`, `home.spec.ts`
  lacked chunk 8's `ui-more-boxes` fixture (stale since wave 3);
  `map-v05.spec.ts`'s drag left the window in Firefox (no `pointerup`),
  now dragged inside it (chunk 19). No flakes.
  **M6** (gzip): JS 160.88 kB + CSS 12.92 kB ≈ 173.8 kB, against v0.4's
  ≈ 164.5 kB (+9.3 kB, +5.7%); ≈ 17% of the 1 MiB ceiling.
  **M1** (Ryzen 5 PRO 8640HS, go1.27.5 amd64 GOAMD64=v1, load 1.1 at
  start, 2.3–4.6 during the benches): first-server 344.7 ns (≤ 2 µs),
  v03-reference 1,055.1 ns (≤ 5 µs), v04-reference 1,079.6 ns; met,
  +2–5% on wave 3, within noise.
- **Wave sync** dispatched (documentalist) over `main..v0.5-w4`. No
  dependency changed (no lockfile, go.mod or base image in the diff):
  no security check.
- **Wave sync** (documentalist, 8f5b716). Applied: `module_availability`
  gains `restore` (D514); `entity_customer_minute_inputs` gains the
  loss input, named `Losses []float64` as the code does (a b per loss
  settled in the minute, in loss order); `rule_no_traffic_no_satisfaction_change`
  gains D523's exception (forced, owner-approved). Not-yet marks lifted
  where the code now does it, the STABLE BUSINESS ones forced on the
  owner's earlier approval of their text ("their syncs lift them",
  above): `rule_continuous_backup`, `rule_removable_media_and_courier`
  (D519), `rule_data_named_apart_from_box`, `rule_disk_gauge_host_metric`
  (D513; on the Contract's surface list, caveat lift only, no bump),
  `specification_scenario_box_data`, `specification_scenario_policies`,
  `specification_state_durability_section` (every group now built).
  Captures: `specification_sim_recovery_record`,
  `specification_ui_map_layout_inputs` (`state.lines` + routes, the
  depth-first back call, D500's arc), `specification_ui_v05_store_slices`
  → REVIEW; `specification_sim_restore` (partial's real rule, D528,
  D532) and `specification_sim_losses` (a b per loss applied in turn;
  D535 recorded not yet built) stay DRAFT until chunks 14, 15. Tags
  added on losses, customers, asymmetric_stock, peak_end, rpo_met,
  registry/restore; `atd lint`, `atd check` pass (39 atoms in the
  diff; `rule_lost_array_loses_declared_data` has no test link: for
  chunk 15).
  **Held for the owner (not applied):** `rule_restore_button`'s
  interface line, proposed: "The restore action takes `what`
  (data.<id> or image.<box>), `mode` (full, partial or point_in_time;
  default full), `policy`, `at` (an instant), `from` (the copy's
  target) and `into` (a test's box). The copy is named by policy, at
  and from. A copy gone when the restore applies fails it
  `copy_gone`." plus the refusal paths (D524, D528) and the console
  from afar (D531). Whether `rule_disk_gauge_host_metric`'s caveat lift
  needs a Contract bump (documentalist: no, additive).
  Drift, all placed: D535 (chunk 15); restore outcomes in the result
  and the report (chunks 14, 15); the restore offer's copies (chunk 14);
  object storage's observables (D529, chunk 14).
- **Report to the owner** (2026-12-14): chunks 11, 12, 13 (13a, 13b),
  18, 19 merged, none moved; the design fix (ux D498–D501); gate passed
  with one e2e fix; M1 and M6 met; sync above. `doc-ids compare main
  v0.5-w4`: 0 collisions. Merged into `main` on the owner's standing
  clearance ("run through all waves without interruptions"); not
  pushed.
  **Owner end-review list, wave 4:** D524 (O79 ruled) extended to
  `no_room`; D525's parameter names and `copy_gone`; D526's readings;
  D528 (a test's refusals on `params.into`, host metrics during a
  restore, the per-day log, `mode` default `full`); D529 (object
  storage's cpu/mem observables refused); D531 (the console from afar,
  `array_ok`/`no_replacement` reused); D532 (`ransomware` failing a
  restore, the box left encrypted); D534 (the reveal rule, locked log
  segments, a region outage losing locked copies); D535 (the
  whole-data rollback felt, tickets, no mentions); the
  `rule_restore_button` edit and the Contract question above.
- **Figures** (`agent-stats wave 4`): 2h24, 25 agents, 1,397 tool
  calls, 167.2M tokens in / 985k out, max context 332k, $46.42 at API
  prices. By role: chunk-builder $22.43 (48%), spec-writer $10.29
  (22%), driver $6.46, documentalist $3.29, ux-writer $2.46,
  coding-executor $1.49. By chunk: 11 $5.32, 12 $3.17, 13a $5.47, 13b
  $0.89, 18 $3.34, 19 $4.24; outside chunks $23.99 (52%: the restart
  after the dropped attempt, five ratifications D524–D535, the design
  points and their fix, the gate, the sync). **Over 300k:** chunk 13a
  (332k): one owner for four event kinds, the broken backup, the
  objectives and four corrections, with D532 relayed mid-chunk; its
  split rule's 13a was the heavy half. Chunk 19 297k, chunk 11 283k.
- **Merged** into `main` as f36f9ae (2026-12-14); `v0.5-w4` and its
  worktree removed; not pushed (G7).
- **State for wave 5:** chunks 14, 15, 20, 21 (G4 done). Carried into
  them by plans v17–v22: chunk 14 builds D529 (object storage's
  cpu/mem observables refused), the restore offer's choices in full
  (D531), restore outcomes into `sim.Result` (D528); chunk 15 builds
  D534's three corrections (ransomware and logs, a broken backup
  breaking a continuous log, `Window` over broken ranges), D535 (one
  shock per restore, share from the achieved RPO), the restore
  outcomes in the validator's report, and a test link for
  `rule_lost_array_loses_declared_data`; chunk 21 the Box tab's DISK
  gauge with the NAS case (D530). Held for the owner: the
  `rule_restore_button` interface edit, the Contract question, and the
  end-review list above. The owner's standing clearance holds: run
  every wave, merge gated waves, never push. Promised: the global
  review at v0.5's end.

## Wave 5 (2026-12-14)

- **Start:** `v0.5-w5` cut from `main` at 0b7462f (wave 4 merged as
  f36f9ae), worktree `/home/bastien/work/arch_gm-wt/v0.5-w5`. Chunks
  14, 15, 20, 21; dependencies merged (9–13, 19) and G4 done. Run under
  the owner's standing clearance (all waves, merge gated waves, never
  push).
- **Preflight** (documentalist, 1b8ad03): PROCEED for 14, 15, 20, 21;
  no halt, nothing against the Contract or the Vision. Capture W5-a:
  `specification_v05_durability_view` (ARCHITECTURE, DRAFT; chunk 14
  picks the JSON key names). Not applied, for the wave 5 sync: the
  `@test-link` for `rule_lost_array_loses_declared_data` (chunk 15
  places it), and rewriting `specification_sim_restore` /
  `specification_sim_losses`'s "not built yet" lines once 14 and 15
  land.
- **Plan v23** (spec-writer, e9f3f89): the preflight's corrections —
  chunk 14's Atoms (+W5-a, `rule_restore_outcomes`,
  `specification_sim_restore`, `rule_object_storage_kind`) and
  `internal/sim/restore.go` read only under Interfaces; chunk 15's
  Atoms (+`rule_continuous_backup`, `rule_loss_shock_on_customers`,
  `rule_lost_array_loses_declared_data`) and the test link in scope;
  chunk 21 "marked and not selectable (shown, disabled, never
  hidden)". The wave 4 carry-overs were already in the text. D534
  gains a note: the reported `Window` runs over broken ranges, what
  can be restored stops at one.
- **For the owner's end review** (added): D529's atom sentence
  (object storage has no `<box>.cpu`/`<box>.mem`, refused
  `unknown_observable`), proposed for `rule_disk_gauge_host_metric` or
  `rule_object_storage_kind` (both STABLE BUSINESS); D534's reported
  window versus `rule_continuous_backup`'s "a broken log segment ends
  a window at it".
- **Order:** 14 and 15 first (κ = 2; Go, disjoint but for the shared
  `testdata/scenarios/invalid/`), then 20 and 21 (web).
- **Chunk 14 merged** (6b9eb4c, merged a6a6adf). Done when met item by
  item: `ui-backups` fixture and `TestBackupsPlayerView` (estimate as a
  projection, next run, running share, window, copies `untested` with
  no `usable`/`lost_share`/rate key in the player JSON, a restore's
  phase then outcome, `encrypted: true`); the estimate request at
  session, HTTP and CLI levels moves neither time nor the save; the
  restore offer (`avail.RestoreOffer`) per `what`, `partial` only after
  a told loss, image copies and the reinstall on a box down for
  encryption; `Result.RestoreOutcomes` in both result documents; D529
  (`<box>.cpu`/`.mem` not built for object storage, `alert_set` and
  `history` refused `unknown_observable`, `nas.disk` still reads);
  validator fixture `conditional-nas-cpu.yaml` (stage 3, so skipped in
  the loader's fixture test). Checks: `go test ./internal/...` 2116
  passed, `lint-go`, `quality-chunk` no figure worse, generate
  committed, goldens and first-server unchanged; no web check (only
  `types.gen.ts` moved). Calls (to spec-writer for ratification): key
  names, the estimate body (absent `target` = a new policy; refused
  `action_unavailable` when `set_policy` is not listed), omniscient
  figures as a block, `durability` block on every frame of a game with
  a durability section, the egress counter in the view with the bill
  left alone, shared docs in `view.SharedDocs`, generic shared names
  exempted in `TestPlayerStateCarriesNoOmniscientOnlyField`. Risks: the
  omniscient `moved_rate_mb_s` reads 0 on the first view after a load
  until a tick; `quality-chunk` listed `restoreStart` complexity and
  three dead web exports outside the chunk (no figure worse; for the
  gate). Figures: 1 agent, 146 tool calls, 28.1M in / 106k out, max
  context **317k** (over 300k: one owner for view, API, stream, CLI,
  offer, result and D529 across 20+ files), $4.63.
- **D536** (spec-writer, f732583): chunk 14's six calls ratified as
  built, no plan change. MS §21.3 (estimate body and refusals), §21.5
  (omniscient figures are not nameable by rules, history or
  conditions; "Part two's names, as built"), §31 known limit (the
  omniscient moved rate reads 0 right after a load, until a tick).
  Marked for the owner's end review (player-visible API names).
- **Chunk 15 merged** (729dcb1, merged 7d92f9c; the wave branch
  builds and vets after both merges). Done when met: a fixture per
  warning (valid `data-no-policy`, `tier-unmet`,
  `estimate-over-free-space`, `data-lost-in-idle-run`; invalid
  `carry-to-not-a-site`); first-server's report unchanged; ransomware
  with no lock leaves no window and refuses a point-in-time restore to
  before it, with a lock keeps the last lock's log (tested with a
  1-day lock, not 7, for game length); region outage with `data_lost`
  empties the cloud log; broken ranges hidden in `Window`, a test
  crossing one ends unusable and reveals it; D535's three shocks
  (`b = 0.5`, `rpo h / 24 × 0.2`, `0.1`); `@test-link` for
  `rule_lost_array_loses_declared_data` on the new
  `TestALostArrayOnADatabaseWithDataLeavesTheDataLost`; goldens
  unchanged. Also: policies' sources, targets and lines count as used;
  map I/O boxes widen when a backup can run; `idle.durability` in the
  report (losses with achieved RPO/RTO, `rpo_met`/`rto_met`, restores
  and tests). **Re-recorded (D498):** `v05-backups`'s validation.json
  (object storage in `map.io_boxes`, its `unused_box` gone),
  `gateway-six-boxes`'s (two `data_no_policy`). Checks: `lint-go`,
  `go test` on sim, scenario, save, cli, httpapi, validate; generate
  clean; `atd check`; `quality-chunk` no figure worse. Calls (to
  spec-writer): the kept log after ransomware with a lock starts at
  `attack − lock`, days cut pro rata; the window spans the hole between
  the attack and the log resuming; broken ranges `[close−59, close]`
  per segment, merged when touching; region outage empties the shipped
  log (cloud target) or the waiting log (cloud source) and resets the
  log's start; a partial restore's share sums the losses it newly
  settles, capped at 1, none settled → no shock; `tier_unmet` and
  `estimate_over_free_space` criteria, `data_no_policy` taking
  precedence. For the owner's end review: `carry_to_not_site` is
  unreachable; `v05-backups` without its continuous policy raises
  `healthy_apdex_below_adequacy` on its healthy run (pre-existing, odd).
  Figures: 1 agent, 111 tool calls, 17.6M in / 76k out, max context
  232k, $3.07.
- **D537** (spec-writer, f1ba1bd): chunk 15's eight calls ratified as
  built, no plan change; MS §17, §19, §23, §31 and data-durability
  §11, §14 updated. Notes: a region outage resets the log's start only
  at a cloud target (a cloud source loses its waiting log and keeps
  its start); a new known limit (MS §31): after ransomware or a cloud
  source's outage the window spans the hole, so a point before the
  loss inside a waiting backlog reads an achieved RPO better than the
  log could give, by at most that backlog (a minute or two); fixing it
  needs per-segment log records, no chunk has them. `idle.durability`
  lists only losses still carried at the run's end.
  `carry_to_not_site` kept as a defence; a possible redefinition (warn
  when `carry_to` names the disk's own site) is for the owner.
- **Owner end-review additions (wave 5 so far):** D536 (player-visible
  API names), D537's ransomware-hole limit and `carry_to_not_site`, the
  `v05-backups` healthy-run oddity without its continuous policy.
- **Chunk 21 merged** (f214cec, merged ef6ef2a). Done when met: a
  database's Box tab shows CPU, MEM, DISK with "of 50 GB" in DISK's
  range line; a NAS DISK alone ("of 8 TB"), never an empty panel;
  cloud object storage "not monitored", no gauge, no history; DISK
  "no data" while the box is down; the resize offer's hint names the
  disk in use, a size too small stays listed and `disabled`, every
  size marked disables the select; `disk_too_small` reads in words
  (chunk 18's `diskTooSmallContext` now used); the costs row's "≈"
  before the 1st. Also: the Box tab's Data part, a "Disk usage" chart.
  Checks: vitest 34 files / 789 tests, `npm run lint`, `box-v05.spec.ts`
  on Chromium 3/3 with axe, `quality-chunk` no figure worse; no Go
  change. Calls (to ux-writer): costs kinds words; disk rules counted
  in the rules line and marking the gauge (design says cpu/mem only);
  DISK not marked as a term (axe vs `Gauge.vue`'s aria-hidden label:
  needs a design call or a `Gauge` change); the DISK range line absent
  before the first frame; cloud vs NAS by the box's site; the Data
  part on both kinds. Tags placed for the sync. Figures: 1 agent, 63 tool calls, 6.6M in / 42k out, max context
  156k, $1.44.
- **ux D502–D507** (ux-writer, 9685ab9): chunk 21's calls. Ratified:
  D502 costs kinds words (already in the costs handoff), D503 disk
  rules in the rules line and the gauge's alert mark (box-details
  updated), D505 no DISK range line before the first frame, D506 cloud
  versus NAS by the inventory placing a part or array on the box, D507
  the Data part on both. Corrected: D504, the "disk usage" term mark
  moves to the disk history chart's caption (no term in the gauge,
  which is one `role="img"`); a coding-executor fix on its own branch
  is dispatched.
- **Chunk 20 merged** (5a31408, merged 4e8d5e2; `messages.ts`
  auto-merged with chunk 21's). Done when met: `lanes.spec.ts` 7 tests
  on Chromium and Firefox (view switch, strands in the legend's
  groups at one width, rows with "⊘ not monitored", one route at a
  time on the map and in words, a segment's journeys, Escape, the
  filter through a box with Show all, colour switch, collapse); no
  number reaches the view (no digits in legend or rows, no inline
  strand width). Checks: lint, `lanes-view.test.ts` 23, 812/812 vitest
  after the merge, `quality-chunk` no figure worse (four dead exports
  un-exported), generate clean, the map, sites, map-v05, panels and
  alerts specs on Chromium after the locator change. Calls (to
  ux-writer): the location chip moved over the drawing's top left
  beside the panel (it blocked the collapsed panel's button); the
  status live region before the panel (the collapsed panel hides it);
  the collapse button's tip wrapper `contents`; route words ("From
  Bakeries" first, a label line per journey, "Lanes through {box}:
  {n}."); order marks the union of call places; dots removed on a
  shown route's strands, still on dimmed ones; third-party rows
  "{party}: inbound events"; group colours kept per page. Open:
  Loading and Error states unit-tested only. Risk: on Firefox a role
  locator then `evaluateAll` over the strands crashed the page; a CSS
  locator avoids it, cause not found. Figures: 1 agent, 90 tool calls,
  11.4M in / 80k out, max context 193k, $2.39.
- **D504 fix** (coding-executor, eaec204, merged b0435ff): the
  "disk usage" term on the disk history chart's caption only; tests
  on the database's and the NAS's captions, none on CPU/MEM or the
  gauge. Lint, 812 unit tests, `box-v05.spec.ts` 3/3 on Chromium with
  axe, `quality-chunk` no figure worse.
- **ux D509–D517** (ux-writer, bf2b0e4; D508 was taken, so from
  D509): chunk 20's calls. Ratified: D509 the location chip over the
  drawing beside the panel, D510 the live region before the panel,
  D512 route words, D513 order marks, D514 dots (none on a shown
  route's strands, still on dimmed ones), D515 third-party rows, D516
  colour slots per open game screen. Corrected: D511, the collapse
  button's tip wrapper must keep a box (`display: contents` puts the
  tip at the window's corner); 4.42's rule now hides only
  `:is(h2, .seg-control)`, `class="contents"` goes. D517, the panel's
  Loading and Error states are removed: as wired they showed on any
  failed re-read (rows replaced while strands still drawn) or on any
  re-read with no lanes. Both fixes go to the wave gate's
  coding-executor, before the gate's commands.
- **Wave gate** (coding-executor, 2026-12-14/15, on 26ec49a):
  first the D511/D517 fix, db8dbf0 (collapse tip anchored on its
  button, asserted in `lanes.spec.ts`; the panel's Loading and Error
  states gone, a test that rows stay on a failed re-read; lanes spec
  passed on Chromium and Firefox, chunk 20's Firefox crash not seen).
  Then: `make lint test` pass (Go all ok, vitest 811); generate clean;
  goldens 22 pass; `doc-ids lint spec` 0/0, `doc-get lint plan` 23
  chunks 0 unresolved; first-server and all seven `scenarios/` reports
  identical; `hardware check` exit 0; `make quality` no figure worse
  (baseline not moved); `check-lockfile` pass (368 packages); `make
  e2e` 219 passed, 8 skipped, 5 failed (3 tests): stale lists without
  `ui-backups` in `harness.spec.ts` and `home.spec.ts`, and
  `hardware-box.spec.ts` H2 comparing an app box with a db box that now
  has a Data section; fixed test-only in 55821c0 (chunks 15, 21) and
  those specs re-run green on both browsers (the whole run not
  repeated). Driver: the gate found `testdata/scenarios/valid/`
  v03- and v04-reference's reports lacking chunk 7's `loads` section
  (no test reads them); re-recorded, only `loads` moves (D498,
  f1dfb3e).
- **M1** (Ryzen 5 PRO 8640HS, go1.27.5, GOAMD64=v1, 2026-12-14, two
  runs): first-server 343.0 / 342.0 ns (≤ 2 µs), v03-reference
  1,049.4 / 1,052.2 ns (≤ 5 µs), v04-reference 1,062.1 / 1,087.4 ns;
  flat against wave 4. Earlier back-to-back runs under load ≈ 3 read
  higher and were set aside.
- **M6:** 179,291 B ≈ 179.3 kB gzipped (JS 168.21, CSS 12.94, HTML
  0.26), +5.5 kB on wave 4's 173.8, v0.4 164.5, ceiling 1 MiB.
- No dependency changed: no security check.
- **Wave sync** (documentalist, fabd2e9): DRAFT → REVIEW for
  `specification_v05_durability_view` (names as built, D536),
  `specification_sim_restore` (outcomes in the result and the report)
  and `specification_sim_losses` (D535's shock as built). No tag
  missing (`rule_lost_array_loses_declared_data`'s test link verified);
  no drift; `atd lint`, `atd check` pass; `atd audit` flags one long
  atom, likely the durability view (a split is a human call). Held for
  the owner, unchanged: `rule_restore_button` (D525), D529's sentence,
  D534 against `rule_continuous_backup`, `carry_to_not_site`; and
  whether D537's known limit belongs in an atom.
- **`doc-ids compare main v0.5-w5`:** 0 collisions.
- **Report to the owner:** chunks 14, 15, 20, 21 merged, none moved;
  gate green after test-only fixes; M1 flat, M6 179.3 kB.
- **Figures** (`agent-stats wave 5`): 1h26, 14 agents, 696 tool
  calls, 83.7M in / 449k out, max context 317k, $20.97 at API prices.
  By role: chunk-builder $11.53 (55%), driver $2.92, spec-writer
  $2.70, ux-writer $2.43, documentalist $0.70, coding-executor $0.70.
  By chunk: 14 $4.63, 15 $3.07, 20 $2.39, 21 $1.44; outside chunks
  $9.44 (45%: two spec ratifications, two design reviews, two fixes,
  the gate, the sync). **Over 300k:** chunk 14 (317k), explained above.
- **Owner end-review list, wave 5:** D536 (API names), D537 (the
  ransomware / cloud-source window hole, `carry_to_not_site`), D529's
  sentence, D534's wording, the `v05-backups` healthy-run oddity, ux
  D502–D517 (D504 and D511/D517 corrected and built), and the long
  durability-view atom.
- **State for wave 6:** chunks 16, 17, 22, 23; G6 (the GM brief,
  spec-writer's) blocks chunk 17. Then the release gate (`v0.5-rg`),
  then the promised global review. Standing clearance holds; never
  push.
- **Merged** into `main` as 908926d (2026-12-15); `v0.5-w5`, its
  worktree and the chunk branches removed; not pushed (G7).

## Wave 6 (2026-12-15)

- **Start:** `v0.5-w6` cut from `main` at 8170525 (wave 5 merged as
  908926d), worktree `/home/bastien/work/arch_gm-wt/v0.5-w6`. Chunks
  16, 17, 22, 23. G3 done; G6 (the GM brief) open, spec-writer
  writing it on this branch. Standing clearance holds.
- **Preflight** (documentalist, f2bcba9): PROCEED for 16 and 22;
  PROCEED-WITH-SIGNOFF-PENDING for 17 (G6 open; the golden atoms
  `rule_golden_replays`, STABLE BUSINESS, and
  `specification_golden_layout` list cases only to v0.4, a Revision
  adding v0.5's cases needs the owner) and 23 (a Revision of
  `specification_ui_connection_reads`, STABLE ARCHITECTURE, adding the
  durability notices' re-reads). Captures: W6-a
  `specification_cap_scenario_bench` (figures recorded when measured),
  W6-b `specification_ui_v05_durability_slices`. Atoms map/trace did
  not run (no LLM); D2 from the tags and the code.
- **Plan corrections** (to spec-writer, after G6): Atoms lines for
  16, 17, 22, 23; 22's and 23's Creates and Design docs lines (G3 is
  done; its handoffs name no file; specimens `backups-v05.html`,
  `policy-editor-v05.html`, `restore-v05.html`); chunk 17's golden
  path is `testdata/golden/<name>/`, plus `internal/save/golden_test.go`;
  the caps live in `internal/scenario/types.go` and
  `internal/registry/policy.go` (checked in `scenario/policies.go`, not
  `caps()`: drift with `specification_scenario_caps`, to settle);
  `BENCH_SCENARIOS` and `scenarios/api-gateway/`; goldens and the G6
  brief avoid the held items (continuous with a broken backup,
  `carry_to` a non-site); chunk 23's Revisions line; chunk 16 states
  no object-storage cpu/mem by hand.
- **Sent to ux-writer:** which durability notices re-read the state
  or the listing (for chunk 23), and the component boundaries G3
  implies.
- **Owner end review (added):** the golden atoms' Revision and the
  connection-reads Revision are held for sign-off; the chunks build
  meanwhile and the sync proposes the text.
- **G6 done** (spec-writer, 7d076a5, 04d657d; D538): the brief
  `specs/versions/v0.5/gm-brief-api-gateway.md`. Calls for the owner:
  a seventh box (cloud object storage `backups-1`), no event on the
  map, `accounts` with a policy and `main` without, tier RPO 24 h /
  RTO 4 h (image meets, dump misses), one partial `data_deleted`.
- **ux D518, D519, Q83** (ux-writer, 317aeb1): the durability notices'
  re-reads (game handoff, "Durability re-read"); the notice wording
  aligned to the build; Q83 to spec-writer.
- **Plan v25** (spec-writer, b35e918): the preflight's eight
  corrections; D539 (Q83: unusable test and every `restore_failed`
  critical; `test` on `restore_started` and the frame's restores; a
  moving `expected_end` on the state's and frame's restores; built in
  chunk 16, capture W6-c, new edge 16 → 23); D540 (the policies cap
  checked in `caps()`, `MaxPolicies` in `types.go`); new gate G9
  (ux-writer re-aligns the handoffs to D539, blocks 23); 22's and 23's
  files named. chunk-cost: 16 222.1k, 17 209.4k, 22 223.1k, 23 222.9k;
  no split; each chunk runs alone in its lane.
- **W6-c** (documentalist, 14ccb74, cb8252b):
  `specification_restore_expected_end` (DRAFT); chunk 16
  PROCEED-WITH-SIGNOFF-PENDING (Revisions of `entity_notice`,
  `rule_backup_notices` STABLE BUSINESS, `specification_sim_restore`,
  `specification_v05_durability_view` held for the owner at the sync).
- **Dispatched:** chunk 22 (backups place, policy editor) and chunk 16
  (skills, D539's engine part); G9 with ux-writer.
- **Owner end review (added):** D538's five calls, D539 (player-visible
  severities and fields), D540, the four held Revisions above.
- **G9 done** (ux-writer, 4203d9a, 8059e24; ux D520, Q83 closed): the
  game and box-details handoffs follow D539 (critical unusable test and
  failed restore; a test's start by `test`, its own wording; the
  expected end read from the latest state or frame, never counted
  down). Call for the owner: a paused restore shows no end on screen
  (the server's paused figure moves every frame), the end returns,
  later, on resume. Not yet through ux-critic.
- **Chunk 16 merged** (49e8860, merged 05396d6; the wave builds).
  Done when met: `example-v05.yaml` validates and is in
  `TestScenarioWritingFilesValidate`; D539 (critical unusable
  `test_finished` and every `restore_failed` path,
  `restore_started.test`, `TestRestoreNoticesAreCriticalWhenBrokenAndMarkTests`;
  `expected_end` equal to the notice's on the first tick and later
  after a 600 s pause, `TestRestoreExpectedEndIsWorkedOutOnEachRead`;
  view, frame and CLI layers tested); goldens 22 unchanged, none
  re-recorded. Skills: `example-v05.yaml`, `tuning-data.md` created;
  scenario-writing, template, tuning pages, hardware-catalogue,
  player-cli and playtest changed; no object-storage cpu/mem stated.
  Checks: go test sim (614), view, stream, cli, content, httpapi,
  avail, validate; lint-go; generate clean; hardware check;
  first-server identical; `quality-chunk` no figure worse. Calls (to
  spec-writer): a carried disk in transit adds the remaining trip, one
  at a site the full travel; `expected_end` RFC 3339 on view and frame;
  `FrameRestore` lives in `stream/messages.go`; schema descriptions
  added. Open: `host_metrics_basic.go`'s sensor description names cpu
  and mem only, not `<box>.disk`; `expectedEnd` gives −1 s for a leg
  with a zero rate (pre-existing in `transferSeconds`). Figures: 1
  agent, 80 tool calls, 7.1M in / 44k out, max context 154k, $1.51.
- **D541** (spec-writer, b9f3c88; plan v26): chunk 16's calls 1–3
  ratified (a carried disk in transit adds the rest of its trip, at a
  site the full travel; RFC 3339 on view and frame; the first tick
  equals the notice). Corrections, as one coding-executor fix before
  chunk 23: a restore with a phase that has no rate (a missing part:
  no internet line, no disks) has no expected end (−1 in the engine,
  `none` in the notice, absent from view and frame, ", no expected
  end" in the CLI; schemas no longer require it); the host-metrics
  reference names `<box>.disk` (the sensor's doc and `cli/catalog.go`'s
  lists; a build gap, not a spec change). Chunk 23's Interfaces and
  Done when say `expected_end` may be absent.
- **Chunk 22 merged** (dce4663, merged 3e1ca75). Done when met: G3's
  backups place on every box of a game with backups, the policy
  editor with its live estimate and tier verdicts, refusals in words,
  the store's durability slice; `policies.spec.ts` 5/5 on Chromium and
  on Firefox with axe. Checks: lint, vitest 861 (37 files) after the
  merge, `go test ./internal/httpapi`, goldens, generate clean,
  `quality-chunk` no figure worse. Outside its lists: `policy_exists`
  and `too_many_policies` added to the API's error codes (schema and
  `types.gen.ts` regenerated); 11 lexicon rows lose "(later)", 20
  glossary terms; `DialogAlerts.vue`; `fieldNumber`. **Gaps against
  the design (to spec-writer):** the listing's `set_policy` carries no
  whats, destinations, test boxes, sites or bounds (MS §21.3), so the
  editor derives choices from the state and holds bounds and presets
  as constants (the server's refusal the backstop); no source in the
  view for the broken-backup mark, the shipping chip and "Shipping
  stopped" line, or the "Limit reached" reason. **Calls (to
  ux-writer):** throttle empty with the source rate as placeholder;
  the strip's money as the destinations' amounts joined; one lock box
  for several object-storage destinations; the default destination;
  re-reads after Save/Delete (now and once a frame passes the
  answer's tick); "Move up destination 2" for axe; "1 d" rather than
  "24 h". Figures: 1 agent, 164 tool calls, 32.3M in / 149k out, max
  context **341k** (over 300k: two components, a dialog, an estimate,
  a store slice and words across 20 files, two browsers' E2E), $5.54.
- **ux D521–D528** (ux-writer, 85c64ef): chunk 22's eight calls
  ratified (D523 replaces "one lock checkbox each" by one naming all;
  D527 corrects the design's "24 h" to "1 d"); ui_common.css 4.9 gains
  the placeholder colour and Throttle's exception. Two small code
  fixes (the throttle hint names what empty means; the lock wording
  uses `joinAnd`) and D522's "Storage on {box}" estimate lines are
  folded into chunk 23's brief; moving ResizeDialog onto
  `DialogAlerts.vue` is optional and left.
- **D542–D544** (spec-writer, 881cb41; plan v27): chunk 22's gaps
  ruled as engine additions (the STABLE `rule_ui_offers_exactly_the_listing`
  and `rule_ui_holds_no_rule` forbid the editor's own choices): the
  listing's `set_policy` gains a policy offer (`ListedAction.policy`:
  whats, kinds, methods, destinations, test boxes, sites, the cap and
  `limit_reached`) and params' bounds and presets; the view's policy
  gains `shipping` and `broken` once revealed (the "since" time and the
  test-or-restore wording trimmed). Go side as a coding-executor fix;
  new chunk 24 (web, 199.9k, a fresh owner) reads it after chunk 23;
  new gate G10 (ux-writer) blocks 24; chunk 23 unchanged. For the
  owner: D542, D543.
- **D541 fix** (coding-executor, 1253294, merged 21676a3): no rate,
  no expected end (engine −1, notice `none` and "its end is not known
  yet", absent from view and frame, CLI ", no expected end", schemas
  optional, regenerated); `<box>.disk` in the host-metrics reference
  and the catalogue, one shared `sim.DiskMetric`. Tested on a
  `removable.db` restore with a zero rate (the cross-site no-line case
  untested: no fixture has it). `go test ./...` 2175, lint, goldens,
  first-server, `quality-chunk`, web lint and tests pass.
- **G10 done** (ux-writer, 1d46ff1, 6ca40a3; ux D529): the editor and
  the rows read D542's offer and D543's marks; call for the owner: a
  saved value off the presets shows as one more option, selected (ux
  D530 was reserved unused; next ux is D531). **Plan v28**
  (spec-writer, a523c8c): chunk 24's Done when keeps the design's
  prefills. **Chunk 24 peek** (documentalist): PROCEED; W6-b revised
  (the offer as the editor's one source; marks from the view), DRAFT;
  for the sync: `specification_v05_durability_view` gains `shipping`,
  `broken` and the offer as built.
- **D542/D543 fix** (coding-executor, 3fb4972, merged 5f665e4): the
  listing's `set_policy` gains `ListedAction.policy` (whats with kinds,
  methods, where, test_into, `source_mb_s`; sites; `max_policies`,
  `limit_reached`) built from `policyWorld` (new
  `internal/scenario/policy_offer.go`) and params' `min`, `max`,
  `unit`, `max_items`, `presets`; `testing()` follows a `copies.<p>`
  source through; the view's policy gains `broken` and `shipping`; the
  CLI writes the offer. Checks: lint, `go test ./...`, goldens, generate
  (only api schema and `types.gen.ts` moved), `quality-chunk`, web
  lint and 861 tests; the seven `scenarios/` reports identical
  (testdata/valid left to the gate). Calls: no `unit` on durations;
  a `copies.<p>` policy is not offered the source's own box. The
  executor used `sed -i` for two renames against the edit rule; the
  driver confirmed the wave builds and vets.
- **Chunk 23 merged** (1e46233, merged 86b27b2). Done when met: a
  restore through its phases with RPO and RTO (Box tab progress line,
  map row and bar, `restore_finished`, "Last restore"); the end moves
  after a pause, none when absent; a test's start reads as a test;
  unusable test and failed restore worded from their fields (severity
  the server's; not asserted); D518's re-reads in the store; parity
  extended (Restore and "Back up now" exactly where the listing offers
  them); `restores.spec.ts` 8 on Chromium and Firefox, the restores,
  parity, policies and box-v05 run 38 on both. Fold-ins A and B done, C
  already built. Checks: lint, vitest 938 (38 files) after the merge,
  goldens 22, generate clean, `quality-chunk` no figure worse (six
  functions split). **Gaps (to spec-writer):** the server refuses
  `box_down`, `no_room`, `restore_running`, `hardware_work` but the
  API's error codes don't list them (worded in a fallback table); the
  state's restores carry no copy time, policy or destination (read
  from the latest `restore_started` notice); no reinstall time in the
  offer. **Not built (to ux-writer):** "room kept for a restore" on
  map boxes; the Box tab's encrypted chip and sentence; first-added-row
  focus after "Show all"; Back up now's focus after accept. Risks: one
  order-sensitive `policy-editor.test.ts` failure seen once; tests on
  the golden "resize" stream's frame times. Figures: 1 agent, 226
  tool calls, 40.1M in / 159k out, max context **365k** (over 300k:
  the restore dialog, copies, notices, re-reads, parity and the map
  in one owner; six quality splits), $6.75.
- **D545** (spec-writer, bcc4eb2): chunk 23's gaps as engine
  additions: the four restore refusal codes in the API's error codes;
  the state's restore, the outcome and `restore_failed` carry the
  copy's `policy`, `from`, `at` (not for a reinstall); the restore
  offer's `reinstall_seconds`. One coding-executor fix (Go, then the
  web workarounds replaced) after chunks 17 and 24 merge. For the
  owner: the copy's time and the reinstall time now show.
- **ux D531–D535** (ux-writer, 3f35fa6): chunk 23's unbuilt pieces
  all required (room kept for a restore on map boxes, the Box tab's
  encrypted line, focus after "Show all" and after Back up now) plus
  three more gaps found (the map's encrypted row, the encrypted
  actions words, ten durability glossary entries); accessible names
  drop the glyph (D532); the copy clause only from the state's restore
  (D533, with D545). One web fix after chunk 24, beside D545's.
- **Chunk 24 merged** (37d47fe, merged 312e174). Done when met: no
  choice, bound or preset in `web/src` (the constants gone; grep
  clean); the editor reads `ListedAction.policy` and the params,
  tested in two states (a trimmed offer; the cap reached); prefills
  kept and sent (ux D529), an off-preset saved value shown as one more
  option; the broken mark and note from `broken`, cleared by one
  re-save (E2E on the ledger's three policies); the continuous chip
  from `shipping`, stopped to caught up; New policy… inert at the cap
  with its hint. Checks: lint, 946 unit tests, generate clean, go test
  on six packages, goldens, `quality-chunk`; E2E `policy-marks`,
  `policies`, `restores`, `box-v05` 30 on Chromium and Firefox.
  Calls: the `ui-backup-marks` fixture (16 policies, a crash, a
  `backup_broken`) written by hand under `testdata/scenarios/ui/`
  (validated; no game master: test fixtures are not `scenarios/`);
  the unit fixture's offer hand-written to `types.gen.ts`'s shape;
  the method radio whenever the offer gives more than one method.
  Figures: 1 agent, 70 tool calls, 6.9M in / 44k out, max context
  152k, $1.48.
- **ux D531–D535 fix** (coding-executor, 85c32ff, merged ee36fdf):
  room kept for a restore on map boxes, the Box tab's encrypted line,
  focus after "Show all" and after Back up now, glyph-free names, the
  map's encrypted row, the encrypted actions words, ten glossary
  entries (eight lexicon rows lose "(later)"). Lint, 955 unit tests,
  `restores` and `box-v05` E2E on both browsers, `quality-chunk`. The
  `policy-editor.test.ts` "asks at once for the draft…" failure (two
  estimate calls) seen a second time under load: for the gate. One
  `sed -i` on two test regexes (grep-checked) against the edit rule.
- **Chunk 17 merged, incomplete** (3f751eb, 83cce41, merged 74854d3):
  the builder could not start agents, so the reference scenario
  (`scenarios/api-gateway/`), its playtest and the reference's M4 are
  undone; the driver runs them (game-master dispatched on v0.5-w6,
  then `bin/playtest api-gateway`, then the bench). Done: nine golden
  cases (`gateway-tree-gate`, `gateway-workloads`, `gateway-cycle`,
  `backup-at-peak`, `restore-full`, `restore-partial`,
  `restore-point-in-time`, `broken-backup`, `ransomware-recovery`;
  three days each, all won; recorded on the new cases only, every
  existing golden byte-identical; 32 pass); the policies cap in
  `caps()` (D540); the cap scenario `testdata/scenarios/valid/caps/`
  (64 boxes, 16 segments × 6 journeys × 12 steps, 32 workloads, 16
  third parties, 16 policies of three targets, 14 days; validate 5 min
  24 s, so its report test skips it, no validation.json);
  `BENCH_SCENARIOS` and benchmarks for both. **Caps lowered** from the
  cap-scenario measurement (the plan's M3; the builder's report calls
  it M4): steps per tree 16 → 12, journeys per segment 12 → 6 (old
  caps 228 µs/tick; final 75.8 µs mean, one run, Ryzen 5 PRO 8640HS,
  go1.27.5, GOAMD64=v1, 2026-12-15; ceiling not measured); to
  spec-writer for a D-number and the spec texts, atoms at the sync.
  Engine bug fixed: `boxClassValue` gave NaN for a box only a transfer
  reaches (frames cannot encode NaN); test
  `TestABoxOnlyATransferReachesReadsAResponseOfZero`. Deviation: the
  restore benchmark restores the 16 data boxes, not one per box.
  first-server unchanged. Checks: go test on eight packages, lint-go,
  vet, generate, web lint and 973 tests, `quality-chunk`. Figures: 1
  agent, 146 tool calls, 19.2M in / 74k out, max context 203k, $3.14.
- **Dispatched together:** game-master (`api-gateway`), spec-writer
  (the caps' D-number and spec texts), coding-executor (D545, Go and
  web, re-recording only the new restore goldens if they move).
- **D546** (spec-writer, baeba2f): the caps as lowered (steps 12,
  journeys 6), with the figures; the data-box restores and the
  unmeasured ceiling accepted (the M3 row now says so); MS §6, §26,
  topology-and-call-trees §3 and §12 (v9), specs/README updated;
  atoms for the sync. For the owner's end review.
- **Reference scenario** (game-master, 6d7230a):
  `scenarios/api-gateway/` (scenario, brief, validation.json): the
  six-box gateway map plus `backups-1`; bakeries 10, cafes 8, hotels
  4; a `plan-lookup` step added so `service-a-1` → `db-main-1`
  carries traffic; `main` 150 GB with tier 24 h / 4 h, `accounts` 2 GB
  with a nightly policy and three copies; 4 Jan – 2 Feb 2027, seed
  5150; one `data_deleted` of 0.3 of `main` on 13 Jan 14:50 UTC. Idle
  run lost (tier failed, 5 customers), healthy won (22, Apdex 0.9997).
  Warnings explained: `data_no_policy` (by design), `heavy_hitter`
  (the gated login on `db-auth-1`), `resize_pointless`,
  `runway_longer_than_game`. The six lines of play end as the brief's
  table says (image + partial won, full won on tier with 5 lost, a day
  late lost on RTO, dump lost on RTO at 5 h 17 min, policy after the
  deletion lost). Reading for the owner: 150 GB at start with ~100 MB
  per active user a year needs ~20 staff users per customer business
  (`main` grows ~45 GB a year).
- **M4** (driver, preliminary, under load ≈ 2.5 with a fix and the
  playtest running): `archgm bench scenarios/api-gateway` 2,057.8
  ns/tick (budget ≤ 10 µs; flow 1,778.9); re-measured at the gate.
- **Playtest** `bin/playtest api-gateway` started (5 games, 3 h
  limit).
- **D545 fix** (coding-executor, d1a7557, merged 5bf804b): the four
  restore codes in the API; the restore, the outcome (also in the save
  and the validation report) and `restore_failed` carry the copy's
  `policy`, `from`, `at`; the offer's `reinstall_seconds`; the web
  stopgaps replaced (`refusals.ts` one table, `originOf` reads the
  restore's own fields, the unusable copy's time worded, "takes about
  4 h"). **Re-recorded (D498):** goldens `broken-backup`,
  `ransomware-recovery`, `restore-full`, `restore-partial`,
  `restore-point-in-time` (their saves hold an outcome, whose encoding
  gained two fields), by a subtest filter; every other golden
  byte-identical. Checks: lint-go, `go test ./...` 2190, generate
  clean, goldens, web lint and 978 tests, `restores` E2E on both
  browsers, `quality-chunk`.
- **Wave gate** (coding-executor, 2026-12-15, on 873d389): the
  `policy-editor.test.ts` flake fixed (66ad267: fake timers, the
  600 ms estimate debounce could elapse under load). `make lint test`
  pass (Go ok, vitest 978); generate clean; goldens pass; `doc-ids
  lint spec` 0/0, `doc-get lint plan` 24 chunks 0 unresolved; all
  eight `scenarios/` reports identical (with `api-gateway`), 40
  `testdata/scenarios/valid/` reports identical (`caps` skipped, no
  report); `hardware check`; `make quality` no figure worse;
  `check-lockfile` (368); `make e2e` first sweep 3 failed (stale
  scenario lists without `ui-backup-marks` in `harness.spec.ts` and
  `home.spec.ts`; fixed test-only in c310c8c, chunk 24), full sweep
  again 250 passed, 8 skipped, 0 failed. **M6:** 211,880 B ≈ 211.9 kB
  gzipped (+32.6 kB on wave 5, +47.4 kB on v0.4; ceiling 1 MiB).
  Benchmarks left to the driver after the playtest.
- **Wave sync** (documentalist, 2a392ab): DRAFT → REVIEW for
  `specification_cap_scenario_bench` (figures recorded),
  `specification_restore_expected_end` (D541),
  `specification_ui_v05_durability_slices`; revised in REVIEW:
  `specification_scenario_caps`, `specification_v05_durability_view`,
  `specification_sim_restore`, `specification_ui_notice_wording`.
  `atd lint` and `atd check --atom` pass; no tag missing. **Held for
  the owner with proposed text** (in the sync's report, to carry into
  the end review): `rule_topology_caps_are_performance_limits` and
  `req_segments_and_journeys` (the lowered caps; check the Contract
  first), `rule_golden_replays` and `specification_golden_layout`
  (v0.5's nine cases), `specification_ui_connection_reads` (the
  durability re-reads), `entity_notice` and `rule_backup_notices`
  (D539's severities and fields); still held from earlier waves:
  `rule_restore_button` (D525), D529, D534, `carry_to_not_site`.
  Finding: `rule_scenario_size_limits` (DRAFT BUSINESS) still says 8
  segments and 6 journeys, against `req_segments_and_journeys`.
- **Proposed atom texts held for the owner** (documentalist, wave 6
  sync; apply through `atd update` once signed off):
  1. `rule_topology_caps_are_performance_limits`: "12 journeys per
     segment, 16 steps per call tree" → "6 journeys per segment, 12
     steps per call tree"; add "The cap scenario's measure, 75.8 µs a
     tick against 228 µs at the earlier caps, set them." (Check the
     Contract first.)
  2. `req_segments_and_journeys`: "1 to 12 journeys" → "1 to 6
     journeys", interface "journeys[] (1 to 12)" → "(1 to 6)", add "(a
     cap measured against the performance budget)".
  3. `rule_golden_replays`: append after "and a shortage event": "; for
     v0.5, a call tree, a gate, a cycle, a workload, a backup at peak,
     a restore of each mode (full, partial, point in time), a
     ransomware recovery and a broken backup (on a nightly policy)".
  4. `specification_golden_layout`: append to the first bullet "For
     v0.5: gateway-tree-gate, gateway-cycle, gateway-workloads,
     backup-at-peak, restore-full, restore-partial,
     restore-point-in-time, ransomware-recovery and broken-backup (a
     nightly policy, never a continuous one)."
  5. `specification_ui_connection_reads`: before "the state alone on
     renewal_upcoming" add "the state and the actions listing on the
     durability notices backup_failed, test_finished, restore_started,
     restore_finished, restore_failed, box_encrypted, data_lost and
     region_outage; the state alone on shipping_stopped and
     shipping_caught_up; nothing on restore_paused and restore_resumed
     (the frames carry them); both again when a frame's runs or
     restores change, and on a courier's arrival;"; EXPECTATION "- Each
     durability notice listed leads to a read of its parts; a
     restore's pause and resumption lead to none."
  6. `entity_notice`: "...except game_ended's: critical if the game is
     lost, info if it is won." → "...except game_ended's (critical if
     the game is lost, info if it is won) and test_finished's
     (critical when its copy is unusable, info when usable)."; add
     the durability kinds' fields (restore_started: box, what, mode,
     policy, from, at, test, expected_end; restore_finished: box,
     what, mode, rpo_hours, rpo_gb, rto; restore_failed: box, what,
     reason, and the copy's policy, from, at; test_finished: policy,
     from, at, box, usable, duration when known) and "restore_failed
     is critical for every reason" (check against
     `internal/view/notices.go`).
  7. `rule_backup_notices`: after "a test found a copy unusable (and so
     a broken backup)" add "(critical; a usable one is info)", after
     "or failed" add "(critical for every reason)"; EXPECTATION "- An
     unusable test copy and every failed restore are announced as
     critical."
- **Playtest** (`bin/playtest api-gateway`, 5 games allowed, $1.61):
  verdict **viable**, reference solution game 2; record committed
  (d19884a). Game 1 (blind) lost on the RTO: the policy was right and
  the restore took 54 min, but the player learned of the deletion 6 h
  late. A `data_lost` notice moves no observable, no alert rule can
  fire on it, and `wait` does not return on a critical notice. Games
  2 and 3 won with short waits around the loss. Also seen: no restore
  test is possible (the only test box, `db-auth-1`, has a 50 GB disk
  for a 150 GB ledger); objectives stay `pending` after a missed RTO
  until the end. **For the owner and spec-writer:** should `wait`
  return on a critical notice (or an alert condition on notices
  exist)? It decides whether a blind player can learn of a silent
  loss in time.
- **Measurements** (driver, idle machine, load ≈ 0.6–1.1; AMD Ryzen 5
  PRO 8640HS, go1.27.5 linux/amd64, GOAMD64=v1, 2026-12-15, `archgm
  bench`, two runs): **M1** first-server 510.2 / 514.1 ns (≤ 2 µs),
  v03-reference 1,262.9 / 1,263.7 ns (≤ 5 µs), v04-reference 1,269.8 /
  1,265.1 ns. These read higher than wave 5's gate (343 / 1,050 ns),
  but `main`'s build measured side by side gave the same (first-server
  516.5 / 508.6 ns, v03-reference 1,261.6 ns): the machine's state
  today, not wave 6's code. **M4** (reference `api-gateway`) 1,871.4 /
  1,856.5 ns (≤ 10 µs). **M3** (cap scenario, 14 days, one run)
  78,110 ns (≤ 100 µs mean; flow 77,433; 3 min 8 s).
- **`doc-ids compare main v0.5-w6`:** 0 collisions.
- **Report to the owner:** chunks 16, 17, 22, 23 and the inserted 24
  merged; four fixes (spec D541, D542/D543, ux D531–D535, spec D545) and two
  gate fixes; the reference scenario `api-gateway` written and
  playtested viable; gate green (e2e 250/0); M1, M3, M4 within budget;
  M6 211.9 kB.
- **Figures** (`agent-stats wave 6`): 2h27 of agent time, 28 agents,
  1,596 tool calls, 188.5M in / 969k out, max context 365k, $50.55 at
  API prices, plus the playtest's $1.61. By role: chunk-builder $18.93
  (37%), spec-writer $9.01, ux-writer $8.06, driver $6.37,
  coding-executor $4.06, game-master $2.31, documentalist $1.82. By
  chunk: 16 $1.51, 17 $3.66, 22 $5.54, 23 $6.75, 24 $1.48; outside
  chunks $31.62 (63%: the G6 brief, the preflight corrections, five
  rulings D539–D546, five design rounds D518–D535, four fixes, the
  game master, the gate, the sync). **Over 300k:** chunk 22 (341k)
  and chunk 23 (365k), explained above.
- **Owner end-review list, wave 6:** D538 (the brief's five calls),
  D539 (critical severities, `test`, the moving end), D540, D541,
  D542/D543 (the policy offer; trims of the shipping time and the
  broken wording), D545 (the copy's time and the reinstall time
  shown), D546 (caps lowered), ux D520 (a paused restore shows no end),
  ux D529 (off-preset values shown), the playtest's `wait` question,
  the `api-gateway` sizing reading (about 20 staff users a customer),
  the seven held atom texts above, `rule_scenario_size_limits`, and
  the earlier waves' items.
- **State for the release gate:** every chunk of v0.5 merged. Next:
  the release gate on `v0.5-rg` (the plan's release-gate section:
  `make whole-game` included), the release notes, then the milestone
  archive (spec-writer, ux-writer), then the promised global review.
  Never push.
- **Merged** into `main` as 08a8184 (2026-12-15); `v0.5-w6`, its
  worktree and the chunk branches removed; not pushed (G7).

## Release gate (2026-12-15, `v0.5-rg`)

- **Gate** (coding-executor, cut from 7bf43ef): every item of MS §29
  met; the engine reports 0.5.0 (dc3263e); lexicon (7b6709c);
  api-gateway's playtest saves re-recorded (f909d99) and v0.4's
  playtest saves' embedded scenarios upgraded (4b03c87); release notes
  (0276172). `make lint test` green, generate clean, goldens, doc
  lints, hardware check, quality, lockfile, e2e 250/0. `make
  whole-game` green on its second run. M4 1,765.8 / 1,789.3 ns, M3
  75,555 ns, reference validation 13.7 s (Ryzen 5 PRO 8640HS, go1.27.5,
  GOAMD64=v1).
- **H1** (coding-executor): passes on all six screens and states after
  one focus fix (152fd3f); kept as `keyboard-v05.spec.ts`, 21 tests
  (da3e8b0); final e2e 294/8/0, vitest 979. Three design gaps for
  ux-writer, in the release notes.
- **Global review** (owner's request, four read-only reviewers on
  7bf43ef): `global-review.md` and `global-review-notes/` (923cc91).
  Four bugs, each checked by the driver, filed as ISS-006 to ISS-009.
  The owner then set v0.5.1 to v0.5.4 (refactor, expandability, moving
  boxes, tick cost) before v0.6; scoping starts in a fresh session.
