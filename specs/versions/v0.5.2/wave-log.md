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

> **Summary for the owner (stopped, 2026-12-15 night).**
> **Merged into the wave branch** `v0.5.2-w1` (not into `main`): chunk 1
> (the per-type limits and the ownership check), chunk 2 (the direction
> guards see nested packages), chunk 3 (the hardware order tests).
> Nothing merged into `main`, nothing pushed. M0 recorded above.
> **Where I stopped:** after chunk 3, before chunks 4 and 5 (both ready,
> briefs written). **Why:** your standing order "a Done when not met":
> chunk 3's Done when says each of rows 1–4 is "shown to fail on its
> reversal", and two of the orders inside those rows cannot fail on
> any reversal. A senior-executor proved both commute (disjoint state,
> details below; each swap passes all 1032 tests). Row 1: the box's
> change against `dropIO`. Row 3: the power's return against the boxes
> ("each seeing the new power"). Every other order of rows 1–4 and the
> failed rebuild is pinned and shown to fail on its reversal.
> **What I need from you:**
> 1. A ruling on chunk 3's two unobservable orders. Either accept the
>    proof as meeting the Done when for them (spec-writer then amends
>    the map's rows 1 and 3, `map.md` §6, and the Done when), or ask for
>    something else. Chunks 4 and 5 may meet the same case. Should a
>    commuting order, proven so, count as met?
> 2. Say whether to go on with chunks 4 and 5 meanwhile next time.
>    Your order read "STOP and wait", so I held them although they are
>    independent test-only chunks.
> 3. Not blocking: ISS-014, filed on the wave branch. A rebuild lost to
>    an unreadable sector loses the array without `data_lost`, unlike a
>    part's failure. Is it a bug or a rule? A fix changes behaviour, so
>    not in v0.5.2.
> 4. Not blocking: `Game` counts 485 methods by the shape tool; MS §13.1
>    says 497. Its ceiling is 485, its current count.
> **Branches left:** `v0.5.2-w1` (worktree
> `/home/bastien/work/arch_gm-wt/v0.5.2-w1`); chunk branches
> `v0.5.2-c1-type-checks`, `v0.5.2-c2-nested-guards`,
> `v0.5.2-c3-order-hardware` (merged, worktrees removed). The wave gate
> has not run. Wave cost so far: 6 agents, 168 tool calls, 11.7M
> tokens in / 123k out, max context 123k, $4.80 at API prices.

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
  - Figures: 2 agents, 88 tool calls, 5.9M tokens in / 52k out, max context 104k, $2.43 at API prices.
- **Chunk 3, the senior's resume** (senior-executor; no commit, nothing
  to add; branch `v0.5.2-c3-order-hardware` at d118912a, worktree
  removed):
  - **The failed rebuild: pinned.** `endRebuild` (rebuild.go:368) sets
    `a.lost` (:386), then `settleBox` (:387), then `rebuild_failed`
    (:389). Swapping :386 and :387 fails `TestOrderOfAHardwareChange`
    at point 10 (`States:app=up` against `app=down`: `settleBox` →
    `runs` reads `lost`). The notice before the settle is unobservable
    (`notify` only appends; `settleBox` emits only for a restoring box,
    which cannot be rebuilding: refused at content/rebuild_array.go:23,
    restore.go:509–520, session/act.go:82).
  - **Row 1, `fleet.change` against `dropIO`: unobservable.**
    `fleet.change` (fleet.go:91–118) touches only `f.boxes[i]` and
    `f.sizes`; `dropIO` (disk.go:249) zeroes `g.disk.ioBacklog[i]`
    unconditionally and reads no box field; `ioBacklog` is read only by
    `diskInput`, `keepIO` and the codec. The orders differ only on a
    panic in `fleet.change`, which fails the game with nothing written.
    The swap passes 1032 tests in sim/..., save, validate, session,
    view, live, httpapi.
  - **Row 3, power returns: unobservable** (power off stays pinned).
    `powerReturns` (power.go:168–181) reads `wasOff` before the write in
    either order; the boxes' loop reaches `endBoot`, `fleet.change`,
    `dropIO`, none of which reads the site's power fields (their
    readers: `runs`, `BoxCause`, reach.go:208, rebuild.go:186,
    `hasPower`). "Each seeing the new power" holds only from the boot's
    end on, on a later tick, in either order. The swap passes the same
    1032 tests.
  - Found: ISS-014 (filed by the driver on the wave branch).
- **Stopped for the owner** after chunk 3 (the summary at this entry's
  top). Chunks 4 and 5 held, their briefs at
  `/tmp/claude-1001/s/615896994578/scratchpad/briefs/c4.md`, `c5.md`
  (regenerate with a fresh driver: the scratchpad may be cleared).
- **The owner's rulings on the stop** (2026-12-16): (1) an order proven
  to commute counts as met: the state each side reads and writes named,
  the two sets shown disjoint, the swap shown passing the suites; it
  gets no order test; spec-writer amends `map.md` §6 rows 1 and 3 and
  chunk 3's Done when and records the rule; chunks 4 and 5 apply it
  without stopping; a claim without that proof is still a stop. (2) A
  stop on one chunk holds only that chunk and its dependents; the
  wave's independent chunks go on (added to the standing orders).
  (3) ISS-014 is a bug: a lost array loses its data whatever lost it;
  fixed after v0.5.2, with ISS-013. (4) The shape tool's count (485) is
  the measure; spec-writer corrects MS §13.1. Then resume wave 1 at
  chunks 4 and 5 under the same standing orders.
- **Rulings recorded** (spec-writer, cc702c89; plan v5): D592 (a
  commuting order, proven, counts as met; map §6 rows 1 and 3, chunk 3's
  Done when, MS §14.1 and §17 item 2, the plan's Read first, chunks 4
  and 5's Done when), D593 (a stop holds only its chunk and dependents;
  the deltas), D594 (ISS-014 a bug, after v0.5.2; MS §2), D595 (`Game`
  485; MS §13.1). Chunk 3 now met. spec-writer's open point for the
  owner: the plan says the swap passes "the chunk checks' tests", the
  owner said "the suites"; the driver briefs chunks 4 and 5 to show the
  swap passing `go test ./...` (every Go package), the wider reading,
  so no plan line waits on it.
- **Wave 1 resumed** (2026-12-16) at chunk 4, then 5, κ = 1.
- **The owner's rulings 5–7** (2026-12-16, while chunk 4 ran; the
  owner also said to stop after chunk 4): (5) goldens may change in
  v0.5.2: where keeping an accidental order or value costs a cut real
  work, the cut may change it, goldens re-recorded in a commit of their
  own, each difference listed with its cause, check-reports figures
  within 1 % per scenario; a change to a rule of the game (an outcome,
  what is lost, what is charged) is still a stop; determinism,
  snapshot/resume, 0 allocs/tick and the bench gate unchanged; ISS-013
  and ISS-014 may be fixed under this rule. (6) A cut may write its
  package fresh from `design.md` instead of moving the old code, as
  long as its Done when holds. (7) Each wave's log entry opens with a
  results table: subsystems done as packages, `Game`'s methods, cycles
  among subsystems, types over the limit, bench vs M0. spec-writer
  records 5–7 and adjusts the plan's Done when lines and the master
  spec's constraints.
- **Rulings 5–7 recorded** (spec-writer, 8fdc6096; plan v6): D597
  (goldens may change, a rule of the game may not; amends D594: ISS-013
  and ISS-014 may be fixed in a cut, no chunk planned), D598 (a package
  written fresh from `design.md`; half `a` still converts the tests in
  its own commit; "a test rewrite is never in the same commit as a code
  move or a fresh package replacing the old code"), D599 (the results
  table; its sources in the workflow deltas; cycles among subsystems
  still inside `sim` are a hand count by the driver, no tool). The
  golden procedure: code-only commit, then a re-record-only commit
  listing each difference with its cause; past 1 %, an uncaused
  difference, or a rule of the game changed is a stop. D596 was already
  taken when spec-writer asked `doc-ids` (check `doc-ids compare` before
  the merge).
  - **O92, for the owner:** may a cut change an order an order test
    pins (MS §14.1), updating the test's expectation in the re-record
    commit? spec-writer recommends no (a stop: those orders are what a
    fresh package is checked against). A stop until ruled; blocks
    nothing today.
- **The owner: go on, κ = 3** (2026-12-16: "proceed onward with the
  standing rules, 3 chunks in parallel, should they allow it"),
  replacing "stop after chunk 4". Chunk 5 starts beside chunk 4 (no
  path between them; only `export_test.go`, a shared list, in common).
- **Chunk 4 merged, Done when partly met** (40e69510, merge 0626104e;
  chunk-builder, 60 tool calls over 69 minutes). Tests only, no golden
  moved. `order_durability_test.go`: rows 5, 7, 8 pinned by failing
  reversals (row 5 the image recovery record after restoring; row 7
  four reversals; row 8 two); D592 proofs in the commit message for
  row 5's cover/restock/expected end/restoring, all of row 6, row 7's
  copies and logs, row 8's logs/copies/losses; every swap together
  passes `go test ./...` (29 packages). Chunk checks pass (reports
  identical, no generate diff); no bench (no production code).
  - **Open:** "other adjacent pairs ... pass the order tests; not
    claimed as pinned": neither pinned nor proven, so the Done when is
    not met for them (D592: a claim without proof is a stop). Row 6's
    proof leaves restock/restores not disjoint. A senior-executor
    resumes (pin or prove each, on `v0.5.2-c4-order-durability-2`).
  - **Incident:** the builder's first merge (9197ea64) was cut from a
    moved wave tip and would have reverted the specs; it reset the wave
    branch one commit (`reset HEAD~1`) and merged again. The driver
    checked: every earlier commit is in the branch, the merge's diff is
    the two test files only. Later briefs forbid resetting the wave
    branch.
  - Figures (builder; the senior's added later): 2 agents, 64 tool calls, 5.6M tokens in / 46k out, max context 133k, $1.70 at API prices
- **Chunk 5 paused (WIP 2c4ed725)** at the builder's call limit (76
  calls). `order_flow_test.go`, a tracer folding hash, notices, minute
  observables and ledger per point. Pinned so far: row 11 (backlog and
  I/O backlog before the memory kill; three boxes killed on one tick),
  row 9 (arrivals before restores; restores before runs, which pins row
  13's restore leg against a run), row 12 (five orders). Open: the
  surviving swaps of rows 9, 11, 12 (a pin or a proof each), row 10,
  row 13's shipping, row 14. The builder reads `chargeEgress` against
  `finishTransfers` as observable (a surgery test owed). A
  senior-executor resumes from the WIP (the handover at
  `/tmp/claude-1001/s/615896994578/scratchpad/briefs/c5-resume.md`).
- **The owner narrowed chunk 5** (2026-12-16): spec D600 (0d383dc4,
  plan v7; map §6 and MS §14.1, §17 item 2 amended): keep what
  2c4ed725 pins; of rows 9–14's other orders, pin only those that
  decide a rule (`chargeEgress` against `finishTransfers` by a surgery
  test); list every other one as "accidental, left to the goldens
  (rule 5)"; a builder resumes. The senior resuming chunk 5 was paused
  (no new pin; branch tip e8872793, the wave merged in) and stopped. A
  chunk-builder resumes. **O93, for the owner:** does D600 reach chunk 4
  (rows 5–8)? spec-writer recommends yes; chunk 4 stays as written
  until ruled, its senior goes on.
- **Chunk 4 completed** (senior-executor; e2070afc, merge e712e831;
  `TestOrderOfARestoreTestEndAndItsRoom`, a restore test with no
  continuous policy). All 21 orders of rows 5–8 settled, none open.
  New pins: 5.6 (expected end read before the notice: "expected_end=none"),
  6.1 (record gone before restock: "db-auth-1 stored=50.000" want 0.000;
  the first commit's swap had passed only because durGame's continuous
  policy recomputes stored sizes every tick). New commute proofs: 5.1,
  7.2, 7.5, 7.7; the first commit's 5.3–5.5, 6.2–6.8, 7.1, 8.3–8.4
  re-checked with lines. Every swap together passes `go test ./...`
  (2274 tests, 30 packages). Chunk checks pass; reports identical.
  - **For the owner (holds chunk 4 only, D593):** 7.1, 7.2, 8.3, 8.4
    commute but their sets are not strictly disjoint: both sides write
    `disk.stored`, which `restock` (durability.go:299-328) rebuilds
    whole from the final state, with no reader between the calls (its
    readers: disk.go:223, :273, restore.go:523, transfers.go:320). D592
    says "show the two sets disjoint". Met or not is the owner's call;
    O93 (D600 extended to chunk 4) would make it moot.
  - Figures (builder and both seniors): 2 agents, 135 tool calls, 13.6M tokens in / 101k out, max context 161k, $5.01 at API prices
- **Chunk 5 merged** (1eb8f164, merge 91e594e7; `order_flow_test.go`
  +371, tests only). Kept from the WIP: rows 11, 9 (couriers before
  restores; restores before runs = row 13's restore leg), 12. Pinned,
  each failing on its reversal (lines in the commit message):
  `TestOrderEgressBeforeFinish` (9b; the single-transfer surgery does
  not fail, `endTransfer` charges a finished transfer's egress itself,
  transfers.go:387; pinned with a moving and a finished transfer and
  20 GB used: entries [-6300000 -4500000], swapped [-10800000]; **the
  total charged is the same, only the entries and the free-GB split
  differ**, pinned on "in doubt, pin"); `TestOrderFinishBeforeArrivals`
  (9c, outcome `backup_failed`); `TestOrderRunBeforeTest` (9g, a test
  refused); `TestOrderWaysBeforeLayout` (9i); `TestOrderExpireBeforeGrow`
  (growth 72 GB, swapped capped at 50); `TestOrderMinuteRanBeforeConditionals`
  (a conditional's count). Chunk checks pass; reports identical.
  - **Accidental, left to the goldens (rule 5)** (D600; the builder's
    lines):
    - 9a lossPhase/egress: lossPhase writes `regionUntil`, reach
      marks, losses, shocks; egress the ledger, cash, `egressKB`,
      `egressUsed`; no rule read across.
    - 9j outage end/loss settling: `markReach` writes only the marks;
      `lostShare` reads only `l.share`, which settling does not write.
    - 9e restores/recoveries: different boxes; only two notices' order.
    - 9f recoveries/runs: `remakeArray` writes `inSync`, `lost`;
      runs read capacity, `usedGB`, media, broken, none of which it
      changes.
    - 9h tests/ways: a restore test enters no restoring state, adds no
      transfer; only notice order.
    - Row 10, the restarting scans: a leg landing before the index
      already done finishes at most a tick later, same outcome and
      charge (a 0 GB leg only).
    - Row 11 leftovers (keepBackEdges/keepGates; edges and gates/box
      loop; backlog/keepIO; box loop/addWrites; addWrites/moveTransfers;
      moveTransfers/addMinutes; addMinutes/meters): disjoint state; no
      outcome, loss or charge read across.
    - Row 12 leftovers (segmentsMinute/expireCopies; expireCopies/
      closeSegments; growData/sample; sample/markUnseen; markUnseen/
      minuteRan; minuteRan/recordMinute; recordMinute/workloadsMinute;
      workloadsMinute/evaluateConditionals; evaluateConditionals/
      resetMinute; resetMinute/clear; clear/resetPushMinute): disjoint,
      or only record the minute's values for later readers.
    - Row 13 shipping/run, shipping/restore leg: the sequence number is
      the last tie-break after start, policy and leg; shipping starts in
      the queue phase, so no such tie arises.
    - Row 14 ledger entries' order: no amount or refusal depends on it.
  - Bench (busy machine, κ = 3): branch 497–522, `main` 498–526
    ns/tick in the same interleaved runs; not the chunk's; the gate
    measures on an idle machine.
  - Figures (builder, the paused senior, the resuming builder): 4 agents, 186 tool calls, 14.4M tokens in / 119k out, max context 153k, $4.13 at API prices
- **Wave gate** (2026-12-16 09:20, idle machine, the M0 machine): `make
  lint` 0; `make quality` 0 ("no figure is worse"); `make test-race` 0;
  `make generate` + `git diff --exit-code` clean; M2 `make check-reports`
  identical (8 scenarios); `doc-ids lint spec` 0/0; `doc-get lint plan`
  27 chunks, 0 unresolved. M1, one run (within 5 %, so no best of
  three): first-server 360.5 ns/tick (+4.8 % on M0), v03-reference
  1113.1 (+4.9 %), v04-reference 1103.8 (+2.5 %), api-gateway 1704.7
  (+4.0 %), caps 77907.4 (+4.8 %); Go benchmarks BenchmarkTick 357.8
  (+3.2 %), V05Reference 1628 (−2.3 %), Caps 75690 (+2.1 %). The wave
  changed no engine code: the margin is the machine's run-to-run noise
  (M0's own three runs spread 343.9–359.5 on first-server). M3: 13
  exception lines, each at its ceiling (no ceiling to lower): `sim`
  `Game` 485 methods / 25 fields, `siteHardware` 132, `market` 118,
  `hardwareState` 27 fields, `restoreState` 24; outside v0.5.2: `live`
  `Game` 45 / 23, `scenario` `decoder` 46, `semantics` 67, `session`
  `Session` 57, `validate` `Run` 32, `view` `Document` 35. The list's
  cut numbers for `siteHardware` (4) and `market` (5) cross MS §14.3's
  (4 market, 5 site): sent to the architect.
- **Wave sync** (documentalist, 1d7cc225; `atd lint` passes; no LLM
  command): `specification_package_dependencies` and
  `specification_determinism_rules_test` revised per chunk 2's
  Revisions; `specification_quality_shared_lists` completed with
  chunk 1's formats (stays DRAFT: its promotion is the owner's call;
  a malformed `tags:` line fixed). Every `@test-link` of the three
  order-test files resolves. Drift: none (the atoms state the orders
  coarsely; D600's accidental orders contradict none; 9b's split is
  stated by no atom). Carried to the next chunk that edits
  `internal/deps_test.go`: its comment above `allowed` (line 21) still
  says "the model packages know only rng, detmath and money", false
  against the table and the atom.
