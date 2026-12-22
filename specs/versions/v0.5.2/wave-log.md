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

| Wave 1 results (D599), 2026-12-16 | Figure |
|---|---|
| Subsystems done as packages | 0 (none marked done in `owners.txt`) |
| `Game`'s methods | 485, ceiling 485 (D595) |
| Cycles among subsystems | between packages 0 (none yet); inside `sim` 1 (site, durability, traffic, market, the joins), 8 groups as placed (architect, carried from the map; the wave moved no function) |
| Types over the limit | 13 exception lines, each at its ceiling: 6 in `sim`, 7 outside v0.5.2 |
| Bench vs M0 | all within 5 %, one run: worst v03-reference +4.9 %, first-server +4.8 % (no engine code changed: noise) |

> **Summary for the owner (stopped, 2026-12-16 morning).**
> **Merged into the wave branch** `v0.5.2-w1` (not into `main`): all five
> chunks. Chunk 1 is the per-type limits and the ownership check.
> Chunk 2 is the nested-package direction and determinism guards.
> Chunks 3, 4 and 5 are the order tests: 3 under D592, 4 with every
> order pinned or proven, 5 narrowed by D600. **Gate green:** lint,
> quality, race, generate, reports identical, M1 within 5 %, sync
> done (1d7cc225).
> Nothing merged into `main`, nothing pushed.
> **Where I stopped:** before the merge into `main`. **Why:** the
> architect's verdict is **DRIFT** (your standing order). The wave's own
> code follows the design; the drift is in later chunks' assumptions.
> No fix chunk is needed, only plan lines and your rulings.
> **What I need from you:**
> 1. **Chunk 8 and the cost of "split"** (architect finding 1).
>    `owners.txt` has no `files` records, so marking an owner split
>    makes every coordinator touch a violation. `boxes` split alone gives
>    303 violations across 142 functions; chunk 8's scope covers none of
>    them. The architect proposes: chunk 8 marks only `boxlife` split,
>    and `boxes` is held at chunk 11, where the package boundary holds it
>    anyway. Each chunk that marks an owner adds its `files` records.
>    Otherwise chunk 8's scope and size grow.
> 2. **Chunk 9 and `dataState`** (finding 2). `dataState` carries
>    durability's `losses`, `rpoFailed` and `rtoFailed`
>    (disk.go:62-72), so chunk 9's "no function outside disks touches
>    its fields" cannot hold. Proposed: chunk 9's scope moves those
>    fields to durability's loss state, indexed by data. `writeRef`
>    goes to disks or traffic: chunk 14 or 16 decides.
> 3. **Only `sim` may import its nested packages** (finding 4), which
>    is consistent with MS §10.3 and §13.4. Chunk 7 must then keep
>    `Notice`, `NoticeKind`, `Severity`, `Field` and the kinds
>    reachable in `sim` (aliases), because `session` names them. The
>    same holds at chunks 12, 13, 20, 22 and 24, and chunk 24's
>    `monitoring.Source` names only leaf and model types. The architect
>    recommends keeping `sim` the only way in; opening nested packages
>    to `view` or `session` would change the engine's public surface,
>    which is your call.
> 4. **O93**: does D600 reach chunk 4? If not, are chunk 4's four
>    commute proofs (7.1, 7.2, 8.3, 8.4) met? Both sides write
>    `disk.stored`, but each rebuilds it whole, with no reader between.
> 5. **O92** (spec-writer's): may a cut change an order an order test
>    pins? spec-writer recommends no.
> 6. Smaller, to clear with the plan revision, no ruling needed unless
>    you differ:
>    - The exceptions list's cut numbers: `siteHardware` is cut 5, not 4;
>      `market` is cut 4, not 5; `hardwareState` is cut 5, not 1. A text
>      fix.
>    - The ownership table's gaps for chunks 7 and 18: a `notice`
>      owner; `clock` as an owner or a stateless leaf; durability split
>      into MS §13.2's nine owners.
>    - The nested packages' imports outside `sim` are narrower than
>      MS §5.2: `scenario`, `flow`, `ledger`, `rng`, widened by each
>      creating chunk.
>    - The stale comment in `deps_test.go`.
>    - Promoting `specification_quality_shared_lists` from DRAFT.
> **Next:** once you rule on 1–3, spec-writer revises the plan on the
> wave branch, and I merge wave 1 into `main` on your word or when the
> architect says ON COURSE. Wave 2 (chunks 6, 7, 8) follows in a fresh
> session; this driver's context is near 220k.
> **Branches left:** `v0.5.2-w1` (worktree
> `/home/bastien/work/arch_gm-wt/v0.5.2-w1`); merged chunk branches
> `v0.5.2-c1-type-checks`, `-c2-nested-guards`, `-c3-order-hardware`,
> `-c4-order-durability`, `-c4-order-durability-2`, `-c5-order-flow`
> (worktrees removed). **Wave cost:** 16 agents, 653 tool calls, 59.1M
> tokens in / 473k out, max context 220k (the driver), $23.57 at API
> prices.

> *(Superseded summary of 2026-12-15 night: stopped after chunk 3 on its Done when; ruled by D592–D595.)*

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
- **Structural review: DRIFT** (architect; 26954328 corrects
  `specs/architecture.md` §2: the guard refuses `internal/sim/...` to
  every package but `sim` and those under it, `view`, `session`,
  `avail`, `validate`, `cli` included). The wave's code follows the
  design (`deps_test.go` matches MS §5.3 exactly). Findings, each in
  the summary above: (1) the cost of "split" without `files` records,
  measured per owner: boxes 303, boxlife 45, disks 165, clock 22, books
  65, site 359, market 134, traffic 142, workloads 72, monitoring 70,
  durability 1115 violations; chunk 8 marks only `boxlife` (proposed);
  (2) `dataState`'s losses fields are durability's (chunk 9); (3)
  table gaps for chunks 7, 18; (4) only `sim` imports its nested
  packages: aliases at chunks 7, 12, 13, 20, 22, 24; (5) the nested
  packages' imports outside `sim` narrower than MS §5.2 (`scenario`,
  `flow`, `ledger`, `rng`), widened by each creating chunk, nothing
  breaks; (6) the exceptions list's cut numbers (`siteHardware` 5,
  `market` 4, `hardwareState` 5). The cycles figure and how to count it
  at later gates: assign by the table's `type`/`files` records, else by
  the map's hand assignment; an upward interface is an edge to its
  declaring package; re-measure at the waves of chunks 8, 10, 13, 17,
  19, 22, else carry; expected 1 until chunk 13, then traffic, market
  and durability, 0 at chunk 17. A tool reporting owner-to-owner edges
  in `tools/quality/ownership` would make it reproducible (a plan line,
  not urgent). The architect's probe lives only in a scratch copy.
- **Stopped for the owner** (standing order: DRIFT). Not merged.
- **Wave figures** (`agent-stats wave 1 --md`; the driver's context
  220k, the largest, the session spanning the night's stop and the
  morning's rulings):

#### v0.5.2 wave 1

- Time: 2026-12-15 22:46 → 2026-12-16 09:38 (10h51)
- Agents: 16 · tool calls: 653 · model turns: 661
- Tokens in: 59.1M (fresh 1k, cache write 1.7M, cache read 57.3M) · out: 473k
- Max context: 220k (driver (top level): driver session 1d211aa6)
- Cost: $23.57 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)

#### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| chunk-builder | 6 | 303 | 23.4M | 227k | $6.23 | 26% | 153k |
| senior-executor | 3 | 142 | 12.4M | 89k | $5.81 | 25% | 161k |
| driver (top level) | 1 | 63 | 13.5M | 60k | $5.80 | 25% | 220k |
| spec-writer | 3 | 76 | 4.9M | 53k | $3.23 | 14% | 116k |
| architect | 1 | 48 | 3.9M | 34k | $2.03 | 9% | 121k |
| documentalist | 2 | 21 | 909k | 11k | $0.47 | 2% | 60k |

#### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | 1 | 39 | 2.4M | 37k | $0.82 | 3% | 87k |
| 2 | 1 | 14 | 465k | 15k | $0.29 | 1% | 43k |
| 3 | 2 | 88 | 5.9M | 52k | $2.43 | 10% | 104k |
| 4 | 2 | 135 | 13.6M | 101k | $5.01 | 21% | 161k |
| 5 | 4 | 186 | 14.4M | 119k | $4.13 | 18% | 153k |
| outside chunks |  |  |  |  | $10.89 | 46% |  |

#### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 18 | 3% |  | 16k |
| doc-get | 15 | 2% |  | 43k |
| plan | 65 | 10% | 20 | 178k |
| spec | 58 | 9% | 6 | 132k |
| intent | 5 | 1% |  | 6k |
| other docs | 32 | 5% | 3 | 241k |
| source | 14 | 2% | 10 | 23k |
| git | 67 | 10% |  | 129k |
| shell other | 357 | 55% | 82 | 706k |
| skills | 1 | 0% |  | 30 |
| other files | 2 | 0% | 1 | 10k |
| other tools | 19 | 3% |  | 1k |

#### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| driver (top level) | driver session 1d211aa6 | 63 | 220k | $5.80 |
| senior-executor | v0.5.2 chunk 4 remaining pairs | 74 | 161k | $3.50 |
| chunk-builder | v0.5.2 chunk 5 build | 77 | 153k | $1.72 |
| chunk-builder | v0.5.2 chunk 4 build | 61 | 133k | $1.50 |
| architect | v0.5.2 wave 1 structural review | 48 | 121k | $2.03 |
- **The owner on the DRIFT** (2026-12-16): "ok agreed with the
  architect": the architect's six findings and proposals are ruled as
  proposed (chunk 8 marks only `boxlife` split, `boxes` held at chunk
  11, `files` records with each split; chunk 9 moves `dataState`'s loss
  fields to durability; only `sim` imports its nested packages, aliases
  at chunks 7, 12, 13, 20, 22, 24; the table gaps; the nested packages'
  imports widened by their creating chunks, `rng` allowed at 12 and 22;
  the exceptions list's cut numbers). Sent to spec-writer. Still open:
  O93, O92.
- **Plan v8** (spec-writer, b940379a; spec D601, the owner's acceptance
  of the architect's findings). Read first: only `sim` imports its
  nested packages, aliases for what `view`, `session`, `avail`,
  `validate` name. Deltas: `files` records with each split/done mark (a
  free function in another owner's file moves to its own; an unclear
  owner is a stop); each creating chunk widens its `deps_test.go` entry
  (`scenario`, `flow`, `ledger`, `customers`; `rng` only at 12, 22); the
  cycles row's counting method. Chunks 7 (`notice` and `clock` owners,
  done; the `deps_test.go` comment), 8 (only `boxlife` split), 9
  (`dataState`'s loss fields to durability, save bytes kept), 11–14,
  16 (`writeRef` to traffic), 17–24 revised. The exceptions list's cut
  numbers corrected (text only; `go test ./tools/quality/...` passes).
  `chunk-cost plan`: no new flag; wave 2's lane 7 → 8 peaks at 290k.
  spec-writer's own calls, cheap to reverse: `clock` an owner, not a
  stateless leaf; `writeRef` to traffic at chunk 16. The architect's
  edge-counting tool not planned (the cycles stay a hand count).
  Open for the owner: O93 (blocks the merge: chunk 4's Done when), O92,
  the DRAFT atom's promotion.
- **The owner's rulings, 2026-12-16:** O93 (a): D600 reaches chunk 4
  (spec D602); O92 (b): a changed order test stays a stop (D603);
  promote the DRAFT atom. Plan v9 (spec-writer, b5ab2f50). Chunk 4's
  Done when met: 7.1, 7.2, 8.3, 8.4 listed as accidental under D602.
  documentalist: `specification_quality_shared_lists` DRAFT → REVIEW
  (a160cd98, no drift; STABLE needs the owner's sign-off and a Contract
  MINOR bump, put to the owner), its `tags:` line fixed (93c7673c).
  `doc-ids compare main v0.5.2-w1`: 0 collisions. Nothing open blocks
  the merge; it waits on the owner's word.

## Wave 2 — chunks 6, 7, 8 (started 2026-12-16)

- **Branch:** `v0.5.2-w2` from `main` f0a423ff, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w2`. κ = 2 (the owner,
  2026-12-16): chunk 6 beside the chain 7 → 8.
- **Preflight** (documentalist, cace7e03): 6 PROCEED, 7 PROCEED, 8
  PROCEED; no owner decision needed. Captures (DRAFT, ARCHITECTURE):
  `specification_sim_codec` (the 7 → 8 edge; encoding rules and the
  decoder's failures, the Go names recorded when chunk 7 builds),
  `specification_sim_notice_outbox`, `specification_sim_clock` (7);
  `specification_sim_boxlife`, `specification_sim_boxes_state_route`
  (8). For the wave sync: the Revisions of `module_simulation` and
  `module_internal_packages`; the tech-interface lines of
  `specification_sim_recovery_record` and `specification_sim_restore`;
  the exported names in the three chunk 7 captures;
  `specification_sim_clock`'s second parent `rule_real_utc_calendar`.
  Promoting the five captures to REVIEW is the owner's call.
- **Plan v10** (spec-writer, 5efc9ad0): the preflight's Atoms lines
  (chunk 8 named `specification_sim_box_order`, the flow's layout
  order; moved to chunk 6; chunks 7 and 8 name their captures).
- **Chunk 7 merged** (chunk-builder; 88597ae7, merge 6d370792). Done
  when met: the three packages import nothing above them (`codec` and
  `notice` the standard library, `clock` `calendar`); `notice` and
  `clock` owners done with their `files` records; `codec` not in the
  table; `session` unchanged, `sim` keeping the notice names and
  `MaxTicks` (aliases, constants declared again). Pure move, no
  re-record; `sim/codec`'s deps entry narrowed to `{}`. `codec`'s
  names: `Encoder` (`Int`, `Float`, `Byte`, `Bool`, `String`, `Raw`,
  `Reset`, `Bytes`), `NewDecoder`/`Decoder` (`Int`, `Float`, `Byte`,
  `Bool`, `String`, `Enum`, `Count`, `Magic`, `Done`, `Fail`, `Err`,
  `Left`), `ErrDecode`; `sim` aliases `encoder`, `decoder`,
  `errDecode`. For the wave gate: the chunk's bench read first-server
  ~7 % over M0 (368–371 ns/tick), interleaved 5–8 % over the w2 head,
  on a loaded machine (chunk 6's probe benching at the same time);
  `BenchmarkTick` at parity. M1 on an idle machine decides.
  Figures: 1 agents, 62 tool calls, 5.0M tokens in / 34k out, max
  context 109k, $1.10 at API prices.
- **Chunk 8 built, stopped before merge** (senior-executor; e9d87fc9 on
  `v0.5.2-c8-boxlife`, worktree kept). Every chunk check passes; no
  golden, report or order test moved; save bytes unchanged. The stop:
  MS §6.2 / design §3.2 allow a completion only from restarting or
  resizing, but auto-recovery (`content/crash.go`) completes a down box
  (`req_box_states`, STABLE); the guard allows down too. Also:
  `boxlife`'s field sits in the embedded `durability` struct, keeping
  `Game` at 25 fields (its ceiling). `Game`'s method ceiling lowered
  485 → 474. Cycle site → `hwPorts` → `boxlife` → site: existing, for
  chunk 10. Bench (loaded machine, chunk 6 probing): chunk 8 at parity
  with the w2 head, both ~12 % over M0; M1 on an idle machine decides.
- **The owner's rulings, 2026-12-16:** the completion row becomes
  "down (auto-recovery), restarting, resizing, when due" (fix the
  spec); `boxlife` stays in the embedded `durability` struct (no G8
  raise). Sent to spec-writer.
- **D604, D605** (spec-writer, e281efdb; plan v11): MS §6.2 and design
  §3.2's completion row corrected; chunks 8 and 13 name the field's
  place. **Chunk 8 merged** by the driver (f948918d). For the wave
  sync, added: `specification_sim_boxlife`'s completion rule to D604's
  wording, and the names chunk 8 ended with (`boxlife`: `change`,
  `complete`, `startRecovery`, `endRecovery`, `endDataRestore`; the
  questions `runs`, `serves`, `flowServes`, `reachedByCallers`,
  `regionBlocks`, `hasPower`, `encrypted`; `fleet.setState` the one
  state route). Figures (with the ruling's spec-writer): 2 agents, 87
  tool calls, 11.3M tokens in / 86k out, max context 199k, $5.21 at API
  prices.
- **Chunk 6 merged** (senior-executor; 02ce99ca, merge 17289c76),
  report [probe-flow.md](probe-flow.md). The probe ran against w2 at
  2f5bcfdb. Variant D-b (the transfers' trees in durability's
  visiting order): goldens, sweep, the 8 reports, allocations and
  state hashes identical; only the per-type check failed, `Game` at
  489–490 methods from the probe's own functions on `Game` (the cut
  puts them on `traffic` and durability). Variant D-a (add order): a
  2-ulp memory-share sum on `db-auth-1`, and a save's reload sorts the
  transfers, so resume would differ (MS §4 item 2): not allowed, and no
  existing test catches it. Bench (loaded, control run alongside):
  first-server +0.3 %, api-gateway +4.3 % (real, ~0.7 % headroom left),
  others within 3.3 %. **G4 cleared by the driver** (2026-12-16): D-b
  all identical; chunk 14 holds to D-b. The probe's 8 risks for chunk
  14 (the order inside a group, a test pinning it, a double removal
  failing loud, a push's copy on an inactive segment, the nine `out`
  readers, one description per transfer, the removed push's slots, the
  cost headroom) sent to spec-writer for chunk 14's text.
  Figures: 1 agents, 105 tool calls, 13.8M tokens in / 73k out, max
  context 192k, $6.01 at API prices.
- **G5, cut 0** (chunks 1–7): each guard shown to fail on a planted
  fault and each order test on its reversal (wave 1); the probe
  reported (chunk 6). Met; confirmed at this wave's gate.
- **Plan v12** (spec-writer, 3a973fa1; spec D606, a precision implied by
  MS §4 item 2: inside a group, trees keep their source's order, the
  transfers durability's visiting order; MS §7.2 and design §4.2 gain a
  sentence each). Chunk 14: the probe's findings (a double removal fails
  loud, a push's copy sets no box field, the `out` readers through the
  handles, no slot reuse), the cost remedies, the bench as its point.
  Chunk 16: the visiting order, one description per transfer, the D-a
  fixture as a save-and-resume test shown to fail on the add order,
  `TestOrderEgressBeforeFinish` through a describing surface (else G7).
  `chunk-cost plan`: 14 at 215k, 16 at 194k, both `listed>8`.

### Wave 2 gate (2026-12-16)

| Wave 2 results (D599), 2026-12-16 | Wave 2 | Wave 1 |
|---|---|---|
| Subsystems done as packages | 2 (`notice`, `clock`; `codec` holds no state, no owner); `boxlife` split | 0 |
| `Game`'s methods | 474, ceiling 474 (lowered by chunk 8) | 485, ceiling 485 |
| Cycles among subsystems | between packages 0; inside `sim` 1, 9 groups as placed (the map's 8 plus `boxlife`, in it through site → `hwPorts` → `boxlife` → site, for chunk 10); joins on `Game` 11 → 7 (architect, re-measured: chunk 8's wave) | 0; 1, 8 groups |
| Types over the limit | 13 exception lines, each at its ceiling: 6 in `sim`, 7 outside v0.5.2 | 13 |
| Bench vs M0 | scenarios all within 5 %, one run: worst v03-reference +2.9 %, first-server +0.6 %, api-gateway +1.0 %, v04-reference +1.3 %, caps +0.1 %. Go benchmarks: `BenchmarkTick` +6.6 %, `BenchmarkTickHardware` +6.0 % over M0 (best of three), the rest within 3 % | worst +4.9 % |

- **Checks** (wave worktree at fc080a20; machine AMD Ryzen 5 PRO 8640HS,
  12 threads, host, go1.27.5, `GOAMD64=v1`): `make lint`, `make quality`
  (no figure worse than the baseline), `make test-race`, `make generate`
  with no diff, `make check-reports` (M2: the 8 reports identical, no
  re-record this wave), `doc-ids lint spec`: all pass. M3: no exception
  line changed but `Game`'s method ceiling 485 → 474.
- **M1 in detail** (12:22 UTC, load ~1.5): first-server 345.8,
  v03-reference 1091.2, v04-reference 1090.7, api-gateway 1656.0, caps
  74434.8 ns/tick. The Go benchmarks' first run read 6–9 % high with
  spec-writer active; rerun best of three at load ~1.0: `BenchmarkTick`
  369.6 (M0 346.8), `Hardware` 371.7 (350.8), `SixBoxes` 1606 (1592),
  `V03Reference` 1077 (1057), `V04Reference` 1093 (1079),
  `V05Reference` 1713 (1667), `Caps` 75864 (74134). Interleaved with
  `main` (f0a423ff), same machine: `BenchmarkTick` main 352–366, w2
  368–380; `Hardware` main 357–364, w2 372–382: a real ~4–5 % on the
  small-tick Go benchmarks, not seen in the scenarios' means. Chunk 7
  (inlining moved into the leaf packages) and chunk 8 (at parity with
  its base) point at chunk 7. M1 gates on the scenarios: met. Put to the
  owner in the report.
- **G5, cut 0:** confirmed (above).
- **Architect** (ON COURSE; architecture.md corrected, 0896c577): two
  findings for later chunks. (1) `Game` at its 25-field ceiling: at
  chunk 13 `boxlife`'s field leaving `durability` (D605) makes 26, 27
  if `disk` leaves too: a foreseeable G8 for the owner, put now. (2) The
  helpers' places (`seconds`, `boxStateCode` and its inverse,
  `recoveryKind`) and chunk 10's `recovery.go`: plan v13 (spec-writer,
  e9230384; chunks 10–13). Note: `hasImage` could become a question to
  `boxes` at chunk 13, kept a note (the design doesn't yet allow it).
- **Wave sync** (documentalist, d345bfba): `module_simulation`,
  `module_internal_packages` (chunk 7's Revisions);
  `specification_sim_recovery_record`, `specification_sim_restore`
  (records in `boxlife.go`); the three chunk 7 captures' names, checked
  against the code; `specification_sim_clock`'s second parent;
  `specification_sim_boxlife` to D604, its names, D605's placement;
  `specification_sim_boxes_state_route` naming `fleet.setState`. Six
  `@test-link` tags on `boxlife_test.go`. No drift. D606 needs no
  intent line now (chunks 14 and 16's captures carry it). `atd check`:
  `specification_sim_boxes_state_route` NO_TESTS (enforced once `boxes`
  is split, chunk 11). One `module_internal_packages` line edited by
  `sed -i` after `atd update` (only that line changed). Stale wording in
  `specification_sim_recovery_record` (`hardware.go`'s `runs`): for
  chunk 13's sync. No dependency changed: no security-advisor check.
- **`doc-ids compare main v0.5.2-w2`:** 0 collisions.
- **Report to the owner** (2026-12-16): all three chunks merged; gate
  green; ON COURSE. For the owner: the merge into `main` (G3); the Go
  tick benchmarks' ~4–5 % over `main` (scenarios within 5 %); the G8
  foreseen at chunk 13 (`Game` 26–27 fields); promoting four captures to
  REVIEW (`specification_sim_codec`, `_notice_outbox`, `_clock`,
  `_boxlife`; `_boxes_state_route` held at DRAFT until `boxes` splits).

#### Wave 2 figures (`agent-stats wave 2 --md`)

### v0.5.2 wave 2

- Time: 2026-12-16 11:14 → 2026-12-16 13:29 (2h15)
- Agents: 11 · tool calls: 432 · model turns: 425
- Tokens in: 45.4M (fresh 858, cache write 1.4M, cache read 44.0M) · out: 315k
- Max context: 199k (senior-executor: v0.5.2 chunk 8 build)
- Cost: $20.24 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 730fb42d

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| senior-executor | 2 | 181 | 24.6M | 153k | $10.68 | 53% | 199k |
| driver (top level) | 1 | 45 | 5.8M | 41k | $3.06 | 15% | 161k |
| architect | 1 | 46 | 4.7M | 35k | $2.30 | 11% | 149k |
| spec-writer | 4 | 48 | 2.5M | 26k | $2.16 | 11% | 72k |
| chunk-builder | 1 | 62 | 5.0M | 34k | $1.10 | 5% | 109k |
| documentalist | 2 | 50 | 2.9M | 26k | $0.94 | 5% | 84k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 6 | 1 | 105 | 13.8M | 73k | $6.01 | 30% | 192k |
| 7 | 1 | 62 | 5.0M | 34k | $1.10 | 5% | 109k |
| 8 | 2 | 87 | 11.3M | 86k | $5.21 | 26% | 199k |
| outside chunks |  |  |  |  | $7.92 | 39% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 10 | 2% |  | 11k |
| doc-get | 8 | 2% |  | 37k |
| plan | 49 | 11% | 9 | 180k |
| spec | 43 | 10% | 2 | 178k |
| intent | 21 | 5% | 6 | 71k |
| other docs | 6 | 1% |  | 16k |
| source | 1 | 0% | 1 | 31 |
| git | 32 | 7% |  | 103k |
| shell other | 240 | 56% | 33 | 504k |
| skills | 5 | 1% |  | 170 |
| other files | 5 | 1% | 4 | 710 |
| other tools | 12 | 3% |  | 2k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| senior-executor | v0.5.2 chunk 8 build | 76 | 199k | $4.66 |
| senior-executor | v0.5.2 chunk 6 build | 105 | 192k | $6.01 |
| driver (top level) | driver session 24a36e33 | 45 | 161k | $3.06 |
| architect | v0.5.2 wave 2 structural review | 46 | 149k | $2.30 |
| chunk-builder | v0.5.2 chunk 7 build | 62 | 109k | $1.10 |

- **The owner's answers, 2026-12-16:** the Go benchmarks accepted and
  watched (spec D607: M1 gates on the scenarios; every gate records the
  Go benchmarks best of three against M0 and the last gate); the moved
  subsystems' fields kept grouped in one embedded struct, `Game` never
  over 25 fields, no G8 raise (spec D608; chunks 13, 20, 27 revised,
  chunk 20's line spec-writer's reading). Plan v14 (spec-writer,
  595017bc). Four captures promoted to REVIEW (documentalist, ea3f2cbf);
  `specification_sim_boxes_state_route` DRAFT until chunk 11. Merge into
  `main` on the owner's word; no push.
- **For the next driver:** wave 3 is chunks 9, 10 (9 before 10). Open
  gates: G3 (standing), G5 (cut 1 ends at chunk 13), G6, G7, G8, G9. No
  branch left but `main`. Baseline for wave 3's Go benchmarks: this
  gate's best of three (above). Chunk 10 breaks the site → `hwPorts` →
  `boxlife` link; its Changes now include `recovery.go` (plan v13).

## Wave 3 — chunks 9, 10 (started 2026-12-16)

- **Branch:** `v0.5.2-w3` from `main` 40c34c6a, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w3`. κ = 1 (default; the owner
  set none for this wave): 9 then 10, a chain.
- **Preflight** (documentalist, 8bafe50d): 9 PROCEED, 10 PROCEED; no
  owner decision needed. Captures (DRAFT, ARCHITECTURE):
  `specification_sim_disks` (the 9 → 10 edge: `resetStored`,
  `addStored`, `keepIO`, `dropIO`, `resetWrites`, `appendWrite`,
  `addWrites`, `growData`, `closeStorageDay`),
  `specification_sim_disk_holder` (declared at chunk 18) (9);
  `specification_sim_site_facts`, `specification_sim_fact_routing`,
  `specification_sim_fact_hand_on` (10). For the wave sync:
  `module_simulation` (file list: `facts.go`, `disk.go`, the disks
  owner; `hwPorts` gone), `specification_sim_losses` (loss state in
  durability), `specification_state_data_section` and
  `specification_state_io_backlog_section` (`disk.go` pointers),
  `specification_sim_boxlife` (`disks` a type),
  `specification_sim_recovery_record` (`settleBox`, `runs`,
  `hardware.go` pointers); the five captures' interface lines against
  the final code. Promoting them to REVIEW is the owner's call.
- **Plan v15** (spec-writer, 9f8a2b5a): the preflight's Atoms lines
  (chunks 9, 10); chunk 9's Changes gains `boxlife.go`, `calls.go`,
  `continuous.go`, `estimate.go`, `durability_view.go`, `boxes.go` and
  three test files (direct field accesses); the 9 → 10 interface named
  as the capture names it. `chunk-cost plan`: 9 at ~225k, 10 at ~215k,
  no split.
- **Chunk 9 merged** (chunk-builder; 6f1f8001, merge d0664ad9). Done
  when met: `disks` marked split (`files disks internal/sim/disk.go`),
  the ownership check passing; the loss records off `dataState`, now
  `dataLoss` in `durabilityState.loss`, save bytes unchanged; every
  chunk check passes, no golden, report or order test moved. `disks`
  is the field `disk` inside the embedded `durability` struct (D608, no
  `Game` field); it is handed `*fleet` and `*siteHardware` at build and
  calls them downward; `boxlife` calls `disks.dropIO`, nothing calls
  back. `Game`'s method ceiling 474 → 466. For the wave sync
  (`specification_sim_disks`): a tenth command `setDataGB`;
  `addWrites(outs)`, `closeStorageDay(t, start)`. Free functions moved
  without body change to their owners' files: `fleet.go` (not on the
  Changes line), `boxes.go`, `segments.go`, `durability_view.go`, and
  `arrayRates`/`arrayCapacityGB` as free functions in `rebuild.go`
  (`siteHardware` at its 132-method ceiling, `hardware.go` over 600
  lines). For the wave gate: `quality-chunk` listed two complexity
  entries in `observables.go` (`buildObservables`, `value`), a file the
  chunk did not touch, not worse than the baseline; the Go benchmarks.
  Bench first-server 344.1 ns/tick vs M0 343.9.
  Figures: 1 agents, 66 tool calls, 5.3M tokens in / 41k out, max
  context 117k, $1.21 at API prices.
- **Chunk 10 merged** (senior-executor; b2c5fe3c, merge 817c1208). Done
  when met: `hwPorts`, `settleBox`, `entryFor` gone (grep); the site
  hardware appends facts to a reused slice and calls nothing above it
  but `Reacher` (MS §5.4's one read, answered by `boxlife.PlayerReaches`,
  handed per call); `routeFact(f fact) route` in `facts.go` reads a
  fixed table only; the hand-on rule pinned by
  `TestOrderOfAHardwareChange` (shown to fail with returned facts
  deferred; `@test-link` added); the allocation tests at 0; the order
  tests unchanged. No golden, report or generated file moved.
  `quality-chunk`: no figure worse (Go file-lines excess 6140 → 6100,
  `hardware.go` 777 → 747). `Game`'s method ceiling 466 → 463;
  `siteHardware` held at 132 by merging four methods. Bench on a loaded
  machine, interleaved with the w3 base: 491.6 vs 492.4 ns/tick
  (parity); M1 at the gate.
  **Deviations, for the architect and the sync:** (1) "the entry an
  action resolves to" has no fact kind: the arrival fact carries the
  waiting actions, the coordinator's `applyOnArrival` applies each; a
  delivery installing a line calls the site's `installPart` (a part on
  a site changes no box): 7 recorded kinds plus 2 that `boxlife`
  returns, against the capture's 8. (2) The coordinator's rows: a
  failure record to the validator's reads (`Game.recordFailure`), the
  arrival to the action application. (3) Replans exactly where today's
  plans were; one bug-path difference: an unreachable console is
  checked before the site is called, skipping `rebuildArray`'s
  work-in-progress panic. (4) Also changed `known.go`, `observables.go`,
  `durability_view.go`, `state.go` and nine test files (call sites to
  new signatures, same commit since the old ones no longer compile);
  new `facts_test.go`. (5) architecture.md §3.1 and §3.3 too.
  Dependencies: `boxlife` → site (`awaitBoot`, `playerReaches`); site →
  `Reacher` (declared by site); the coordinator → `boxlife`, durability,
  site, validator reads. The site → `boxlife` → site cycle broken.
  Risk named: receivers run after the whole command; the one late read
  (`markReach` in `failRecovery`) is recomputed by the replan after.
  For the sync: `module_simulation`'s "ports hwPorts";
  `specification_sim_recovery_record`'s `settleBox` (now `boxlife.settle`
  and `Game.settleRestoring`); `specification_sim_site_facts`' eighth kind.
  Figures: 1 agents, 100 tool calls, 17.1M tokens in / 101k out, max
  context 248k, $6.62 at API prices.

### Wave 3 gate (2026-12-16)

| Wave 3 results (D599), 2026-12-16 | Wave 3 | Wave 2 |
|---|---|---|
| Subsystems done as packages | 2 (`notice`, `clock`); split: `boxlife`, `disks` | 2; split: `boxlife` |
| `Game`'s methods | 463, ceiling 463 (lowered by chunks 9, 10) | 474, ceiling 474 |
| Cycles among subsystems | between packages 0; inside `sim` 1, 3 groups (`traffic`, `market`, durability), the site → `hwPorts` → `boxlife` → site link gone (architect, re-measured: chunk 10's wave; the same method on 40c34c6a gives wave 2's 9) | 0; 1, 9 groups |
| Types over the limit | 13 exception lines, each at its ceiling: 6 in `sim` (`Game` 463 methods, 25 fields; `siteHardware` 132; `market` 118; `hardwareState` 27 fields; `restoreState` 24 fields), 7 outside v0.5.2 | 13 |
| Bench vs M0 | scenarios, one run: worst api-gateway +3.2 %, first-server −3.2 %, v03-reference −1.1 %, v04-reference −0.7 %, caps +0.2 %. Go benchmarks best of three: all within 1.9 % of M0 (`BenchmarkTick` 344.1 vs 346.8, `Hardware` 350.5 vs 350.8, `V05Reference` 1698 vs 1667 the worst); against wave 2's gate every one at or below (`BenchmarkTick` −6.9 %, `Hardware` −5.7 %) | worst +2.9 %; `BenchmarkTick` +6.6 % |

- **Checks** (wave worktree at 2e3a9500; machine AMD Ryzen 5 PRO 8640HS,
  12 threads, host, go1.27.5, `GOAMD64=v1`): `make lint`, `make quality`
  (no figure worse than the baseline; the vitest teardown's happy-dom
  `AbortError` traces are noise, tests pass), `make test-race`, `make
  generate` with no diff, `make check-reports` (M2: the 8 reports
  identical, no re-record this wave), `doc-ids lint spec`: all pass. M3:
  no exception line added; `Game`'s method ceiling 474 → 463.
- **M1 in detail** (14:50–14:55 local, load 1.2–1.6, machine otherwise
  idle): first-server 332.8, v03-reference 1048.6, v04-reference
  1069.6, api-gateway 1691.6, caps 74515.0 ns/tick. Go benchmarks, best
  of three: `BenchmarkTick` 344.1, `V03Reference` 1063, `V04Reference`
  1083, `Hardware` 350.5, `HardwareLeftOut` 351.8, `SixBoxes` 1600,
  `Layers` 507.4, `LayersV03Reference` 1220, `LayersV04Reference` 1247,
  `V05Reference` 1698, `Caps` 74528, `CapsRestoring` 67021,
  `LayersV05Reference` 1834, `LayersCaps` 74603. Wave 2's ~4–5 % on
  the small-tick benchmarks is gone. M1 met.
- **G5:** cut 1 ends at chunk 13; nothing to confirm at this gate.
- **Architect** (ON COURSE; architecture.md §3 and §6 corrected,
  2262c16b). The cycle is already down to the three groups cuts B–D
  break (chunks 14–16), ahead of the plan. Findings: (1) chunk 10's
  missing "entry" fact is design §3.1's intent; MS §6.1's wording
  corrected. (2) Deviations 2–4 match MS §6.1; a nested `afterSite`
  mid-loop is safe only while the arrival fact is recorded last. (3)
  Chunk 12's Scope: `facts.go`'s split, `boxlife`'s two kinds, `OwnAction`,
  the site's exported reads. (4) `disks` as designed; chunks 14–16 find
  the commands they assume. None breaks a later chunk.
- **Plan v16** (spec-writer, 16ecd30a): D609 (MS §6.1 and design §3.1:
  no "entry" fact; `entryFor` gone; a correction in the owner's stead,
  no rule of the game changed); D610 (`boxlife.settle` returns its own
  result type, at chunk 12b); chunk 12's Scope (a)–(d), `site_joins.go`
  created; the `afterSite` note on chunks 12 and 23; chunks 11 and 13's
  Changes gain what chunks 9–10 moved; the cycles' Expected line "1
  (`traffic`, `market`, durability) from chunk 10, 0 from chunk 17".
  `chunk-cost plan`: 11 ~204k, 12 ~224k, 13 ~200k.
- **Wave sync** (documentalist, 47a014ae): `module_simulation` (STABLE;
  the pre-authorized file-list revision: `hwPorts` gone, `facts.go`,
  `disk.go`), `specification_sim_losses`, `_state_data_section`,
  `_state_io_backlog_section`, `_sim_boxlife` (also its received facts
  `settle`, `powerBack`, `reinstallEnded` and `PlayerReaches`, beyond the
  brief, from the code), `_sim_recovery_record`, `_site_reachability`;
  the four wave 3 captures against the code (`specification_sim_disks`'
  tenth command; `_site_facts` and `_fact_routing` to D609). Tags:
  `@spec-link` and `@test-link` for `specification_sim_disks`. No status
  moved, no drift, `atd check` passed (no NO_TESTS left).
  `specification_sim_boxlife` and `_sim_losses` flagged bloated (already
  so). No dependency changed: no security-advisor check.
- **`doc-ids compare main v0.5.2-w3`:** 0 collisions.

#### Wave 3 figures (`agent-stats wave 3 --md`)

### v0.5.2 wave 3

- Time: 2026-12-16 13:50 → 2026-12-16 15:08 (1h18)
- Agents: 8 · tool calls: 340 · model turns: 337
- Tokens in: 37.4M (fresh 680, cache write 931k, cache read 36.5M) · out: 251k
- Max context: 248k (senior-executor: Build chunk 10 (hardware facts))
- Cost: $15.23 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 24a36e33

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| senior-executor | 1 | 100 | 17.1M | 101k | $6.62 | 43% | 248k |
| architect | 1 | 60 | 6.0M | 30k | $2.51 | 17% | 147k |
| driver (top level) | 1 | 27 | 3.6M | 29k | $2.24 | 15% | 141k |
| spec-writer | 2 | 43 | 2.9M | 25k | $1.74 | 11% | 97k |
| chunk-builder | 1 | 66 | 5.3M | 41k | $1.21 | 8% | 117k |
| documentalist | 2 | 44 | 2.5M | 26k | $0.90 | 6% | 89k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 9 | 1 | 66 | 5.3M | 41k | $1.21 | 8% | 117k |
| 10 | 1 | 100 | 17.1M | 101k | $6.62 | 43% | 248k |
| outside chunks |  |  |  |  | $7.39 | 49% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 7 | 2% |  | 7k |
| doc-get | 4 | 1% |  | 35k |
| plan | 33 | 10% | 4 | 155k |
| spec | 29 | 9% | 3 | 86k |
| intent | 17 | 5% |  | 68k |
| other docs | 10 | 3% | 1 | 73k |
| source | 8 | 2% | 4 | 25k |
| git | 33 | 10% |  | 72k |
| shell other | 175 | 51% | 36 | 346k |
| skills | 5 | 1% |  | 170 |
| other files | 12 | 4% | 2 | 95k |
| other tools | 7 | 2% |  | 427 |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| senior-executor | Build chunk 10 (hardware facts) | 100 | 248k | $6.62 |
| architect | Wave 3 structural review | 60 | 147k | $2.51 |
| driver (top level) | driver session c5f0b598 | 27 | 141k | $2.24 |
| chunk-builder | Build chunk 9 (disks) | 66 | 117k | $1.21 |
| spec-writer | Plan v16: wave 3 review findings | 32 | 97k | $1.32 |

- **Report to the owner** (2026-12-16): both chunks merged; gate green;
  ON COURSE. For the owner: the merge into `main` (G3); D609 (an
  approved spec's wording corrected to the build) and D610 (review
  list); the sync's additions to `specification_sim_boxlife`; promoting
  the wave 3 captures to REVIEW (`specification_sim_disks`,
  `_site_facts`, `_fact_routing`, `_fact_hand_on`).
- **For the next driver:** wave 4 is chunks 11, 12 (11 before 12; 12
  carries D610 and the architect's Scope notes). Open gates: G3
  (standing), G5 (cut 1 ends at chunk 13), G6, G7, G8, G9. Branch left:
  `v0.5.2-w3` until it merges. Baseline for wave 4's Go benchmarks: this
  gate's best of three (above). No chunk over 350k (chunk 10 at 248k).

## Wave 4 — chunks 11, 12 (started 2026-12-16)

- **Branch:** `v0.5.2-w4` from `main` ba17708b, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w4`. κ = 1 (default; the owner
  set none for this wave): 11a, 11b, then 12a, 12b, a chain.
- **Preflight** (documentalist, a92b7314): 11 PROCEED, 12 PROCEED; no
  owner decision needed. Captures (DRAFT, ARCHITECTURE):
  `specification_sim_boxes_api`, `specification_sim_books_api` (the
  11 → 12 edge), `specification_sim_site_api` (12). `atd index` timed
  out (120 s): entries resolved by id and by reading. For the wave
  sync: `module_simulation`, `module_internal_packages` (both chunks),
  `specification_sim_site_facts`, `_fact_routing` (D610),
  `specification_sim_clock` (`seconds`).
- **Plan v17** (spec-writer, 5c7472dd): the preflight's Atoms lines
  (chunks 11, 12; `specification_package_dependencies` is STABLE, a
  change to it a stop); chunk 11's Changes gain `decode.go`,
  `state.go`, `restore_test.go`; waves table updated. `chunk-cost
  plan`: 11 ~208k, 12 ~224k, both with their a/b split.
- **Chunk 11a merged** (chunk-builder; 0a06a108, merge f8d6f251). Done
  when met: every test read of `fleet`'s or `books`' private state a
  read method, same expected values, no code moved; the forces routed
  through `internal/sim/forces_test.go` (six helpers, 38 call sites),
  left for 11b. Read methods: `fleet` `State`, `ID`, `IDs`, `Index`,
  `Size`, `SizeOf`, `BootTime`, `Own`, `Readings` (a copy), `BilledSize`,
  `BoxSpec`, `Count`, and new `Gen`, `Pending`, `Backlog`, `BoxMinute`;
  `books` `Ledger`, `NextBilling`, `NextBatch`, `DayCash`, `Expenses`
  (every line, not only the added ones), `Invoices`. 36 test files
  converted. Chunk checks pass (995 + 72 tests, reports identical,
  generate clean, quality-chunk no worse); `make bench` ran but its
  figures were not read: M1 at the gate. No new dependency.
  Open for 11b: how the forces reach the moved types' private state
  (`forceBoxState` keeps the generation; `SetState` bumps it) — sent
  to spec-writer.
  Figures: 1 agents, 35 tool calls, 2.4M tokens in / 24k out, max
  context 93k, $0.69 at API prices.
- **Plan v18** (spec-writer, 23b52d65): spec D611 (for the owner's end
  review): the forces become exported `Force…` assignments,
  `boxes/force.go` (`ForceState` keeping the generation, `ForcePending`,
  `ForceBacklog`, `ForceBilled`, `ForceReading`) and `books/force.go`
  (`ForceNextBilling`); `forces_test.go`'s helpers keep their names; a
  guard test fails on any `Force…` call outside a test file, so
  `SetState` stays the game's only state write. Chunk 11 lists 11a's
  read names; the sync revises the two captures and
  `specification_sim_boxes_state_route` (the test seam).
- **Chunk 11b merged** (chunk-builder; 3e3259ab, merge 253dc16d). Done
  when met: `deps_test.go` passes (`sim/boxes` gains `flow`, `scenario`;
  `sim/books` gains `scenario`; `specification_package_dependencies`
  untouched); `boxes` and `books` marked done with their `files`
  records; every chunk check passes (1070 tests, reports identical,
  generate clean, quality-chunk exit 0), no golden, report or generated
  file moved. `boxes.StateCode`/`DecodeState` replace the two inline
  decodes; D611's seam in place with `TestNoGameCodeCallsAForce`
  (shown to fail on a planted call). `Fleet` held at 40 methods
  (minute sums an embedded type in `boxes/minutes.go`; `IndexSizes`
  folded into `Build`; `readingsPerBox` free; `SensorCount`,
  `SizeCount` dropped). `buildSegments`/`buildJourneys` take a
  `boxIndex` lookup function in place of the `boxByID` map.
  Architecture.md §2, §3.1, §3.5. Dependencies: `sim` → `boxes`,
  `books`; `books` → `boxes`; no cycle.
  **For the gate:** (1) the quality baseline still keys
  `buildObservables` and `value` under `(*Game)` while the code has
  `(*monitoring)` (an earlier chunk's receiver rename), re-key at the
  gate; (2) the bench: the builder read first-server 409.8 vs the
  wave base 370.7 on a loaded machine; the driver's interleaved Go
  benchmarks (best of 3–4, an emulator running, load ~3.4):
  `BenchmarkTick` 428.0 vs 409.8 (+4.4 %), `TickHardware` 428.4 vs
  417.2 (+2.7 %), `TickV05Reference` 2003 vs 1954 (+2.5 %),
  `TickSixBoxes` 1843 vs 1828, `TickV03Reference` 1199 vs 1215. Under
  5 %, not a stop; M1 on an idle machine at the gate decides.
  Figures: 1 agents, 84 tool calls, 8.7M tokens in / 51k out, max
  context 151k, $1.73 at API prices.
- **Chunk 12's forces:** 12a routes the hardware's forces through
  helpers as 11a did; 12b gives them D611's seam (`site/force.go`,
  test files only, under the same guard). The driver's reading of D611
  for the same problem, not a new ruling; a force the seam cannot
  carry without changing what its test checks is a stop (G7).
- **Chunk 12a merged** (chunk-builder; a5aff3ef, merge 3b6632d0). Done
  when met: every test read of the hardware's private state a call, same
  expected values, no code moved; the forces routed through twenty
  helpers in `forces_test.go` (D611 as the driver applied it), no G7.
  **Deviation:** the reads sit on a separate type `siteReads`
  (`internal/sim/site_reads.go`, from `g.hardware.Reads()`), not on
  `siteHardware`: on it they took the type to 153 methods against its
  132 ceiling (G8 not asked); `outageRunning` moved to
  `hardwareState` to stay at 132. Private methods the tests call
  exported in place (`Place`, `GearPowered`, `Internal`, `Online`,
  `Project`, `NewPartID`, `FailPart`, `CutPower`, `PowerOff`,
  `PowerReturns`, `EncodeActionParams`). For 12b: `forceSitePower`
  and `forceRebuildWork` take private enum types; `EncodeActionParams`
  takes sim's private `*encoder`. Chunk checks pass; no dependency
  added.
  Figures: 1 agents, 46 tool calls, 3.5M tokens in / 35k out, max context 108k, $0.94 at API prices
- **The tick's cost after 11b** (found by the driver before 12b, not
  waiting for the gate): first-server `overall`, idle host, best of 3
  interleaved: main 337.4, after 11a 342.8, after 11b 381.7, after 12a
  371.1 ns/tick (M1's 5 % broken by 11b). Fixed on the wave branch by a
  senior-executor (be8de5a8): `Fleet.BoxSpec(i)` returned a 40-byte
  struct by value, copied twice per box in `flowPhase` (a
  store-forwarding stall); now `*registry.BoxSpec`. Also the per-box
  `SizeOf(Size(b))` map lookup main paid too: a new read
  `CurrentSize(i) *scenario.Size` (a box keeps its running size as a
  pointer, save bytes unchanged). `Readings(i)` now a view, not a copy
  (`Game.Readings` keeps the copy); `Reading(i,k)` removed, `Fleet`
  at 40. After: first-server 323.2 vs main 335.7 (−3.7 %);
  `BenchmarkTick` 349.1 vs 359.2; `V05Reference` 1649 vs 1749;
  `Caps` 76119 vs 77192. The driver's check: 318.3 vs 332.6. Every
  chunk check passes, reports identical, allocations 0. For the sync:
  `specification_sim_boxes_api` (`CurrentSize`; `BoxSpec`,
  `Readings` read in place; `Reading` gone); chunk 11's text still
  says "`Readings(i)` (returns a copy)", left as history of the
  merged chunk.
- **Chunk 12b merged** (chunk-builder; 4bccc83d, merge 8c8335b3). Done
  when met: `site` imports only `hardware`, `money`, `registry`,
  `rng`, `scenario`, `sim/books`, `sim/boxes`, `sim/clock`,
  `sim/codec`, `sim/notice` (`deps_test` passes; `ledger` not
  needed, so not allowed); `site` marked done with its `files`
  records (types `Hardware`, `Reads`, `Views`, `Forces`); no
  package outside `sim` imports it; every chunk check passes, no
  golden, report or generated file moved. `clock.Seconds`, no copy.
  D610: `boxlife.settle` returns `settled`; `facts.go` holds
  `routes` (the site's seven kinds) and `returns` (the two
  `settle` values), asserted by `TestBoxlifeReturnsRoutes`; the
  `afterSite` note beside it. D611's seam: `site.ForcesOf`, under
  the guard. Joins in `site_joins.go`, `site_joins_view.go`,
  `site_joins_orders.go`; aliases and constants in `site_aliases.go`.
  Exception lines moved to `site` at the same ceilings (`Hardware`
  132 methods, `hardwareState` 27 fields). `Build` now lists the
  hardware sensors' observables (moved from `buildSensors`, same
  order, same bytes). Dependencies: `site` → `boxes` (at `Build`),
  `books` (per call), `clock`, `codec`, `notice`; the one upward
  call `site.Reacher`, answered by `boxlife`, per call; no cycle.
  For the sync: the atoms still name `site_hardware.go`,
  `hardware.go`, `siteHardware`. Risk named: many exported site
  methods keep their old unexported doc text.
  **Bench:** the builder read +6 % on `archgm bench` pinned to one
  core, `BenchmarkTick` −5 % in the same runs. The driver's check,
  idle host, best of 4 interleaved: main 344.2, wave after the fix
  (be8de5a8) 326.2, after 12b 342.1 ns/tick: level with main and M0,
  within M1; +4.9 % on the fix's figure, a watch item, not a stop.
  Figures: 1 agents, 185 tool calls, 32.7M tokens in / 117k out, max context 284k, $5.11 at API prices

### Wave 4 gate (2026-12-16)

| Wave 4 results (D599), 2026-12-16 | Wave 4 | Wave 3 |
|---|---|---|
| Subsystems done as packages | 5 (`notice`, `clock`, `boxes`, `books`, `site`); split: `boxlife`, `disks` | 2; split: `boxlife`, `disks` |
| `Game`'s methods | 463, ceiling 463 (the joins stay on `Game` until later cuts) | 463, ceiling 463 |
| Cycles among subsystems | between packages 0 (`boxes` ← `books` ← `site`); inside `sim` carried from wave 3 (1, 3 groups), re-measured at chunk 13 | 0; 1, 3 groups |
| Types over the limit | 13 exception lines, each at its ceiling; `Hardware` (132 methods) and `hardwareState` (27 fields) moved to `internal/sim/site` at the same ceilings; none added, none raised | 13 |
| Bench vs M0 | scenarios, one run: worst caps +2.7 %, v03-reference +2.3 %, api-gateway +0.2 %, v04-reference −0.3 %, first-server −0.5 %. Go benchmarks, one run: `BenchmarkTick` 348.7 vs M0 346.8 (+0.5 %), `V05Reference` 1772, `Caps` 79432, `SixBoxes` 1671 vs 1592 (+5.0 %) | worst api-gateway +3.2 % |

- **Checks** (wave worktree; machine AMD Ryzen 5 PRO 8640HS, 12
  threads, host, go1.27.5, `GOAMD64=v1`, load ~1.2): `make lint`, `make
  test-race`, `make generate` with no diff, `make check-reports` (M2:
  the 8 reports identical, no re-record this wave), `doc-ids lint spec`:
  pass. `make quality` first failed: `go.coverage_total` 81.2 against
  88, and two complexity entries new by name. Fixed on the wave branch
  by a coding-executor: the coverage was attribution (the moved code
  counted only by its new packages' own tests): the engine's packages
  now run with `-coverpkg=./internal/sim/...`, profiles merged, the
  chunk form too (3ae7b965); main 88.2 by both methods, the wave 81.2 →
  88.2 (`site` 88.7, `boxes` 95.7, `books` 92.7); baseline unmoved. The
  two entries re-keyed `(*Game)` → `(*monitoring)`, same figures
  (74d92675, spec D614 for the owner's end review). Then `make
  quality` and `make lint` pass. M3: no line added, two moved.
- **M1 in detail** (one run): first-server 342.2, v03-reference
  1085.2, v04-reference 1074.2, api-gateway 1641.9, caps 76335.9
  ns/tick. Go benchmarks: `BenchmarkTick` 348.7, `V03Reference` 1110,
  `V04Reference` 1122, `Hardware` 360.2, `HardwareLeftOut` 356.2,
  `SixBoxes` 1671, `Layers` 529.3, `LayersV03Reference` 1298,
  `LayersV04Reference` 1310, `V05Reference` 1772, `Caps` 79432,
  `CapsRestoring` 72924, `LayersV05Reference` 1919, `LayersCaps` 81031:
  against wave 3's gate +1 to +7 % (one run against a best of three,
  recorded, not gating). M1 met. The wave's tick history: 11b +12 %,
  fixed (be8de5a8) to −4 %; 12b back to M0's level (the driver's
  interleaved runs above).
- **G5:** cut 1 ends at chunk 13; the architect found its first half
  (`site` imports nothing above it; `hwPorts` gone) already met.
- **Architect** (DRIFT, small, no fix chunk; architecture.md §3,
  §3.1–§3.4, §3.7 corrected, 3d997d58): (1) the site's surface is ~190
  functions, not `Hardware`'s 132: `Reads` 34, `Views` 14, `Forces` 20,
  five free functions over `*Hardware`; chunk 23 was sized without
  them (breaks chunk 23's assumption). (2) `ChangeModel`,
  `UnlockModels`: commands as free functions in `views.go`. (3) Chunk
  26's one `View` per package clashes with `site.Views`/`Reads`; and
  `Reads.Observable` returns a pointer into state (breaks chunk 26's
  assumption). (4) Chunks 14, 15 named the removed
  `internal/sim/reach.go`. Nothing contradicts chunk 13.
- **Plan v19** (spec-writer, 25743217): D612 (chunk 23 shares out the
  whole site surface among its inner types; `Reads` and `Views` merge
  into `site.View` at chunk 23; `Forces` split per inner type, one
  entry; new Done when line); D613 (a view returns no pointer into its
  state; chunk 26's ownership test refuses one); chunks 14, 15's
  Changes; chunk 26's Creates skips `site`. Chunk 23 ~214k, split
  kept. Both for the owner's end review. Raised, not planned:
  `books.Invoices()` returns `*ledger.Open` and `accounts.go` writes
  through it, a command dressed as a read (D613 covers views only),
  for the owner or the architect at chunk 22's preflight.
- **Wave sync** (documentalist, 035ff557): `module_simulation` and
  `module_internal_packages` (STABLE; the pre-authorized revisions for
  `boxes`, `books`, `site`); the captures `specification_sim_boxes_api`,
  `_books_api`, `_site_api` against the code (the tick fix's reads;
  `site` imports `books`, which the capture had not said);
  `_boxes_state_route` (D611's seam the second exception);
  `_site_facts`, `_fact_routing` (D610); `specification_sim_clock`
  (`clock.Seconds`). Tags moved with the code, all resolve; `atd check`
  9/9, no status moved, nothing advanced on D611–D614. Notes: (1)
  `books.Expenses()` holds only the `first_of_month` lines
  (`Payroll()` the `last_working_day` ones, `AddedExpenses()` the
  offers'): the driver's brief said "every line"; the code is right,
  the capture records it. (2) Eight atoms outside the Revisions still
  name `hardware.go`, `site_hardware.go`, `fleet.go` in prose
  (`specification_sim_boxlife`, `_sim_recovery_record`,
  `_part_failure_draw`, `_known_hardware_projection`,
  `_hardware_state_section`, `_hardware_instants_queue`,
  `_run_without_drawn_failures`, `api_entry_state_access`): for wave
  5's preflight, which chunk 13 (`boxlife`) touches anyway. No
  dependency changed: no security-advisor check.
- **`doc-ids compare main v0.5.2-w4`:** 0 collisions.

#### Wave 4 figures (`agent-stats wave 4 --md`)

### v0.5.2 wave 4

- Time: 2026-12-16 15:35 → 2026-12-16 18:52 (3h16)
- Agents: 13 · tool calls: 654 · model turns: 656
- Tokens in: 74.6M (fresh 1k, cache write 1.4M, cache read 73.2M) · out: 403k
- Max context: 284k (chunk-builder: Build chunk 12b (site move))
- Cost: $20.46 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: c5f0b598

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| chunk-builder | 4 | 350 | 47.3M | 226k | $8.47 | 41% | 284k |
| senior-executor | 1 | 92 | 9.6M | 48k | $3.69 | 18% | 168k |
| driver (top level) | 1 | 55 | 7.9M | 41k | $3.53 | 17% | 167k |
| spec-writer | 3 | 46 | 2.9M | 27k | $2.01 | 10% | 86k |
| architect | 1 | 32 | 2.4M | 20k | $1.35 | 7% | 100k |
| documentalist | 2 | 52 | 3.4M | 28k | $1.02 | 5% | 98k |
| coding-executor | 1 | 27 | 1.2M | 13k | $0.40 | 2% | 58k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 11a | 1 | 35 | 2.4M | 24k | $0.69 | 3% | 93k |
| 11b | 1 | 84 | 8.7M | 51k | $1.73 | 8% | 151k |
| 12a | 1 | 46 | 3.5M | 35k | $0.94 | 5% | 108k |
| 12b | 1 | 185 | 32.7M | 117k | $5.11 | 25% | 284k |
| outside chunks |  |  |  |  | $12.00 | 59% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 12 | 2% |  | 13k |
| doc-get | 6 | 1% |  | 56k |
| plan | 46 | 7% | 13 | 170k |
| spec | 27 | 4% | 7 | 74k |
| intent | 27 | 4% | 9 | 96k |
| other docs | 26 | 4% | 6 | 189k |
| source | 20 | 3% | 13 | 27k |
| git | 49 | 7% |  | 129k |
| shell other | 419 | 64% | 127 | 774k |
| skills | 7 | 1% |  | 248 |
| other files | 2 | 0% |  | 15k |
| other tools | 13 | 2% |  | 851 |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| chunk-builder | Build chunk 12b (site move) | 185 | 284k | $5.11 |
| senior-executor | Fix 11b tick slowdown | 92 | 168k | $3.69 |
| driver (top level) | driver session a5a0b227 | 55 | 167k | $3.53 |
| chunk-builder | Build chunk 11b (the move) | 84 | 151k | $1.73 |
| chunk-builder | Build chunk 12a (site test reads) | 46 | 108k | $0.94 |

No agent over 350k (chunk 12b's builder at 284k, 185 tool calls, past
the 100-call WIP mark without a pause: a whole-package move it chose
to finish in one go).

- **Report to the owner** (2026-12-16): both chunks merged; gate green
  after two fixes on the wave branch (the tick's cost after 11b; the
  coverage measurement); architect DRIFT, small, absorbed by plan v19.
  For the owner's end review: D611 (the `Force…` test seam), D612
  (chunk 23 shares out the site's whole surface), D613 (a view returns
  no pointer), D614 (coverage measured with `-coverpkg` on the engine,
  two baseline entries re-keyed); `books.Invoices()` written through
  (raised, not planned). The merge into `main` (G3).
- **For the next driver:** wave 5 is chunks 13, 14 (13 before 14; 13
  ends cut 1: G5, and re-measures the cycles; 14 needs G4, done). Open
  gates: G3 (standing), G5, G6, G7, G8, G9. Branch left: `v0.5.2-w4`
  until it merges. Baseline for wave 5's Go benchmarks: this gate's
  one run (above); first-server interleaved against `main` is the
  better check (the driver's method this wave: build both binaries,
  `archgm bench testdata/scenarios/valid/first-server/scenario.yaml`,
  best of 3–4, line `overall`). Wave 5's preflight: the eight atoms
  with stale paths; `books.Invoices()`'s write-through.

## Wave 5 — chunks 13, 14 (started 2026-12-16)

- **Branch:** `v0.5.2-w5` from `main` 4a52dc1a, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w5`. κ = 1 (default; the owner
  set none): 13a, 13b, then 14, a chain.
- **Preflight** (documentalist, 4765331e): 13 PROCEED, 14 PROCEED; no
  owner decision needed. Captures (DRAFT, ARCHITECTURE):
  `specification_sim_disks_api`, `specification_sim_boxlife_api` (the
  13 → 14 edge), `specification_sim_traffic_plan` (14). Wave 4's
  leftovers: of the eight stale-path atoms, chunk 13 touches
  `specification_sim_boxlife`, `_recovery_record` (and `_sim_disks`,
  not in the eight); `api_entry_state_access` was already right; the
  driver's call (for the owner's end review): the wave 5 sync fixes the
  other five's paths too (`_part_failure_draw`,
  `_known_hardware_projection`, `_hardware_state_section`,
  `_hardware_instants_queue`, `_run_without_drawn_failures`), plain
  path fixes. `books.Invoices()`: no bearing on 13–14.
- **Plan v20** (spec-writer, 1f542672): chunks 13, 14's Atoms lines
  (the atoms whose paths move, the captures); 13's Revisions spelled
  out; 14 gains a Revisions line (`module_simulation`'s `segments.go`
  clause becomes `traffic.go`'s).
- **Chunk 13a merged** (chunk-builder; 0817ecf3, merge bbb6de7e). Done
  when met: every test read of the disks' and recovery records' private
  state a read method, same expected values, no code moved; 1079 tests
  pass, reports identical, generate clean, quality-chunk exit 0.
  `disks` reads exported by rename: `DataCount`, `DataID`, `DataBox`,
  `DataGB`, `WritesKB`, `StoredOn`, `GBDaysOf`; added `IOBacklog`,
  `IOBox`, `CloudCount`. `boxlife`: `recovery` → `Recovery` (does not
  create the record on read, unlike `record`), added `RegionUntil`.
  For the sync: the four added reads are not in the captures' lists.
  Forces in `forces_test.go`: `forceIOBacklog`, `forceStored`,
  `forceWritesKB`, `forceRegionUntil`, `forceEncrypted`,
  `forceReinstall`. No dependency added.
  Figures: 1 agents, 26 tool calls, 1.3M tokens in / 12k out, max context 67k, $0.40 at API prices
- **Chunk 13b merged** (chunk-builder; f72cec09, merge 04166f55; a
  move by `git mv`, not written fresh). Done when met: G5, cut 1's
  condition, holds (`go list -deps ./internal/sim/site`: leaves and
  `sim/{codec,boxes,books,clock,notice}` only; `hwPorts` nowhere; the
  driver checked both); `disks` (`disks.go`, `codec.go`, `force.go`)
  and `boxlife` (`boxlife.go`, `force.go`) marked done; 1081 tests,
  reports identical, generate clean, quality-chunk exit 0 (an unused
  `recoveryKind` alias removed after the first run). `deps_test.go`:
  `sim/disks` gains `flow`, `ledger`, `scenario`; `boxlife` nothing.
  `Game` gained no field (both in `durability`); no exception line
  added or raised: `Disks` hit 41 methods, its saved parts became
  free functions. D611's seam: `Force…` in each package's `force.go`.
  Architecture.md §2, §3, §3.1, §3.3. **For the sync:** the captures
  differ: `disks`' saved parts free functions; `Gauge(i) (percent,
  ok)` (a package under `sim` cannot name `Value`; `DiskMetric` stays
  in `sim`); `Holder` not declared yet; `RecoveryKind`, `Settled`
  exported in `boxlife`. Dependencies: `disks` → `boxes`, `site` (at
  `Build`); `boxlife` → `boxes`, `site`, `disks` (at `Build`; calls
  `Disks.DropIO`); `site` → `boxlife` only through `Reacher`; no cycle.
  Bench (builder, first-server, interleaved best of 4): base 331.2,
  chunk 317.8 ns/tick (−4 %).
  Figures: 1 agents, 45 tool calls, 3.1M tokens in / 27k out, max context 95k, $0.79 at API prices
- **G5 (cut 1):** met at chunk 13; confirmed at this wave's gate.
- **Owner, 2026-12-16 (during chunk 14):** "there are no saved games
  (or existing ones don't matter anyway)". Relayed to chunk 14's owner:
  a change to the save's bytes is no longer a stop; determinism,
  snapshot and resume, allocations, the order tests (D603) and the
  outcomes still hold; moved bytes go through the golden procedure;
  keeping today's bytes still preferred when cheap. For spec-writer to
  record as a ruling (with the memory "saves disposable until v1.0")
  and revise Read first / the escalation delta.
- **Owner, same day:** comparing with the golden records is another
  matter: slight changes are accepted when documented and acceptable
  (the golden procedure). **Spec D615** (spec-writer, 4d7a2142): save
  compatibility dropped; the goldens stay a check moved only by the
  golden procedure; round trip, determinism, D603, outcomes, losses and
  charges hold. MS §2, §4 (item 10 the wire only), §8, §11.2, §16;
  plan v21: Read first, the owners delta, Escalation, chunks 14 and
  18's Owner and Scope. Merged chunks 6, 9 left as written. Chunk 14's
  running owner already had the same instruction.
- **Chunk 14 merged** (senior-executor; 14ac1e80, merge a7b8ad18).
  Done when met: back edges are indexes into `traffic.vals` (the
  transfers' places stay plain indexes until 16); the market holds no
  flow value (`journey`/`push`/`workload` `success`, `back`, `out`
  gone; it keeps `requires`, `beta`, `blocked`); readers go through
  `Result(h)`, `Classes(h)`; `TestAPushsTreesAreRemovedOnce` (second
  `Remove` panics); `traffic` split with `files` `traffic.go`,
  `layout_index.go`; 1082 tests, reports identical, generate clean,
  quality-chunk exit 0. Today's bytes kept (D615 not needed). `Game`'s
  ceiling 463 → 454 (fell).
  **Differs from the spec (for spec-writer, at the report):** (1) `gates`
  is traffic, market, traffic, market (push count and blocked as market
  free functions in `gates.go`, `market` held at its 118 ceiling); MS
  §11.2 says two traffic parts and one market part; bytes identical.
  (2) `Ask(h, demand)` returns the blocked demand (the market keeps
  `beta`); MS §7.2 shows no return. (3) `flowPlan` (traffic, groups,
  metering order, workloads) left unowned, the coordinator's. **For the
  sync:** `specification_sim_traffic_plan` differs (`Ask`'s return,
  `Require`, `SetOn`, the temporary place methods `AppendPath`,
  `AskAt`, `Output`, `ClaimBox` until 16); `module_simulation`'s
  revision. Files beyond the plan's list, by the compiler: `restore.go`,
  `transfers.go`, ten test files (no expectation changed);
  `buildOrder` moved to `segments.go`. Architecture.md §3, §3.4, §3.6,
  §3.7, §6, §7. D-a's order test left to chunk 16.
  Dependencies: `market` → `traffic` (per call), `traffic` → `disks`
  (per call), coordinator → `traffic` via `flowPlan`; no cycle.
  Bench (builder, shared machine, best of 3): api-gateway 1627.0 vs
  base 1624.4, −0.7 % vs M0 (the chunk's point: met); first-server
  325.1 vs base 312.0 (+4.2 %), −5.5 % vs M0; `BenchmarkTick` +5.3 %
  vs base, +3.1 % vs M0; allocations 0. A fixed ~15–18 ns/tick on
  one-journey games, mostly in untouched code (placement suspected).
  Risks: tree and back-edge slots never reused (bounded by pushes).
  Figures: 1 agents, 148 tool calls, 31.0M tokens in / 116k out, max context 314k, $10.00 at API prices

### Wave 5 gate (2026-12-16)

| Wave 5 results (D599), 2026-12-16 | Wave 5 | Wave 4 |
|---|---|---|
| Subsystems done as packages | 7 (`notice`, `clock`, `boxes`, `books`, `site`, `disks`, `boxlife`); split: `traffic` | 5; split: `boxlife`, `disks` |
| `Game`'s methods | 454, ceiling 454 (fell from 463, chunk 14) | 463, ceiling 463 |
| Cycles among subsystems | between packages 0; inside `sim` 1, 3 groups (durability, market, traffic), re-measured by the architect at chunk 13's merge and at the head; traffic → durability (19 edges, the transfers: chunk 16), traffic → market (11, the marks: chunk 15) | 0; **6 groups** (re-measured now on 4a52dc1a: the wave 4 row's "1, 3 groups" was carried, not measured; the rise is the method's, `site`'s calls left its sight) |
| Types over the limit | 13 exception lines, each at its ceiling; `Game` methods 463 → 454; none added, none raised (`Disks` held at 40 by free functions) | 13 |
| Bench vs M0 | scenarios, interleaved with `main`, best of 3: first-server 330.2 (main 330.7, M0 −4.0 %), api-gateway 1675.8 (main 1688.7, M0 +2.3 %), v03-reference 1047.2 (main 1064.7), v04-reference 1068.5 (main 1075.6), caps 75402 (main 74947, +0.6 %). Go benchmarks, interleaved best of 4: `BenchmarkTick` 361.9 vs main 342.7 (+5.6 %; M0 +4.4 %), `TickHardware` 365.6 vs 347.4 (+5.2 %); sequential best of 3: `SixBoxes` 1686 vs 1695, `V05Reference` 1769 vs 1779 | worst caps +2.7 % |

- **Checks** (wave worktree; AMD Ryzen 5 PRO 8640HS, 12 threads, host,
  go1.27.5, `GOAMD64=v1`, load ~1.6–2.9, the owner's apps open): `make
  lint`, `make quality` (no figure worse than the baseline), `make
  test-race`, `make generate` with no diff, `make check-reports` (M2:
  the 8 reports identical, no re-record this wave), `doc-ids lint
  spec`: all pass first time, no fix on the wave branch. M3: no line
  added or raised.
- **M1:** met; the scenarios are level with `main`. The Go benchmarks
  on one-journey games are ~5 % over `main` (chunk 14; recorded, not
  gating, D607). The architect finds no structural cause (every
  `traffic` accessor on the tick inlined, no interface, no allocation;
  a few ns of extra loads at most): code placement suspected. A watch
  item for chunks 15–16 (the flow phase again); if it persists at the
  release gate, diff CPU profiles of `BenchmarkTick`.
- **G5 (cut 1):** met at chunk 13, confirmed at this gate (driver and
  architect).
- **Architect** (ON COURSE, architecture.md §3.6 f587e1f2): no finding
  breaks a later chunk. (1) the marks (four, `markWorkloadReach`
  included) write `Classes(h)`'s slice, and `flowPhase`/`Disks.Input`
  fill `BoxIn`'s box, from outside `traffic`: end checked at 15, 16.
  (2) a tree's path is the source's slice (`back` set by `buildOrder`):
  `Add` copies it. (3) `gates.go`'s market code has no owner record:
  chunk 21. (4) MS §11.2 and design §5.2 named the save parts wrongly;
  chunk 14 is right. Watch: `flowPlan`'s rest; `SetOn` decided by the
  coordinator; `traffic` at 31 of 40 methods.
- **Plan v22** (spec-writer, ea685018): D616 (`flowPlan`'s groups and
  metering order stay the coordinator's; `traffic` and `market` each
  own their parts of `gates`, `back_edges`), D618 (`traffic.Add` copies
  the path, at chunk 15); D617 skipped (taken by another session while
  it worked). Chunks 15, 16, 17, 18, 21, 22, 24 revised; MS §5.2, §7.1,
  §7.2 (`blocked := Ask(h, demand)`), §11.2. Both for the owner's end
  review. Design §1 row 3 and §5.2 (architect, fd244de1).
- **Wave sync** (documentalist, 9a091552, then aa299555): revisions of
  `module_simulation` (chunks 13, 14) and `module_internal_packages`
  (five packages under `sim`; `disks.Holder` not claimed); the three
  captures brought to the code; path fixes in 15 atoms (wave 4's five
  included); tags all resolve; `atd lint` passes, `atd check --full`
  no row of this wave. Six DRAFT/REVIEW atoms reworded to D615 (a save
  resumes to the same run; goldens move only by the golden procedure),
  aa299555, on the owner's ruling. No dependency changed: no
  security-advisor check.
- **`doc-ids compare main v0.5.2-w5`:** 0 collisions.

#### Wave 5 figures (`agent-stats wave 5 --md`)

### v0.5.2 wave 5

- Time: 2026-12-16 19:22 → 2026-12-16 21:29 (2h07)
- Agents: 10 · tool calls: 443 · model turns: 442
- Tokens in: 56.7M (fresh 902, cache write 1.2M, cache read 55.6M) · out: 294k
- Max context: 314k (senior-executor: Build chunk 14 (traffic handles))
- Cost: $20.66 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: a5a0b227

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| senior-executor | 1 | 148 | 31.0M | 116k | $10.00 | 48% | 314k |
| driver (top level) | 1 | 48 | 7.2M | 35k | $3.24 | 16% | 163k |
| architect | 1 | 57 | 6.0M | 34k | $2.62 | 13% | 155k |
| spec-writer | 3 | 56 | 3.8M | 29k | $2.28 | 11% | 97k |
| documentalist | 2 | 63 | 4.3M | 41k | $1.34 | 6% | 103k |
| chunk-builder | 2 | 71 | 4.4M | 39k | $1.19 | 6% | 95k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 13a | 1 | 26 | 1.3M | 12k | $0.40 | 2% | 67k |
| 13b | 1 | 45 | 3.1M | 27k | $0.79 | 4% | 95k |
| 14 | 1 | 148 | 31.0M | 116k | $10.00 | 48% | 314k |
| outside chunks |  |  |  |  | $9.47 | 46% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 13 | 3% |  | 11k |
| doc-get | 8 | 2% |  | 60k |
| plan | 56 | 13% | 9 | 192k |
| spec | 41 | 9% | 4 | 168k |
| intent | 35 | 8% | 5 | 130k |
| other docs | 11 | 2% | 3 | 121k |
| source | 6 | 1% | 6 | 6k |
| git | 38 | 9% |  | 66k |
| shell other | 214 | 48% | 42 | 504k |
| skills | 3 | 1% |  | 103 |
| other files | 5 | 1% | 2 | 1k |
| other tools | 13 | 3% |  | 790 |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| senior-executor | Build chunk 14 (traffic handles) | 148 | 314k | $10.00 |
| driver (top level) | driver session aa998e64 | 48 | 163k | $3.24 |
| architect | Wave 5 structural review | 57 | 155k | $2.62 |
| documentalist | Wave 5 preflight | 31 | 103k | $0.63 |
| documentalist | Wave 5 post-task sync | 32 | 102k | $0.70 |

No agent over 350k (chunk 14's senior-executor at 314k, 148 tool calls,
past the 100-call WIP mark: one chunk with no split rule, finished in
one go).

- **Report to the owner** (2026-12-16): both chunks merged; gate green
  first time; architect ON COURSE; cut 1 done. For the owner's end
  review: D615 (the owner's, recorded), D616, D618; the Go benchmarks'
  ~5 % on one-journey games (watch). The merge into `main` (G3).
- **For the next driver:** wave 6 is chunks 15, 16 (15 before 16; both
  change the flow phase; watch the Go benchmarks). Open gates: G3
  (standing), G5 (cut 2 ends at chunk 17), G6, G7, G8, G9. Branch left:
  `v0.5.2-w5` until it merges. Cycles re-measured next at chunk 17's
  wave (the architect's tool and hand assignments: the review's
  scratch `cyc/main.go`, `ovr3.txt` plus `Game.StepOn=coord`,
  `Game.applyDue=coord`, `IFACE=Reacher=site`; scratch may be gone,
  the method is map §2). Bench method: interleaved binaries on the
  scenarios, and the compiled `sim` test binaries interleaved for the
  Go benchmarks.

## Wave 6 — chunks 15, 16 (started 2026-12-16)

- **Branch:** `v0.5.2-w6` from `main` 81ec0b1d, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w6`. κ = 1 (default; the owner
  set none): 15 then 16, a chain.
- **Preflight** (documentalist, 48e584cc): 15 PROCEED, 16 PROCEED; no
  owner decision needed. Captures (DRAFT, ARCHITECTURE):
  `specification_sim_flow_marks` (15), `specification_sim_traffic_transfers`
  (16); `specification_sim_traffic_plan` revised (`Add` copies the path,
  one layout site, `SetOn` by the segment's activation): the 15 → 16
  edge. For the owner's end review: the marks atom's list of what bumps
  the `site`/`boxlife` revision numbers, and "durability tells `traffic`
  the share lost" read literally (a kept value, never asked during the
  run). Existing drift, not this wave's: `specification_site_reachability`
  names `internal/sim/reach.go` and `Game.markReach` (now
  `site/reach.go`, `site_joins.go`); for the wave 6 sync.
- **Plan v23** (spec-writer, d125b096): chunk 15's Changes (`buildOrder`
  in `segments.go`, `layout_index.go` dropped), Scope (the lost share
  told to `traffic`, built by 15), Atoms, Revisions; chunk 16's Changes
  (`disks/disks.go`), Shared (`owners.txt`), Atoms, Revisions.
  `chunk-cost plan`: 15 peak 210.6k, 16 196.4k, no split.
- **Chunk 15 merged** (senior-executor; ff42284b, merge a2071b49). Done
  when met: the four marks and `lostMarked` gone, marked in `traffic`
  (`marks`, in `Run` before `flow.Run`, again only on a new layout, a
  moved lost share or a moved `site`/`boxlife` revision); only
  `traffic.go` writes `Unreached`/`Lost`; `Add` copies the path, one
  `back` assignment (`traffic.go`), `markWorkloadBackEdges` gone;
  `layoutStep` called from `runPhase` only. All chunk checks pass;
  goldens, reports, generated files unchanged (no golden procedure).
  Probes (not committed): a skipped marking equalled a full recompute
  in every sim/save/session/view/validate test; new marks equal the old.
  **Differs (to spec-writer):** (1) `layoutFlow` also runs at build
  and in `Restore` (`decodeOutputs` reads the last layout; tests read
  the layout after `New`): the Done when's "one layout call site" read
  as MS §7.2's "one place in the tick". (2) `endPushes` moved to the
  run phase's end, before the layout (MS §11.1 lists pushes ended at
  step 4, after step 3's layout: the removed trees would stay in the
  input); D592 proof in the commit; `TestOrderWaysBeforeLayout` kept.
  (3) The site's revision moves at each reach-setting `Replan`
  (every site command passes `afterSite` → `Replan`), read through
  `Reads().Rev()` (`Hardware` at its 132 ceiling); `Replan` returns
  nothing. (4) Tests: `TestReachIsPerCall` (next tick, the design's
  one), `TestWorkloadBackEdge` (reads `traffic`'s copy, D618); the
  hand-set tests call `tellLost`. architecture.md §3.1–3.3, §3.6, §4,
  §7 (§3.x beyond the plan's line). **For the sync:** the five
  Revisions atoms; `specification_sim_flow_marks` and `_traffic_plan`
  to say the layout ends the run phase after `endPushes`.
  Dependencies: `traffic` → site via `siteMarks` (coordinator's
  `siteReach` adapter), → boxlife via `lifeMarks`, both handed at build
  (`markFrom`); durability → `traffic.SetLost`; `activateSegment`,
  `decodeActive` take `*traffic`. No cycle. **Watch:** `traffic.go` at
  599/600 lines, `traffic` 35/40 methods, `boxlife` 37: chunk 16 must
  split. Bench: first-server 346.2 vs M0 343.9 (+0.7 %);
  `BenchmarkTick` interleaved ×4 345.3 vs wave base 365.3 (−5.5 %: wave
  5's drift gone), allocations 0.
  Figures: 1 agents, 136 tool calls, 26.5M tokens in / 109k out, max context 301k, $8.90 at API prices
- **Spec D619** (spec-writer, 10601fe8; the driver's call under the
  owner's hand-over, for the owner's end review): chunk 15's departures
  ruled: one layout in the tick (`layoutStep`, run phase's end, after
  `endPushes`) plus one at build and one in `Restore`; MS §7.1, §7.2,
  §7.4, §11.1, design rows, chunk 15's Done when. Plan v24: chunk 16's
  Scope (a transfer asks for a layout through `NeedsLayout`/`dur.relayout`,
  never calls it), Watch (split `traffic.go` before adding), Creates
  `internal/sim/traffic_codec.go`.
- **Chunk 16 stopped** (senior-executor; WIP b1a736cb on
  `v0.5.2-c16-transfers`, worktree kept, not merged). Every Done when
  item met on the WIP but the bench: first-server 404.9 ns/tick vs M0
  343.9 (+17.7 %), api-gateway +7.5 %, `BenchmarkTick` +14.8 % (0
  allocs), interleaved with the wave base. Cause (pprof): `traffic`
  filling each box's input through the `boxSource` interface (the
  coordinator's `boxInputs` adapter returning a `flow.Box` value),
  ~40–60 ns/tick on two boxes; `Written` via interface, the separate
  OOM loop and the fourth group ~10–20 ns. Variants measured (noisy):
  (c) the old in-place fill in `flowPhase` ~342–358 (base 327–355),
  breaks "traffic alone fills the input"; (d) the interface writing
  into `&t.in.Boxes[k]` ~361–390, breaks "no pointer to a box's input
  outside traffic"; (e) value built by the coordinator, copied in
  ~372–376. No variant keeps the capture
  (`specification_sim_traffic_transfers`) within 5 % of M0. Not run
  yet: check-reports, generate, quality-chunk, doc-ids, make bench.
  Also: `traffic_codec.go`, `transfer_trees.go`, `box_input.go`
  created; `traffic.Insert`; `dur.relayout` kept; architecture.md §7's
  tick-cost line. Routed to the architect for the fill's design.
  Figures: see the chunk's line at merge (agent-stats chunk 16).
- **The fill decided** (architect, design §4.3, 180822d5): variant (g),
  `traffic` fills each reached box's entry in place at `Run`'s start
  through concrete `*boxes.Fleet`, `*boxlife.Boxlife`, `*disks.Disks`
  handed at `Build` (design §2.4 already said concrete; the WIP's
  interface was the cost); `disks.Input(b, writes, fb *flow.Box)` for
  that call only; `Written()` concrete. Measured on scratch copies off
  the WIP, interleaved ×4 with the wave base: first-server 347.5 vs
  base 347.2 (M0 +1.0 %), api-gateway +0.7 %; `BenchmarkTick` ~+5 % vs
  base (not gating, D607). Rejected: (c) the coordinator writes the
  input; (d), (e) cost; (f) a revision-kept cache of box facts, a
  second copy of state. Not costly to reverse: the driver's call under
  the owner's hand-over. **Spec D620** (spec-writer, fae65f8c), plan
  v25: chunk 16's Scope/Interfaces/Done when; chunk 17 makes chunk 15's
  downward `siteMarks`/`lifeMarks` concrete (or says why), the
  `traffic` imports delta corrected. Capture
  `specification_sim_traffic_transfers` reworded (documentalist,
  d8eb7893). For the owner's end review: D620.
- **Chunk 16 resumed** by a fresh senior-executor from b1a736cb.
- **Chunk 16 merged** (senior-executor, resumed; 0274f148 on the WIP
  b1a736cb, merge b57a19ea). Done when met: `traffic` names no
  transfer; durability and `flowPhase` write none of the input
  (`traffic.fill` alone, concrete pointers, D620); `disks` holds no
  index into the input (`writeRef`, `AppendWrite`, `ResetWrites`
  gone; `AddWritten`); `BoxIn`, `FlowBox`, `AppendPath`, `AskAt`,
  `Output`, `ClaimBox` gone; `TestTransfersLaidOutInVisitingOrder`
  (the probe's D-a fixture, shown failing on the add order); no tree
  removed twice. 1171 tests pass; reports identical; generate clean;
  quality-chunk no worse; no golden moved. `traffic.go` 584/600,
  `traffic` 30 methods (encode/decode free in `traffic_codec.go`);
  `transfers.go` 739 → 683 (`transfer_trees.go`).
  Bench (reference machine, interleaved best of 3): first-server 350.9
  vs base 347.2 (+1.1 %; M0 +2.0 %), api-gateway 1642.7 vs 1647.3: M1
  met. `BenchmarkTick` ×4: ~+6 % vs base (355–365 vs 333–344), 0
  allocs; profile: the fill's move neutral, the flow's input checks
  (`checkOutput`, `checkClass`, `checkBackEdge`) on the transfers'
  group ~+10–20 ns. For the architect at the gate.
  **For the sync:** `specification_sim_transfers`, `_disks`,
  `_disks_api`, `_class_index` (concrete fill). Dependencies:
  `traffic` → `boxes`, `boxlife`, `disks` (concrete, at `Build`);
  durability → `traffic` handles and `SetLost`; no cycle.
  Figures (both owners, WIP and resume): 2 agents, 156 tool calls, 23.9M tokens in / 138k out, max context 272k, $9.17 at API prices

### Wave 6 gate (2026-12-17)

| Wave 6 results (D599), 2026-12-17 | Wave 6 | Wave 5 |
|---|---|---|
| Subsystems done as packages | 7 (`notice`, `clock`, `boxes`, `books`, `site`, `disks`, `boxlife`); split: `traffic` | 7; split: `traffic` |
| `Game`'s methods | 451, ceiling 451 (fell from 454 at this gate) | 454, ceiling 454 |
| Cycles among subsystems | between packages 0; inside `sim` carried from wave 5 (1, 3 groups), not re-measured (next at chunk 17); the architect reads both edges holding it (traffic → durability via the transfers, traffic → market via the marks) as gone | 1, 3 groups |
| Types over the limit | 13 exception lines; `Game` methods 454 → 451, `market` methods 118 → 117 (5dd65119); none added, none raised | 13 |
| Bench vs M0 | scenarios, interleaved with `main` 81ec0b1d, best of 3: first-server 343.8 (main 325.7, +5.6 %; M0 0.0 %), api-gateway 1626.6 (main 1612.4), v03-reference 1083.9 (main 1051.0), v04-reference 1087.8 (main 1059.2), caps 75202 (main 77462). Go benchmarks, interleaved best of 4: `BenchmarkTick` 350.3 vs main 349.7, `TickHardware` 358.2 vs 351.4, `SixBoxes` 1547 vs 1525, `V05Reference` 1641 vs 1612, the rest within 2 % | first-server M0 −4.0 %; `BenchmarkTick` +5.6 % vs main |

- **Checks** (wave worktree; AMD Ryzen 5 PRO 8640HS, 12 threads, host,
  go1.27.5, `GOAMD64=v1`, load ~1.6–2.9): `make lint`, `make quality`
  (no figure worse), `make test-race`, `make generate` with no diff,
  `make check-reports` (M2: the 8 reports identical, no re-record this
  wave), `doc-ids lint spec`: all pass first time, no fix. M3: two
  ceilings lowered, none added or raised.
- **M1:** met (first-server at M0). first-server +5.6 % over `main`:
  the architect's short check (6 runs) finds a steady ~20–25 ns in the
  `archgm` binary but ~5 ns (+1.5 %) in `BenchmarkTick` on the same
  scenario and loop: ~5 ns real fixed work (`endPushes` and
  `layoutStep` every tick, `mark()`'s two revision reads, the OOM
  loop, `fill`'s `writeBox` lookup, `Written`), the rest binary
  layout. No fix; cheapest if ever needed: guard `endPushes` on the
  push count again. Wave 5's `BenchmarkTick` drift: gone.
- **Architect** (ON COURSE, nothing committed): wave 5's items closed
  (only `traffic.go` writes a class; `traffic.fill` alone fills the
  input). `traffic` 30/40 methods, `traffic.go` 584/600. Findings for
  later chunks, put into **plan v26** (spec-writer, 51b1f363, no
  ruling): chunk 17 moves `callerBox` with `pathStep`; chunk 18 owns
  `dur.relayout` (read and cleared by the coordinator today; a
  `TakeRelayout()` or `NeedsLayout`, the chunk's choice, keeping a
  tree-less transfer's layout so `egressUsed` holds).
- **Wave sync** (documentalist, aee4ffb5, 74677449): chunk 15's and
  16's Revisions applied (`_boxlife_api`, `_site_api`,
  `_segment_activation`, `_box_order`, `module_simulation`,
  `_transfers`, `_disks`, `_disks_api`, `_class_index`); the captures
  brought to the code (the layout ends the run phase after
  `endPushes`; build and restore; the concrete fill);
  `specification_site_reachability`'s stale paths fixed; one tag
  (`disks.go` → `specification_sim_disks_api`). D619, D620 not cited in
  atoms (the register restates, never cites); in the commit message.
  `atd lint` passes; `atd check --full`: the wave's rows have impl;
  `_flow_marks`, `_boxlife_api`, `_disks_api` have no test link (for
  the owner: which test claims them). No dependency changed: no
  security-advisor check.
- **`doc-ids compare main v0.5.2-w6`:** 0 collisions.

#### Wave 6 figures (`agent-stats wave 6 --md`)

### v0.5.2 wave 6

- Time: 2026-12-16 21:30 → 2026-12-17 00:12 (2h41)
- Agents: 13 · tool calls: 557 · model turns: 541
- Tokens in: 71.1M (fresh 1k, cache write 1.4M, cache read 69.7M) · out: 396k
- Max context: 301k (senior-executor: Build chunk 15 (marks, layout))
- Cost: $28.38 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: aa998e64

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| senior-executor | 3 | 292 | 50.4M | 247k | $18.07 | 64% | 301k |
| architect | 2 | 93 | 7.3M | 53k | $3.53 | 12% | 126k |
| driver (top level) | 1 | 42 | 6.4M | 32k | $3.03 | 11% | 162k |
| spec-writer | 4 | 67 | 3.6M | 32k | $2.61 | 9% | 76k |
| documentalist | 3 | 63 | 3.5M | 32k | $1.14 | 4% | 87k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 15 | 1 | 136 | 26.5M | 109k | $8.90 | 31% | 301k |
| 16 | 2 | 156 | 23.9M | 138k | $9.17 | 32% | 272k |
| outside chunks |  |  |  |  | $10.31 | 36% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 12 | 2% |  | 13k |
| doc-get | 18 | 3% |  | 72k |
| plan | 51 | 9% | 8 | 150k |
| spec | 43 | 8% | 1 | 140k |
| intent | 31 | 6% | 12 | 115k |
| other docs | 8 | 1% | 1 | 80k |
| git | 42 | 8% |  | 102k |
| shell other | 318 | 57% | 24 | 500k |
| skills | 3 | 1% |  | 98 |
| other files | 19 | 3% | 2 | 202k |
| other tools | 12 | 2% |  | 732 |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| senior-executor | Build chunk 15 (marks, layout) | 136 | 301k | $8.90 |
| senior-executor | Build chunk 16 (transfers) | 120 | 272k | $8.08 |
| driver (top level) | driver session ea87a87a | 42 | 162k | $3.03 |
| architect | Design the box input fill | 58 | 126k | $2.33 |
| architect | Wave 6 structural review | 35 | 91k | $1.20 |

No agent over 350k (chunk 15's senior-executor at 301k, 136 tool
calls; chunk 16's first owner at 272k, stopped on the bench).

- **Report to the owner** (2026-12-17): both chunks merged; chunk 16
  stopped once on the bench and resumed after the architect's fill
  (D620); gate green first time; architect ON COURSE. For the owner's
  end review: D619, D620 (the driver's calls under the hand-over), the
  marks atom's revision list, the three atoms without a test link.
- **For the next driver:** wave 7 is chunks 17, 18 (17 before 18:
  18's durability types call 17's `traffic` package; both change
  `transfers.go`). Chunk 17 ends cut 2 (G5: check it, confirm at the
  gate) and makes chunk 15's downward `siteMarks`/`lifeMarks` concrete
  (plan v25) and moves `callerBox` (v26); chunk 18 owns `dur.relayout`
  (v26). Cycles re-measured at wave 7's gate (map §2's method; the
  architect expects the 3-group cycle gone). Open gates: G3 (standing),
  G5 (cut 2 at 17), G6, G7, G8, G9. Bench method: interleaved
  binaries; run the `sim` test binary from `internal/sim` (its
  testdata paths are relative).

## Wave 7 — chunks 17, 18 (started 2026-12-17)

- **Branch:** `v0.5.2-w7` from `main` 47eaa455, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w7`. κ = 1 (the owner set
  none): 17a, 17b, then 18a, 18b, a chain.
- **Preflight** (documentalist, 5e8db005): 17 PROCEED, 18 PROCEED; no
  owner decision needed. Captures (DRAFT): `specification_sim_traffic_api`,
  `specification_sim_workloads_api` (17; names from today's functions,
  the owner of the chunk may rename), `specification_sim_disk_holder`
  revised (holders copies, transfers, tests, logs; the question a free
  function of `disks` or replacing the stored-size commands),
  `specification_sim_durability_save_parts` (18: policies group 1,
  copies 2, transfers 3, 4, 9 (egress), shipping 6, media 7, estimates
  none; losses 5, 8 and restores 10 the coordinator's; `relayout` the
  transfers type's). Notes: the sync carries the moved files'
  `@spec-link`s to `traffic`/`workloads`; `specification_package_dependencies`
  changes only if `deps_test.go` widens; who implements `Holder` for
  "tests" while restores are not split is chunk 18's owner's call
  (capture: through the coordinator until then).
- **Chunk 17a merged** (chunk-builder; 0fe772eb, merge 9c74fe1d). Done
  when (17a): the tests read no private field of `traffic` (`in`,
  `outs`, `inBox`, `order`, `backs`, `trees`, `groups`, `vals`,
  `boxAt` gone) nor of the workloads (`tree`, `arr`, `id`, `lost`);
  read methods in `traffic_read.go` (`Input`, `Order`, `Place`,
  `Success`, `IsGate`, `BackStep`, `BackValues`, `GroupTrees`,
  `BackEdges` with a `BackEdge` type) and `workloads_read.go`
  (`ID`, `Tree`, `Arrived`, `thirdParty.Lost`); no code moved, no
  golden, report or generated file moved; chunk checks pass (1006
  tests), quality-chunk no worse. Bench not run (no tick-path change).
  No workloads name renamed. Dependencies: none.
  Figures: 1 agents, 28 tool calls, 1.2M tokens in / 13k out, max context 63k, $0.40 at API prices
- **Chunk 17b merged** (chunk-builder; 577d4174, merge 62f46e3f). Done
  when: `internal/sim/traffic` (`Traffic`, `Handle`, `Group`,
  `CallTree`, `PathStep`, `CallerBox`, `BackEdge`; `marks.go`,
  `layout.go`, `codec.go`, `read.go`) and `internal/sim/workloads`
  (API names the owner's: `Build`, `AddTrees`, `EachCaller`,
  `Arrivals`, `AddMinute`, `Minute`, `Len`, `Workload(i)`,
  `ThirdPartyLen`, `ThirdParty(i)`, …; the capture's names not
  followed exactly: for the sync); both marked done with `files`
  records; `siteMarks`, `lifeMarks`, `siteReach` gone: `MarkFrom`
  takes `*site.Hardware`, `*boxlife.Boxlife` (nil where none), called
  after `buildReach`, not inside `Build` (the reach exists only after
  it; said in architecture §3.6); `segByID` in `workloads`;
  `gatesSection`, `backEdgesSection` stay in `sim`; aliases
  `pathStep`, `callTree`, `handle`, `group` in `state.go`; new
  `workloads_game.go` (the coordinator's segments reader, passed per
  `Arrivals` call). Tests by the compiler only; no golden or report
  moved; generate clean; `Game` ceiling 451 → 444. `deps_test.go`:
  `traffic` + `scenario`; `workloads` + `customers`, `flow`,
  `scenario`, `traffic`. Dependencies: `workloads` → `traffic`;
  `traffic` → `site`, `boxlife`, `boxes`, `disks`, `scenario`;
  no cycle. **quality-chunk** exit 2 on one entry outside the chunk's
  diff: `go.complexity_over_15` lists `(*Game).decodeDurability`
  (`durability.go`, unchanged since main; flagged because `sim` is
  a changed package); left to chunk 18 (which splits that decoder by
  type) and the gate's `make quality`.
- **G5, cut 2** (driver, 2026-12-17): the structure half met (no other
  package names the flow's input; no stored address; no downward
  interface). Bench: the builder read +8.2 % on M0 under load (2–8).
  The driver re-measured, load ~1.8, interleaved ×6, `archgm bench`
  first-server: base (main 47eaa455) best 355.8, chunk 17b best 368.1:
  **+3.5 % over the wave base**. The base itself reads +3.5 % on M0
  today against −5.3 % at wave 6's gate (325.7): the machine is slower
  today, so the ratio is the figure; scaled to wave 6's base reading,
  ≈ M0 +3 %, within 5 %. Cut 2 recorded met, the bench to confirm at
  the gate (M1). **Trend for the owner:** waves 6 and 7 together add
  ~+9 % to first-server's tick over `main` at wave 5, all in the flow
  layer; the margin to 5 % is small for cut 3.
  Figures: 1 agents, 77 tool calls, 8.3M tokens in / 54k out, max context 154k, $1.72 at API prices
- **Chunk 18a merged** (senior-executor; 603dae44, merge b4a95573).
  Done when (18a): `restock` gone (20 call sites call `askHolders`);
  `disks.Holder` (`Hold(disks.Stored)`), `Stored`, free
  `disks.AskHolders` in `disks/holder.go`; `ResetStored`/`AddStored`
  gone (`Disks` 34 → 32 methods); holders asked copies, transfers,
  tests, logs, pinned by `TestStoredTotalsAskHoldersInOrder` (shown
  failing on tests/logs swapped); no allocation. Save parts:
  `durabilityParts` in today's byte order (policies `policies.go`,
  copies `copies.go`, transfers `transfer_codec.go` (new, outside
  Creates: `transfers.go` at 683), the rest unchanged); the trees and
  stored totals derived once after the last part (D592 proof in the
  commit). Save bytes unchanged; no golden, report or generated file
  moved. `decodeDurability` gone (the complexity flag with it);
  `Game` ceiling 444 → 442; the `group` alias (unused, chunk 17)
  removed. Chunk checks pass (1007 + 79 tests), except
  **quality-chunk: `go.coverage.internal/sim` 88.0 vs baseline 88.6**,
  already on the wave tip before 18a (88.043 there, 88.045 after): from
  chunk 17b's move of covered code out of `sim`; for the gate.
  Bench interleaved vs wave tip: 337.4 vs 357.1 (layout noise;
  first-server has no durability). Dependencies: `sim` →
  `disks.AskHolders`; `disks.Holder` implemented in `sim`; no cycle.
  **For the sync:** `specification_sim_disks_api` (names
  `ResetStored`/`AddStored`, "Holder not yet declared"; files +
  `holder.go`). Pre-existing jscpd clone moved (`restore.go` ↔
  `transfer_codec.go`).
  Figures: 1 agents, 119 tool calls, 15.2M tokens in / 70k out, max context 192k, $5.76 at API prices
- **Chunk 18b merged** (senior-executor; 83343925, merge a08f8201).
  Done when: `restock` gone; `relayout` is `transferBook.relayout`,
  named only in `transfers.go`/`transfer_trees.go` (`takeRelayout()`
  read-and-clear in `layoutStep`/`layoutFlow`, `layoutPending()` in
  `durabilityPhase`; set and cleared at the same points; goldens
  unchanged); the table's nine durability owners (policies, copies,
  estimates, transfers, media, shipping split with `files` records;
  losses, `restorechoices`, restores listed); `durabilityState` the
  front's, the coordinator's until chunk 19; ownership and per-type
  checks pass; `Game` 442 → 439 (ceiling lowered). Chunk checks pass;
  quality-chunk passes (coverage `sim` 88.2 vs 88.6, within
  tolerance; dupl 0.62 → 0.54, complexity 49 → 48, Go file excess
  6151 → 5405). Bench interleaved vs wave tip ×7: new 3–5 % above,
  best 349.5 vs 331.6; M0 +1.6 % on the best; no durability code in
  first-server's tick (pprof diff: spread over `flow`, `ledger`,
  `traffic`). **Choices for review:** logic stays `Game` methods
  sorted into owner files (chunk 9's mechanism) with 41 one-line read
  methods; the list types are named slices (indexed by the
  coordinator); holders keep `*Game` (no allocation); chunk 20's move
  will need real receivers or design §8's concrete pointers. Calls-only
  cycles inside `sim` (policies ↔ transfers, copies ↔ media,
  shipping ↔ transfers; MS §8 accepts). **For the sync:** `media.go`
  has no `@spec-link`; `specification_sim_durability_save_parts`
  (groups 3, 9 are `transferBook` methods). For the gate:
  `restore.go` 1304 lines, `transfers.go` 636.
  Figures: 1 agents, 110 tool calls, 16.3M tokens in / 96k out, max context 218k, $6.19 at API prices

### Wave 7 gate (2026-12-17)

| Wave 7 results (D599), 2026-12-17 | Wave 7 | Wave 6 |
|---|---|---|
| Subsystems done as packages | 9 (`notice`, `clock`, `boxes`, `books`, `site`, `disks`, `boxlife`, `traffic`, `workloads`); split: durability's policies, copies, estimates, transfers, media, shipping (by file ownership; see F1) | 7; split: `traffic` |
| `Game`'s methods | 439, ceiling 439 | 451, ceiling 451 |
| Cycles among subsystems | between packages 0; inside `sim` (durability's nine as one) **0**, re-measured by the architect (map §2's method; seven entry points hand-assigned to the coordinator), and already 0 at the wave's base; inside durability, one calls-only cycle (copies, media, policies, restores, transfers; MS §8 accepts) | 1, 3 groups (carried) |
| Types over the limit | 13 exception lines; `Game` methods 451 → 439; none added, none raised | 13 |
| Bench vs M0 | M1 met. first-server, the architect's interleaved ×5, both binaries checked with `go version -m`: main 352.4, tip 357.8 (unstamped) / 362.7 (stamped): +1.5 % to +2.9 % over main, scaled to M0 the same; a dead 10-line function moves it +15 ns (layout). The driver's scenario runs (base binary later found to be 18a's build, not main): api-gateway 1679.2 vs 1683.7, v03-reference 1086.0 vs 1091.7, v04-reference 1103.8 vs 1102.9, caps 75428 vs 76582. Go benchmarks, best of 3 vs that base: `BenchmarkTick` 344.4 vs 353.3, `TickHardware` 347.0 vs 363.2, `SixBoxes` 1577 vs 1569, `V05Reference` 1657 vs 1647, the rest within 2 % | first-server M0 0.0 % |

- **Checks** (wave worktree; AMD Ryzen 5 PRO 8640HS, 12 threads, host,
  go1.27.5, `GOAMD64=v1`, load ~2–2.8): `make lint`, `make quality`
  (no figure worse; coverage `sim` within tolerance), `make test-race`,
  `make generate` with no diff, `make check-reports` (M2: the 8 reports
  identical, no re-record this wave), `doc-ids lint spec`: all pass
  first time, no fix. M3: `Game` ceiling lowered three times (451 →
  444 → 442 → 439), none added or raised.
- **G5, cut 2:** confirmed at the gate (structure met by 17b; bench M1
  met as above).
- **Driver's measuring slip:** chunk 18a's owner rebuilt
  `scratchpad/archgm-base` from the wave worktree, so the driver's "+19
  ns over main" paired 18a's build with the tip's. Lesson, now in the
  architect's method for M1: build both binaries the same way, check
  each revision with `go version -m`, judge on interleaved means with
  `BenchmarkTick` beside; give a chunk owner its own binary names.
- **Architect** (DRIFT, one finding; cd8f65f5 fixes architecture §3.6's
  marks paragraph and where `MarkFrom` is called): **F1** 18b's six
  types are split by file only, their logic still 93 `Game` methods in
  their owners' files (~135 more in the rest of durability); chunk 19
  (`Game` holds no durability method) omits those files and chunk 20
  (a builder's move) would not compile: a plan gap, not 18b's. Smallest
  correction: chunk 19 split 19a (the six types' receivers, concrete
  pointers below, never `*Game`; holders become the types), 19b
  (restore choices, restores), 19c (losses, the front, the view, the
  routines). **F2** a calls-only cycle inside durability, mostly
  transfers calling up on end and failure: for 19a, transfers returns
  the outcome and the front hands it on. **F3** `durabilityPhase`'s
  has-work test to chunk 19's front; `restore.go` 1304 lines.
  Sent to spec-writer (below).
- **Spec D621, plan v27** (spec-writer, 2cd13022; the driver's call
  under the owner's hand-over, for the owner's end review): chunk 19
  split in thirds, all senior, in order, wave 8 kept with 20 (G6 after
  wave 8's gate): **19a** the 93 `Game` methods of the nine files onto
  the six types (concrete pointers, never `*Game`; holders become the
  types; transfers returns end/failure outcomes, the front hands them
  on; Done when: none left in those files, `Game` down ~90, each type
  ≤ 40, `transfers.go` ≤ 600); **19b** restore choices and restores
  (`restore.go` split, `restore_choices.go`); **19c** losses, the
  front (with the has-work test), the view, the routines; no
  durability method left on `Game`. Chunk 20's Changes widened. M1's
  method: M0's revision run again beside the wave's, interleaved, on
  the means, `go version -m` on both, `BenchmarkTick` beside. **MS §4
  item 9 amended by one sentence** (M0 "never re-measured" → its
  revision stays the reference, run again beside each wave's, never
  replaced): spec-writer's own addition; the 5 % and the reference
  unchanged; for the owner's end review. `chunk-cost plan`: 19 intake
  131k (projected peak 232k), the 19 → 20 chain 324k.
- **Wave sync** (documentalist, b14243b4): chunk 17's Revisions
  applied (`module_simulation`, `module_internal_packages`: seven
  packages under `sim`); `specification_package_dependencies` brought
  to the widened `deps_test.go`; the captures brought to the code
  (`_traffic_api`, `_workloads_api` with the owner's names, `_disks_api`,
  `_disk_holder`, `_durability_save_parts`); tags carried with the
  moved files, `_flow_marks` added to `traffic/marks.go`,
  `rule_removable_media_and_courier` to `media.go` (the owner may drop
  it). `atd lint` passes; nothing promoted. Not applied: NO_TESTS on
  `_flow_marks`, `_traffic_api`, `_workloads_api`, `_disks_api`,
  `_durability_save_parts` (tests exist, untagged). Notes: code
  comments citing "MS v0.5.2 §…" in five new files (intent by tags
  only: a later cleanup); two tags above the `package` clause. No
  dependency changed: no security-advisor check.
- **`doc-ids compare main v0.5.2-w7`:** 0 collisions.

#### Wave 7 figures (`agent-stats wave 7 --md`)

### v0.5.2 wave 7

No agent over 350k (18b's senior-executor at 223k, 110 tool calls).

- **Report to the owner** (2026-12-17): chunks 17, 18 merged (four
  halves, none stopped); gate green first time; G5 cut 2 met; M1 met
  (+1.5–2.9 % on main, the driver's first reading a mismatched
  binary); architect DRIFT on F1, corrected by plan v27 (D621). For the
  owner's end review: D621 (and its MS §4 item 9 sentence), the
  `media.go` tag, the five atoms without a test link.
- **For the next driver:** wave 8 is chunks 19 (thirds 19a, 19b, 19c,
  senior, in order, one commit each) and 20 (builder, the move), a
  chain: 19a → 19b → 19c → 20 (`chunk-cost plan`: the chain peaks at
  324k). Chunk 20 ends cut 3 (G5: check it, confirm at the gate);
  cycles re-measured at wave 8's gate (chunk 19; the architect's tool
  is `scratchpad/cyc/main.go` of this session, gone in a fresh one:
  map §2's method, seven entry points hand-assigned to the
  coordinator: `StepOn`, `applyDue`, `queuePhase`, `New`, `Restore`,
  `checks`, `effectGame.AddObjective`). Then **G6**: report to the
  owner after wave 8's gate (go on to cuts 4–6, or close here). M1 by
  plan v27's method; give each owner its own binary names in the
  scratchpad. Open gates: G3 (standing), G5 (cut 3 at 20), G6, G7, G8,
  G9.

## Between waves 7 and 8: split guard (2026-12-17)

Plan v28 (spec D622), from the gap the architect found at wave 7's gate
(18b split durability's six types by file, their logic still on `Game`).
Chunk 19a's last commit tightens the ownership check: a split or done
owner's files may name none of the coordinator's types (`Game`,
`entryGame`, `effectGame`); today it fails on the six durability owners
only (92 `Game` methods, three holders holding a `*Game`,
`encodeTransfer`'s parameter), none of the done owners. 19a also creates
`durability_reads.go` for `Game`'s exported durability reads, one line
each, until chunk 26. The Done whens of chunks 19–24, 26 and 27 now
state the code's end state (whose receivers hold what, what `Game`
loses); no chunk gained scope past moves. `chunk-cost plan`: 19 peaks at
248k, lane 19 → 20 at 343k.

## Wave 8 — chunks 19 (19a, 19b, 19c), 20 (started 2026-12-17)

- **Branch:** `v0.5.2-w8` from `main` 26e76008, worktree
  `/home/bastien/work/arch_gm-wt/v0.5.2-w8`. κ: the owner set 2
  (2026-12-17, "so long they don't interfere"); in effect 1 here:
  19a, 19b, 19c, then 20 is a chain sharing `holders.go`,
  `durability.go` and `durability_reads.go`. κ = 2 first applies to
  wave 9 (21 and 23, disjoint files).
- **Preflight** (documentalist, 3af801ed): 19a, 19b, 19c, 20 all
  PROCEED; no owner decision, no plan correction. Captures (DRAFT):
  `specification_sim_durability_receivers` (19a),
  `specification_sim_restore_description` (19b),
  `specification_sim_durability_front` (19c),
  `specification_durability_api` (20). 19a's split guard is tooling:
  no atom (business-only rule). Chunk 20's Revisions
  (`module_simulation`, `module_internal_packages`) at the wave sync.
- **19a merged** (b1b8902e; a7985e73 conversion, 7c07cf6a the asks'
  early return, 8c9de33e the split guard). Done when met: the six
  types on their own receivers (a `front` holding them, bound once in
  `buildDurability` from a `lower` struct of concrete pointers); the
  holders are copies, transfers, shipping (`held*` gone; `heldTests`
  left, 19b's); `Game` 439 → 354 (85: the 84 plus the dead `stores`
  adapter `quality-chunk` flagged), ceiling 354; types 11/7/16/34/19/20
  methods; `transfers.go` 574 lines; the guard flags 99 declarations
  on the base, none on 19a; goldens unchanged. Transfers returns a
  `legOutcome`, `front.handOn` hands it on in today's order (all order
  tests unchanged). One order moved under D592: `endBroken` after
  `policies.apply` on a re-save (only `dur.broken`; proof in
  a7985e73). Source asks: interface `transferAsks` (with two writes,
  `ship`, `shipped`), answered by the coordinator's `durAsks{g}` until
  19b/19c; the crossing map kept on the transfer book (an escape cost
  an allocation). Saved-state checks in `decode.go`, passed to
  `transfers.decode` as a closure. Files outside Changes, compiler
  only: `boxes.go`, `losses.go`, `restore.go`, `durability_view.go`,
  `tick.go`, `subsystems.go`, `order_flow_test.go` (calls renamed,
  expectations unchanged), `docs/quality.md`. Bench (M1 method, its
  own binaries): first-server −0.8 % vs M0 after the early return
  (+5.9 % before); others within ±2 %; `BenchmarkTick` −3.6 %. For
  the gate: M1 in full; `quality-chunk` not re-run after 7c07cf6a;
  the ownership tool walks `internal/sim` ~10 times (pre-existing).
  Figures: 1 agent, 100 tool calls, 20.0M tokens in / 144k out, max
  context 287k, $9.61. Sent to the architect (19a against 19b, 19c,
  20) before 19b.
- **Architect, mid-wave** (19a against 19b, 19c, 20): ON COURSE;
  five plan lines to match the code. **Spec D623, plan v29**
  (spec-writer, 509f6855; the driver's call under the owner's
  hand-over, for the owner's end review): 19c's front keeps today's
  order (losses before the has-work test, then charge, transfers'
  ends, couriers, restores, recovery, runs, tests, ways); 19b's
  Changes widened (7 files) and Scope gains the tests holder, the
  restores' asks interface answered by an interim coordinator adapter
  (writes listed in the commit), site joins via `lower`; 19c ends
  `durAsks` and that adapter, folds `durabilityState` into the front,
  transfers returns what it shipped (the architect's option (a),
  chosen by the driver), `front.resave`; chunk 20 allows the
  coordinator's answer to durability's declared asks (site joins).
  Captures widened by the plan (19b's asks, 19c's front holding the
  records): the documentalist brings them to the code at the sync.
- **19b merged** (58957f2b; 76388dd0). Done when met: `restoreChoices`
  (17 methods, no records) and `restores` (38) on their own receivers
  in the front; no `Game`, `entryGame`, `effectGame` in `restore.go`,
  `restore_choices.go`, `holders.go`; five reads one line each in
  `durability_reads.go`; `Game` 354 → 307, ceiling 307; `restores.Hold`
  holds the tests (`heldTests` gone; order copies, transfers, tests,
  logs); planning takes `restorePlan`, a description. Restores' asks:
  `restoreAsks` (5 reads, 9 writes listed), answered by the
  coordinator's `restoreAdapter{g}` until 19c; via `lower`: `SiteBox`,
  `OwnWorkInProgress`, `ArrayLost`, `RemakeArray`, `notify`, `usedGB`,
  `capacityGB`; left as coordinator asks: `consoleAnswers` (needs
  `PlayerReaches`), `actionFailed` (one wording), which D623's
  allowance in chunk 20 covers. A restore running on the destination
  is passed to the choices as a `busy` flag (first case of the same
  switch; no cycle choices → restores). Not marked split yet (the
  losses still read `restoreState`): 19c's "last three owners".
  Planning sits on the choices, not `estimates` (`estimate.go` outside
  Changes). Files outside Changes, compiler only: three tests (calls
  renamed), architecture §3.3, §4, §6, `owners.txt`,
  `type-exceptions.txt`. Goldens, reports unchanged. Bench (M1 method):
  first-server −0.2 % vs M0 interleaved; `BenchmarkTick` ~+5 % vs base
  (348–352 vs 329–338; layout, `front` grew), for the gate.
  `restore.go` 981 lines (codec ~160 could move later). For the sync:
  `specification_sim_disk_holder` still names the `held*` holders;
  `specification_sim_restore_description` to bring to the code.
  Figures: 1 agent, 69 tool calls, 10.5M tokens in / 82k out, max
  context 212k, $4.78.
- **19c merged** (4110f699; d2dbf122, 6452c609 a staticcheck fix).
  Done when met, one figure off: `Game` 307 → 246 (−61, not "about
  68": 83 removed, 15 reads added back, 6 disk/boxlife joins and
  `HasDurability` kept on `Game` in `boxes.go`/`encode.go`, not
  durability logic; the plan's 87 likely counted `entryGame`'s four).
  The losses type takes `lossCover`, a description; the front holds
  the records (`records` embedded: 20-field limit), `g.dur` gone; the
  phase order today's (outage end, losses every tick, has-work test,
  charge, transfers' ends, couriers, restores, recovery, runs, tests,
  ways); `durAsks`/`restoreAdapter` gone, `frontAsks` answers;
  `consoleAnswers`, `actionFailed` left via `siteAsks`, answered by
  `durabilitySite{*Game}` in `site_joins.go` (D623's allowance);
  transfers return `shippedKB`, `front.move` hands it to shipping
  after the move loop (order moved under D592, proof in d2dbf122; on
  a non-finite error, which stops the game, earlier ships no longer
  run, nothing reads them); `front.resave`; the view `durabilityView{f}`;
  ransomware and outage routines of the front, `effects.go` calling.
  Losses, restore choices, restores marked split (`recovery.go` with
  restores); `durability.go`, `durability_view.go` left to the
  coordinator (registration and parts name `*Game`). Deviations
  beyond the plan: `plan` moved to `restores`, `restoreReq`/
  `restorePlan` fields exported (23, gopls) to mark the owners split;
  `restores` at 20 fields. Files outside Changes: `tick.go`,
  `encode.go` (renames, `HasDurability`; order unchanged), `state.go`,
  `site_joins.go`, `facts.go`, `result.go`, three tests. Tags for
  `rule_ransomware_event`, `rule_region_outage_event` moved to
  `durability.go`. Bench (M1): first-server −3.5 % vs M0
  interleaved, `BenchmarkTick` −0.9 %, 0 allocs. For the gate:
  `quality-baseline.json` keys `(*Game).restoreStart` (now
  `(*restores).start`) and 19a's `(*Table).record`: `make quality`
  may need a logged re-key (as D614). Cycles: restores → `frontAsks`
  → recovery → restores (the declared knot); front ⇄ view
  (back-pointer). Files at the limit: `durability.go` 600,
  `losses.go` 635, `restore.go` 1036. Figures: 1 agent, 100 tool
  calls, 17.5M tokens in / 124k out, max context 259k, $7.18.
- **Chunk 19 merged** (4110f699). No architect check before 20: 20's
  Done when already allows what 19c left (the site joins' adapter,
  the registration and save parts' calls in `sim`); 19c's items go
  in 20's briefs; the gate's review covers the wave.
- **20a merged** (a9b01a10; 39e60745). No G7. The tests' uses of
  durability's unexported names in `sim`'s tests: 789 before (the
  plan's 589 predates chunk 19), 38 after (18 the `front` type in the
  two decode-refuse tables, qualified in 20b; 4 `durabilitySection`,
  the coordinator's; 16 in `TestTransfersVisitingOrder`, moved to
  `transfers_visit_test.go`, which moves with the package). The seam:
  accessors on `front` (`front_seam.go`: `Policies()` … `Recovery()`),
  read and `Force…` methods on each owner's type in per-owner seam
  files (in the ownership table, no owner marked done);
  `TransferSeam`, `LossSeam`, `RestoreSeam` wrap their owners to keep
  them under 40 methods; record mirrors (`PolicyRec`, `CopyRec`,
  `TransferRec`, `ShipRec`, `RestoreRec` 13 fields…) with hidden
  fields; seven names exported for tests (`DumpReadMBs`,
  `ReasonSourceDown`…). `DurabilityFacts` prints the private losses
  with `%+v` (a mirror changed three order tests' literals; reverted,
  no order expectation changed). For the gate: `RestoreRec.state()`
  keeps the hidden state when `Mode` or `Phase` is "" (a silent
  default, test-only: a fix commit at the gate, fail loud); the
  baseline re-key for `(*restores).start` (did not trip
  `quality-chunk`). Figures: 1 agents, 119 tool calls, 16.6M tokens in / 95k out, max context 225k, $3.15 at API prices.
- **20b merged** (97f40370; 05bb59ed), the move, written not fresh;
  tests by the compiler only (`transfers_visit_test.go` moved
  unchanged). `internal/sim/durability` (7534 lines): `Front` (40
  methods, at the limit), `View` (~39, the reads), `Lower` (`sc` →
  `Scenario`, `groups` → `TransferGroup`). `sim` holds: `Game`'s one
  field in the embedded struct (renamed `durabilityState`, the package
  name colliding), `durabilitySection` (registration, calling
  `EncodeParts`/`DecodeParts`), `durability_reads.go` (via
  `g.front.Reads()`), `durability_aliases.go` (aliases, constants,
  `EgressFreeGB`), `durabilitySite` (`site_joins.go`), `HasDurability`,
  six disk/boxlife joins, the coordinator's calls. Moved beyond the
  plan's file list: the decoder's three source checks, the presence
  tests (`Present`, `PolicyActionReachable`), the save parts,
  `vocab.go`; `indexOfBox` deleted from `sim` (dead). Nine owners
  done; the front's and view's files the package's, no owner;
  `restoreState fields 24` exception repointed, ceiling unchanged.
  `deps_test.go`: `sim/durability` + `flow`, `ledger`, `scenario`
  (siblings: boxes, books, boxlife, clock, codec, disks, notice, site,
  traffic; also calendar, detmath, money, registry); no `rng`, no
  cycle to `sim`. **G5 cut 3: met** (the owner's report; to confirm
  at the gate). Duplicated literal `effectUnlockActions` in
  `durability/presence.go`. Architecture §2, §3.3 updated. Bench (M1
  method): first-server +0.3 % vs M0 interleaved; `BenchmarkTick`
  365.9/366.5 vs 366.3/385.1. **Merged with `quality-chunk` failing**
  (the owner's call, against the brief's done rule; logged): four
  path-key moves (`(*restores).start`, `(*Table).record`, file
  lines of `durability/losses.go`, `durability/restore.go`) and
  `go.coverage.internal/sim` 86.3 vs 88.6 (covered code left `sim`;
  attribution, as 17b's 88.0): for the gate. Figures: 1 agents, 100 tool calls, 9.8M tokens in / 59k out, max context 166k, $1.96 at API prices.

### Wave 8 gate (2026-12-17)

| Wave 8 results (D599), 2026-12-17 | Wave 8 | Wave 7 |
|---|---|---|
| Subsystems done as packages | 10 (`notice`, `clock`, `boxes`, `books`, `site`, `disks`, `boxlife`, `traffic`, `workloads`, `durability`: its nine owners done) | 9; split: durability's six |
| `Game`'s methods | 246, ceiling 246 | 439, ceiling 439 |
| Cycles among subsystems | between packages 0; inside `sim` (coordinator, market, monitoring) **0**, re-measured by the architect (map §2's method, `go/types` call graph; eight entry points hand-assigned to the coordinator); inside `durability`: logic calls 0, with record reads one cycle (copies, estimates, media, policies, shipping, transfers; MS §8 accepts), with the declared asks and the holder protocol one group (front, losses, choices, restores: by design) | 0 (durability's nine as one) |
| Types over the limit | 12 exception lines, 13 limits; `Game` 439 → 246; `restoreState` (24 fields) repointed to `durability`; none added, none raised | 13 lines |
| Bench vs M0 | M1 met. The architect, interleaved ×3, `go version -m` on both (a227d13a, 29357419): first-server 347.9 vs 368.6 (−5.6 %; without M0's 417.0 outlier +2.6 %), v03-reference +1.5 %, v04-reference +0.7 %, api-gateway +1.4 %, caps −0.6 %; `BenchmarkTick` 339.4 vs 357.2 (−5.0 %), 0 allocs | M1 met |

- **Checks** (wave worktree; AMD Ryzen 5 PRO 8640HS, host, go1.27.5,
  `GOAMD64=v1`; a coding-executor): `make lint`, `make test-race`,
  `make generate` with no diff, `make check-reports` (M2: the 8 reports
  identical, no re-record this wave), `doc-ids lint spec`: pass. `make
  quality` failed on `go.coverage.internal/sim` alone after the fixes
  (a vitest step died once, passed on rerun: transient). Fixes, each
  its commit: 2db7428d `(*Table).record` (19a's split guard,
  complexity 17, a real entry) split by record kind; 1e2f0b3d four
  baseline entries re-keyed, same or lower figures (`(*restores).start`,
  `durability/losses.go`, `durability/restore.go`), spec D624;
  0a2bdc0c `RestoreRec.state()` panics naming `Mode`/`Phase` on an
  unknown name (20a's silent default), its test, one caller naming the
  zero values it got. Coverage: attribution (`sim` 86.3, `sim/durability`
  91.9, together 88.7 vs 88.6; total 88.4 vs 88): the driver's call,
  D624 amended, the baseline moved (29357419) with the nested
  packages' figures added; `make quality-baseline` also read `avail`,
  `save`, `session` and the UI's `durability.ts` lower (noise): kept at
  their committed values by hand before the commit; `make quality`
  then passes. M3: every line at its ceiling.
- **G5, cut 3: met** in the code (the architect): `sim` holds of
  durability `Game`'s field, the registration, the coordinator's
  calls, the registry port's forwards, `durabilitySite` (two forwards),
  `durability_reads.go` (29 reads), the aliases; `boxes.go:177` routes
  `RecoveryReason`'s refusal (durability's rule, the coordinator only
  routes it).
- **Architect** (ON COURSE, no drift; 139e5699 fixes architecture.md
  §3 intro and §3.3, false against the code): **F1** `restoreState`
  (24 fields) still on the exceptions list as "removed by cut 3"; no
  chunk 21–27 removes it: a fix chunk splitting a restore's phase, leg
  and way state, or an owner ruling (G8/G9) — for G6. **F2** `Front`
  at 40 methods (12 test accessors in `front_seam.go`), `View` 39: no
  headroom for chunks 25–27; smallest correction one seam type
  (`Front.Seam()`), a fix chunk or chunk 26's scope. **F3**
  `"unlock_actions"` declared three times (`scenario/effects.go`,
  `sim/effects.go`, `durability/presence.go`): export it from
  `scenario`, a line in chunk 21 or 25. F2, F3 go to spec-writer once
  the owner rules G6.
- **Wave sync** (documentalist, 897466a4, fece1fc2): chunk 20's
  Revisions applied (`module_simulation`, `module_internal_packages`:
  three leaves and eight packages under `sim`, durability among them);
  the four captures brought to the code (`_sim_durability_receivers`,
  `_sim_restore_description`, `_sim_durability_front`,
  `_durability_api` from the exported API); `_sim_disk_holder`
  (`held*` gone) and `_package_dependencies` brought to the code; nine
  more atoms' TECHNICAL INTERFACE paths to `internal/sim/durability`
  (no meaning changed; group 10's pointer now `restore.go`, checked by
  the driver: `parts.go` keys "restores, group 10", encoded there).
  Tags moved with the files; none dangling. `atd lint` passes; no
  status changed. Drift: `_sim_durability_front` said restores before
  losses, corrected to the code (losses first, as main ran it; DRAFT,
  for the owner's review); `front_seam.go`'s comment says "nine types"
  (ten: recovery too), a later cleanup; four atoms name sim files
  gone before this wave (`reach.go`, `recovery.go`, `traffic.go`),
  left as they were. No dependency changed: no security-advisor check.
- **`doc-ids compare main v0.5.2-w8`:** 0 collisions.
- **Open for the owner:** G6 (go on to cuts 4–6, or close v0.5.2
  here); F1 (`restoreState`'s exception line); the driver's calls D623,
  D624 for the end review. F2, F3 go to spec-writer once G6 is ruled.
  Branches left: `v0.5.2-w8` (worktree kept until the merge); chunk
  branches `v0.5.2-c19a-receivers`, `-c19b-restores`, `-c19c-front`,
  `-c20a-reads`, `-c20b-move` (merged, removed at the wave's merge).

#### Wave 8 figures (`agent-stats wave 8 --md`)

### v0.5.2 wave 8

- Time: 2026-12-17 11:28 → 2026-12-17 15:34 (4h05)
- Agents: 12 · tool calls: 743 · model turns: 737
- Tokens in: 97.0M (fresh 1k, cache write 2.2M, cache read 94.9M) · out: 659k
- Max context: 287k (senior-executor: Build chunk 19a)
- Cost: $37.15 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 7ca7ca9c

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| senior-executor | 3 | 270 | 48.0M | 351k | $21.56 | 58% | 287k |
| chunk-builder | 2 | 219 | 26.4M | 155k | $5.11 | 14% | 225k |
| driver (top level) | 1 | 57 | 8.6M | 49k | $4.57 | 12% | 187k |
| architect | 2 | 96 | 8.2M | 49k | $3.57 | 10% | 139k |
| spec-writer | 1 | 18 | 1.1M | 16k | $0.91 | 2% | 79k |
| documentalist | 2 | 42 | 2.5M | 24k | $0.86 | 2% | 95k |
| coding-executor | 1 | 41 | 2.2M | 15k | $0.56 | 1% | 77k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 19a | 1 | 100 | 20.0M | 144k | $9.61 | 26% | 287k |
| 19b | 1 | 69 | 10.5M | 82k | $4.78 | 13% | 212k |
| 19c | 1 | 101 | 17.5M | 124k | $7.18 | 19% | 259k |
| 20a | 1 | 119 | 16.6M | 95k | $3.15 | 8% | 225k |
| 20b | 1 | 100 | 9.8M | 59k | $1.96 | 5% | 166k |
| outside chunks |  |  |  |  | $10.47 | 28% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 12 | 2% |  | 12k |
| doc-get | 7 | 1% |  | 28k |
| plan | 52 | 7% | 9 | 145k |
| spec | 58 | 8% | 14 | 133k |
| intent | 17 | 2% |  | 80k |
| other docs | 17 | 2% | 4 | 107k |
| source | 18 | 2% | 7 | 30k |
| checks | 4 | 1% |  | 3k |
| git | 47 | 6% |  | 84k |
| shell other | 471 | 63% | 122 | 859k |
| skills | 5 | 1% |  | 174 |
| other files | 22 | 3% | 2 | 293k |
| other tools | 13 | 2% |  | 885 |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| senior-executor | Build chunk 19a | 100 | 287k | $9.61 |
| senior-executor | Build chunk 19c | 101 | 259k | $7.18 |
| chunk-builder | Build chunk 20a | 119 | 225k | $3.15 |
| senior-executor | Build chunk 19b | 69 | 212k | $4.78 |
| driver (top level) | driver session 623fcfa0 | 57 | 187k | $4.57 |

#### Wave 8: the owner's rulings and merge (2026-12-17)

- **The owner:** "commit, merge, push; continue with cuts 4–6; F1: fix
  it". **Spec D625** (G6 done: cuts 4–6 in this release; the release
  gate after wave 11) and **D626** (F1 fixed by inserted chunk 28,
  senior, wave 9: `restoreState` split to ≤ 20 fields, its exception
  line removed; F2 in chunk 28: `Front.Seam()`, `Front` ≤ 29 methods;
  F3 in chunk 25: `"unlock_actions"` exported from `scenario`), plan
  v30 (spec-writer, 4f180df0). Wave 9 = 21, 28, 23 with κ = 2: 21
  beside 28, then 23 after 28 (in-wave edge 28 → 23: the site's
  calls inside 28's files; 23's Changes corrected). Chunk 28 is
  inserted before wave 9's preflight, which covers it (no separate
  peek). `chunk-cost`: 28 peaks 206.5k, lane 28 → 23 313.2k.
- **Merge:** `v0.5.2-w8` into `main` `--no-ff` and pushed on the
  owner's word (G3).
- **For the next driver (wave 9, fresh session):** read the model, the
  plan's header, gates, waves and deltas, and this entry. κ = 2 (21 ∥
  28, then 23). Open: the owner's end review of D619–D626; G9 at the
  release's close.

## Wave 9 — chunks 21, 28, 23 (started 2026-12-21)

Branch `v0.5.2-w9` in `/home/bastien/work/arch_gm-wt/v0.5.2-w9`, cut
from `main` c4681ff4 (the status fix: waves 5 and 7 marked merged, the
versions index brought to the code; pushed on the owner's word).
Driven from the owner's session, which started it on the owner's word
("we will continue with the next waves"). κ = 2.

### Preflight (documentalist, c6193793)

| Chunk | Verdict | Sign-off pending |
|---|---|---|
| 21 | PROCEED | none |
| 28 | PROCEED | none |
| 23 | PROCEED | none |

- **Captures** (DRAFT, architecture): `specification_sim_market_front`
  (21); `specification_sim_restore_state`,
  `specification_sim_durability_seam` (28);
  `specification_sim_site_front`, `specification_sim_site_view` (23).
  The 28 → 23 interface: every site call in durability stays on the
  concrete `*site.Hardware`; no type split off `restoreState`, nor the
  seam type, holds a site pointer.
- **Plan corrections** to spec-writer, applied before any chunk: plan
  v31, spec D627 (4797ab18): 23 also depends on 21 (both change
  `segments.go`, `boxes.go`); the three chunks' Atoms lines; chunk 28's
  ten accessors; chunk 21's file list made explicit (its coordinator
  method moves are spec-writer's calls under the hand-over, in D627,
  for the owner's end review).
- **Drift for the wave sync:** `specification_durability_api` (the
  front's accessors become `Seam()`), `specification_sim_site_api`
  (23 changes `Reads`, `Views`, `Forces`), and
  `specification_spares_and_orders_state` (stale paths since chunk 12).
- **Order:** 21a ∥ 28; 21b after 21a (21's split rule); 23 after 21b
  and 28. 21 and 28 both touch `losses_test.go` and `restore_test.go`
  on different lines: the second to merge resolves.

### Review of D619–D626 (reviewer, at the owner's request)

OKAY for the set; nothing blocks waves 9–11. D619, D620, D622–D626
sound; D621 a concern, not blocking. Three points for the owner's end
review:

1. D621 reworded MS §4 item 9, an owner-approved acceptance item (M0
   "never re-measured between cuts" → M0's revision re-run interleaved
   beside each wave's): confirm or restore.
2. D622 reads cut 3's "nothing on `Game`" as allowing one-line exported
   reads until chunk 26: confirm (G5: no cut narrowed by a log entry).
3. Cut 3 was recorded met under G5 with its exception line
   (`restoreState`, "removed by cut 3") still open (chunk 28 fixes it).
   **For G9 at the release gate:** check every "removed by cut N" line
   was removed by its cut.

### Chunk 28 merged (6526aa3c, merge 33f65452)

Senior owner; Done when met item by item: `restoreState` 19 fields;
no `restoreState` exception line (shape check exits 0); `Front` 29
methods, the test accessors and forces on `Seam`; no expectation
changed, save bytes and goldens unchanged. Chunk checks all pass,
`quality-chunk` included (`restore.go` excess 438 → 358).
Deviations: a new file `durability/restore_state.go` against "Creates:
none" (the split types kept out of the size offender `restore.go`);
the bench left for the wave gate. No port, callback or cycle added.
The `.Seam()` rewrite of the tests' calls was passed to 21a's owner
for its merge.

Figures: 1 agents, 56 tool calls, 5.4M tokens in / 34k out, max
context 128k, $2.38 at API prices.

### Chunk 21a merged (705f3c3b, merge 68eb3ce6)

Builder; the half's part of the Done when met: `signals`, `segments`,
`accounts` own types with their logic, no `*Game`; split owners with
`files` records; `market` ceiling 117 → 58; ownership and shape checks
pass; goldens and the 8 reports unchanged; bench first-server 552.0
vs 549.2 on the wave branch (+0.5 %, one pass after the last fix not
repeated). Merged 28 first: one conflict, `losses_test.go`, resolved
to `.Seam()`.

- **Red for the gate:** `quality-chunk` worsens two complexity
  entries, `accountsSave.checkAccount` and `segments.buildSegment`:
  the old `market.checkAccount` and `market.buildSegments` under new
  keys (a re-key like wave 8's D624). Dead code removed after the
  run; the full chunk gate not re-run.
- **Left for 21b:** pushes, offers, the front proper (`market` split);
  the objectives' moves to `objectives.go`, the availability's to
  `effects.go`, `consistency` to `decode.go`, the `StartPush` /
  `OpenOffer` adapters to `boxes.go`; `encodePushCount` /
  `decodePushCount`; `Game`'s count lowered by the market's share
  (246 now); tests still reach the market's private fields.
- **To the architect before 21b** (a report item that touches 21b and
  22): signals and accounts read the segments (`Active()`, `people()`,
  `seg(i)`) and the accounts command them (`setFigures`,
  `addWonOffer`) through pointers handed at build, not through the
  front; `addedAccount` handed to the accounts as a callback.
- New files beyond the plan's: `market_sections.go`,
  `segments_minute.go`, `segments_codec.go`, `accounts_step.go`,
  `accounts_codec.go` (for the wave sync: the capture's file list).
  `journeyMinute`'s fields exported for reads.

Figures: 1 agents, 134 tool calls, 26.8M tokens in / 128k out, max
context 285k, $4.64 at API prices.

### Mid-wave: the architect on 21a (spec D628, plan v32, 1b9ed6fe)

ALLOWED: inside the market a type reads and commands a sibling through
pointers handed at build, changing its state only through its own
methods; `segments` at the bottom; a knot goes through the front.
`addedAccountOf` acceptable (a peek, decode only). For chunk 22: the
callback keyed by the segment's ID, its type exported by `market`
(added to 22 by spec-writer).

### Chunk 21b merged (16e62dae, merge ed44b6b8)

Builder; checks green, `quality-chunk` passing but for 21a's two
re-keys (for the gate); goldens, reports unchanged; bench first-server
522–527 vs 507–520 on the wave branch (noise; not against M0).
`pushes`, `offers` own types, `market` the front and split; the
`market` exception line deleted; `Game` 246 → 245 (exceptions line
lowered to 245). Coordinator moves done; `startPush`, `endPushes`,
`answerOffer` kept on `Game` in a new `market_calls.go`. Choices: the
front's five fields exported (`Sig`, `Segs`, `Acc`, `Psh`, `Ofr`) for
the coordinator's reads; `pushOrigin` in no owner's list. Pointers:
`pushes` → `offers` → `segments`; no cycle.

**To the architect before 23:** `Game` lowered by 1 against a scope of
27 market methods on `Game` (Done when: "lower by the market's
share") — met or short; and the exported fields against chunks 22, 26.

Figures: 1 agents, 60 tool calls, 6.5M tokens in / 48k out, max
context 152k, $1.48 at API prices.

### Mid-wave: the architect on chunk 21 complete

1. **Done when MET.** No coordinator method in the market owners'
   files; `demand` on `journey`, `openOffer` folded into
   `entryGame.OpenOffer`; the rest coordinator methods moved; the four
   kept on `Game` (`answerOffer`, `startPush`, `endPushes`,
   `segmentsMinute`) were already joins at base, 1–4 lines each, the
   pattern of durability's joins in 19c. 246 → 245 confirmed.
2. **Exported fields: SHORTFALL, for 22b**, no owner ruling (D622
   settles front-only). 127 non-test calls `g.market.<Sig|Segs|Acc|
   Psh|Ofr>.x`, among them the market's own per-tick order from
   `tick.go`. 22b: front commands for the tick's order (ask, add the
   minute, end the minute), save-part methods, reads one line in
   `market_reads.go` (26's View), the five fields unexported. Not
   accessors returning inner pointers (D613). Sent to spec-writer for
   chunk 22's Scope and Done when.

### Plan v33 (spec D629, a41b662e)

Chunk 22 (wave 10) takes the market front's exported fields as counted
work: 161 reaches (127 `g.market.<field>.x`, 31 `m.market.<field>.x`
in `observables.go`, 3 `&g.market.Segs` handed out); the front runs
the tick's order, save parts, one-line reads; fields unexported; Done
when: no exported field on the front, the coordinator calls no inner
type's method. 22 projected 237.5k peak (split 22a/22b holds); the
chain 22 → 24 → 25 377k: **24 and 25 get their own owners.**

### Chunk 23 merged (dd255aff, merge b83caae2)

Builder; Done when met item by item (site's 132 methods and 27 fields
shared out among ten inner types and the front; `Reads`, `Views`
gone, one `site.View`; owners done; both exception lines gone; no
behaviour change: goldens, 8 reports, save bytes unchanged). Checks
green but for 21a's two re-keys. Bench first-server parity (563–569
base vs 561–567; the machine slower than at M0's 343.9).

- Deviations: one commit, not 23a/23b (the halves interlock); `Arrays`
  and stateless `Inventory` beyond the plan's types (`Parts` would
  have had 67 methods; it sits at 40); constructors free functions in
  each owner's files; files outside the lists (`disks`, `boxlife`,
  durability's site calls, `traffic/marks.go`, `sim` callers).
- **For the gate's structural review:** callers outside `site` reach
  the inner types through accessors (`hardware.Parts().X()`), the
  pattern D629 refused for the market's front (D613: no accessor
  returning an inner pointer); `Forces` a struct of inner-type
  pointers. Chunk 26 (views) depends on the answer.
- For the sync: `specification_sim_site_api`,
  `specification_hardware_instants_queue`,
  `specification_spares_and_orders_state` stale.
- Context: the builder reached 314k at 100 tool calls (past the
  ~250k watch line, under 350k).

Figures: 1 agents, 100 tool calls, 21.6M tokens in / 177k out, max
context 314k, $4.67 at API prices.

### Wave 9 gate (2026-12-21)

| Wave 9 results (D599), 2026-12-21 | Wave 9 | Wave 8 |
|---|---|---|
| Subsystems done as packages | 10 (unchanged: wave 9 made types, no package; the site's eleven inner owners and `sitefront` done inside `site`; the market's six owners split inside `sim`) | 10 |
| `Game`'s methods | 245, ceiling 245 (fields 25/25) | 246 |
| Cycles among subsystems | carried: 0 (not a re-measure gate; the architect: `deps_test.go` unchanged, no cycle among the site's or the market's pointers) | 0 |
| Types over the limit | 9 lines, all at ceiling; removed: `site.Hardware` methods 132, `market` methods 117, `site.hardwareState` fields 27, `durability.restoreState` fields 24 | 12 lines |
| Bench vs M0 | M1 met: means, three interleaved rounds, M0 a227d13a vs wave 8dc3cc23 (`go version -m`, unmodified): first-server +1.4 %, v03-reference +4.1 % (worst), v04-reference +2.4 %, api-gateway +2.8 %, caps 0.0 %; `BenchmarkTick` 429.8 vs 442.2 (+2.9 %), 0 allocs; the host loaded (absolute figures above M0's recorded) | M1 met |

- **Checks** (wave worktree; AMD Ryzen 5 PRO 8640HS, host, go1.27.5,
  `GOAMD64=v1`; a coding-executor): `make lint`, `make quality` (three
  runs; one vitest `ECONNREFUSED :3000`, passed on rerun: transient),
  `make test-race`, `make generate` no diff, M2 `make check-reports`
  (8 identical, no re-record this wave), `doc-ids lint spec`: pass.
  Fix 8dc3cc23: two baseline entries re-keyed under D624's precedent,
  same or lower (`(*market).checkAccount` 27 → `(accountsSave).checkAccount`
  27; `(*market).buildSegments` 29 → `(*segments).buildSegment` 25); no
  other figure moved. M3: every line at its ceiling.
- **G5, cut 5: met** (the architect): no `site` type over a limit
  (`Parts` 40, `Power` 33, `Work` 29, `Orders` 29, …); `reads.go`,
  `views.go` gone; eleven owners and `sitefront` done. Cut 4 closes
  at chunk 22.
- **Architect: DRIFT, one finding.** **F1** `site.View`'s nine
  accessors returned inner-type pointers (D613, D612; chunk 26's test
  would fail): fixed cbc30143 (accessors deleted, `Observable` kept;
  the stale `applyArrival` comment fixed); chunk 26 revised. Rulings
  (plan v34, 9b0218e5): **D630** the site's reads to read-only callers
  through one value view per inner type on `site.View`; **D631** the
  site's inner types are its API (182 calls, all downward, writes
  through owners' methods), not the market's D629 shortfall; **D632**
  `Parts` stays at 40, new parts reads on `Inventory`. 51ef3d89 fixed
  architecture.md §2, §3.2 (false statements); §3.3, §3.4 true.
- **Wave sync** (documentalist, 1671fc4e): nine DRAFT atoms brought to
  the code (the five captures; `_sim_site_api` rewritten to D631, its
  read list for a human's read; `_durability_api` to `Seam()`;
  `_hardware_instants_queue`, `_spares_and_orders_state` paths); tags
  on twelve files; no Revisions due (21, 23, 28 carry none); no status
  change; `atd lint` passes. Drift left: `_sim_site_view` against
  `Hardware`'s eleven exported accessors (D631 for commanders; chunk
  26's value views for read-only callers: the atom to say so at 26);
  `_sim_market_front` records D629's temporary exported fields (22b);
  `ancestry_complete: false` on the market and site front atoms.
  Candidates for REVIEW: `_restore_state`, `_durability_seam`,
  `_site_front`.
- `doc-ids compare main v0.5.2-w9`: 0 collisions.
- **For the owner:** the merge (G3); the end review now holds D619–D632
  (D627 spec-writer's file calls for chunk 21, D628–D632 the
  architect's structural rulings) and the reviewer's three points
  (above); nothing blocks wave 10.
- **For the next driver (wave 10):** chunks 22 (22a, 22b; D629: the
  161 reaches into the market's inner types undone, fields
  unexported; the `addedAccountOf` callback keyed by segment ID,
  D628), then 24 and 25 **each with its own owner** (the chain is
  377k). D632 binds 24–27. κ = 2.

### v0.5.2 wave 9

- Time: 2026-12-21 11:14 → 2026-12-21 14:01 (2h47)
- Agents: 16 · tool calls: 621 · model turns: 620
- Tokens in: 80.6M (fresh 1k, cache write 1.8M, cache read 78.8M) · out: 544k
- Max context: 314k (chunk-builder: Build chunk 23)
- Cost: $23.42 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 623fcfa0

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| chunk-builder | 3 | 294 | 54.9M | 353k | $10.79 | 46% | 314k |
| driver (top level) | 1 | 51 | 7.7M | 46k | $3.67 | 16% | 180k |
| spec-writer | 4 | 63 | 3.7M | 32k | $2.62 | 11% | 85k |
| senior-executor | 1 | 56 | 5.4M | 34k | $2.38 | 10% | 128k |
| architect | 3 | 55 | 3.3M | 31k | $2.25 | 10% | 90k |
| documentalist | 2 | 54 | 3.4M | 34k | $1.12 | 5% | 92k |
| coding-executor | 2 | 48 | 2.3M | 14k | $0.59 | 3% | 66k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 21a | 1 | 134 | 26.8M | 128k | $4.64 | 20% | 285k |
| 21b | 1 | 60 | 6.5M | 48k | $1.48 | 6% | 152k |
| 23 | 1 | 100 | 21.6M | 177k | $4.67 | 20% | 314k |
| 28 | 1 | 56 | 5.4M | 34k | $2.38 | 10% | 128k |
| outside chunks |  |  |  |  | $10.26 | 44% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 17 | 3% |  | 17k |
| doc-get | 14 | 2% |  | 35k |
| plan | 62 | 10% | 11 | 201k |
| spec | 47 | 8% | 7 | 128k |
| intent | 16 | 3% | 4 | 59k |
| other docs | 11 | 2% | 4 | 118k |
| source | 21 | 3% | 16 | 27k |
| git | 51 | 8% |  | 157k |
| shell other | 349 | 56% | 120 | 782k |
| skills | 8 | 1% |  | 285 |
| other files | 9 | 1% | 4 | 89k |
| other tools | 16 | 3% |  | 1k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| chunk-builder | Build chunk 23 | 100 | 314k | $4.67 |
| chunk-builder | Build chunk 21a | 134 | 285k | $4.64 |
| driver (top level) | driver session 717ab7b1 | 51 | 180k | $3.67 |
| chunk-builder | Build chunk 21b | 60 | 152k | $1.48 |
| senior-executor | Build chunk 28 | 56 | 128k | $2.38 |

#### Wave 9: merged (2026-12-21)

- **The owner:** "ok" to the merge and push. `v0.5.2-w9` merged into
  `main` `--no-ff` as 54c00046 and pushed (G3). Worktrees and the
  wave's branches removed.
- **For the next driver (wave 10, fresh session):** read the model,
  the plan's header, gates, waves and deltas, the wave 9 gate entry's
  last bullets and this one. κ = 2. Open: the owner's end review of
  D619–D632 and the reviewer's three points; G9 at the release's close.

## Wave 10 — chunks 22, 24, 25 (started 2026-12-21)

Branch `v0.5.2-w10` in `/home/bastien/work/arch_gm-wt/v0.5.2-w10`, cut
from `main` 1864213a (wave 9 merged and logged). Driven from a fresh
owner's session, on the owner's word ("we're ready for wave 10"). κ = 2.
Before it, on the owner's word: the old agent worktree
`.claude/worktrees/agent-a4f270c3681cd4f34` (ux D492, v0.5 specimens,
fully merged via `v0.5-prep`) removed with its branch; the merged
branches `v0.5-prep` and `v05-more-boxes` deleted. The stash "v0.5.2
wave 1: chunk 2 recorded" is kept.

### Preflight (documentalist, 6577d11a)

| Chunk | Verdict | Sign-off pending |
|---|---|---|
| 22 | PROCEED-WITH-SIGNOFF-PENDING | STABLE architecture atoms revised (`module_simulation`, `module_internal_packages`, `specification_package_dependencies`): covered by the plan's Revisions |
| 24 | PROCEED-WITH-SIGNOFF-PENDING | `module_internal_packages`: covered by the plan's Revisions |
| 25 | PROCEED-WITH-SIGNOFF-PENDING | `module_registry`: covered by the plan's Revisions |

- **Captures** (DRAFT, architecture): `specification_sim_market_api`
  (22), `specification_sim_monitoring_source` (24),
  `specification_sim_registry_ports` (25).
- **Plan corrections** to spec-writer, applied before any chunk: plan
  v35 (a4efc624), spec D633 (the six corrections: atoms and Revisions
  of 22, 24, 25; chunk 25's `scenario` constant export and durability's
  constant removal made explicit) and D634, decided in the owner's
  stead: `monitoring.Source` names no model or subsystem type; such a
  source is an adapter in `sim`; its exact signature is the chunk
  owner's. For the owner's end review.
- **For the wave sync:** `specification_sim_market_front` rewritten
  after 22b and checked against `specification_sim_market_api`;
  `specification_sim_monitoring_source` brought to D634 (chunk 24's
  Revision); `specification_package_dependencies` already behind
  `deps_test` (`site` → `rng`, `hardware`; `disks` → `flow`, `ledger`);
  `ancestry_complete: false` on the market front atom unchanged.
- **Order:** 22a, then 22b; then 24 ∥ 25, each its own owner.

### Chunk 22a merged (1bce3472, merge 6b95b8fb)

Builder; the half's part of the Done when met: no test reads the
market's insides (the five fields), forced states through `Force…`
methods (`TestNoGameCodeCallsAForce` passes), expectations unchanged.
Chunk checks all pass, `quality-chunk` included; no bench (tests only).
Choices where the spec is silent: test handles in `*_seam.go` as
values over a hidden pointer (D613); `SegSeam` embeds
`*customers.Segment`, `SignalLine`/`Social` return `*customers.*`
(leaf types); `AccountsSeam` its own type (`accounts` at 40). Left for
22b: private names the tests still use (`pushOrigin`, `originEvent`,
`originOffer`, `OfferStatus`, `Receivable`). No dependency or cycle
added. Sent to the architect before 22b (the seam's shape against
22b's end state and 24–27).

Figures: 1 agents, 71 tool calls, 7.3M tokens in / 50k out, max
context 160k, $1.61 at API prices.

### Before 22b: the architect's check, plan v36, chunk 29 inserted

- **Architect** (on 6b95b8fb): NOT ON COURSE. The seam's handles hold
  as a shape, but D629's "one front method per read" would give the
  front ~75 methods (~95 with the seam): 22b's "no type over the
  limits" could not be met. Proposed R1 (its structural call, no owner
  gate): reads through one read-only value view per inner type, the
  front keeping commands, the tick order and one save-parts entry; and
  nine changes for 22b (the seam behind one test-only entry, named
  Force writes, no inner pointer by any route, no unexported or untyped
  results, `ContractOf` gone, the front ≤ 40, `ForcePipelineTrace` on
  the seam). Nothing further for 24–27.
- **Spec-writer:** plan v36 (9de4f22c), spec D636 (R1, the architect's)
  and D637 (decided in the owner's stead: 22b reshapes the API in
  `sim`; the move is **inserted chunk 29**, the third part of chunk 22;
  `chunk-cost plan` 22b 255.7k, 29 278.7k, together 411.6k over 380k).
  Wave 10 is now 22, 29, 24, 25: 22b, then 29, then 24 ∥ 25 (both now
  depend on 29); G5 cut 4 ends at 29; chunk 26's market part forwards
  the views.
- **Documentalist** (a75bf826): `specification_sim_market_api` revised
  to D636/D637; the peek over inserted chunk 29: PROCEED (its files are
  chunk 22's, covered by the preflight). For the syncs:
  `specification_sim_market_front` checked against the code after 22b;
  the api atom's "the five types stay unexported" re-read after 29.
- 22a's Record line corrected: the private names are chunk 29's to
  export.
- For the owner's end review: D633, D634, D636, D637.

### Chunk 22b merged (250fe6ed, merge d4be7243)

Builder; Done when met item by item: fields unexported, the coordinator
reaches no inner method or front field (ownership check, owners split);
front 31 methods (`MarketSeam` 26, `SaveParts` 31; `accounts` 39,
`segments` 39, `pushes` 38); five value views, one line per read in
`market_reads.go`; one save-parts entry; `seamOf` guarded by
`TestNoGameCodeCallsAForce`; named Force writes, `SegSeam` by value;
no callback or hand-over gives out an inner pointer; `JourneyMinute`,
`PushOriginKind`; `ContractOf` gone; `AddedAccountOf` keyed by segment
ID; save bytes, goldens and reports unchanged. Chunk checks pass,
`quality-chunk` included (three dead functions removed).
Choices and deviations, for the gate's architect: ending the minute
stays two commands (`RecordMinute`, `ResetMinute`: the conditionals and
`workloads.Minute()` read between them); `AddMinute` reorders the
pushes' and segments' integrals before the boxes' metering, commuting
(proof in the commit); `seg(i)` kept between sibling types (D628);
`market_save.go` added; the signals seam returns copies; architecture
§3.4 updated. For chunk 29: `pushOrigin` in `StartPush`'s signature
(already in 29's exports); `encoder`/`decoder` are `sim`'s aliases of
`codec`'s, renamed by the move as `durability` did (driver checked).
Bench: one run 345.5 vs M0 343.9 ns/tick, two noisy runs after; the Go
benchmarks not run: M1 at the gate.

Figures: 1 agents, 112 tool calls, 16.4M tokens in / 83k out, max
context 214k, $2.98 at API prices.

### Chunk 29 merged (1dbc3f91, merge cb7ddd11)

Builder; Done when met: the market's types, front, views and seam in
`internal/sim/market`, which imports no `sim` (`go list`); `sim` holds
the field, the front calls, the section wiring and the one-line reads
(`Offers()` adds the effects' words, as before); no exported field;
`SeamOf` called by no non-test file; no unexported type in an exported
signature (`traffic.PathStep`, `traffic.Handle`); six owners done with
`files`; `deps_test` widened (`flow`, `ledger`, `rng`, `scenario`); save
bytes, goldens, the 8 reports unchanged. **G5, cut 4: met** by the
chunk; to confirm at the gate.
Deviations, for the gate's architect: nine of the ten listed tests stay
in `sim` (they drive a `Game`; durability's precedent); two
consumer-defined ports `market.EventBook` and `market.Reads` for what
`sim` owns (the events, the validator's reads), an interface the
preflight did not capture; `sim`'s own `eventOrigin` for a fired event
(not a push); `sim.OfferInfo` embeds `market.OfferInfo`; `HasEffect`,
`CustomersText`, two effect constants and `RenewalDraw` moved to
`market`. Risk: `EventBook.Event(i)` copies a small struct per call in
`dueAnnouncements`, per event per tick (no allocation).
**For the gate:** `quality-chunk` fails at merge: `sim` coverage 84.7
vs 86.3 (the market's coverage counts in its own package, as wave 8's
durability, 29357419) and two moved complexity entries
(`accountsSave.checkAccount`, `segments.buildSegment`; as 8dc3cc23).
Bench: `archgm bench` first-server, interleaved with a `v0.5.2-w10`
build, best of three 369.3 vs 353.3 ns/tick (+4.5 %); vs M0 343.9 the
best run 360.8 is +4.9 %; the Go benchmarks equal, 0 allocations.
M1 by its method at the gate.

Figures: 1 agents, 94 tool calls, 9.6M tokens in / 48k out, max
context 154k, $1.80 at API prices.

### Chunk 25 merged (210d6ba5, merge 65b2afec)

Builder (beside 24, κ = 2); Done when met: no `content` entry changed;
each adapter method one command (`ports.go`); `registry.Game` five
ports, same methods; `unlock_actions` declared once in `scenario`
(guard test fails on the old code); goldens, reports, streams
unchanged. Chunk checks pass but the wave's known `quality-chunk` items
(`sim` coverage 84.8, the two moved complexity entries); two tests
added for the adapters' refusals and the one-declaration rule. Bench
interleaved best of three: wave branch 607.0, chunk 599.7 (noisy runs,
600–850: the machine was shared with chunk 24).
Choices, for the gate's architect: the methods' split among the five
ports; `drawDuration` left in the adapter for `CutPower`,
`StartOutage`, `RegionOutage`; the rebuild's console check moved to
`site` (`ConsoleAnswers`, `RebuildArray` taking `site.Reacher`, `sim`
passing `&g.boxlife`); a rebuild from afar with no console now also
runs `afterSite` (no facts; goldens and sweep unchanged);
`durability` now imports `scenario` (allowed). No cycle.

Figures: 1 agents, 53 tool calls, 4.0M tokens in / 29k out, max context 102k, $0.92 at API prices.

### Chunk 24 merged (24a 9fbc5648, 24b b161217a + 3cfa91be, merge 2d68ff36)

Builder (beside 25, κ = 2; merged second, no conflict); Done when met:
the alert engine in `internal/sim/monitoring` on its own types, its
rules' section encoded there; `obsPorts` gone; the package imports
`calendar`, `money`, `codec`, `clock` only (no subsystem, no model
package, no `sim`); `monitoring.Source` = `Read(r Ref, at int64, player
bool) Value`, naming only monitoring's types (spec D634); `sim` keeps
the adapters (`monitoring_sources.go`), `obsBuilder`, the aliases, the
one-line reads, `QueueAlert`, `alertStep`, the conditionals; `monitoring`
done; goldens and the 8 reports unchanged.
Checks: the chunk list passed before merge (1008 tests), targeted
re-runs after the `nameLength` split; after merge only build, vet,
`./internal`, `monitoring`, `tools/quality`: the full suite runs at the
gate. `Game` hit 246 against its ceiling 245 once; the list-building
became `obsBuilder`, back to 245. `quality-chunk`: `sim` coverage 84.2
(the moved coverage); staticcheck 8 vs 7 fixed, not re-run by
`quality-chunk`; the two moved complexity entries are 29's.
Choices, for the gate's architect: `Ref.Kind` from one shared `obsKind`
enum in `sim`; a segment's activity a func at `Open`, not a port; the
disks source gives the percent and the flag, `sim` builds the `Value`.
For the sync: `deps_test.go`'s `sim/monitoring` entry still allows
`detmath`, `registry`, `notice` the package does not use (not narrowed).
Bench interleaved best of three: base 572.3, chunk 560.0 ns/tick.

Figures: 1 agents, 67 tool calls, 6.3M tokens in / 48k out, max
context 128k, $1.41 at API prices.

### Wave 10 gate (2026-12-21)

| Wave 10 results (D599), 2026-12-21 | Wave 10 | Wave 9 |
|---|---|---|
| Subsystems done as packages | **12** (`clock`, `notice`, `boxes`, `books`, `site`, `disks`, `boxlife`, `traffic`, `workloads`, `durability`, `market`, `monitoring`); all 35 owners in `owners.txt` done, none split or pending | 10 |
| `Game`'s methods | 244, ceiling lowered 245 → 244 (a229da9e); fields 25/25 | 245 |
| Cycles among subsystems | re-measured by the architect (map §2's method, wave 8's `go/types` tool; seven entry points hand-assigned to the coordinator): between packages 0; inside `sim` **0** (no subsystem left in `sim`: 346 coordinator functions, 4 joins, 0 owner edges); four upward ports counted as edges to their declaring package (`market.EventBook`, `market.Reads`, `monitoring.Source`, `site.Reacher`), none a cycle; durability's internal cycle (MS §8) carried | 0 (carried) |
| Types over the limit | M3: every line at its ceiling (`live.Game`, `scenario` decoder and semantics, `session.Session`, `validate.Run`, `view.Document`, `sim.Game`); none removed; no `market` or `monitoring` line | 9 lines |
| Bench vs M0 | **M1 not met on a loaded host** (see below): first-server +8.9 % (best +7.9 %), v04-reference +13.8 % (an outlier; best +7.3 %), v03-reference +2.1 %, api-gateway +0.7 %, caps +3.7 %; re-run five rounds beside wave 9's head: first-server +3.7 % on M0, +0.4 % on 54c00046; v04-reference +5.1 % on M0, +3.2 % on 54c00046 | M1 met |

- **Checks** (wave worktree; AMD Ryzen 5 PRO 8640HS, host, go1.27.5,
  `GOAMD64=v1`; a coding-executor): `make lint`, `make quality` (2339
  Go tests, goldens and sweep included), `make test-race`, `make
  generate` no diff, M2 `make check-reports` (8 identical, no re-record
  this wave), `doc-ids lint spec`: pass. Fix 100fabcb under D624's
  precedent: `sim` coverage read at 84.4 (market's and monitoring's
  covered code moved), new entries `sim/market` 89, `sim/monitoring`
  89.5; `checkAccount` 27 and `buildSegment` 25 re-keyed to
  `internal/sim/market/`, same complexity; Go coverage total 88.5 vs
  88.4. M3 a229da9e: `Game` methods ceiling 245 → 244.
- **M1** (D621's method: M0 a227d13a and the wave a229da9e, both plain
  `go build`, `go version -m` unmodified, three interleaved rounds):
  first-server 347.1 → 377.9, v04-reference 1108.1 → 1260.8 ns/tick,
  both past 5 % even at best of three. Five more rounds, M0 / 54c00046
  / wave, on a host ~25 % loaded: wave 10's own share +0.4 %
  (first-server) and +3.2 % (v04-reference) over wave 9's head, which
  already sat ~3 % over M0. Chunk 29's +4.5 % did not reproduce as a
  step. Go benchmarks (recorded, not gating; allocations unchanged:
  `BenchmarkTick` 0): `Tick` 416.8 / 434.4 / 475.3 (M0 / w9 / w10),
  `TickV03Reference` 1276 / 1237 / 1400, the twelve others equal or
  faster (`TickCapsRestoring` −15 %); spread large (`Tick` 416–501
  across rounds). **Re-measure on an idle host pending**: at 18:43 the
  host ran another project's checks (`db_audit_gm` `gmctl check`, a
  postgres at 93 %), not this session's. **For the owner.**
- **G5, cut 4: met** (the architect): no `market` type over a limit
  (`accounts` 39, `segments` 38, `pushes` 38, `offers` 36, `signals` 23;
  `Market` 31, `SaveParts` 31, `MarketSeam` 26); no exceptions line
  names `market`; largest file 482 lines.
- **Architect: DRIFT (minor), fixed as plan changes**, no fix chunk.
  F1 `SegmentsView.AnniversaryBills` writes (`Groups.Settle`); F2
  `SegView.Groups()` returns `*ledger.Groups`; F3 `JourneyView.Path()`
  returns its slice; F4 `Game.Offers()` is a join; F5 two routes to the
  views; F6 (chunk 27) `eventBook` handed by value at build,
  `drawDuration` a decision in the adapters; F7 `deps_test.go` allows
  more than `market`, `monitoring` use. Accepted: 22b's choices, 29's
  two ports (uncaptured: recorded by the sync), 25's five ports and
  the console check in `site`, 24's `Source` and `obsKind`.
  architecture.md fixed d5620805 (§3 "no subsystem left in `sim`",
  §3.2, §3.4). Plan v37 (b122e887): **D638** (F1–F3, F5, the
  architect's: chunk 26, its ownership test following a view's calls
  down its package and counting a slice or map as a pointer), **D639**
  (F4), **D640** (F7 into chunk 26; `intText` left), **D641** (F6 into
  chunk 27); all three decided in the owner's stead. `chunk-cost plan`:
  26 ~229k, 27 ~197k, no split. Chunk 26's files grew past what
  wave 10's preflight saw: wave 11's preflight covers them.
- **Wave sync** (documentalist, ed1fa85b): Revisions applied
  (`module_simulation`, `module_internal_packages` ten packages,
  `specification_package_dependencies` to the code,
  `specification_sim_market_api` with `EventBook`/`Reads` recorded,
  `specification_sim_market_front` to "in the market package",
  `specification_sim_monitoring_source` to D634 as built,
  `specification_sim_registry_ports` the five ports); six link tags;
  `atd check` 26/26 with tests, no `NO_TESTS`. Drift left: F1–F3 in
  the api atom until chunk 26; `ancestry_complete: false` on the
  market front atom, caused upstream (three business atoms). No
  status advanced, no REVIEW candidates.
- `doc-ids compare main v0.5.2-w10`: 0 collisions.
- **For the owner:** M1 (above); the merge (G3); the end review now
  holds D619–D641 (D633, D634, D637, D639–D641 decided in the owner's
  stead; D636, D638 the architect's) and the reviewer's three points.
- **For the next driver (wave 11):** chunks 26 (its split rule: 26b
  carries the market corrections, `deps_test` narrowing and the
  ownership test) then 27 (F6); `make e2e` at wave 11's gate. G9 at
  the release's close. Branch `v0.5.2-c25-registry-ports` was left by
  its owner: removed with the wave's branches.

### v0.5.2 wave 10

- Time: 2026-12-21 15:52 → 2026-12-21 18:42 (2h50)
- Agents: 15 · tool calls: 727 · model turns: 717
- Tokens in: 70.6M (fresh 1k, cache write 1.7M, cache read 69.0M) · out: 459k
- Max context: 214k (chunk-builder: Build chunk 22b)
- Cost: $21.07 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 717ab7b1

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| chunk-builder | 5 | 397 | 43.6M | 258k | $8.72 | 41% | 214k |
| driver (top level) | 1 | 52 | 7.8M | 47k | $3.80 | 18% | 190k |
| architect | 2 | 86 | 6.9M | 47k | $3.32 | 16% | 135k |
| spec-writer | 3 | 70 | 4.8M | 52k | $3.17 | 15% | 100k |
| documentalist | 3 | 80 | 5.6M | 40k | $1.56 | 7% | 108k |
| coding-executor | 1 | 42 | 2.0M | 15k | $0.51 | 2% | 66k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 22a | 1 | 71 | 7.3M | 50k | $1.61 | 8% | 160k |
| 22b | 1 | 112 | 16.4M | 83k | $2.98 | 14% | 214k |
| 24 | 1 | 67 | 6.3M | 48k | $1.41 | 7% | 128k |
| 25 | 1 | 53 | 4.0M | 29k | $0.92 | 4% | 102k |
| 29 | 1 | 94 | 9.6M | 48k | $1.80 | 9% | 154k |
| outside chunks |  |  |  |  | $12.36 | 59% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 15 | 2% |  | 16k |
| doc-get | 10 | 1% |  | 29k |
| plan | 80 | 11% | 13 | 205k |
| spec | 51 | 7% | 10 | 132k |
| intent | 26 | 4% | 8 | 93k |
| other docs | 12 | 2% | 1 | 170k |
| source | 19 | 3% | 13 | 48k |
| git | 57 | 8% |  | 170k |
| shell other | 428 | 59% | 127 | 943k |
| skills | 7 | 1% |  | 248 |
| other files | 2 | 0% | 2 | 671 |
| other tools | 20 | 3% |  | 2k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| chunk-builder | Build chunk 22b | 112 | 214k | $2.98 |
| driver (top level) | driver session 6d5fa9c6 | 52 | 190k | $3.80 |
| chunk-builder | Build chunk 22a | 71 | 160k | $1.61 |
| chunk-builder | Build chunk 29 | 94 | 154k | $1.80 |
| architect | v0.5.2 wave 10 structural review | 68 | 135k | $2.42 |

#### Wave 10: merged (2026-12-21)

- **The owner:** "ok commit merge push" with M1 left open: the
  re-measure on an idle host carried to wave 11's gate (M1 there
  against M0 and against wave 10's head). `v0.5.2-w10` merged into
  `main` `--no-ff` and pushed (G3). Worktrees and the wave's branches
  removed (`v0.5.2-c25-registry-ports` included).
- **For the next driver (wave 11, fresh session):** read the model,
  the plan's header, gates, waves and deltas, the wave 10 gate entry's
  last bullets and this one. κ = 2. Open: M1 (above); the owner's end
  review of D619–D641 and the reviewer's three points; G9 at the
  release's close.

## Wave 11 — chunks 26, 27 (started 2026-12-21)

Branch `v0.5.2-w11` in `/home/bastien/work/arch_gm-wt/v0.5.2-w11`, cut
from `main` f31bf677 (wave 10 merged, logged and pushed). Driven from a
fresh session on the owner's word ("let's work on next wave"). κ = 2,
moot: 26 → 27 is a chain. The last wave of v0.5.2; the release gate
follows.

- **The owner, at the wave's start:** wave 10's open M1 re-measure is
  dropped; after this wave, an overall code review and a new batch of
  measurements, then a wave of fixes if need be; `make e2e` run now as
  a baseline on f31bf677; the remaining open questions (D619–D641 and
  the reviewer's three points) go to a `reviewer`, judged against the
  version's goal (the engine's refactor) and the app's (an
  architecture/SRE teaching game), whose verdict the owner accepts.

### Preflight (documentalist, 56469b40)

- **Verdicts:** 26 PROCEED, 27 PROCEED; no sign-off pending.
- **Capture:** `specification_sim_package_views` (DRAFT, architecture,
  parent `req_quality`: the parent is the documentalist's choice, for
  the owner's end review).
- **Governing, beyond the Atoms lines:** 26 `specification_sim_site_view`,
  `specification_sim_market_api`, `specification_sim_market_front`,
  `specification_sim_durability_front`, `…_receivers`,
  `specification_sim_monitoring_source`, `specification_package_dependencies`,
  `specification_quality_shared_lists`; 27 `specification_sim_registry_ports`,
  `specification_sim_market_api`, `specification_availability_state`,
  `specification_objective_mode`, `specification_conditional_event_state`,
  `specification_sim_site_api`. D638–D641's five corrections confirmed
  still to do at f31bf677.
- **Plan corrections** to spec-writer before any chunk: 26's Changes
  (the getters' callers `boxes.go`, `calls.go`, `flow_layout.go`,
  `workloads_game.go`, `objectives.go`, `queue.go`, `ports.go`), 26's
  Shared (the exceptions list, the ownership table), both chunks'
  Atoms (`module_view` and `module_availability` are the wrong atoms),
  27's Changes (`effects.go`, the availability type), 26's Creates
  named per file, the Revisions lines.

### The owner's end review, delegated (reviewer, 2026-12-21)

**OKAY**, accepted as the owner's ruling (the owner's word: "I'll
accept its verdict"). D619–D641 all confirmed (D635 a numbering gap,
no ruling); the three points of the earlier review confirmed: D621's
rewording of MS §4 item 9 stands (wave 10's M1 set aside does not
waive the release gate's M1, best of three on an idle host); D622's
reading of cut 3 stands (the reads close at chunk 26, cut 6); G9's
check suffices (the only "removed by cut N" lines left are
`sim.Game`'s two, cut 6). Notes: D631 ties callers to the site's inner
split (v0.7.1 touches more call sites; the alternative was worse); the
bench trend (~3 % over M0 at wave 9) matters for v0.6.1.
**Raised:** `Game` at 244 methods / 25 fields against 40 / 20; chunks
26 and 27 as planned leave `site_joins*.go` (~57) and `boxes.go` (~23)
on it, so 27 would end far above 40 and come to the owner under G8.
Sent to the architect for an estimate before chunk 26 starts.

### Plan v38 (spec-writer, 07353b03)

The preflight's six corrections applied, plus three files the
preflight missed (`monitoring.go`, `conditions.go`,
`site_joins_orders.go`: `Game`'s one-line reads of `monitoring` and
`site`). Chunk 26: view files named (new in `boxes`, `books`,
`boxlife`, `disks`, `monitoring`; `durability` and `site` extended;
`market.View` in `market_views.go`; none in `traffic` or `workloads`,
whose reads are joins), Revisions line added, peak ~282k (no split).
Chunk 27: `effects.go` in Changes, `availability.go` created (the type
and its own methods), atoms fixed, Revisions line added. **D642**
decided in the owner's stead (no view in `traffic`/`workloads`;
`availability.go`): cheap to reverse, for the owner's end review. For
the wave sync: `specification_sim_package_views` says "each subsystem
package that holds state has one view": narrow to "each package `Game`
reads through".

### `Game`'s end count (architect, before chunk 26)

Estimate (grep-based): 244 methods today; as planned ~150–180 after
26 and ~95–130 after 27. ~91 one-line forwards, ~45 joins across
owners, ~32 phases and queue, ~12 save list, ~10 builders, ~55 chunk
27's types, 9 notices. Fields 25, ~33 if each view embeds alone.
- **Gap A (structural, the architect's call):** chunk 26 as worded
  keeps the site's ~32 forwards on `Game` (Go promotes through
  embedded fields, not through returned values): `site.View` and
  `market.View` embed their per-type value views so the reads are
  promoted with callers unchanged; the views grouped in one embedded
  struct for the field count; 26 checks no two views share a
  promoted name. To spec-writer before 26.
- **Gap B (the owner's: an MS §10.4 amendment):** the ~45 joins have
  no home in the spec; proposed a read-only join type in `sim`,
  embedded, plus notices onto `noticeOutbox` and builders into `New`'s
  functions, as an inserted chunk after 27; G8 then at ~50. Sent to a
  reviewer under the owner's delegation.
- **Gap B ruled** (reviewer, under the owner's delegation): **CONFIRM**
  with conditions: two join types (player-facing; validator/result),
  each holding the subsystems' pointers or views, never `*Game`,
  listed as split owners in the ownership table, under chunk 26's view
  rule; embedded, callers and goldens unchanged, `Game`'s fields
  ceiling not raised; notices onto `noticeOutbox`, builders into
  `New`'s functions. No per-tick cost (the joins are called from
  outside `sim`). D639 re-worded, not reversed. Now, not in the fix
  wave, so G8 reaches the owner at ~50 with the review seeing the
  final shape. To spec-writer with gap A: plan v39, inserted chunk 30
  (after 27; G5 cut 6 and G8 move to it).
- **e2e baseline** (f31bf677, wave worktree, host): `make e2e` 294
  passed, 8 skipped, 0 failed (7.1 min, Chromium and Firefox).

### Plan v39 (spec-writer, d9d18e6b)

D643 (gap A: `Game` embeds one `packageViews` struct; `site.View` and
`market.View` embed their per-type views; `views_test.go` refuses a
name promoted twice; the views under unexported aliases; colliding
reads renamed to `Game`'s names) and D644 (gap B: MS §10.4 amended,
the two join types `playerReads` and `resultReads`; D639 re-worded).
Chunk 30 inserted after 27 (G5 cut 6 and G8 moved to it); 27's
Changes completed. `chunk-cost`: 26 294k, 27 233k, 30 240k; 26 its own
owner, 27 and 30 one owner each. Wave 11 a chain of three (one over
the model's two: the three change the same files; 30 alone would be a
one-chunk wave). **For the owner's end review:** condition (c) as
worded does not hold (each leaving field is replaced by its type's);
`Game` kept at 25 fields by sharing embedded structs (decided in the
owner's stead in D643); G8 will likely cover fields (25 vs 20) as
well as methods.

### Chunk 26 dispatched; chunk 30's peek (documentalist, 1877188d)

Chunk 26 to a `chunk-builder` (branch `v0.5.2-c26-views`), cut after
0fc164c9. Chunk 30's peek: **PROCEED**; capture
`specification_sim_join_reads`; `specification_sim_package_views`
aligned to D642/D643; `specification_sim_notice_outbox` back to DRAFT
(describes code not yet written). Three corrections to chunk 30
(`TakeNotices` stays on `Game`, eight methods move; Revisions add
`api_game_reads` and `rule_felt_on_whole_customer_state`;
`CustomerStateHash`'s encoder against the view rule and allocations)
to spec-writer as plan v40.
- **Plan v40** (spec-writer, 6c797fce): chunk 30 only. Eight notice
  methods move, `TakeNotices` stays on `Game`, the outbox a named field
  (never embedded); the two Revisions; `specification_sim_join_reads`
  on Atoms; `CustomerStateHash` a local encoder per call (no write by a
  read type; the per-minute allocation is outside the zero-allocation
  rule, which measures `Step`).

### Chunk 26 merged (e18179a2, merge 1ec9d56f)

Builder; Done when met item by item: only `ledger` changed outside
`sim` (`ComingGroups.Groups` by value); views for boxes, books,
boxlife, disks, monitoring, durability, market, site (none in traffic,
workloads), embedded through `packageViews`; `site.View` and
`market.View` embed their value views; `Game` 244 → 154 methods
(ceiling lowered), 25 fields (`enc`, `optional` in `stateEncoding`);
the front 31 → 27; `Parts` 40; `views_test.go` fails on a planted
duplicate and a planted shadow, only `Segments` and `Offers` hidden,
restored-game reads equal; `durability_reads.go`, `market_reads.go`
gone; `SettleAnniversary`, `HasGroups`, `Step(i)`; direction table
narrowed; the view check (`ownership/views.go`) fails on planted
faults, through called methods too. No golden, report or save byte
moved. Chunk checks all pass, `quality-chunk` included.
Choices, for the gate's architect: fresh pointers (not the package's
state) allowed (`durability.View`'s refusals); `OffersView.Terms`
returns event terms through `EventBook` (the check's stated limit:
no interface call); two copies added (`BoxProfile` via
`registry.Profile.Clone`, the site's `FailureCurve`); `Game`'s promoted
surface grew (coordinator-only reads `ID`, `Terms`, `Paid`,
`CheckRecovery`, `ShocksFor`, `HasCallers`: D643's consequence);
distinct names for the site's non-exported reads; `ReachView` has no
reader yet; `TicketTerms`, `ServiceFees`, `EndTick`, `Now` kept on
`Game`; `ViewOf(x)` functions. For the sync: the Revisions not
applied; also `specification_durability_api` and
`specification_sim_restore_description` name the gone files.
No new port, callback or cycle; `obsBuilder`, `marketSource`,
`flowSource` hold value views.
Bench (load ~2.3): chunk 361.4 vs base 363.2 ns/tick, both ~+5 % over
M0: M1 on an idle host at the gate.

Figures: 1 agents, 71 tool calls, 12.8M tokens in / 87k out, max
context 294k, $2.86 at API prices.

### Chunk 27 merged (5e3d8cd4, merge cca8400f)

Builder; Done when met: `schedule` (28 methods, 9 fields),
`objectives` (22, 9), `availability` (8, 5), each with its own
receivers; adapters one command each; the schedule the market's
`EventBook` by pointer with `drawDuration` (`schedule_test.go`: a
later event seen; its red was a compile failure only); `Game` 154 →
121 methods (ceiling 121), 25 fields. Chunk checks pass,
`quality-chunk` included; reports, goldens, save bytes unchanged.
Choices and deviations: `scheduleReads`, `objectiveReads`,
`availabilityReads` embedded in `packageViews` instead of the types
(embedding `schedule` would export `EventBook`'s methods on `Game`;
by-value embedding ~30 staticcheck findings), not named `…View`
(`AvailableActions`, `ObjectiveTerms` return slices/maps as before);
`site.Hardware.Answers(i, Reacher)` added (a join over four site inner
types, read as allowed by D631); `buildConditionals`,
`buildObjectives`, `buildEvents` moved onto their types (one fewer for
30); `applyEffects`, `deriveOffers` kept on `Game` (a judgement call);
`front.BuildLosses()` reordered on the error path only; `Game.value`
to `export_test.go`; the three types not added as owners to the
ownership table. **Cycle:** market → `schedule` (`EventBook`) and
`schedule` → market (its view, segment ids), previously hidden
through `Game`. **Bench:** +0.7 % over its base (350.1 / 352.6),
+2.5 % over M0; the `checks` layer slower (~25–33 ns/tick, non-inlined
`judge`/`verdict`?): look at the gate, `api-gateway` especially.
Report items touching chunk 30 sent to the architect before 30.

Figures: 1 agents, 63 tool calls, 8.3M tokens in / 67k out, max
context 216k, $2.00 at API prices.

### Before chunk 30: the architect's check of 27's choices

Structural, the architect's calls. ACCEPT: the market ↔ `schedule`
reading (`EventBook` the market's read-only interface; no call or
import cycle); `site.Hardware.Answers` (D631, D632 hold);
`applyEffects`, `deriveOffers` on `Game` (coordinator commands).
CHANGE in 30: 27's three `…Reads` under the view rule (the check
matched the `View` suffix only; a scratch run fails `AvailableActions`
and `AvailableSizes`, which return the state's own slice), through a
`view` record in `owners.txt`; 27's three types marked split (24
violations in a scratch run, four causes); `playerReads` and
`resultReads` lists corrected (seven reads already on the views
struck; reads and helpers added; `handsBy`'s `*Game` hand-out to an
adapter); builders and test-only helpers. **`Game`'s target ≈ 60, not
≈ 50.** Gate note: measure the `checks` layer on the idle host; a fix
only if M1 fails. For the owner at G8: ~60 methods vs 40, fields up to
25 vs 20. To spec-writer as plan v41.
- **Plan v41** (spec-writer, dd59327e): **D646** (the architect's,
  structural). Chunk 30 amended; peak ~313k, no split (halves named:
  30a join types, `view` record, owners; 30b notices, builders,
  ceilings). `specification_sim_join_reads` lags the plan's lists until
  its Revision: the builder told the plan's lists win.

### Chunk 30 merged (5739c750, merge 0b69f94a)

Builder, unsplit; Done when met: `Game` 121 → **58** declared methods
(ceiling 58), 25 fields (ceiling 25); no join, notice wording or
builder left on it; `playerReads` 26 methods / 16 fields,
`resultReads` 11 / 18; five owners split with `files` (`playerreads`,
`resultreads`, `schedule`, `objectives`, `availability`), each refusing
a planted reach to `Game` and to another owner's field; the `view`
record covers the five types (planted writes refused; fixture
`Reads.Writes`); clones from `AvailableActions`/`AvailableSizes`;
`effectGame` without `peek` (`accountPeek`); the names test covers the
join types (only `Segments`, `Offers` hidden); restored-game joins read
its own state; no diff outside `sim` in `internal/`, `testdata`,
`scenarios`, `schema`, `web`; architecture §3 updated (the never-copied
argument). Chunk checks pass, `quality-chunk` included; reports
identical; nothing re-recorded.
Choices: seven wording methods moved, not eight; `customerSections`
pairs each with its `market.SaveParts` method; `comingFees` a free
function, `serviceFees` gone; `sourcesOf(g)`; long constructor
parameter lists (the check refuses a keyed literal in a coordinator
file); `upcoming.go`, `calls.go`, `site_joins_orders.go` deleted.
No new package dependency, no cycle. Risk: `AvailableActions`,
`AvailableSizes` and the `HandsFree` adapter allocate on reads and
queued actions only (the zero-allocation tests pass).
**G5 cut 6: not met until G8.** The residual: methods 58 vs 40 —
phases 19, queue handlers 5, commands across subsystems 15, save list
8, entry points 11; fields 25 vs 20 — scenario/time/status 7,
subsystems 7, coordinator's types 3, queue and journal 5, save and
reads 3.
Bench (load ~2): `archgm bench` first-server 512.2 vs base 512.3;
`BenchmarkTick` 378.5 vs base 352.7 vs M0 343.9 (+7 %, read as code
layout: `-randlayout` over 8 seeds, base 386–430, chunk 377–425):
re-measure idle.

Figures: 1 agents, 69 tool calls, 10.2M tokens in / 70k out, max
context 240k, $2.30 at API prices.

### Wave 11 gate (2026-12-21/22)

- **Checks** (wave worktree at 9be0d636; AMD Ryzen 5 PRO 8640HS, host,
  go1.27.5, `GOAMD64=v1`; a coding-executor): `make lint`, `make
  quality` (no figure worse), `make test-race`, `make generate` no
  diff, M2 `make check-reports` (8 identical, no re-record this wave),
  `doc-ids lint spec`, `doc-get lint plan` (30 chunks, 0 unresolved):
  pass. **`make e2e`: 294 passed, 8 skipped, 0 failed** (as the
  baseline on f31bf677). No fix commit.
- **M1** (D621's method; M0 a227d13a, w10 f31bf677, w11 9be0d636, plain
  `go build`, `go version -m` clean; three interleaved rounds, means;
  load 0.94 → 1.4–1.6 with the bench's own thread):

  | Scenario | M0 | w10 | w11 | w11/M0 | w11/w10 |
  |---|---|---|---|---|---|
  | first-server | 338.7 | 366.4 | 372.3 | **+9.9 %** | +1.6 % |
  | v04-reference | 1060.2 | 1148.1 | 1106.9 | +4.4 % | −3.6 % |
  | api-gateway | 1632.9 | 1662.3 | 1679.5 | +2.9 % | +1.0 % |
  | v03-reference | 1077.9 | 1139.7 | 1090.7 | +1.2 % | −4.3 % |
  | caps | 75732 | 73635 | 74144 | −2.1 % | +0.7 % |

  **Not met on first-server** (+9.9 %, ~8 points already at w10). The
  `checks` layer +8–12 ns/tick in wave 11 (first-server 24.7 → 32.9;
  chunk 27; cause not confirmed); the `queue` layer up since M0, mostly
  before wave 11 (first-server 41 → 58 → 61, api-gateway 80 → 122 →
  133). Go benchmarks (not gating): `Tick` 343.5 / 374.5 / 378.2, the
  rest within a few % or faster; allocations unchanged (0 per tick;
  Caps, LayersCaps 1; CapsRestoring 2). Per the owner's plan at the
  wave's start, M1 goes to the measurements batch after the overall
  code review, and to a fix wave if need be. Raw runs kept outside the
  repo (the driver's scratchpad, `keep/w11-m1-bench.log`).
- **M3:** every exceptions line at its ceiling, nothing to lower:
  `sim.Game` 58/58 methods, 25/25 fields; `live.Game` 45, 23;
  `scenario.decoder` 46; `scenario.semantics` 67; `session.Session`
  57; `validate.Run` 32 fields; `view.Document` 35 fields.
- **G8: granted by the owner** (2026-12-22, asked directly): `sim.Game`'s
  line at 58 methods / 25 fields, the coordinator's residual (phases
  19, queue handlers 5, commands across subsystems 15, save list 8,
  entry points 11; fields: scenario/time/status 7, subsystems 7, the
  coordinator's types 3, queue and journal 5, save and reads 3); the
  overall code review after this wave may still propose a further
  split as a fix wave. **G5 cut 6: met under the grant.**
- **Architect: ON COURSE** (cut 6 met under D647; no new package
  dependency or cycle). architecture.md fixed 256f8547 (stale names;
  the grant, the entry points, `stateEncoding`, the joins; §3's prose
  for M4 still). Findings, for the owner's code review and fix wave:
  F1 `pushes.dueAnnouncements` calls `EventBook.Event(i)` per event per
  tick, copying a `market.Event` (an interface on the tick path,
  growth §3; predates wave 11): the pushes hold the indexes announced
  ahead. F2 the view rule's three holes within the check's limit
  (`ObjectiveTerms`, `Offers`' `Params`, the offers' `Terms` return the
  game's own map/slice in a value; no writer seen): clone, off the
  tick. F3 `growth.md` still "draft, for the owner's sign-off"; §6
  omits the embedded view and the ownership table (left unedited).
  **Per-tick cost** (probes, host not idle): `queue` +~18 ns since M0,
  ~8–12 of it F1, part likely `EndPushes` now every tick in the queue
  layer (at M0 only while a push ran); `checks` +~8 ns from chunk 27's
  `judge` → `verdict` → `periodVerdict` (not inlined) and `TickCash`
  copied into `judgment` (a pointer recovered 5–6 ns in 3 of 4
  rounds). For later versions: `Game` at its 25-field ceiling (a new
  subsystem's "one field", growth §6, fails the gate); promoted view
  names (`ID`, `Start`, `Terms`, `Paid` taken); v0.6 `meterBox` decides
  in the coordinator; v0.6.1 `gameSegments` a second per-tick interface
  holding `*Game`; v0.7.1 a box's ownership read from the scenario
  (`buildLedger`, `view.go:742`), `buildReach` once at build, D631's
  call sites.
- **Wave sync** (documentalist, d232de3f): every merged chunk's
  Revisions applied (market api F1–F3 closed; market front; site view;
  durability front, receivers, restore description, durability api;
  package dependencies; registry ports; availability state; join
  reads; package views; notice outbox; site api; shared lists' `view`
  record; `api_game_reads`, `rule_felt_on_whole_customer_state`
  Technical Interface only; `module_simulation` without the 58/25
  figure, which goes stale as ceilings fall); four more atoms' file
  paths fixed. Two `@test-link` tags (`views_test.go`); none in
  `tools/quality` (the owner's rule: tooling carries no ATD links).
  `atd lint`, `atd check` pass; `--full` 644 atoms, 583 implemented,
  575 tested. No status advanced. Drift left, for the owner: ~45
  atoms name `internal/sim` files gone before this wave (a Technical
  Interface cleanup pass); `module_simulation` and
  `specification_sim_package_views` flagged bloated; several atoms in
  the area without a test link. No dependency changed (no
  security-advisor check). `doc-ids compare main v0.5.2-w11`: 0
  collisions.
- **The owner, after the gate:** a developer's manual for adding a
  subsystem (`docs/adding-a-subsystem.md`), a section in `growth.md`
  pointing to such manuals, and what is outdated revised in
  `growth.md`, `architecture.md`, the README and CLAUDE.md: to the
  architect, on the wave branch.

### v0.5.2 wave 11

- Time: 2026-12-21 20:43 → 2026-12-22 08:50 (12h07)
- Agents: 19 · tool calls: 546 · model turns: 435
- Tokens in: 58.0M (fresh 890, cache write 2.7M, cache read 55.3M) · out: 464k
- Max context: 294k (chunk-builder: Build chunk 26 — Read-only views)
- Cost: $25.27 at API list prices (checked 2026-12-21)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 6d5fa9c6

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| chunk-builder | 3 | 203 | 31.4M | 224k | $7.16 | 28% | 294k |
| driver (top level) | 1 | 65 | 11.5M | 56k | $6.18 | 24% | 214k |
| spec-writer | 5 | 74 | 4.7M | 59k | $4.50 | 18% | 205k |
| architect | 4 | 85 | 4.0M | 47k | $4.15 | 16% | 244k |
| documentalist | 3 | 72 | 4.5M | 54k | $1.81 | 7% | 161k |
| reviewer | 2 | 28 | 939k | 13k | $0.86 | 3% | 55k |
| coding-executor | 1 | 19 | 920k | 10k | $0.61 | 2% | 64k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 26 | 1 | 71 | 12.8M | 87k | $2.86 | 11% | 294k |
| 27 | 1 | 63 | 8.3M | 67k | $2.00 | 8% | 216k |
| 30 | 1 | 69 | 10.2M | 70k | $2.30 | 9% | 240k |
| outside chunks |  |  |  |  | $18.10 | 72% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 18 | 3% |  | 19k |
| doc-get | 19 | 3% |  | 140k |
| plan | 88 | 16% | 21 | 541k |
| spec | 54 | 10% | 5 | 360k |
| intent | 25 | 5% |  | 179k |
| other docs | 9 | 2% | 1 | 85k |
| source | 13 | 2% | 9 | 23k |
| checks | 1 | 0% |  | 2k |
| git | 30 | 5% |  | 195k |
| shell other | 244 | 45% | 47 | 1.4M |
| skills | 11 | 2% |  | 393 |
| other files | 16 | 3% |  | 248k |
| other tools | 18 | 3% |  | 2k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| chunk-builder | Build chunk 26 — Read-only views | 71 | 294k | $2.86 |
| architect | v0.5.2 w11 structural review | 44 | 244k | $2.07 |
| chunk-builder | Build chunk 30 — Game's joins | 69 | 240k | $2.30 |
| chunk-builder | Build chunk 27 — coordinator's own types | 63 | 216k | $2.00 |
| driver (top level) | driver session a586fd0e | 65 | 214k | $6.18 |

### After the gate: the subsystem manual and the docs (architect, 195cbfee, 338c779d)

`docs/adding-a-subsystem.md` (13 steps; log collection file by file;
the import, grouping, view and save steps tried on a throwaway `logs`
package: `Game` stayed at 25 fields, the checks passed). `growth.md`
revised and **marked stable on the owner's word** ("you may mark the
growth doc as stable", 2026-12-22; given before the revised text was
final: two new rules for the owner to read once, §4 the coordinator's
size a ceiling that only falls, systems held in groups; §6 an upward
question's asker is handed the list of those it asks), §8 the
manuals. `architecture.md`, README (status and roadmap stopped at
v0.4), CLAUDE.md (the dependency rule, the ownership rule, targets),
four lexicon terms, `specs/README.md`'s growth row. Findings: joining
is not wiring alone for bytes on a box's disk (durability's holders)
or a new kind of charge (`ledger`, `books`); no check reports a
package missing from `owners.txt`; four scenario/validate/view types
at their ceilings. Left: README's open issues lack ISS-013/014 and
`issues/README.md` lists ISS-006/008/009 open though closed;
`docs/quality.md` omits the view rule; stale file names in
`subsystems.go`, `state.go` comments.
- **D648** (spec-writer, cd93c417): `growth.md` signed off stable
  (195cbfee marked it). `specs/README.md` and the versions' READMEs
  brought to the record (v0.5.1 all six waves merged and pushed; v0.5
  pushed). For the owner: v0.5.1's release gate has no record of being
  run or waived; O87 (v0.5.1's halving of `Game`'s excess) still open,
  closable on v0.5.2's 485 → 58.
- **Methodology review** (reviewer, at the owner's request):
  [methodology-review.md](methodology-review.md). Fit: good at
  protecting behaviour, weak at projecting the end state. Eight of its
  nine recommendations are the dev team's shared method, not this
  repository.

#### Wave 11: merged (2026-12-22)

- **The owner:** "commit merge push". `v0.5.2-w11` merged into `main`
  `--no-ff` (d64a203b) and pushed (G3). The wave worktree and branches
  removed (`v0.5.2-c26-views`, `v0.5.2-c27-own-types` included).
- **The owner on `growth.md`:** "agreed with the new growth": §4 and
  §6's two new rules read and agreed (D648's sign-off confirmed on the
  final text).
- **After the merge, on the owner's word:** the stale records to a
  documentalist (the ~45 atoms naming gone `internal/sim` files); a
  check for a package missing from the ownership table, in `make
  quality`, to another agent. Tick cost: the owner points to v0.6.1;
  M1 stays an acceptance item of v0.5.2 (MS §4 item 9) until ruled.
- **Next:** the owner's overall code review and measurements batch,
  then a fix wave if need be, then the release gate (G9; M1 best of
  three; M4; the sweep).

## Wave 12 — chunks 31, 32: the tick cost (started 2026-12-22)

Branch `v0.5.2-w12` in `/home/bastien/work/arch_gm-wt/v0.5.2-w12`, cut
from `main` 278a0cd2 (the v0.8 lease, D650); `main` merged in after
the stale-paths cleanup (5acb8d0c) and the views fix (0618b549). The
owner's ruling: the tick cost fixes in this version, as extra (D651);
M1 stays the acceptance item. Plan v44 (1316ec7e). κ = 1 (bench).

- **After wave 11, merged into `main` on the owner's word ("once all
  this has been concluded"), not pushed:** `game-lease-v08` (D650:
  `sim.Game`'s line a temporary lease until v0.8, no new declared
  method; the v0.8 roadmap item); `atd-stale-paths` (49 atoms' paths,
  a dangling and two malformed tags, nine first test links; drift
  left: the disk atoms' `addStored`/`resetStored`/`AddWrites`; the
  split proposals for `module_simulation`, `…_package_views`);
  `views-clone` (`ObjectiveTerms`, the offers' `Terms` and so
  `Offers()` hand out copies; `registry` `Block.Clone`, `Offer.Clone`;
  the cash effect's booking now copies an offer on an accept tick:
  for the final review; two extensions of the view check proposed).
- **Preflight** (documentalist, no commit): 31 PROCEED, 32 PROCEED; no
  sign-off; no plan correction. For 31's brief: `@test-link
  [[rule_push_announcement]]` and `[[specification_sim_market_api]]` on
  `push_announce_test.go`. For the sync: 31's Revision; a `@spec-link`
  from `result.go` to `specification_objective_mode`.
- **The owner's sequence to the close:** wave 12, then a reviewer over
  every change since wave 11's merge, then the release gate, the
  archive, the cleanup, the tag and the push.

### Chunk 31 merged (6041d5fd, merge 9d9cd283)

Builder; Done when met: `dueAnnouncements` reads only the kept and
later-added events (`TestDueAnnouncementsReadsOnlyTheAnnouncedAhead`,
a counting `EventBook`, red before); the indexes derived at hand-over,
never encoded; `finish` returns at once without a running push (its
place unchanged); a push added after build still announced; no golden,
report, save byte or order test moved; 0 allocs/op. Probe
(`BenchmarkTickLayers` queue, first-server, three interleaved rounds):
base 53.7, indexes alone 49.4, `finish` alone 51.4, both **47.0**
(−13 %). `archgm bench` first-server: M0 352.2, base 394.6, chunk
**359.3** (−8.9 % vs base, +2.0 % vs M0 in the same rounds; loads
1.05–1.93; a fourth round at load 2.7 left out). Risk: the kept list
assumes an event's announce and conditionality fixed after hand-over
and events only appended (true today). The queue layer is still ~4 ns
over M0; the checks layer ~34 vs 25 (chunk 32). `main` merged in after
(the ownership coverage check, the issues).

Figures: 1 agents, 32 tool calls, 1.8M tokens in / 20k out, max
context 96k, $0.59 at API prices.

### Chunk 32 merged (51f4070c, merge adff47a4)

Builder; Done when met: `judgment.cash` and `cashFailed` take
`*books.TickCash` (no copy); `judge`, `verdict`, `periodVerdict` one
function `judge`, a tick with nothing to judge makes no call that is
not inlined (`-gcflags=-m` in the commit); judging still on
`objectives`, no `Game` method; nothing moved, 0 allocs/op. Figures
(plain builds, three interleaved rounds, load 1.19–1.53): checks layer
M0 24.8 / w11 33.5 / base 33.8 / chunk **26.2** ns/tick; `archgm bench`
first-server overall M0 358.6 / w11 384.6 / base 358.3 / chunk **382.9**
(+6.8 % vs M0). Over 8 randomized layouts (`-ldflags=-randlayout=1..8`,
load 1.10–1.77): M0 392.5 / base 403.1 / chunk **392.0**: the plain
build's jump read as code layout, not the change; a diagnostic, not
D621's method. `result.go` gains its `@spec-link`. Only
`objectives.go`, `result.go` changed.

Figures: 1 agents, 22 tool calls, 1.0M tokens in / 17k out, max context 78k, $0.44 at API prices.

### Wave 12 gate (2026-12-22, at 414355d5)

Coding-executor, verification level wave gate; no fix commits, nothing
moved. `make lint`, `make quality` (ownership ok, ISS-015 did not
fail), `make test-race`, `make generate` + `git diff --exit-code`,
`make check-reports` (8 identical), `doc-ids lint spec`, `doc-get
--release v0.5.2 lint plan` (32 chunks, 0 unresolved): all pass. M3:
every exceptions line at its ceiling (`sim.Game` 58/25), nothing to
lower.

M1 (ns/tick, mean of 3 interleaved rounds, plain builds; M0 a227d13a,
w11 278a0cd2, w12 414355d5; host load 1–5 from other sessions, round 2
high for every binary):

| Scenario | M0 | w11 | w12 | vs M0 |
|---|---|---|---|---|
| first-server | 359.3 | 381.8 | 387.7 | **+7.9 %** |
| v04-reference | 1163.6 | 1195.6 | 1170.3 | +0.6 % |
| api-gateway | 1769.5 | 1837.9 | 1813.3 | +2.5 % |
| v03-reference | 1165.1 | 1176.9 | 1160.1 | −0.4 % |
| caps | 80140 | 77990 | 80929 | +1.0 % |

first-server without round 2 +5.0 %, best of three +6.6 %. Layers
(M0 / w11 / w12 ns/call): queue 43.4 / 62.3 / 53.2, checks 25.6 /
34.0 / 27.8. Diagnostic over 8 randomized layouts (not D621's method):
overall M0 416.9, w12 405.1 (−2.8 %); queue +11.5 %, checks +8.7 %.
Go benchmarks: `BenchmarkTick` M0 337.1 / w11 387.6 / w12 352.9;
allocations per tick unchanged (0, except caps 1–2). first-server past
5 % on the plain build goes to the owner (D621); the release gate
re-measures M1 on an idle host. Raw outputs in the driver's scratchpad.

Figures: 1 agent, 65 tool calls, 80k tokens, about 2 h (mostly waiting
for load).

### Wave 12 architect review: ON COURSE

No new import, port or package; `sim.Game` 58/25 unchanged (D650);
`architecture.md` needs no line. Chunk 31's assumption (events only
appended after the hand-over; an event's announce mode and
conditionality fixed) holds today: `push`/`when` set only in
`schedule.newEvent`, one append. Optional follow-up, not blocking:
state that obligation on `EventBook`'s comment
(`internal/sim/market/names.go:123`) with the next code change or the
pre-release review; no dedicated check.

### Wave 12 sync (documentalist, 44047901)

Chunk 31's Revision applied to `specification_sim_market_api`'s
`EventBook` bullet (the kept indexes, derived, never encoded). Beyond
the plan: `specification_objective_mode`'s technical interface now
places the modes in `objectives.go`, not `result.go`. No status
changes, no drift; `atd lint`, `check`, `audit` clean
(`specification_objective_mode` flagged BLOATED, a split for later).
No dependency changed, so no security-advisor check. Wave 12 is ready
to merge on the owner's word; M1's +7.9 % is with the owner.

### Wave 12 merged (c0c31583), with the issue fixes (2026-12-22)

The owner: "ok approved. merge into main and push." Read as: M1's
first-server +7.9 % stands until the release gate's idle-host
re-measure; ISS-017 halts too; the addition to
`rule_preconditions_depend_on_visible_state` signed off. Merged into
main after wave 12: ISS-013, 014, 016 (D652), 015, 001 (Playwright
1.66.0), Node 26.15.1 (D653), the dormant notes (ISS-004, 005, 007),
the owner's rulings (D654: v0.5.1's release gate waived; D655: O87
closed), ISS-017 (D656), ISS-019 (an alert rule on a segment an offer
activated made the snapshot refused, since v0.3; only `make
whole-game` saw it). Agents' "Claude Code" trailers rewritten to the
project's. Checks on the merged main, exit codes read: lint, `go test
-race` (internal/save takes ~12 min under load, past `go test`'s
10-minute default: `make test-go` timed out once at load 7), test-web,
quality, check-reports, generate with no diff, and after ISS-019 the
whole-game Go test (8 cases), `internal/sim/...` and `internal/save`.

Open for the owner: two replacements at once on RAID 1 (one failing
halts the whole rebuild, the agent's reading in D656); ISS-018 (a disk
swapped in mid-rebuild counts as rebuilt: halt, restart or refuse).
For the pre-release review: `specification_state_encoding` should say
the alert conditions are checked after the optional sections;
`EventBook`'s comment (chunk 31's obligation). Next: the reviewer over
every change since a60a58a5, then the release gate.

### Release (2026-12-22)

The owner: "ok have a short review then, if pass, tag this version."
Reviewer over a60a58a5..main: OKAY, no blocking bug (two older
findings added to ISS-018). Release branch: engine 0.5.2 (462fa2af,
goldens bb7e3620), release notes, ISS-018; checks all exit 0 (lint, go
test, check-reports, generate with no diff, test-web, make e2e 296
passed / 8 skipped, doc-ids lint). D657: the short review replaces the
release gate (M1's idle re-measure, M4, whole-game, image-check and G9
line by line waived). D658: the archive (specs/archive/v0.5.2/). O94
opened (which failures halt a rebuild when the array survives).
Earlier versions tagged retroactively: v0.2 108fb814, v0.3 fb49e5c6,
v0.4 dccfb94b, v0.5 51d50128, v0.5.1 120b56f4. Tag v0.5.2 on the
release merge.

Carried: the `EventBook` comment (v0.6); v0.5.1's archive; the owner's
review of D611–D614, D616, D618, D642, D643; O94; ISS-018; the
methodology review's recommendations.
