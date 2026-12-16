# v0.5.2 — Build plan

Status: v20 (2026-12-16): wave 5's preflight: chunks 13 and 14 name the atoms whose paths move and the wave's captures, and what each sync revises.
Approved by the owner (spec D591, plan v4, 2026-12-15). From the
[master spec](master-spec.md) (MS) and the approved [design](design.md)
with the owner's rulings (spec D578–D582) and spec D583.

The model is `~/.local/share/dev_team/references/build-plan-model.md`;
this plan states only its deltas. It adds no behaviour: where it
disagrees with the master spec, the master spec wins and the plan is
corrected.

## Read first

- **This release changes no rule of the game** (spec D597). Every chunk
  passes every check of [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked);
  determinism, snapshot and resume, zero allocations per tick and the
  bench against M0 hold as before. Where keeping an accidental order or
  value costs a chunk real work, it may change it: the goldens, the
  validator reports (each figure within 1 % per scenario) and the
  values the same cause moves in other tests are re-recorded by **the
  golden procedure** (workflow deltas), never in the commit that
  changed them. A change to an outcome, to what is lost or to what is
  charged, a difference whose cause is not found, a report figure past
  1 %, or a generated file edited by hand is a stop. ISS-013 and
  ISS-014 may be fixed under this rule, each its failing test first; no
  chunk is planned for them.
- **Two steps per subsystem** ([MS §5](master-spec.md#5-the-structure),
  [MS §12](master-spec.md#12-the-tests)): its types separated inside
  `sim` under the checks, then moved to its package. A package move is a
  chunk split in halves: half `a` converts the tests' reads of the
  subsystem's private state into calls to its read methods (exported,
  added on the type while it is still in `sim`), no code moved; half `b`
  moves the code, the tests following only by the compiler (imports,
  qualified names).
- **Or written fresh** (spec D598): a chunk may write its package fresh
  from the [design](design.md) instead of moving the old code, as long
  as its Done when holds; its first commit says so. Half `a` is
  unchanged, against the old code, its read methods named as the fresh
  package names them; half `b` replaces the old code with the fresh
  package, the tests following only by the compiler. A choice that
  would skip or merge another chunk's work (a type-split chunk whose
  types the fresh package writes) comes to spec-writer for a plan
  revision first. **A test rewrite is never in the same commit as a
  code move or a fresh package replacing the old code.**
- **A test that cannot be converted without changing what it checks**
  goes to the owner (G7); it is never dropped or weakened.
- **The order of effects is the invariant.** The map's
  [order table](map.md#6-the-order-of-effects-a-cut-must-keep) lists the
  orders a cut must keep; wave 1 pins each with a test shown to fail on
  its reversal (rows 5–14: only those that decide a rule of the game,
  the rest listed as accidental, spec D600 and D602). A chunk that
  would change an order test's expectation stops and reports, spec D597
  notwithstanding (spec D603).
- **An order proven to commute counts as met** (spec D592): the commit
  message names the state each side reads and writes, shows the two
  sets disjoint and the swap passing the chunk checks' tests; it gets no
  order test. A claim without that proof is a stop.
- **Where the owner's rulings amend the design:** the coordinator's
  table of facts is MS §6.1, not design §3.1 (every box fact goes to
  `boxlife`; the hand-on rule); the probe before the flow's cut is
  chunk 6; the stop after cut 3 is G6; the growth document is
  `specs/growth.md`. Design §12 calls the flow's values "cut D"; its §4
  calls them C and the transfers D: chunk 6 probes both.
- **The architecture document** ([specs/architecture.md](../../architecture.md))
  is where this plan starts. The release changes §2 (packages and
  direction), §3 (the game: every subsection), §4 (the tick), §5 (the
  route's delivery), §6 (state: the parts) and §7 (the seams). Each
  chunk names on its `Architecture doc:` line the sections it changes,
  and changes them in its own commit.
- **Only `sim` imports the packages under it** ([MS §10.3](master-spec.md#103-read-only-views),
  [MS §13.4](master-spec.md#134-the-coordinator); spec D601):
  `view`, `session`, `avail` and `validate` keep naming `sim` alone.
  A chunk that moves an exported type, a constant or a variable that
  any of them names into a package under `sim` keeps it reachable in
  `sim`: a type alias (`type X = pkg.X`), each constant and variable
  declared again in `sim` from the package's. The names are on the
  chunk's Scope; the compiler lists any it missed.
- **Chunk owners:** *builder* a `chunk-builder`; *senior* a
  `senior-executor`, for a chunk whose order of effects or saved bytes
  the existing checks cannot fully confirm (named on the line).
- **No new declared intent is expected** (business intent only here).
  The architecture atoms that list packages and files
  (`module_simulation`, `module_internal_packages`,
  `specification_package_dependencies`,
  `specification_determinism_rules_test`) are revised where a chunk
  changes what they list (its **Revisions** line). The wave preflights
  confirm per wave.
- **No data preflight:** the project has no data register, and v0.5.2
  adds no data.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | The owner approves the master spec, `specs/growth.md` and this plan | owner | every chunk | done (2026-12-15, spec D591) |
| G2 | The owner rules on O89: the per-type exceptions list's opening content ([MS §13.1](master-spec.md#131-per-type)) | owner | chunk 1 | done (2026-12-15, spec D589: every type over a limit at its count, a ceiling that only falls) |
| G3 | Merging each gated wave into `main`, and every push | owner | the next wave's branch | standing |
| G4 | The probe's result (chunk 6). All identical, or every difference one MS §4 allows (an accidental order or value with its cause, the reports within 1 %; determinism, snapshot and resume, allocations and the bench held; spec D597): the driver records it and the gate clears. Any other difference: the owner rules before cut 2 | driver, or owner | chunk 14 | done (2026-12-16, the driver: D-b identical on every check; chunks 14 and 16 hold to it, spec D606) |
| G5 | A cut's condition ([MS §14.3](master-spec.md#143-the-cuts)), checked by the chunk that ends the cut (cut 0: chunks 1–7; cut 1: 13; cut 2: 17; cut 3: 20; cut 4: 22; cut 5: 23; cut 6: 27) before the next cut's first chunk starts, and confirmed at that wave's gate. Met: the driver records it. Not met: work stops for the owner; no cut is dropped or narrowed by a log entry | driver, or owner | the next cut's chunks | standing |
| G6 | **The stop after cut 3:** the driver reports to the owner after wave 8's gate; the owner says go on to cuts 4–6 in this release, or close v0.5.2 here (release gate on MS §17 items 1–9 and 14) with cuts 4–6 their own version | owner | chunks 21–27 | open |
| G7 | A test that cannot be converted without changing what it checks (MS §12) | owner | the chunk that meets it | standing |
| G8 | Adding a line to the exceptions list or raising a ceiling (MS §13.1), including `Game` at chunk 27 if it stays over a limit | owner | the chunk that needs it | standing |
| G9 | **The exceptions list re-evaluated at the release's close** (MS §17 item 14; spec D589): the release gate puts each remaining line to the owner with its count, its ceiling and what removing it would take; whichever cut the release closes on (after cut 3 by G6, or after cut 6) | owner | the release's close | open |

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 3, 4, 5 | G1, G2 (both done), M0 | merged into `main` (f0a423ff) |
| 2 | 6, 7, 8 | wave 1 | merged into `main` (2026-12-16) |
| 3 | 9, 10 | wave 2 | merged into main (ba17708b) — two chunks: both rewrite the hardware's and durability's files (9 before 10); nothing else of cut 1 can start before 10 |
| 4 | 11, 12 | wave 3 | gated (2026-12-16), merge on the owner's word — two chunks: each package move renames across every file of `sim`; 12 (site) needs 11's packages |
| 5 | 13, 14 | wave 4; G4 | planned, preflight done — two chunks: 13 moves `disks` and `boxlife`, which 14's `traffic` type calls; nothing else is free |
| 6 | 15, 16 | wave 5 | planned — two chunks: both change the flow phase after 14; 15 before 16 |
| 7 | 17, 18 | wave 6 | planned — two chunks: 18's durability types call 17's `traffic` package; both change `transfers.go` |
| 8 | 19, 20 | wave 7 | planned — two chunks: cut 3's end; 20 moves what 19 splits. Then G6 |
| 9 | 21, 23 | wave 8; G6 | planned — two chunks: the market's and the site's types, disjoint files; 22 needs 21 |
| 10 | 22, 24, 25 | wave 9 | planned |
| 11 | 26, 27 | wave 10 | planned — two chunks: `Game`'s last reads and types; 27 needs 26's views |

```
1 ─┬──────────────────────────────▶ (every later chunk: the checks)
2 ─┴─▶ 7 ──▶ 8 ──▶ 9 ──▶ 10 ──▶ 11 ──▶ 12 ──▶ 13 ──▶ 14 ──▶ 15 ──▶ 16
3,4 ──▶ 8          5 ──▶ 9                         6 ─(G4)─▶ 14
16 ──▶ 17 ──▶ 18 ──▶ 19 ──▶ 20 ─(G6)─┬─▶ 21 ──▶ 22 ─┬─▶ 24
                                     └─▶ 23 ────────┴─▶ 25 ──▶ 26 ──▶ 27
```

**Why so many thin waves.** The release is one chain: nearly every
chunk rewrites files the next one rewrites (a package move renames
across all of `sim`; the encoder, the decoder and the tick's phase calls
are order-bound, not shared lists), so two chunks share a wave only as
a two-chunk chain whose interface the preflight fixes. Cheaper waves
would mean larger chunks, past one session. In-wave edges, each
fixed by a capture: 7 → 8 (the `codec` API), 9 → 10 (the `disks`
commands), 11 → 12 (the `boxes` and `books` packages' API), 13 → 14 (the
`disks` and `boxlife` packages' API), 15 → 16 (the plan's handles),
17 → 18 (the `traffic` package's API), 19 → 20 (the durability types),
22 → 24 and 22 → 25 (the `market` package's API), 26 → 27 (the views).
The probe (6) is in wave 2, well before cut 2, rather than wave 1,
which holds the five guards cut 1 needs.

## Workflow deltas

- **κ:** the owner sets it per wave (default 1).
- **Branches and worktrees:** waves `v0.5.2-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.5.2-w<n>`, cut from `main`; chunks
  `v0.5.2-c<id>-<slug>` in `/home/bastien/work/arch_gm-wt/v0.5.2-c<id>-<slug>`;
  the release gate `v0.5.2-rg`. Never the main checkout. Nobody pushes
  (G3).
- **Shared lists:** `specs/architecture.md`; `internal/sim/state.go`'s
  `Game` struct field list (not `build`, whose order is kept);
  `internal/sim/subsystems.go`'s embedded structs' field lists;
  `internal/sim/export_test.go` and `internal/sim/sim_test.go`'s
  helpers; `internal/deps_test.go`'s table of allowed imports; the
  ownership table and the exceptions list (chunk 1); the architecture
  atoms named in Read first; when a chunk re-records them, the golden
  replays (`testdata/golden/`), the committed validation reports and
  the UI's golden streams: a chunk merging after another that
  re-recorded them re-records again on the wave branch, by the golden
  procedure, rather than resolving the files by hand.
- **Order-bound files, never shared lists:** the encoder, the decoder
  and the tick's phase calls in `internal/sim` (`encode.go`,
  `decode.go`, `tick.go`); the plan's edges keep two chunks from
  changing them side by side.
- **Marking an owner split or done** (spec D601): the chunk adds, in
  the same commit, that owner's `files` records to
  `tools/quality/ownership/owners.txt`: the files whose free functions
  serve it. Without them a free function is the coordinator's, and
  every one that touches the owner's fields is a violation. A file
  is listed only when all its free functions serve that owner. A free
  function that serves one owner but sits in a file of another's, or
  in a file of the coordinator's, moves to a file of its owner in the
  same commit (a move, no change to its body). A function whose owner
  the chunk cannot tell from MS §5.2 and §8 is a stop.
- **The nested packages' imports outside `sim`** (spec D601):
  `internal/deps_test.go`'s entries start narrower than
  [MS §5.2](master-spec.md#52-the-subsystems) says; the chunk that
  creates a package widens its entry, in its own commit, with what its
  code imports today. From today's files (the creating chunk confirms
  with the compiler): `notice` `customers` if the notices' wording
  moves with the outbox (7); `boxes` `scenario`, `flow` (11); `books`
  `scenario`, `ledger` (11); `site` `scenario`, `ledger`, `rng` (12);
  `disks` `scenario`, `flow`, `ledger` (13); `boxlife` `scenario` if
  it needs it (13); `traffic` `scenario`, `flow` (17); `workloads`
  `scenario`, `flow`, `customers` (17); `durability` `scenario`,
  `flow`, `ledger` (20); `market` `scenario`, `flow`, `ledger`,
  `customers`, `rng` (22); `monitoring` `scenario`, `ledger` (24).
  `rng` is allowed only to `site` and `market`; any other import
  outside this list is a stop.
- **Chunk checks,** beyond the model's: `make check-env`; `make
  lint-go`; `go test` on the packages touched, and always `./internal/sim/...
  ./internal/save ./internal/validate ./internal/session ./internal/view`
  (the order tests, the goldens with the snapshot sweep, the restore
  tests); `go test ./internal ./internal/detmath ./tools/quality/...` (the
  direction, determinism, per-type and ownership checks);
  `make check-reports` (identical to the reports committed, the
  chunk's own re-record included); `make generate` then `git diff
  --exit-code`;
  `make quality-chunk BASE=v0.5.2-w<n>`; `doc-ids lint spec` and `doc-get
  lint plan` when `specs/` is touched; `make bench` on `first-server`
  against M0, best of three.
- **The golden procedure** (spec D597; [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked)
  item 1), when a chunk changes an accidental order or value:
  1. The commit that changes it holds code only; its message names the
     goldens it moves and why keeping them would cost real work.
  2. The next commit, of its own, holds the re-record and nothing else:
     `make golden`; each moved scenario's report rewritten (`archgm
     validate scenarios/<id>/scenario.yaml --write --hardware
     hardware`), and the validator's fixtures (`go test
     ./internal/validate -update`) if they moved; `make generate` (the
     UI's golden streams); the values other tests pin that the same
     cause moves, never an order test's (spec D603).
  3. Its message lists each difference: the case or scenario, the hash
     or figure, old and new, and its cause. A report figure past 1 % of
     its committed value, a difference whose cause is not found, or one
     that changes an outcome, what is lost or what is charged: a stop,
     the re-record not committed.
  4. The chunk checks run on the pair. The snapshot sweep, the
     determinism rules, the allocation tests and the bench against M0
     are never re-recorded or relaxed.
- **Wave gate:** `make lint`; `make quality` (the Go tests once inside
  it, the goldens and the sweep among them); `make test-race`; `make
  generate` and `git diff --exit-code`; M1, M2, M3; G5 at a cut's last
  wave; `doc-ids lint spec`; then the documentalist sync, after the
  tests. No `QUALITY_ALLOW`: from chunk 1 on, the per-type figures are
  checks, not totals.
- **The wave log's results table** (spec D599): each wave's log entry
  opens with it, one row per figure, the value at this gate and at the
  last one:

  | Figure | Source |
  |---|---|
  | Subsystems done as packages | the ownership table (`tools/quality/ownership/owners.txt`): the owners marked done, each a package under `internal/sim/`, out of [MS §5.2](master-spec.md#52-the-subsystems)'s subsystems |
  | `Game`'s methods | the per-type check (`tools/quality/shape`, its report from `make quality`): `Game`'s declared methods, the count of spec D595, with its ceiling |
  | Cycles among subsystems | between packages: none, or the build fails (the compiler; `internal/deps_test.go` allows only [MS §5.3](master-spec.md#53-the-graph)'s downward imports). Among the subsystems still inside `sim`: the driver's count by the [map's method](map.md#2-how-it-was-measured-and-its-limits) (calls and field accesses read with `go/types`), said in the table as a hand count (spec D601): each function assigned to an owner by the ownership table's `type` and `files` records, else by the map's hand assignment; an upward interface counts as an edge to the package that declares it. Re-measured at the gates of the waves holding chunks 8, 10, 13, 17, 19 and 22; at other gates the last figure is carried, said so. Expected: 1 (`traffic`, `market`, durability) from chunk 10, 0 from chunk 17 |
  | Types over the limit | M3, the per-type check's report: the exceptions list's lines, their number, each type's count against its ceiling |
  | Bench vs M0 | M1: each bench scenario's mean tick as a share of M0, the worst named; the Go benchmarks (`BenchmarkTick`, `BenchmarkTickHardware` and the rest of `make bench`'s), best of three, each against M0 and against the last gate (spec D607), recorded, not gating |
- **The sweep** (`make whole-game`) and `make e2e`: at the release gate
  only; `make e2e` also at wave 11's gate (the views carry the exported
  reads `view`, `session`, `avail` and `validate` use).
- **Performance figures** on the reference machine, processor and
  versions recorded; a virtual machine's figure never gates.
- **A stop holds only its chunk** (spec D593): a stop on one chunk holds
  that chunk and the chunks that depend on it; the wave's independent
  chunks go on.
- **Escalation:** a chunk owner who finds the work would change a rule
  of the game (an outcome, what is lost, what is charged; the two
  issues of Read first excepted), a report figure past 1 %, the API, a
  schema, a save's or a stream's format, or an order test's
  expectation, or who finds a difference it cannot explain, stops and
  reports. An accidental order or value it may change by the golden
  procedure.

## Measurements and hand checks

| Measurement or check | Who runs it | Records |
|---|---|---|
| M0. `make bench` on `main` before wave 1, best of three: every bench scenario's mean tick and the Go benchmarks | the driver, before wave 1's first chunk | figures, machine; never re-measured |
| M1. `make bench` against M0: each scenario's mean within 5 % (MS §4, item 9); the Go benchmarks recorded beside, best of three, against M0 and the last gate, so a drift shows, gating nothing (spec D607) | every wave gate: one run of the scenarios, best of three only past 5 %; the release gate: best of three | figures |
| M2. `make check-reports` passes against the reports as last committed; the wave's re-records listed (chunk, commit, scenarios moved, largest figure moved, all within 1 %; spec D597) | every wave gate; the release gate | pass and the re-records, or the diff |
| M3. The per-type check's report: each exception's count against its ceiling; ceilings lowered to the counts reached (anyone may lower) | every wave gate | the list's changes |
| M4. The architecture document against the merged code, statement by statement (an independent `reviewer` or `codebase-explorer`) | the release gate | statements checked, any false one and its fix |
| M5. The cut's condition (G5) | the chunk that ends the cut; confirmed at its wave's gate | met, or the owner's ruling |

## Chunks

### Chunk 1 — The per-type limits and the ownership check

Status: merged (w1, 752a0aa8)
Record: fd04a9c0, one commit (no split needed). `Game` counted 485 methods by the shape tool, its ceiling (MS §13.1 corrected to 485, spec D595); a new file `tools/quality/shape/types.go` outside the Creates line; reported in the wave log.
Wave: 1
Owner: builder
Depends on: G1, G2
Architecture capture: the exceptions list's and the ownership table's format and place (both shared lists for every later chunk)
Architecture doc: §8

- Goal: [MS §13.1](master-spec.md#131-per-type) and
  [MS §13.2](master-spec.md#132-ownership): the two checks that say a
  split is done, in place before any code moves.
- Scope: in: the shape tool reports every Go type over 40 declared
  methods or 20 fields and fails on one not in the exceptions list, or
  over its ceiling, and prints a ceiling that can fall; the list
  committed with its opening content ([MS §13.1](master-spec.md#131-per-type):
  every type over a limit at its current count, a ceiling that only
  falls; the engine's lines name the cut that removes them, the others
  say "outside v0.5.2"); the two total figures
  (`go.shape.methods_per_type`, `go.shape.fields_per_struct`) leave the
  ratchet; the ownership test with its table (owners, the state types
  each owns, the files of free functions each owns, a "split" mark and
  a "done" list), no owner marked split yet (none is clean today); each
  check shown to fail on a planted fault (a 41st method; a foreign field
  read inside an owner marked split in a fixture); `CLAUDE.md`'s "Size"
  rule for Go types and `docs/quality.md`'s "The size figures" rewritten
  to say per type, no total. Out: function, nesting and file figures; the
  UI's figures.
- Creates: `tools/quality/type-exceptions.txt`,
  `tools/quality/ownership/ownership.go`,
  `tools/quality/ownership/ownership_test.go`,
  `tools/quality/ownership/owners.txt`,
  `tools/quality/ownership/testdata/`.
- Changes: `tools/quality/shape/main.go`,
  `tools/quality/shape/shape_test.go`, `tools/quality/quality.sh`,
  `tools/quality/report.mjs`, `tools/quality/report.test.mjs`,
  `quality-baseline.json`, `CLAUDE.md`, `docs/quality.md`, `Makefile`.
- Shared: `specs/architecture.md`.
- Interfaces: the shape tool's offenders list — `tools/quality/shape/main.go`;
  the map's analyzer as a model of the ownership reading (a throwaway
  program on the standard library's type checker, not in the
  repository; [map §2](map.md#2-how-it-was-measured-and-its-limits)).
- Spec sections: [MS §13](master-spec.md#13-when-a-split-is-done-the-checks),
  [MS §18](master-spec.md#18-deferred-and-open); definition of done item 1.
- Atoms: none expected.
- Done when: both checks run in `make quality` or `make test-go` and in
  `make quality-chunk`; each fails on its planted fault; the ratchet has
  no per-type total; the baseline moved only by the two figures' removal.
- Verification: chunk checks.
- Split rule: 1a the per-type limits (shape, list, ratchet, docs); 1b the
  ownership test and its table.

### Chunk 2 — The direction guards see nested packages

Status: merged (w1, 3405b268)
Record: 94e07a89. No deviation; the nested packages' imports outside `sim` are the builder's reading of MS §5.3 (wave log).
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: §1, §2

- Goal: [MS §13.3](master-spec.md#133-direction).
- Scope: in: `internal/deps_test.go` reads a package's full path under
  `internal/` and holds [MS §5.3](master-spec.md#53-the-graph)'s
  allowed imports for the packages to come (an entry for a package not
  yet created is inert); transports, `save` and `live` refused any
  `internal/sim/...` import as they are refused `sim`; the determinism
  rules treat every package under `internal/sim/` as a simulation
  package without a hand list; each shown to fail on a planted fault (a
  nested package importing upward; a wall-clock call in a nested
  package). Out: moving any code.
- Creates: none.
- Changes: `internal/deps_test.go`, `internal/detmath/rules_test.go`.
- Shared: `specs/architecture.md`.
- Interfaces: none.
- Spec sections: [MS §13.3](master-spec.md#133-direction).
- Atoms: `specification_package_dependencies`,
  `specification_determinism_rules_test`.
- Revisions: both atoms, where they describe how the packages are listed.
- Done when: both tests pass on today's tree and fail on their planted
  faults.
- Verification: chunk checks.

### Chunk 3 — Order tests: a box's change and the hardware

Status: merged (w1, d118912a)
Record: 90496329. Row 1's box change against `dropIO` and row 3's power return against the boxes proven to commute (senior-executor, wave log), met by spec D592.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: none

- Goal: [MS §14.1](master-spec.md#141-cut-0-the-guards-the-leaves-the-probe)
  for the map's order rows 1 to 4 (a box's change; a part fails; power
  off and back; a reinstall ends) and a rebuild that fails.
- Scope: in: for each row, the existing test that pins it, or a new one;
  each shown to fail when that order is reversed by a temporary edit
  laid over the build (not committed; the reversal and the failing
  output said in the commit message). The scenario, from the design's
  probe: a hardware game (the tests' `newHardwareGame`, no random draws)
  whose database box `db` is on the office site with a RAID 1 array of
  two `hdd-4tb-nas` disks and one `psu-550w`, holding data `ledger` of
  5 GB; an object storage box `backups` (size `s3`); a full backup policy
  of `data.ledger` every 24 h at 01:00 to `backups`, kept 30 days;
  actions `restart`, `rebuild_array`, `restore`. Play 2 days; start a
  full restore of `ledger` on `db` from the first copy; 5 ticks later
  fail both disks through the events' port: "restore failed" must come
  before "data lost". Then cut the site's power for 600 s and let it
  return; replace both disks; rebuild the array and run the reinstall
  to its end and the box's boot. On a second game: fail a disk of
  `app`'s array, replace it, rebuild with an unreadable sector hit:
  the rebuild fails. At each of these ten points compare the notices'
  kinds, every box's state, the state hash and the hardware's next
  instant with the values today's code gives. Reads of private state go
  through helpers in `export_test.go`, so step 2 converts them once.
  Out: rows 5 to 14.
- Creates: `internal/sim/order_hardware_test.go`.
- Changes: none.
- Shared: `internal/sim/export_test.go`.
- Interfaces: `eventGame`, `newHardwareGame`, `rebuildArrayOn`,
  `restoreBlock` — the test helpers of package `sim`.
- Spec sections: [MS §6.3](master-spec.md#63-why-the-order-is-kept);
  definition of done item 2.
- Atoms: `rule_failures_on_one_tick_ordered`,
  `rule_hardware_instants_order_in_a_tick`, `rule_order_part_action`.
- Done when: rows 1–4 and the failed rebuild each pinned, each shown to
  fail on its reversal, but for the two orders proven to commute (spec
  D592; [map §6](map.md#6-the-order-of-effects-a-cut-must-keep) rows 1
  and 3): row 1's box change against `dropIO`, row 3's power return
  against the boxes.
- Verification: chunk checks.

### Chunk 4 — Order tests: restores, ransomware, a region's outage

Status: merged (w1, e712e831)
Record: 40e69510 (chunk-builder) and e2070afc (senior-executor: the open orders); all 21 orders of rows 5–8 pinned or proven; 7.1, 7.2, 8.3, 8.4 (`disk.stored` rebuilt whole by `restock`, no reader between) listed as accidental under spec D602, the reason in the wave log.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: none

- Goal: [MS §14.1](master-spec.md#141-cut-0-the-guards-the-leaves-the-probe)
  for the map's order rows 5 to 8.
- Scope: in: as chunk 3, for a restore's start and its end (record,
  recovery record, box restoring, losses covered, stored sizes, expected
  end, notice; and the end's ten steps), ransomware (per box, then per
  data) and a region's outage. Out: other rows.
- Creates: `internal/sim/order_durability_test.go`.
- Changes: none.
- Shared: `internal/sim/export_test.go`.
- Interfaces: as chunk 3.
- Spec sections: [MS §6.3](master-spec.md#63-why-the-order-is-kept);
  definition of done item 2.
- Atoms: none expected.
- Done when (narrowed by spec D602, as chunk 5 by D600): of rows 5–8,
  each order that decides a rule of the game (an outcome, what is lost,
  what is charged) pinned and shown to fail on its reversal, or proven
  to commute (Read first); what is already pinned or proven kept; every
  other order listed as accidental, with why it decides no rule, in the
  wave log, no pin and no proof owed.
- Verification: chunk checks.

### Chunk 5 — Order tests: the run phase, the flow, the minute, counters and the ledger

Status: merged (w1, 91e594e7)
Record: 1eb8f164 (from WIP 2c4ed725; chunk-builder, a senior paused, a builder resumed under D600). `chargeEgress` against `finishTransfers` pinned on the ledger entries' split (the total charged is the same either way); the accidental orders listed in the wave log.
Wave: 1
Owner: builder
Depends on: G1
Architecture capture: none
Architecture doc: none

- Goal: [MS §14.1](master-spec.md#141-cut-0-the-guards-the-leaves-the-probe)
  for the map's order rows 9 to 14.
- Scope: in: as chunk 3, for durability's run phase; the three scans
  that start again from the first item; after the flow's run (back
  edges, gates, per box backlog, disk queue, out-of-memory kill; writes;
  transfers; minute sums; meters), including a case where two boxes are
  killed for memory on one tick, which [MS §7.4](master-spec.md#74-why-the-order-is-kept)
  moves after the loop; the minute's twelve calls; transfer sequence
  numbers taken by shipping, runs and restores; ledger entries booked by
  trips, orders, hands, couriers, egress, refunds. Out: other rows.
- Creates: `internal/sim/order_flow_test.go`.
- Changes: none.
- Shared: `internal/sim/export_test.go`.
- Interfaces: as chunk 3.
- Spec sections: [MS §7.4](master-spec.md#74-why-the-order-is-kept);
  definition of done item 2.
- Atoms: `rule_tick_processing_order`, `rule_segment_minute_order`.
- Done when (narrowed by spec D600): what WIP 2c4ed725 pins is kept
  (rows 11 and 12 as pinned there; row 9's couriers before restores and
  restores before runs, which is row 13's restore leg). Of rows 9–14's
  remaining orders, each that decides a rule of the game (an outcome,
  what is lost, what is charged) is pinned and shown to fail on its
  reversal; in doubt, it is pinned. `chargeEgress` against
  `finishTransfers` is one: a surgery test (the state set directly, then
  `runPhase` on a month's first tick, as `TestEgressAtTheMonthsStart`)
  shows a finished transfer's owed egress charged before it is removed,
  and fails on the swap. Every other remaining order gets no pin and no
  commute proof: the chunk owner lists each in its report as
  "accidental, left to the goldens (rule 5)" with one line on why it
  decides no rule, and the driver copies the list into the wave log.
- Verification: chunk checks.

### Chunk 6 — The probe of the flow's values and the transfers

Status: merged (w2, 17289c76)
Wave: 2
Owner: senior (saved bytes and float sums: the back edges' values read by the save before any layout; the classes' summation order)
Depends on: wave 1
Architecture capture: none
Architecture doc: none

- Goal: [MS §14.2](master-spec.md#142-the-probe-before-the-flows-cut).
- Scope: in: on a scratch copy, with temporary files laid over the
  build, the flow's working values held in one `traffic`-owned array
  with the back edges' slots as indexes ([MS §7.2](master-spec.md#72-call-trees-their-handles-and-their-values)),
  and the transfers asked and read as trees ([MS §7.3](master-spec.md#73-transfers)),
  inside `sim` (no package). Run the goldens with the sweep, the tests of
  `sim`, `save`, `validate`, `session` and `view`, `make check-reports`,
  the allocation tests and `make bench` against M0. Out: committing any
  code; the probe's files are thrown away.
- Creates: `specs/versions/v0.5.2/probe-flow.md` (what was tried, each
  result, every difference found, where, its cause, and whether
  [MS §4](master-spec.md#4-what-stays-identical-and-how-it-is-checked)
  allows it).
- Changes: none.
- Interfaces: `keepBackEdges`, `layoutFlow`, `flowPhase` —
  `internal/sim/layout_index.go`, `internal/sim/segments.go`,
  `internal/sim/tick.go`.
- Spec sections: [MS §14.2](master-spec.md#142-the-probe-before-the-flows-cut);
  definition of done item 3.
- Atoms: `specification_sim_box_order` (the back-edge order).
- Done when: the report exists with a result for every check; G4 is
  cleared by the driver (all identical, or every difference one MS §4
  allows) or put to the owner.
- Verification: the checks the probe runs.
- Record: 02ce99ca, merged 17289c76. G4 cleared on variant D-b (the
  transfers' trees laid out in durability's visiting order: every check
  identical); D-a (add order) breaks snapshot and resume, so chunk 14
  uses D-b ([probe-flow.md](probe-flow.md)).

### Chunk 7 — The three leaves: `codec`, `notice`, `clock`

Status: merged (w2, 6d370792)
Wave: 2
Owner: builder
Depends on: chunks 1, 2
Architecture capture: the `codec` package's API (the encoder and decoder every section owner uses); `notice`'s outbox; `clock`
Architecture doc: §2, §3, §6

- Goal: the leaves of [MS §5.2](master-spec.md#52-the-subsystems) as
  packages.
- Scope: in: the encoder and decoder, the notice outbox and the clock
  moved to `internal/sim/codec`, `internal/sim/notice`,
  `internal/sim/clock`, their tests with them; `deps_test.go` entries
  widened as the workflow deltas say, and its comment above `allowed`
  corrected ("the model packages know only rng, detmath and money" is
  false against the table); `Notice`, `NoticeKind`, `NoticeKinds`,
  `Severity`, `Field` and every notice kind constant kept reachable in
  `sim` for `session` (aliases, constants declared in `sim`; Read
  first); the ownership table: a `notice` owner of the outbox
  (`noticeOutbox`, by its name in the new package) and `clock`'s
  record pointed at its package, both marked done with their `files`
  records; `codec`, holding no state, has no owner. Out: any section's
  body.
- Creates: `internal/sim/codec/codec.go`, `internal/sim/notice/notice.go`,
  `internal/sim/clock/clock.go`, and their `_test.go` files.
- Changes: `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/notices.go`, `internal/sim/clock.go`, and every file of
  package `sim` that names them (the compiler lists them).
- Shared: `internal/deps_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: none.
- Spec sections: [MS §5.2](master-spec.md#52-the-subsystems).
- Atoms: `module_simulation`, `module_internal_packages`,
  `specification_sim_codec`, `specification_sim_notice_outbox`,
  `specification_sim_clock`.
- Revisions: both, for the new packages.
- Done when: the three packages exist and import nothing above them;
  `notice` and `clock` marked done in the ownership table, with their
  `files` records (`clock` is an owner: its start and end instants are
  state, fixed at build); `codec` not in the table; `session` still
  imports only `sim` of the engine; everything passes.
- Verification: chunk checks.
- Record: 88597ae7, merged 6d370792. A pure move, no re-record. No
  difference from the spec or the design. `sim/codec`'s deps entry
  narrowed to none (it imports nothing).

### Chunk 8 — `boxlife`: one guarded route for a box's state

Status: merged (w2, f948918d)
Wave: 2
Owner: senior (the order of a box's change and of a restore's start and end; every transition's generation)
Depends on: chunks 1, 3, 4, 7
Architecture capture: `boxlife`'s commands and questions (change, complete, start and end of recovery, end of data restore; runs, serves, reached); `boxes`' one state-assigning method
Architecture doc: §3.1, §3.3, §4, §6

- Goal: [MS §6.2](master-spec.md#62-one-guarded-route-for-a-boxs-state):
  the four routes by which a box changes state become one, in a
  `boxlife` type inside `sim`, its field inside the embedded
  `durability` struct (reached as `g.boxlife`, not a field of `Game`,
  whose 25 fields stay at their ceiling; spec D605).
- Scope: in: the `boxlife` type owning the recovery records (reinstall,
  image restore, encryption) and the cloud region's outage, taken from
  durability; `boxes` with one method that assigns a box's state, called
  only by `boxlife`; the five rows of the table, each with its guard and
  its new generation (a completion allowed from down too, a crash's
  auto-recovery; spec D604); the joins `runs`, `serves`, `flowServes`,
  `reachedByCallers`, `hasPower`'s box side and `encrypted` answered by
  `boxlife`; `changeBox`, `enterRestoring`, `leaveRestoring` and
  `finishRestore`'s assignment routed through it in today's order; the
  ownership table marks `boxlife` split, with its `files` records
  (workflow deltas); the tests follow renamed fields (step 1). Out:
  marking `boxes` split (chunk 11: its package holds it; marked now it
  would make every coordinator function that touches a box a
  violation); the hardware's callbacks (chunk 10); the disks (chunk 9);
  packages.
- Creates: `internal/sim/boxlife.go`, `internal/sim/boxlife_test.go`
  (the table's rows and guards).
- Changes: `internal/sim/boxes.go`, `internal/sim/fleet.go`,
  `internal/sim/recovery.go`, `internal/sim/restore.go`,
  `internal/sim/losses.go`, `internal/sim/calls.go`,
  `internal/sim/hardware.go`, `internal/sim/encode.go`,
  `internal/sim/decode.go`, `internal/sim/recovery_test.go`,
  `internal/sim/restore_test.go`, `internal/sim/losses_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/subsystems.go`,
  `internal/sim/sim_test.go`, `internal/sim/export_test.go`,
  `specs/architecture.md`, the ownership table.
- Interfaces: `codec` — chunk 7.
- Spec sections: [MS §6.2](master-spec.md#62-one-guarded-route-for-a-boxs-state),
  [MS §11.2](master-spec.md#112-the-save) (the region's outage and the
  recovery records as `boxlife`'s parts).
- Atoms: `req_box_states`, `specification_sim_recovery_record`,
  `specification_sim_restore`, `specification_sim_boxlife`,
  `specification_sim_boxes_state_route`.
- Done when: a box's state is assigned in one method of `boxes`, called
  only from `boxlife`; each guard panics on a disallowed transition in
  its own test; `boxlife` marked split in the ownership table, with its
  `files` records, and the ownership check passes; the order tests and
  everything else pass.
- Verification: chunk checks.
- Split rule: none; its many files are one change of order, and its
  projected peak is under budget.
- Record: e9d87fc9, merged f948918d. The completion guard allows down
  (a crash's auto-recovery), where MS §6.2 said restarting and resizing
  only; reported by the chunk owner, the spec corrected (spec D604).
  `boxlife`'s field inside the embedded `durability` struct (spec D605).

### Chunk 9 — `disks` out of durability

Status: merged (w3, d0664ad9)
Record: 6f1f8001, merge d0664ad9. Differs from the capture's wording (for the wave sync): a tenth command `setDataGB` (a restored copy's size); `addWrites(outs)`, `closeStorageDay(t, start)`; the loss record `dataLoss` in `durabilityState.loss`. Free functions moved to their owners' files (`fleet.go`, `boxes.go`, `segments.go`, `rebuild.go`'s `arrayRates`, `arrayCapacityGB`); `Game`'s method ceiling 474 → 466. Wave log, wave 3.
Wave: 3
Owner: builder
Depends on: chunks 5, 8
Architecture capture: `disks`' commands (`resetStored`, `addStored`, `keepIO`, `dropIO`, `resetWrites`, `appendWrite`, `addWrites`, `growData`, `closeStorageDay`; `specification_sim_disks`) and `disks.Holder` (captured now, declared at chunk 18; `specification_sim_disk_holder`)
Architecture doc: §3.3, §6

- Goal: the `disks` subsystem of [MS §5.2](master-spec.md#52-the-subsystems)
  as a type inside `sim`.
- Scope: in: the disks' state (`diskState`: data sizes, disk queues,
  object storage's month) as a `disks` type with its own save parts
  (`io_backlog`, `data`); the writes by the stored-size recomputation and
  by the flow plan through `disks`' commands, in today's order (the
  recomputation itself stays with durability until chunk 18);
  `dataState`'s `losses`, `rpoFailed` and `rtoFailed`
  (`internal/sim/disk.go`) moved to durability's loss state, a
  per-data record indexed as the data are, read and written by
  `losses.go` and `restore.go` there, in the save's bytes of today;
  `writeRef` and the flow plan's appends to it stay with `disks`,
  through a command, until chunk 16 moves them to `traffic`; the
  ownership table marks `disks` split, with its `files` records
  (workflow deltas); tests follow (step 1). Out: the holders
  (chunk 18).
- Creates: none.
- Changes: `internal/sim/disk.go`, `internal/sim/durability.go`,
  `internal/sim/transfers.go`, `internal/sim/rebuild.go`,
  `internal/sim/hardware.go`, `internal/sim/restore.go`,
  `internal/sim/recovery.go`, `internal/sim/losses.go`,
  `internal/sim/segments.go`, `internal/sim/encode.go`,
  `internal/sim/decode.go`, `internal/sim/tick.go`,
  `internal/sim/boxlife.go` (its `dropIO` calls),
  `internal/sim/calls.go`, `internal/sim/continuous.go`,
  `internal/sim/estimate.go`, `internal/sim/durability_view.go`,
  `internal/sim/boxes.go` (read the disk state directly today),
  `internal/sim/disk_test.go`, `internal/sim/losses_test.go`,
  `internal/sim/restore_test.go`, `internal/sim/boxlife_test.go`,
  `internal/sim/transfers_test.go`, `internal/sim/order_flow_test.go`
  (their direct field accesses only; an order test's expectation never
  moves).
- Shared: `internal/sim/state.go`, `internal/sim/subsystems.go`,
  `internal/sim/export_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: `boxlife` — chunk 8; `codec` — chunk 7.
- Spec sections: [MS §5.2](master-spec.md#52-the-subsystems),
  [MS §11.2](master-spec.md#112-the-save).
- Atoms: `specification_sim_disks`, `specification_sim_disk_holder`
  (captures); `specification_state_io_backlog_section`,
  `specification_state_data_section`, `specification_sim_losses`,
  `specification_sim_boxlife` (`dropIO`).
- Done when: no function outside `disks` touches its fields (the
  ownership check, `disks` marked split with its `files` records); no
  loss record left on `dataState`; everything passes.
- Verification: chunk checks.

### Chunk 10 — The hardware reports facts; its ports are gone

Status: merged (w3, 817c1208)
Record: b2c5fe3c, merge 817c1208. Differs from the capture (reported, wave log, wave 3): "the entry an action resolves to" has no fact kind; the arrival fact carries the waiting actions and the coordinator (`applyOnArrival`) applies them, a delivery installing a line calls the site's `installPart` (7 recorded kinds plus 2 `boxlife` returns, not 8). Rows to the coordinator: the failure record to the validator's reads (`Game.recordFailure`), the arrival to the action application. Also changed `known.go`, `observables.go`, `durability_view.go`, `state.go` and nine test files (call sites only), architecture §3.1, §3.3. `Game`'s method ceiling 466 → 463; `siteHardware` held at 132.
Wave: 3
Owner: senior (the order inside one hardware change, which only the order tests of chunks 3 and 4 pin)
Depends on: chunks 8, 9
Architecture capture: `site`'s `Facts` and `Replan`, the fact kinds, the coordinator's fixed table (the routing function `routeFact`) and the hand-on rule
Architecture doc: §3.2, §4, §5, §7

- Goal: [MS §6.1](master-spec.md#61-facts-and-the-coordinators-table):
  the hardware/durability cycle broken.
- Scope: in: each command of the site hardware records facts in order
  in one reused slice; the coordinator's fixed table hands every box
  fact to `boxlife` and hands on what it returns ("a restoring box
  changed" to durability, "the swap booted the box" to the site
  hardware) before taking the next fact; then the hardware replans
  once; the fourteen ports go as [MS §6.1](master-spec.md#61-facts-and-the-coordinators-table)'s
  second table says, `site.Reacher` answered by `boxlife`; the table's
  rows for the validator's failure record and an action's entry, routed
  to the coordinator's part that holds that state today (named in the
  commit). Out: packages; the site's inner types.
- Creates: `internal/sim/facts.go`.
- Changes: `internal/sim/site_hardware.go`, `internal/sim/hardware.go`,
  `internal/sim/power.go`, `internal/sim/rebuild.go`,
  `internal/sim/reach.go`, `internal/sim/tickets.go`,
  `internal/sim/orders.go`, `internal/sim/location.go`,
  `internal/sim/shop.go`, `internal/sim/boxes.go`,
  `internal/sim/losses.go`, `internal/sim/boxlife.go`,
  `internal/sim/recovery.go` (the `Game.encrypted` wrapper, a port
  today), `internal/sim/tick.go`, `internal/sim/hardware_test.go`,
  `internal/sim/power_test.go`, `internal/sim/rebuild_test.go`.
- Shared: `internal/sim/state.go`, `internal/sim/export_test.go`,
  `specs/architecture.md`, the ownership table.
- Interfaces: `boxlife` — chunk 8; `disks` — chunk 9, its commands as
  `specification_sim_disks` names them.
- Spec sections: [MS §6](master-spec.md#6-a-boxs-life-and-the-hardwaredurability-cycle-cut-1).
- Atoms: `rule_failures_on_one_tick_ordered`, `rule_order_part_action`,
  `specification_sim_site_facts`, `specification_sim_fact_routing`,
  `specification_sim_fact_hand_on` (captures);
  `specification_sim_boxlife` (the site `Reacher`);
  `specification_hardware_instants_queue`,
  `rule_hardware_instants_order_in_a_tick`;
  `specification_site_reachability` (`markReach` goes, `PlayerReaches`
  becomes the `Reacher`); `specification_hardware_state_section`.
- Done when: `hwPorts` is gone; the site hardware calls nothing above it;
  the routing function, `routeFact` in `internal/sim/facts.go` (named for
  the wave gate's structural review), takes only the fact and has no
  access to `Game` or to any subsystem's state; the hand-on rule is
  pinned by chunk 3's restore case (an array lost during a restore:
  "restore failed" before "data lost"); a quiet tick allocates nothing;
  the order tests pass.
- Verification: chunk checks.
- Split rule: none; as chunk 8.

### Chunk 11 — `boxes` and `books` become packages

Status: merged (w4, 253dc16d)
Record: 11a 0a06a108 (merge f8d6f251), 11b 3e3259ab (merge 253dc16d). No deviation from the spec or the design. Beyond the Creates line: `internal/sim/boxes/minutes.go` (the minute sums, an embedded type, to keep `Fleet` at 40 methods), `internal/sim/forces_test.go` (11a); `IndexSizes` folded into `Build`; `compareCashFailures` moved to `books`. Reported in the wave log.
Wave: 4
Owner: builder
Depends on: chunks 7, 10
Architecture capture: the `boxes` and `books` packages' exported API and read methods
Architecture doc: §2, §3.1, §3.5

- Goal: [MS §5](master-spec.md#5-the-structure) for the two lowest
  subsystems.
- Scope: in: 11a, the tests' private reads of the boxes and the books
  converted to read methods, one for one, same expected values; the
  tests that force a box's or the books' state done by hand (G7 for any
  that cannot be). 11b, `fleet` and `books` moved to
  `internal/sim/boxes` and `internal/sim/books` with their save parts;
  their `deps_test.go` entries widened (workflow deltas); both marked
  split and done in the ownership table, with their `files` records
  (`boxes` is first held here, not at chunk 8); `boxStateCode` moved
  from `encode.go` to `boxes`, exported with its inverse, which replaces
  the two inline decodes (`fleet.go`'s and `boxlife.decodeRecovery`):
  one function each way; the reads chunk 9 added to `fleet.go`
  (`profile`, `boxSpec`, `billedSize`, `index`, `stores`, `anyStores`)
  exported with it; `SensorObservables` (`boxes.go`, returned by
  `fleet.sensorObservables`) moved to `boxes`, kept reachable in `sim`
  (Read first). Out: other subsystems.
- Reads 11a fixed, kept by 11b under the same names (exported as they
  are): `fleet` `Count`, `ID`, `IDs`, `State`, `Size`, `Gen`, `Pending`,
  `Backlog`, `BoxMinute(i)`, `BootTime`, `Own`, `Readings(i)` (returns
  a copy; nothing writes through it), `SizeOf`; `books` `Ledger`,
  `NextBilling`, `DayCash`, `NextBatch`, `Expenses()` (every expense
  line, `first_of_month` included), `Invoices()` (returns
  `*ledger.Open`). Still unexported, exported by 11b with the move:
  `Due`, `Completion`, `NextCashBatch` and chunk 9's reads above.
- Test seam (spec D611): the forced writes of `forces_test.go` become
  exported methods in one file of each package, `boxes/force.go`
  (`ForceState` with the generation unchanged, `ForcePending`,
  `ForceBacklog`, `ForceBilled`, `ForceReading`) and `books/force.go`
  (`ForceNextBilling`), each a plain assignment documented as a test
  seam. `forces_test.go`'s six helpers keep their names and call them,
  so no call site and no assertion changes. A guard test in
  `forces_test.go` parses every non-test Go file of the repository and
  fails on any call of a `Force…` method: `SetState` stays the one
  state assignment the game makes, `boxlife` its only caller.
- Creates: `internal/sim/boxes/boxes.go`, `internal/sim/books/books.go`,
  `internal/sim/boxes/force.go`, `internal/sim/books/force.go`,
  and their tests.
- Changes: `internal/sim/fleet.go`, `internal/sim/boxes.go`,
  `internal/sim/books.go`, `internal/sim/encode.go`,
  `internal/sim/boxlife.go`, `internal/sim/disk.go` (chunk 9's reads
  `stores`, `profile`), `internal/sim/decode.go`,
  `internal/sim/state.go`, `internal/sim/restore_test.go` (it tests
  `boxStateCode` directly; it follows the exported function),
  `internal/sim/batch_test.go`, `internal/sim/forces_test.go`,
  `internal/sim/invoices_test.go`, `internal/sim/money_test.go`, and
  every file of package `sim` that names them.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `internal/sim/sim_test.go`, `specs/architecture.md`, the ownership
  table, the exceptions list.
- Interfaces: `codec`, `notice` — chunk 7.
- Spec sections: [MS §5.3](master-spec.md#53-the-graph),
  [MS §12](master-spec.md#12-the-tests).
- Atoms: `module_simulation`, `module_internal_packages`,
  `specification_sim_boxes_state_route` (`SetState`),
  `specification_package_dependencies` (STABLE: the widened
  `deps_test.go` entries match its layering text; a change to that
  text needs the owner's sign-off, so the chunk stops for it rather
  than revising it), `module_ledger`, `module_save`.
- Revisions: `module_simulation` and `module_internal_packages`, for
  the new packages; at the wave sync, `specification_sim_boxes_api`
  and `specification_sim_books_api` gain the read names above (the
  books capture's "added expenses" is every line), and
  `specification_sim_boxes_state_route` names the test seam as the
  second exception, test files only, held by the guard (spec D611).
- Done when: both packages import only as MS §5.3 allows; `boxes` and
  `books` marked done in the ownership table, with their `files`
  records; everything passes.
- Verification: chunk checks.
- Split rule: 11a tests (no code moved), 11b the move (no assertion
  changed), each its own owner and commit.

### Chunk 12 — `site` becomes a package, whole

Status: merged (w4, 8c8335b3)
Record: 12a a5aff3ef (merge 3b6632d0), 12b 4bccc83d (merge 8c8335b3). No deviation from the spec or the design. Beyond the Creates line: `internal/sim/site_reads.go` (12a, the reads on `siteReads`, `siteHardware` at its ceiling), `site/hardware_codec.go`, `site/site_test.go`, `sim/site_aliases.go`, `site_joins_view.go`, `site_joins_orders.go`; `site`'s `deps_test` entry without `ledger` (not imported). Reported in the wave log.
Wave: 4
Owner: builder
Depends on: chunks 10, 11
Architecture capture: the `site` package's exported API, `site.Reacher`
Architecture doc: §2, §3.2

- Goal: cut 1's site step: the site hardware in its package, still one
  type inside (its split is cut 5).
- Scope: in: 12a, the tests' private reads of the hardware (252 field
  accesses) converted to read methods; the tests that force a hardware
  state by hand (G7). 12b, the site hardware and its files moved to
  `internal/sim/site` with the `hardware` section; its `deps_test.go`
  entry widened (workflow deltas; `rng` allowed); `PartFailure`,
  `PartStatus`, `ShopModel` and `OwnAction` (`observables.go`) kept
  reachable in `sim` (Read first);
  `site` marked split and done, with its `files` records; `seconds`
  moved from `internal/sim/clock.go` to the `clock` package, exported,
  every caller (the site's files, `boxlife`, durability) calling it
  there, no copy. `facts.go` split (12b): the site's vocabulary
  (`fact`, `factKind`, `noticeFact`, the seven kinds the site records)
  goes to `site`, exported; the coordinator's table (`routes`,
  `routeFact`, `afterSite`, `applyOnArrival`, `handNotice`,
  `applyHardware`) stays in `sim`'s `facts.go`; `thenAction`
  (`location.go`) exported for `applyOnArrival`. `boxlife.settle`
  returns its own result type, declared in `boxlife.go`, its values
  "a restoring box changed" and "the swap booted the box", each one row
  of `sim`'s table under the hand-on rule; the site's enum loses
  `factRestoringChanged` and `factSwapBooted` (spec D610). The site's
  reads used outside it become exported read methods at 12b (12a's
  read methods reused where they match): the place, the player's
  place, `siteBox`, `powered`, `sitePowered`, `arrayRates`,
  `arrayCapacityGB` and the rest `boxlife` and `disks` call; the
  joins `answers`, `consoleAnswers` (`rebuild.go`) and `BoxCause`
  (`hardware.go`), with the other `Game` methods the moved files hold,
  stay in `sim` and read through them. Out: its inner types.
- Note (no decision): a receiver's nested command calls `afterSite`
  in the middle of its loop; that is safe only because the arrival
  fact is the last one `applyArrival` records (`location.go`). The
  move keeps that order; the chunk says it beside `afterSite`.
- Creates: `internal/sim/site/` (the moved files) and its tests;
  `internal/sim/site_joins.go` (the moved files' `Game` methods, the
  joins among them; split by responsibility if the builder needs,
  named in the commit).
- Changes: `internal/sim/site_hardware.go`, `internal/sim/hardware.go`,
  `internal/sim/hardware_view.go`, `internal/sim/power.go`,
  `internal/sim/reach.go`, `internal/sim/rebuild.go`,
  `internal/sim/tickets.go`, `internal/sim/orders.go`,
  `internal/sim/shop.go`, `internal/sim/known.go`,
  `internal/sim/location.go`, `internal/sim/facts.go`,
  `internal/sim/facts_test.go`, `internal/sim/observables.go`
  (`OwnAction`), `internal/sim/boxlife.go` (its site reads, `settle`'s
  result type), `internal/sim/disk.go` (`arrayRates`,
  `arrayCapacityGB`, `siteBox`, the place),
  `internal/sim/clock.go`, `internal/sim/clock/clock.go`, their
  `_test.go` files, and every file that names them or `seconds`.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `internal/sim/sim_test.go`, `specs/architecture.md`, the ownership
  table, the exceptions list.
- Interfaces: `boxes`, `books` — chunk 11; `boxlife` — chunk 8, the
  facts' table — chunk 10.
- Spec sections: [MS §6.1](master-spec.md#61-facts-and-the-coordinators-table),
  [MS §14.3](master-spec.md#143-the-cuts).
- Atoms: `module_simulation`, `module_internal_packages`,
  `specification_spares_and_orders_state`,
  `specification_sim_site_facts`, `specification_sim_fact_routing`,
  `specification_sim_fact_hand_on`, `specification_sim_clock`,
  `specification_site_reachability` (the Reacher),
  `specification_hardware_state_section` (the `hardware` section),
  `specification_known_hardware_projection`,
  `specification_site_power_state`, `specification_shop_state`,
  `specification_suppliers_and_tickets_state`,
  `specification_player_location_state`,
  `specification_hardware_instants_queue`.
- Revisions: the first two, for the new package;
  `specification_sim_site_facts` and `specification_sim_fact_routing`,
  for `boxlife`'s own result type (spec D610);
  `specification_sim_clock`, for `seconds` moving to `clock`.
- Done when: `site` compiles importing nothing above it (cut 1's
  condition, first half); `site` marked done in the ownership table,
  with its `files` records; no package outside `sim` imports `site`;
  everything passes.
- Verification: chunk checks.
- Split rule: 12a tests, 12b the move.

### Chunk 13 — `disks` and `boxlife` become packages

Status: merged (w5, 04166f55)
Wave: 5
Owner: builder
Depends on: chunk 12
Architecture capture: the `disks` and `boxlife` packages' exported API
Architecture doc: §2, §3.1, §3.3

- Goal: cut 1's end.
- Scope: in: 13a, the tests' private reads of the disks and the
  recovery records converted; 13b, both moved to `internal/sim/disks`
  and `internal/sim/boxlife` with their parts, `boxlife`'s and
  `disk`'s fields staying grouped in one embedded struct, never fields
  of `Game` of their own (spec D605, D608; `Game` at most 25 fields, no
  ceiling raised); their `deps_test.go`
  entries widened (workflow deltas); `DiskMetric` kept reachable in
  `sim` (Read first); both marked done, with their `files` records;
  the `recoveryKind` type moved from `vocab.go` into `boxlife.go`, by
  its constants. Out: durability's other state.
- Note (no decision): `decodeRecovery` takes the coordinator's
  `hasImage` as a function at load; `hasImage` reads only the
  scenario's box parameters, so it could become a question to `boxes`.
  The design gives `boxes` no such answer, so it stays a function here.
- Creates: `internal/sim/disks/`, `internal/sim/boxlife/` and their
  tests.
- Changes: `internal/sim/disk.go`, `internal/sim/boxlife.go`,
  `internal/sim/vocab.go`, `internal/sim/facts.go` (`boxlife`'s
  result rows, spec D610), `internal/sim/subsystems.go` (the grouped
  fields, spec D608), `internal/sim/boxlife_test.go`, `internal/sim/disk_test.go`,
  `internal/sim/recovery_test.go`, and every file that names them.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `internal/sim/sim_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: `site`, its exported reads, `clock.Seconds` — chunk 12;
  `boxes`' state code and its inverse, its reads — chunk 11.
- Spec sections: [MS §14.3](master-spec.md#143-the-cuts).
- Atoms: `module_simulation`, `module_internal_packages`,
  `specification_sim_boxlife`, `specification_sim_disks`,
  `specification_sim_disk_holder`, `specification_sim_recovery_record`,
  `specification_sim_boxes_state_route` (their paths move, not their
  meaning); the captures `specification_sim_disks_api`,
  `specification_sim_boxlife_api`.
- Revisions: both: `module_simulation`, whose Technical Interface makes
  `boxlife.go` and `disk.go` fields of the embedded durability struct
  and `facts.go` the coordinator's table, now packages
  `internal/sim/boxlife` and `internal/sim/disks`;
  `module_internal_packages`, "three packages under sim" becoming five,
  with `disks.Holder` declared.
- Done when: cut 1's condition holds (`site` imports nothing above it,
  `hwPorts` gone; G5); `disks` and `boxlife` marked done in the
  ownership table, with their `files` records; everything passes.
- Verification: chunk checks.
- Split rule: 13a tests, 13b the move.

Record: 13a 0817ecf3 (merge bbb6de7e), 13b f72cec09 (merge 04166f55), moved, not written fresh. Differs from the captures: `disks`' saved parts are free functions (`EncodeIO`, `DecodeIO`, `EncodeData`, `DecodeData`, `AnyData`), `Disks` at its 40 methods; `Gauge` returns a percent and a flag, `sim` builds the `Value`; `Holder` not declared yet. Reported in the wave log, for the wave sync.

### Chunk 14 — The plan's handles: the flow's values in `traffic`

Status: planned
Wave: 5
Owner: senior (saved bytes of `gates` and `back_edges`; the classes' summation order)
Depends on: chunk 13; G4
Architecture capture: `traffic`'s `Add`, `Ask`, `Result`; `sim` registers the flow's groups at build in today's order (segments, pushes, workloads, transfers), and `traffic` holds no list of sources, so a new source changes no existing package
Architecture doc: §3.4, §3.6, §6

- Goal: [MS §7.2](master-spec.md#72-call-trees-their-handles-and-their-values),
  as a `traffic` type inside `sim`, from the probe's report.
- Scope: in: segments, pushes and workloads describe their trees once
  and get handles; `traffic` holds every working value from `Add`;
  the back edges' stored addresses become indexes into its array; the
  gate's shared success moves to it; `gates` and `back_edges` written as
  `traffic`'s and `market`'s parts in today's bytes; the ownership table
  marks `traffic` split, with its `files` records. Out: the transfers
  and `writeRef` (chunk 16); the marks and the single layout (chunk 15).
- The probe's findings ([probe](probe-flow.md) §4, items 1, 3–5, 7, 8):
  inside a group the trees keep their source's order (spec D606; for
  these three groups the order they are added in); `Remove` fails loud
  on a handle already removed; a push's copy sets none of a box's own
  fields (backlog, I/O backlog, out-of-memory kill), today's value kept
  (a box crossed only by a push on an inactive segment keeps no
  backlog); the readers of `journey.out`, `push.out` and `workload.out`
  (the reach and loss marks, the observables, the validator's reads,
  `calls.go`) read through the handles, no place copied back; a removed
  push's back-edge slots are never reused (bounded by the pushes a
  scenario can start).
- Cost: the probe left api-gateway at +4.3 % over M0, about 0.7 % under
  the 5 % limit. Ask straight into the input at the tree's place (no
  `fill` pass before the run), and walk the gates and back edges from
  flat lists laid out with the input, as today's `backs`.
- Creates: `internal/sim/traffic.go`.
- Changes: `internal/sim/layout_index.go`, `internal/sim/gates.go`,
  `internal/sim/calls.go`, `internal/sim/segments.go`,
  `internal/sim/push.go`, `internal/sim/workloads.go`,
  `internal/sim/tick.go`, `internal/sim/encode.go`,
  `internal/sim/decode.go`, `internal/sim/site_joins.go` (`markReach`),
  `internal/sim/losses.go`, `internal/sim/observables.go`,
  `internal/sim/validator_reads.go`, `internal/sim/cycles_test.go`,
  `internal/sim/gates_test.go`, `internal/sim/push_test.go`,
  `internal/sim/layout_index_test.go`.
- Shared: `internal/sim/subsystems.go`, `internal/sim/state.go`,
  `internal/sim/export_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: `boxlife`, `disks` — chunk 13; the probe's report — chunk 6.
- Spec sections: [MS §7.2](master-spec.md#72-call-trees-their-handles-and-their-values),
  [MS §11.2](master-spec.md#112-the-save).
- Atoms: `module_simulation`, `specification_state_gates_section`,
  `specification_state_back_edges_section`, `specification_sim_box_order`,
  `specification_flow_call_classes_from_journeys`; the capture
  `specification_sim_traffic_plan`.
- Revisions: `module_simulation` (STABLE, revised by this line): its
  `segments.go` clause "the segments' journeys, the flow's layout…"
  becomes `traffic.go`'s.
- Done when: no stored address into another subsystem's slice remains;
  the market holds no flow value; no `out` field read outside
  `traffic`; a test removing a handle twice fails loud; `traffic`
  marked split, with its `files` records, and the ownership check
  passes; everything passes.
- Verification: chunk checks, plus `make bench` against M0, best of
  three, api-gateway's mean within 5 % (M1): the chunk's point.
- Split rule: none; as chunk 8.

### Chunk 15 — The marks once, the layout at one place

Status: planned
Wave: 6
Owner: senior (the marks' and the layout's timing against the reads in the same phase)
Depends on: chunk 14
Architecture capture: `site`'s and `boxlife`'s revision numbers; durability's call telling `traffic` the share lost
Architecture doc: §4, §7

- Goal: [MS §7.1](master-spec.md#71-the-marks) and the single layout
  of [MS §7.2](master-spec.md#72-call-trees-their-handles-and-their-values).
- Scope: in: the nine recomputations of the marks replaced by one in
  `traffic`, before the run, on a revision change; the eight layout
  callers replaced by one layout step after the run phase; the `sim`
  test that reads a mark between an event and the next tick becomes a
  check on the next tick (the one assertion change the design names,
  said in the commit); the two tests that set private state by hand and
  skip the recomputation made to go through it. Out: transfers.
- Creates: none.
- Changes: `internal/sim/site_joins.go` (`markReach`),
  `internal/sim/site/reach.go` (`OpenReach`, `CallReaches`, `Reached`),
  `internal/sim/losses.go`,
  `internal/sim/recovery.go`, `internal/sim/traffic.go`,
  `internal/sim/segments.go`, `internal/sim/transfers.go`,
  `internal/sim/tick.go`, `internal/sim/reach_test.go`, and the site and
  boxlife packages' revision counters.
- Shared: `internal/sim/export_test.go`, `specs/architecture.md`.
- Interfaces: `traffic` — chunk 14.
- Spec sections: [MS §7.1](master-spec.md#71-the-marks),
  [MS §11.1](master-spec.md#111-the-tick).
- Atoms: `rule_tick_processing_order`.
- Done when: `markReach` and its two kin are gone; one layout call site;
  everything passes.
- Verification: chunk checks.

### Chunk 16 — Transfers described to the flow

Status: planned
Wave: 6
Owner: senior (the transfers' admitted shares and the disk queue after the run)
Depends on: chunk 15
Architecture capture: the transfers' trees through the plan's handles; what `traffic` hands back per box
Architecture doc: §3.3, §3.6, §4

- Goal: [MS §7.3](master-spec.md#73-transfers).
- Scope: in: durability describes each transfer as a tree, asks its
  share each tick, reads what was admitted; `traffic` fills each box's
  input and hands back each box's queue, its disk's queue and its writes;
  `writeRef` and the list of the flow's writing classes move from
  `disks` to `traffic` (spec D601: their indexes are the flow input's),
  `disks` receiving each box's written KB through a command, in
  today's order; the ownership table's `writeRef` record moves to
  `traffic`; the out-of-memory kills applied by the coordinator after
  the loop over the boxes (chunk 5's test pins it). Out: durability's
  types.
- The probe's findings ([probe](probe-flow.md) §3.1, §3.3, §4, items
  1–6, 8): the transfers' trees are laid out in durability's visiting
  order, never the order they are added in (spec D606; durability lists
  them again in its order when it changes them, or `traffic` takes the
  order from it at layout); each transfer is described once, when it
  enters the visiting order and when the save is decoded, not at each
  layout (no transfer's description changes in flight; a later change
  that lets one must describe it again); the readers of `g.dur.flows`
  read through the handles; a transfer's copy sets a box's own fields
  only as today (first segment, workload or transfer crossing it, never
  a push's); `TestOrderEgressBeforeFinish`'s hand-made copy of a running
  transfer built through a surface that describes it, its expectation
  unchanged (spec D603; if it cannot be, G7). Cost as chunk 14's.
- Creates: none.
- Changes: `internal/sim/transfers.go`, `internal/sim/continuous.go`,
  `internal/sim/traffic.go`, `internal/sim/tick.go`,
  `internal/sim/segments.go`, `internal/sim/disks/` (`writeRef` out),
  `internal/sim/durability_view.go`, `internal/sim/transfers_test.go`,
  `internal/sim/order_flow_test.go`.
- Shared: `internal/sim/export_test.go`, `specs/architecture.md`, the
  ownership table.
- Interfaces: `traffic` — chunks 14, 15.
- Spec sections: [MS §7.3](master-spec.md#73-transfers),
  [MS §7.4](master-spec.md#74-why-the-order-is-kept).
- Atoms: none expected.
- Done when: `traffic` names no transfer; durability writes nothing of
  the flow's input; `disks` holds no index into the flow's input; a
  test pins the transfers' order (the probe's D-a fixture: several
  policies starting on one tick, a later leg starting ahead of a
  running transfer, a save taken after it and resumed, compared to the
  run kept going, state hash for state hash), shown to fail on the
  order they were added in; no tree removed twice; everything passes.
- Verification: chunk checks, plus `make bench` against M0, best of
  three, api-gateway's mean within 5 % (M1).

### Chunk 17 — `traffic` and `workloads` become packages

Status: planned
Wave: 7
Owner: builder
Depends on: chunk 16
Architecture capture: the `traffic` and `workloads` packages' exported API
Architecture doc: §2, §3.6

- Goal: cut 2's end.
- Scope: in: 17a, the tests' private reads of the flow plan and the
  workloads converted; 17b, both moved to `internal/sim/traffic` and
  `internal/sim/workloads`, their `deps_test.go` entries widened
  (workflow deltas); `workloads` marked split, both done, with their
  `files` records. Out: the market.
- Creates: `internal/sim/traffic/`, `internal/sim/workloads/` and their
  tests.
- Changes: `internal/sim/traffic.go`, `internal/sim/layout_index.go`,
  `internal/sim/gates.go`, `internal/sim/calls.go`,
  `internal/sim/workloads.go`, `internal/sim/subsystems.go`,
  `internal/sim/workloads_test.go`, `internal/sim/gates_test.go`,
  `internal/sim/cycles_test.go`, `internal/sim/layout_index_test.go`,
  and every file that names them.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `internal/sim/sim_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: `boxlife`, `disks` — chunk 13.
- Spec sections: [MS §14.3](master-spec.md#143-the-cuts).
- Atoms: `module_simulation`, `module_internal_packages`.
- Revisions: both.
- Done when: cut 2's condition holds (no other package names the flow's
  input; no stored address; G5); `traffic` and `workloads` marked done
  in the ownership table, with their `files` records; everything
  passes.
- Verification: chunk checks.
- Split rule: 17a tests, 17b the move.

### Chunk 18 — Durability's types, first half: holders, save parts, policies to shipping

Status: planned
Wave: 7
Owner: senior (the stored totals' summation order through `disks.Holder`; durability's save bytes per type)
Depends on: chunk 17
Architecture capture: `disks.Holder`'s order of holders; each durability type's save part
Architecture doc: §3.3, §6

- Goal: [MS §8](master-spec.md#8-durability-cut-3) for the stored
  sizes, the save and six of the nine types.
- Scope: in: the stored-size recomputation leaves durability: `disks`
  asks its holders in the fixed order (copies, transfers, tests, logs);
  each type writes and reads its own part of `durability` in today's
  bytes; the policies, copies, estimates, transfers, media and shipping
  types, each with its responsibility; the ownership table's one
  `durability` owner replaced by [MS §8](master-spec.md#8-durability-cut-3)'s
  nine (policies, copies, estimates, transfers, media, shipping,
  losses, restore choices, restores; [MS §13.2](master-spec.md#132-ownership)),
  each with its `type` records, the six of this chunk marked split
  with their `files` records; the front and the view the coordinator's
  until chunk 19. Out: losses, restore choices, restores (listed, not
  split), the front and the view.
- Creates: `internal/sim/policies.go`, `internal/sim/copies.go`,
  `internal/sim/media.go`.
- Changes: `internal/sim/durability.go`, `internal/sim/estimate.go`,
  `internal/sim/transfers.go`, `internal/sim/couriers.go`,
  `internal/sim/continuous.go`, `internal/sim/restore.go`,
  `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/durability_test.go`, `internal/sim/estimate_test.go`,
  `internal/sim/transfers_test.go`, `internal/sim/continuous_test.go`.
- Shared: `internal/sim/subsystems.go`, `internal/sim/state.go`,
  `internal/sim/export_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: `disks` — chunk 13; `traffic` — chunk 17.
- Spec sections: [MS §8](master-spec.md#8-durability-cut-3),
  [MS §11.2](master-spec.md#112-the-save).
- Atoms: none expected.
- Done when: `restock` is gone; the table holds durability's nine
  owners in place of one; the six types pass the per-type and
  ownership checks, each marked split, with its `files` records;
  everything passes.
- Verification: chunk checks.
- Split rule: 18a the holders and the save parts; 18b the six types.

### Chunk 19 — Durability's types, second half: losses, restores, the front, the view

Status: planned
Wave: 8
Owner: senior (the knot of a loss aborting a restore and a restore settling losses; the orders of a restore's start and end)
Depends on: chunk 18
Architecture capture: the restore's description handed to planning; the front's phase order
Architecture doc: §3.3, §4

- Goal: [MS §8](master-spec.md#8-durability-cut-3) completed inside
  `sim`.
- Scope: in: the losses, restore choices and restores types; planning
  receives a description of a restore, not the running record; the front
  runs the phases in today's order (restores, then losses); the view;
  ransomware and the region's outage as routines of durability (taken
  from the registry's port, the outage's state changed through
  `boxlife`); nothing of durability left on `Game`. Out: the package.
- Creates: `internal/sim/restore_choices.go`.
- Changes: `internal/sim/losses.go`, `internal/sim/restore.go`,
  `internal/sim/recovery.go`, `internal/sim/durability.go`,
  `internal/sim/durability_view.go`, `internal/sim/transfers.go`,
  `internal/sim/losses_test.go`, `internal/sim/restore_test.go`,
  `internal/sim/durability_view_test.go`.
- Shared: `internal/sim/subsystems.go`, `internal/sim/state.go`,
  `internal/sim/export_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: the six types — chunk 18.
- Spec sections: [MS §8](master-spec.md#8-durability-cut-3).
- Atoms: none expected.
- Done when: the nine types, the front and the view pass the per-type
  and ownership checks, the last three owners marked split with their
  `files` records (the front's and the view's files given to an owner
  or left to the coordinator, said in the commit); `Game` holds no
  durability method; everything passes.
- Verification: chunk checks.
- Split rule: 19a restore choices and restores; 19b losses, the front,
  the view, the two routines.

### Chunk 20 — `durability` becomes a package

Status: planned
Wave: 8
Owner: builder
Depends on: chunk 19
Architecture capture: the `durability` package's exported API
Architecture doc: §2, §3.3

- Goal: cut 3's end.
- Scope: in: 20a, the tests' private reads of durability (589 field
  accesses) converted, the forced states by hand (G7); 20b, durability's
  files moved to `internal/sim/durability`, its `deps_test.go` entry
  widened (workflow deltas); `Estimate`, `PolicyInfo`,
  `RestoreOutcome` and `EgressFreeGB` kept reachable in `sim` (Read
  first); the nine owners' records pointed at the package, each
  marked done; `disks`' and `boxlife`'s fields stay in one embedded
  struct of `Game` holding nothing of durability's (spec D608; `Game`
  at most 25 fields). Out: the market.
- Creates: `internal/sim/durability/` and its tests.
- Changes: `internal/sim/durability.go`, `internal/sim/durability_view.go`,
  `internal/sim/estimate.go`, `internal/sim/transfers.go`,
  `internal/sim/couriers.go`, `internal/sim/continuous.go`,
  `internal/sim/losses.go`, `internal/sim/restore.go`,
  `internal/sim/recovery.go`, `internal/sim/restore_choices.go`,
  `internal/sim/policies.go`, `internal/sim/copies.go`,
  `internal/sim/media.go`, `internal/sim/subsystems.go`, their
  `_test.go` files, and every file that names them.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `internal/sim/sim_test.go`, `specs/architecture.md`, the ownership
  table.
- Interfaces: `traffic` — chunk 17.
- Spec sections: [MS §14.3](master-spec.md#143-the-cuts);
  definition of done items 4–6.
- Atoms: `module_simulation`, `module_internal_packages`.
- Revisions: both.
- Done when: cut 3's condition holds (nothing of durability on `Game`;
  G5); durability's nine owners marked done in the ownership table,
  with their `files` records; everything passes. Then G6.
- Verification: chunk checks.
- Split rule: 20a tests, 20b the move.

### Chunk 21 — The market's types

Status: planned
Wave: 9
Owner: builder
Depends on: chunk 20; G6
Architecture capture: the market's front and its stage order
Architecture doc: §3.4

- Goal: [MS §9](master-spec.md#9-the-site-and-the-market-cuts-4-and-5)
  for the market, inside `sim`.
- Scope: in: signals, segments, accounts, pushes, offers as types, the
  build, save and planning code moved to a front that runs the minute's
  stages in order; marked split, with their `files` records. Out: the
  package.
- Creates: `internal/sim/market_front.go`.
- Changes: `internal/sim/market.go`, `internal/sim/accounts.go`,
  `internal/sim/segments.go`, `internal/sim/push.go`,
  `internal/sim/push_objective.go`, `internal/sim/offers.go`,
  `internal/sim/signals.go`.
- Shared: `internal/sim/export_test.go`, `specs/architecture.md`, the
  ownership table, the exceptions list.
- Interfaces: `traffic` — chunk 17; `books` — chunk 11.
- Spec sections: [MS §9](master-spec.md#9-the-site-and-the-market-cuts-4-and-5).
- Atoms: `module_customer_segment`.
- Done when: no market type over the limits; the ownership check passes
  for them, each marked split in the ownership table, with its `files`
  records; everything passes.
- Verification: chunk checks.
- Split rule: 21a signals, segments, accounts; 21b pushes, offers, the
  front.

### Chunk 22 — `market` becomes a package

Status: planned
Wave: 10
Owner: builder
Depends on: chunk 21
Architecture capture: the `market` package's exported API
Architecture doc: §2, §3.4

- Goal: cut 4's end.
- Scope: in: 22a, the tests' private reads of the market (615 field
  accesses) converted, forced states by hand (G7); 22b, the move to
  `internal/sim/market`, its `deps_test.go` entry widened (workflow
  deltas; `rng` allowed); `SegmentStatus` and `RenewalDraw` kept
  reachable in `sim` (Read first); the market's owners marked done.
- Creates: `internal/sim/market/` and its tests.
- Changes: the market's files of chunk 21; their tests
  `internal/sim/accounts_test.go`, `internal/sim/segments_test.go`,
  `internal/sim/push_test.go`, `internal/sim/offers_test.go`,
  `internal/sim/signals_test.go`, `internal/sim/renewal_test.go`,
  `internal/sim/reputation_test.go`, `internal/sim/anniversary_test.go`;
  and every file that names them.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `internal/sim/sim_test.go`, `specs/architecture.md`, the ownership
  table, the exceptions list.
- Interfaces: the market's types — chunk 21.
- Spec sections: [MS §14.3](master-spec.md#143-the-cuts).
- Atoms: `module_simulation`, `module_internal_packages`.
- Revisions: both.
- Done when: cut 4's condition holds (G5); the market's owners marked
  done in the ownership table, with their `files` records; everything
  passes.
- Verification: chunk checks.
- Split rule: 22a tests, 22b the move.

### Chunk 23 — The site's inner types

Status: planned
Wave: 9
Owner: builder
Depends on: chunk 20; G6
Architecture capture: the site's front: the facts and the table of instants; `site.View` and the inner types' reads and commands (spec D612)
Architecture doc: §3.2

- Goal: cut 5, [MS §9](master-spec.md#9-the-site-and-the-market-cuts-4-and-5).
- Scope: in: shop, parts, power, reach, work, orders, tickets, the
  player's place, known state, view as types inside `site`; the
  hardware state's 27 fields shared out among them; the build, save
  and planning code in the front. The site's whole surface, not only
  `Hardware`'s 132 methods (spec D612): `Reads` (34 methods,
  `reads.go`, `reads_game.go`), `Views` (14, `views.go`) and the
  exported free functions over `*Hardware` (`ArrayRates`,
  `ArrayCapacityGB` in `rebuild.go`; `ChangeModel`, `UnlockModels` in
  `views.go`, which become the shop's commands) become methods of the
  inner type that owns their state; `Reads` and `Views` merge into the
  one `site.View` (`view.go`), which holds no state of its own and
  exposes the inner types' reads, and which chunk 26 extends; the
  reads only tests call go with the rest, none dropped (MS §12);
  `View.Observable(at)` returns `HwObservable` by value (spec D613).
  `Forces` (spec D611) splits the same way: each inner type's force
  methods assign its own fields, all kept in `force.go`, `ForcesOf`
  the tests' one entry, so the guard test still holds. Out: anything
  outside `site`.
- Note (no decision): the arrival fact stays the last one the player's
  arrival records (chunk 12's note on `afterSite`); the player's place
  as a type keeps that order.
- Creates: `internal/sim/site/front.go`, `internal/sim/site/view.go`.
- Changes: the files of `internal/sim/site/` (chunk 12) and their tests
  (`internal/sim/site/reads.go`, `internal/sim/site/reads_game.go`,
  `internal/sim/site/views.go` merged into the view and the inner
  types' files); every file outside `site` that calls
  `Reads()`, `Views()`, `ArrayRates`, `ArrayCapacityGB`, `ChangeModel`,
  `UnlockModels` or `ForcesOf` (about 30 at wave 4, half of them tests:
  `internal/sim/site_joins.go`, `internal/sim/site_joins_view.go`,
  `internal/sim/site_joins_orders.go`, `internal/sim/observables.go`,
  `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/queue.go`, `internal/sim/transfers.go`,
  `internal/sim/validator_reads.go`, the moved `disks` and `boxlife`,
  `internal/sim/forces_test.go`, `internal/sim/site_reads_test.go`,
  and the rest that name them).
- Shared: `specs/architecture.md`, the ownership table, the exceptions
  list.
- Interfaces: `site` — chunk 12.
- Spec sections: [MS §9](master-spec.md#9-the-site-and-the-market-cuts-4-and-5).
- Atoms: `specification_spares_and_orders_state`.
- Done when: cut 5's condition holds (no site type over the limits;
  G5); no exported type or free function in `site` reaches across the
  inner types' state (`View` and `Forces` only expose the inner types'
  own methods); `Reads` and `Views` gone, one `site.View`; the site's
  inner types marked split, then done, in the ownership table, with
  their `files` records; everything passes.
- Verification: chunk checks.
- Split rule: 23a shop, parts, power, reach, work, each with its
  reads, commands and force methods (`Reads`, `Views`, `Forces` reach
  them through the inner types until 23b); 23b orders, tickets, the
  player's place, known state, view, the front, the merge into
  `site.View`.

### Chunk 24 — Monitoring's sources and package

Status: planned
Wave: 10
Owner: builder
Depends on: chunk 22
Architecture capture: `monitoring.Source`
Architecture doc: §2, §3.7

- Goal: [MS §10.1](master-spec.md#101-monitorings-sources).
- Scope: in: each subsystem that provides figures implements
  `monitoring.Source`; `obsPorts` gone; the workloads' and disks'
  observables answered by their packages; monitoring moved to
  `internal/sim/monitoring` (its tests converted in a first commit, the
  move in a second), its `deps_test.go` entry widened (workflow
  deltas); `Value`, `ObservableInfo` and the alert types kept reachable
  in `sim` (Read first); `monitoring.Source` names only leaf and model
  types, or each source is an adapter in `sim` over its subsystem's
  reads (the chunk says which in its commit); `monitoring` marked split
  and done, with its `files` records. Out: the alert step's place in
  the tick.
- Creates: `internal/sim/monitoring/` and its tests.
- Changes: `internal/sim/monitoring.go`, `internal/sim/observables.go`,
  `internal/sim/alerts.go`, `internal/sim/conditions.go`,
  `internal/sim/alerts_test.go`, `internal/sim/conditions_test.go`.
- Shared: `internal/deps_test.go`, `internal/sim/export_test.go`,
  `specs/architecture.md`, the ownership table.
- Interfaces: `market` — chunk 22.
- Spec sections: [MS §10.1](master-spec.md#101-monitorings-sources).
- Atoms: `module_alert_engine`.
- Done when: monitoring imports none of the subsystems;
  `monitoring.Source` names only leaf and model types; `monitoring`
  marked done in the ownership table, with
  its `files` records; everything passes.
- Verification: chunk checks.
- Split rule: 24a tests, 24b the sources and the move.

### Chunk 25 — The registry's ports

Status: planned
Wave: 10
Owner: builder
Depends on: chunks 22, 23
Architecture capture: `registry.Game` as five named ports; the adapters
Architecture doc: §5, §7

- Goal: [MS §10.2](master-spec.md#102-the-registrys-port).
- Scope: in: `registry.Game` composed of five named ports with the same
  method set; `entryGame` and `effectGame` as small adapters in `sim`,
  each method one command of one subsystem, then the facts handed on;
  the array rebuild checks moved to `site`. Out: `content` (unchanged).
- Creates: `internal/sim/ports.go`.
- Changes: `internal/registry/engine.go`, `internal/sim/boxes.go`,
  `internal/sim/effects.go`, `internal/sim/effects_test.go`.
- Shared: `specs/architecture.md`, the ownership table.
- Interfaces: `site` — chunk 23; `market` — chunk 22.
- Spec sections: [MS §10.2](master-spec.md#102-the-registrys-port).
- Atoms: `module_registry`, `module_content`.
- Done when: no entry of `content` changed; each adapter method calls
  one command; everything passes.
- Verification: chunk checks.

### Chunk 26 — Read-only views

Status: planned
Wave: 11
Owner: builder
Depends on: chunks 24, 25
Architecture capture: each package's view type and the methods it takes from `Game`
Architecture doc: §3

- Goal: [MS §10.3](master-spec.md#103-read-only-views).
- Scope: in: each package's one `View` (no exported field, no changing
  method) embedded in `Game`; `site`'s is chunk 23's `site.View`
  (spec D612), extended here, never a second view type; `Game`'s
  exported one-line reads move to
  the view of the package that owns the answer; `view`, `session`,
  `avail` and `validate` unchanged; chunk 1b's ownership test extended so
  a view type's methods write no field, assign through no pointer and
  return no pointer (spec D613).
  Out: `Game`'s own types.
- Creates: a view file in each subsystem package but `site` (chunk
  23's `site/view.go`).
- Changes: `internal/sim/validator_reads.go`, `internal/sim/upcoming.go`,
  `internal/sim/result.go`, `internal/sim/state.go`,
  `tools/quality/ownership/ownership.go`,
  `tools/quality/ownership/ownership_test.go`.
- Shared: `specs/architecture.md`.
- Interfaces: the packages — chunks 11–24.
- Spec sections: [MS §10.3](master-spec.md#103-read-only-views).
- Atoms: `module_simulation`, `module_view`.
- Done when: no caller outside `sim` changed; one view per package;
  each view within the
  limits; the ownership test refuses a view method that writes a field,
  assigns through a pointer or returns a pointer, shown to fail on a
  planted fault for each;
  everything passes, `make e2e` at the wave gate.
- Verification: chunk checks.

### Chunk 27 — The coordinator's own types

Status: planned
Wave: 11
Owner: builder
Depends on: chunk 26
Architecture capture: none
Architecture doc: §3, §4, §6, §7

- Goal: [MS §10.4](master-spec.md#104-the-coordinators-own-types) and
  cut 6's condition.
- Scope: in: the events' schedule, the objectives, the availability and
  the ports' adapters as types of their own; `Game` holds the phases,
  the queue and the save's list of parts; the engine's lines leave the
  exceptions list, or `Game`'s stays by the owner's grant (G8); the
  embedded group of moved subsystems' fields (spec D608) undone only
  if `Game` stays within 25 fields. Out:
  nothing else.
- Creates: `internal/sim/schedule.go`.
- Changes: `internal/sim/state.go`, `internal/sim/tick.go`,
  `internal/sim/objectives.go`, `internal/sim/conditions.go`,
  `internal/sim/queue.go`.
- Shared: `specs/architecture.md`, the exceptions list, the ownership
  table.
- Interfaces: the views — chunk 26.
- Spec sections: [MS §10.4](master-spec.md#104-the-coordinators-own-types);
  definition of done items 10–13.
- Atoms: `module_simulation`, `module_availability`.
- Done when: cut 6's condition holds (G5); everything passes.
- Verification: chunk checks.

## Release gate

On `v0.5.2-rg`, after the last wave's gate (wave 11, or wave 8 if G6
closes the release after cut 3): every item of
[MS §17](master-spec.md#17-definition-of-done) that the release covers
on the merged code; M1 best of three; M2; M4; `make whole-game`; `make
e2e`; the version commit (engine `0.5.2`, the saves' and reports'
`engine` field, nothing else); the release notes; `doc-ids lint spec`;
then G9, the exceptions list re-evaluated with the owner (MS §17
item 14), before the release closes.
