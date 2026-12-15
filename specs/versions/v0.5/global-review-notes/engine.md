# arch_gm global review, part A: the Go engine's code quality (v0.5, 7bf43ef)

Snapshot read: /home/bastien/work/arch_gm-wt/review (detached at main 7bf43ef). Read-only: no file in the
repository changed, no make target run. Commands run: `go list` (imports), `go vet ./...` (clean),
`go test -count=1 -short ./internal/flow ./internal/money` (ok), golangci-lint v2 with the repo's
`.golangci.yml`, and a second config held in the scratchpad (gocyclo, gocognit > 25, funlen, dupl at 100,
nestif). Two small stdlib-only AST scripts, also in the scratchpad, measured function lengths and found
`range` over maps through go/types.

## 0. Figures

| Figure | Value |
|---|---|
| Non-test Go (internal, cmd, tools) | 62,177 lines; 46,783 code, 10,563 comment, 4,745 blank (comment/code 0.23) |
| Test Go | 47,456 lines (0.76 of the non-test lines); 952 Test funcs, 17 benchmarks, 3 fuzz targets (all in `scenario`) |
| Functions (non-test) | 2,563; mean 14 lines; 44 over 60 lines, 17 over 100 |
| gocyclo > 15 (repo config) | 51, the baseline's figure exactly (quality-baseline.json, unchanged since 2026-12-11, v0.3) |
| gocognit > 25 (not gated) | 36 functions; worst `(*semantics).effects` 97 (scenario/effects.go:126), `(*validator).record` 83 (validate/ablation.go:295), `avail.List` 75 (avail/avail.go:244), `(*Game).decodeState` 66 (sim/decode.go:237), `view.State` 66 (view/view.go:678), `(Param).parse` 61 (registry/params.go:415), `(*Outcome).Warnings` 62 (validate/warnings.go:124) |
| Other lint (repo config) | errcheck 39 (all deferred Close/Remove on cleanup paths, 21 in tests or tools), staticcheck 7 (QF style only), ineffassign 1 (test); all at the baseline |
| go vet | clean |
| `@spec-link` (non-test) / `@test-link` | 1,251 / 2,008; 252 of 265 non-test files tagged (the 13 untagged ones are fixtures, `view/docs.go`, `flow/integrals.go`) |
| Game struct (internal/sim/state.go:310) | ~65 fields; 673 methods on `*Game` across 47 files, 139 exported |

## 1. Structure

### Dependency direction (go list, internal imports)

```
sim       -> customers detmath flow hardware ledger money registry rng scenario
view      -> hardware ledger money registry scenario sim
avail     -> money registry scenario sim
session   -> avail ledger registry save scenario sim version view
live      -> hardware registry save scenario session sim view
stream    -> live money registry save session view            (no sim: as specified)
httpapi   -> avail live registry save scenario session stream view webui   (no sim: as specified)
client    -> avail httpapi session view
cli       -> avail client content hardware httpapi live registry save scenario session sim stream validate version view webui
registry  -> customers money rng
save      -> version                                           (never session: as specified)
```

What holds from specs/architecture.md §1: the transports (`httpapi`, `stream`) never import `sim`; `save`
never imports `session`; no cycle; `flow` depends only on `detmath`.

Departures (all low impact, no cycle):
- `registry` (the framework) imports `customers` (a model package), for the trait-model return types
  (registry/engine.go:456-505). The spec says the model packages know `registry`, not the reverse. Today this
  only means `customers` can never use the registry framework.
- `sim` types leak upward through `session`'s API: `live` uses `sim.StopReason`, `sim.AlertChange`,
  `sim.Notice` (live/game.go:218-261, live/wait.go:50-51). `cli` uses `sim.Stop`, `sim.Severity`,
  `sim.Condition`, `sim.ParseCondition` (cli/author_run.go:55-124). Re-exporting them from `session` would
  make "live sits above session" true in the imports too.
- `client`, the player's HTTP client, imports `session`, `httpapi` and `view` for their wire types
  (client/client.go:153-190), so it carries the whole engine with it. That is harmless in one binary, but it
  prevents a thin client later.
- Validator-only concerns sit inside `sim`: validator_reads.go (282 lines: renewal draws, push wins, part
  failures, recorded "never encoded, never restored"). This is presentation logic in the simulation package.

### Largest files and functions

Files: registry/engine.go 1,367 (the extension interfaces), sim/restore.go 1,347, httpapi/schema.go 1,343
(mostly documentation strings), scenario/semantics.go 1,239, view/view.go 1,175, scenario/decode.go 1,150,
sim/state.go 967, registry/params.go 917.

Longest functions: content/notice_kinds.go:16 `noticeKindEntries` 176 lines and content/effects.go:351
`effectEntries` 151 (data tables, acceptable); sim/decode.go:237 `decodeState` 172; view/view.go:678
`State` 169 (20 `if`s, one per optional part added by successive versions); validate/ablation.go:295
`record` 159; registry/params.go:415 `parse` 141; scenario/canonical.go:122 `scenario` 134;
validate/warnings.go:124 `Warnings` 127; scenario/effects.go:126 `effects` 126; sim/encode.go:134
`encode` 112.

### `internal/sim`

The package has 19,543 lines in 47 non-test files, flat, one type. `Game` holds every subsystem: boxes,
disk, dur(ability), hw, segments, pushes, offers, ledger, invoices, workloads, flow buffers, observables,
alert rules, encoder, validator reads. Each version's feature arrived as files of `*Game` methods:
- v0.3 customers: accounts, offers, push, signals, effects, continuous; about 3.1k lines.
- v0.4 hardware: hardware, location, tickets, orders, power, shop, known, rebuild, reach, hardware_view;
  about 3.9k lines.
- v0.5 durability: restore, durability, losses, transfers, couriers, recovery, disk, estimate,
  durability_view; about 5.6k lines.

It stays navigable because every file opens with a header naming its spec section and atoms, and file
names match features. But nothing enforces a boundary: any file reads any field. The v0.5 files reach into
`g.boxes`, `g.hw`, `g.segments` and `g.outs` directly, and the tests do too (906 accesses to private
`g.<field>` in sim tests, 61 of them assignments).

## 2. Duplication and accretion

**D1. Five copies of the JSON-Schema builder (medium).** `type obj` (an ordered map), `newObj`, `set`,
`MarshalJSON` and `describe` are defined separately in httpapi/schema.go:1295, stream/schema.go:487,
scenario/schema.go:34, validate/schema.go:153 and save/document.go:185. The reflection walker `schemaOf` /
`closedObject` / `addFields` exists twice, httpapi/schema.go:1163-1293 and stream/schema.go:384-485. It has
already drifted:
- `required := []string{}` against `var required []string`;
- `additionalProperties` set at a different point;
- stream's error text says "omitted when empty", httpapi's "omitted when empty or optional".

`noticeKindNames`, `noticeKinds` and `fieldList` are copied in httpapi/schema.go:1216-1254 and
stream/schema.go:323-362. `closedObject(reflect.Type, doc, props)` appears again in save/document.go:236 and
validate/schema.go:423. About 700 lines in all. Recommendation: one `internal/jsonschema` package (obj, the
reflection walker with options for omitEmpty and docs maps, closedObject, the notice-kind alternatives); the
five generators keep only their documents. The generated schemas must come out byte-identical: `make
generate` and a diff. Effort: 1 day.

**D2. Value formatting implemented two or three times (medium; one latent bug).**
- view/view.go:1145 `exactMoney` is a copy of scenario/values.go:137 `canonicalMoney`.
- view/view.go:1160 `duration` copies scenario/values.go:153 `canonicalDuration`.
- view/view.go:1081 `paramValue` re-implements scenario/canonical.go:435-490 `value`/`composite` as a
  second switch on `registry.Value.Type`. The copy has already drifted: it has **no `registry.Boolean`
  case** and ends in `panic("view: a parameter of type %v")` (view/view.go:1140). Boolean parameters exist
  today, in content/set_policy.go:42-44 and content/data_loss_events.go:41,113, but only on actions and
  events. The first Boolean parameter on an objective or an offer effect (view/view.go:717 and 921,
  view/scenario.go:33 render those) will panic the state view.

The parameter-type switch appears in 10 places: registry/params.go:191 and 419, registry/catalog.go:168,
scenario/canonical.go:436 and 461, scenario/schema.go:126, scenario/decode.go:370, scenario/semantics.go:536,
view/view.go:1082, sim/location.go:340 (which panics on unknown types too), and cli/catalog.go:664. Adding a
parameter type means 10 coordinated edits.

Recommendation: move the canonical text forms (money, duration, instant, decimal, value-to-JSON) into
`registry` (or `money`) as exported functions. Have view call scenario's canonical value writer. Add a test
that iterates every `registry.Type` through every switch. Effort: 0.5-1 day.

**D3. Action routing by capability interfaces, repeated in four places (medium).** Whether an action
targets an offer, a policy, hardware or a box is decided by type assertions on `registry.Action`
(OfferAction, PolicyAction, PolicyRun, RestoreAction, HardwareAction, ArrayAction, RecoveryExcluded,
ModelAction, TicketAction, TripAction), in a fixed order, separately in:
- sim/boxes.go:228-258 `Queue` and :179-220 `apply`, which then dispatch on bool flags `answer`, `hardware`,
  `policy` and `alert` in `queuedAction` (state.go:449-468), a tagged union written as booleans;
- avail/avail.go:244-333 `List` (cognitive 75), with `isAnswer`, `isArrayAction`, `isPolicyAction`,
  `isRestoreAction` and one special case per version ("a scenario before v0.5 never has", :249-253);
- session/act.go:146-200;
- scenario/semantics.go.

`session.Act` validates by finding the action in the listing (act.go:52), which keeps avail and session
from disagreeing. That part is good. But `sim.Queue` re-derives the route on its own and panics on a
mismatch (boxes.go:231-256).

Recommendation: add `Route() registry.Route` (box | offer | policy | hardware) to `registry.Action`, or
store the route on the registry entry. Have avail, session and sim switch on that one value, and replace the
bool flags with a `route` field. Effort: 1-2 days.

**D4. Notice kinds listed three times (low-medium).** The lists are sim/notices.go:39 (`NoticeKinds []string`,
plus the constants spread across files such as sim/restore.go:31-38), content/notice_kinds.go:16 (registry
docs) and view/notices.go:22 (field lists). Stream and httpapi then each derive their schema from the view's
list. Cross-check tests exist (content_test, view_test, sim_test reference `NoticeKinds`), so drift is
caught, but every new notice touches three files, four with the UI. Recommendation: carry the fields on the
registry entry (content), and derive the sim list and the view list from it. Effort: 0.5 day.

**D5. Smaller accretions (low).**
- Time constants defined six times: cli/bench.go:31, cli/author_run.go:62, validate/ablation.go:57,
  hardware/clock.go:29-31, ledger/storage.go:63, sim/clock.go:24-25.
- Tick-to-instant conversion twice: ledger/billing.go:42 `instant` against sim/clock.go:52.
- The daily-checkpoint stride written twice: cli/author.go:172-186 and live/game.go:219-246 (+
  live/pacing.go:142 `nextMidnight`).
- The entry-kind classification of a billing batch is a duplicated switch: sim/tick.go:286-295 `bill` and
  :336-348 `batch`.
- `ledger.Bill(..., storage ...StorageBill)` gained v0.5's storage as a variadic tail rather than a field of
  a bills struct like `ledger.Batch`.
- dupl at threshold 100 finds three small clones: cli/author_ledger.go:20 against author_notices.go:15,
  cli/game.go:476 against :499, httpapi/documents.go:248 against :259.

**D6. Queue entry kinds packed into `seq` offsets (low).** sim/queue.go:30-44 and tick.go:253-273 work this
way:
- `seq == seqContract` (-1) marks the contract step;
- a hardware instant is "number of boxes + kind's rank";
- an offer push is "seq past the events', the offer's index added", decoded as `int(e.seq)-len(g.events)`
  (tick.go:268), plus bools `announce` and `offerPush`.

The order is correct and documented, but adding a kind means reworking the arithmetic. Recommendation: an
explicit `kind` field ranked inside each class. Effort: 0.5 day, golden-neutral if the order is kept.

**D7. Byte-for-byte compatibility branches that D302 no longer requires (low).** flow/flow.go:277-278 and
308-310 keep a single-class branch (`d = only.CPU`, `Admitted = adm`) "as v0.1 did, bit for bit"
(flow.go:171-173). view/lanes.go:154-189 `moreBoxes` keeps a v0.4 map's stream as it was. The billing
notice has two field variants (view/notices.go:26-27). avail/avail.go:247-253 keeps a v0.1 listing as it
was. Saves are disposable until v1.0 (D302), so these branches only protect golden bytes. Recommendation:
at a version boundary, drop them with one `make golden` re-record said in its commit. Effort: 0.5 day each.

## 3. Correctness hygiene

**C1. 116 `panic` calls in non-test code and no `recover` anywhere (medium-high for the server).** Examples:
- sim/location.go: 8 (e.g. :232 "by self on site while travelling", :261 "a trip while travelling");
- sim/effects.go: 8 (:131 "activates segment already active", :161, :216, :242, :288);
- sim/boxes.go: 8 (`Queue`, :231-256);
- ledger/journal.go:57 "balance overflows";
- ledger/billing.go:231 "revenue overflows";
- money/money.go:144;
- session/act.go:59.

Most are honest invariant asserts. But each live game runs in its own goroutine (live/driver.go:216,
live/store.go:133 `go g.loop()`), and player requests execute inside that loop. One invariant breach in one
game therefore exits the whole `archgm serve` process: every game on the server dies, with progress lost
since its last daily checkpoint. The server is public on the VPS. The validator's worker goroutines
(validate/validate.go:254-262) have the same exposure.

Recommendation: a `recover` at three boundaries:
1. `live.Game.loop`: mark that game failed, persist what is safe, log the stack, keep the server up;
2. `validate.parallel`'s goroutines: turn a panic into an engine-error finding;
3. the HTTP handler middleware, for symmetry.

Also convert the panics that a hostile but valid input can reach into `g.err` (the sticky error already in
`Game`, state.go:444). The overflow panics are the case here; see C2. Effort: 0.5-1 day.

**C2. Money overflow is checked in some places and not others (low-medium).** `ledger` checks segment
revenue (billing.go:231) and the balance (journal.go:57), by panic. These products are unchecked:
sim/accounts.go:343 and sim/signals.go:59 (`money.Amount(n) * s.monthlyValue()`), sim/result.go:269, and
ledger/hardware.go:42 (`Amount(count) * price`).

The registry bounds allow it. With market_size ≤ 1e7 customers (content/bass.go:36) and price ≤ 100,000
(content/self_serve.go:45), one segment's month is 1e18 micro-units, against a ceiling of 9.2e18; 16
segments over 12 months pass it. A scenario that validates can therefore crash the engine (C1).

The float-to-Amount conversions `money.Amount(math.Floor(x))` (ledger/egress.go:34, sim/calls.go:100,
sim/estimate.go:244 and 253) have no range check; an out-of-range float gives MinInt64 on amd64.

Recommendation: have the validator check a scenario-level money envelope (max customers × max price ×
months × segments < MaxAbsAmount). Add a checked `money.Mul` that fails into `g.err`. Effort: 0.5 day.

**C3. Determinism is well guarded.** detmath/rules_test.go statically refuses `math/rand`, `time.Now`,
`time.Since`, `go` statements, `math.Exp`, `unsafe` and dot imports in the simulation and presentation
packages. The platform is fixed (GOAMD64=v1, refused elsewhere: detmath/platform.go). The flow uses
`detmath.Exp`. The test leaves map iteration to review, so it was checked here with go/types. The non-test
`range` over a map in sim, view, session, scenario, registry and stream is 20 sites, and all of them build
maps or sort first. Examples: scenario/policies.go:283 `sortedIDs`, view/view.go:1057 "building a map",
sim/durability.go:812 (feeds `CheckPolicy`, which sorts). The lookup maps on `Game` are commented "never
iterated" (state.go:323, 396).

Two gaps:
- `registry` and `scenario` are in neither rules set (rules_test.go:20-23), though both feed the game's
  state: scenario resolution, parameter defaults.
- The determinism rules do not cover `hardware` and `content` map iteration either.

Recommendation: add `registry` and `scenario` to the rules sets. Add a go/types map-range check to
rules_test (about 40 lines, like the scratchpad script) that flags any `range` over a map whose body
appends to an outer slice without a sort. Effort: 0.5 day.

**C4. Input bounds are good.**
- scenario: MaxFileSize 1 MiB and MaxDepth (scenario/json.go);
- save: 16 MiB, snapshot: 64 MiB, both read through a LimitReader (save/io.go:48-80, save/snapshot.go:150-170);
- HTTP: MaxBytesReader per route (httpapi/server.go:153) and every server timeout set (server.go:56-59);
- the remaining errcheck findings are cleanup paths of atomic writes (save/snapshot.go:182-200), which is
  correct.

## 4. Tests

- Proportion: 47.5k test lines for 62.2k non-test lines. Total coverage was 86% at the baseline. The low
  packages there were customers 61.8%, client 59.6% and validate 79.7%.
- Kinds:
  - unit tests (952);
  - 30 golden replays, each checking the stream, save, result and checkpoint hashes (save/golden_test.go:66);
  - the whole-game e2e;
  - 17 benchmarks with stated budgets (sim/bench_test.go:255-283);
  - 3 fuzz targets, all on scenario parsing and canonical round trips (scenario/canonical_test.go:25,41,
    reader_test.go);
  - "resumes identically across a save" tests per feature (sim/transfers_test.go:122,
    continuous_test.go:120, cycles_test.go:83/117, disk_test.go:118, restore_test.go:147).
- **T1. Tests pin the implementation (medium).** 47 of 48 sim test files are `package sim`; 906 accesses to
  private `g.<field>` (top: `g.boxes` 108, `g.dur` 102, `g.segments` 80, `g.hw` 72), 61 of them
  assignments. Splitting `Game` (S1 below) will touch many tests that do not test the thing they reach
  into. Some of this is legitimate: sim_test.go:362-376 mutates fields to prove the hash covers them.
  Recommendation: new tests drive the game through `New`/`Queue`/`Step` and the exported reads; add a small
  `export_test.go` accessor per subsystem rather than raw field access. Effort: ongoing, no big bang.
- **T2. Snapshot/resume equivalence is tested per feature, not swept (medium, cheap).** The golden test
  replays from tick 0 only. `TestLoadFromSnapshotEqualsAFullReplay` (session/snapshot_test.go:118) uses one
  fixture. Recommendation: in TestGolden, for every case, take a snapshot at each daily checkpoint (or the
  middle one), restore it, run to the end, and require the same final save and hash. This catches any
  field encoded but decoded wrong (encode.go `encode` 112 lines against decode.go `decodeState` 172, plus
  22 optional sections) across all 30 cases. Effort: 0.5 day; cost a few seconds of test time.
- **T3. No fuzzing where untrusted or derived input meets the engine (low-medium).** Three targets are
  missing:
  - `sim` state decode from a snapshot: the file sits in `.archgm/`, and a corrupted one must be a clean
    cache miss, never a panic;
  - `flow.Run` with random valid inputs: outputs finite and within ranges, Run never panics;
  - `session.Act` with random kinds, targets and params against a game: an error or acceptance, never a
    panic. This is the C1 path.

  Effort: 1 day for three targets.
- T4. TestGoldenFilesGainOnlyTheAddedFields (save/golden_test.go:337-353) pins SHA-256 values of v0.1's
  released files. It is an API-additivity proof, but its `addedFields` list only grows. Low; review at v1.0.

## 5. Readability and docs in code

- Comments are dense and precise: they state units, ranges, orders and the spec section, e.g. flow/flow.go
  `Box`/`Class` field docs and sim/queue.go:26-35. The comment-to-code ratio is 0.23. Spec-link coverage
  is near total (1,251 tags; 252 of 265 files).
- Version archaeology in comments (low): 537 mentions of "v0.1"-"v0.5" in non-test code. Many describe
  history ("as v0.3 did", "a v0.1 scenario's listing stays as it was", avail/avail.go:249; "v0.1's, in the
  order of MS §11.7, then v0.3's, then v0.4's", content/notice_kinds.go:15). They age into noise once the
  compat branches go (D7). Recommendation: state the current rule and keep the version in the spec, at the
  same time as D7.
- Lexicon: spot checks found the code's identifiers following docs/lexicon.md: box, journey, call class,
  segment, backlog, Apdex, restore, policy, copy, outage. "downtime" appears only in player text where the
  lexicon allows it, e.g. content/resize.go:78. No everyday-word identifier was found where the lexicon
  names a trade term.
- Hard-coded kind names where the registry profile exists (low-medium, drift). sim/observables.go:208
  `Kind != "object_storage"` and view/lanes.go:181/189 `const objectStorage = "object_storage"` decide
  "object storage" by name, while sim/disk.go:157 decides it by `!bx.prof.CPU` and flow by
  `Box.ObjectStorage`. A NAS kind or a second object-storage kind (v0.9 caches, v0.11 providers) would be
  missed by the first two. Recommendation: use `registry.Profile` (CPU/Memory flags) in both. Effort:
  1 hour.

## 6. Performance structure

Measured in the wave log (specs/versions/v0.5/wave-log.md:1806 and 1955), not re-run here:
- the cap scenario's tick is 75.8-78.1 µs, of which the flow layer is 77.4 µs;
- the reference scenarios' ticks are 0.34-1.3 µs;
- validating the cap scenario takes 5 min 24 s, so its report test skips it.

Where the flow layer's time goes, from the code (not profiled here; benchmarks were out of scope). The flow
layer (tick.go:177-181) times `flowPhase` (tick.go:438-510). The sim-side work there is per box or per
journey and cheap: demand (gates.go:45), keepGates, addJourneyMinute (gates.go:91), meterBox. So the cost
is `flow.Run` over 16 × 6 × 12 = 1,152 classes on 64 boxes, about 67 ns a class:

- **P1. Per-tick validation of a static input (likely 20-35%).** `checkInput` (flow.go:424-469) re-checks
  every box and every class, about 20 comparisons and a closure-carrying call per class, plus `checkIndex`
  (:474), every tick. Yet the topology, CPU, calls, caller, I/O figures and the index change only at
  `layoutFlow`. `checkOutput` (:633-649) runs 13 `finite` checks per class plus 5 per journey. The wave log
  already found `checkIndex` alone at ~8 ns of ~300 ns on the small reference.

  Recommendation: split `Input` into a layout, checked once when built, and per-tick variables (Arrivals,
  Backlog, IOBacklog, Serves, Prev, Lost, DiskFull), checked each tick. Check outputs by summing every
  output and testing the sum's finiteness once; scan for the culprit's name only on failure (NaN and Inf
  propagate through a sum, and the error text stays identical). Golden-neutral. Effort: 1 day.
- **P2. Quadratic tree walks per journey (likely 10-20% at 12 steps).** `markTree` (flow/tree.go:37-58) and
  `holdTimes` (:82-91) scan every later step and call `callerOf` per pair: O(steps²) per journey, about
  13k branchy iterations a tick at the caps. The children lists are static. Recommendation: precompute each
  class's children and earlier siblings at layout (in `Input`'s layout part), which makes both O(steps).
  This is what makes 16-step trees (the cap lowered by M3) and v0.8 modules affordable. Effort: 0.5 day.
- **P3. Box-level outputs written once per class (moderate).** `BoxOutput` mixes class and box quantities
  (flow.go:123-148, documented). `cpuStage` and `memoryStage` write Backlog, Utilisation, Busy, InFlight,
  Mem and OOM into every class of the box (flow.go:303-320, 354-359): about 18 copies per box at the caps,
  and `memoryStage` walks the classes 2-3 times. Recommendation: a `[]BoxResult` per box beside the
  per-class outputs. Callers read box figures through `boxAt` already (tick.go:487). Effort: 1-2 days
  (touches sim readers and view lanes).
- **P4. Small allocations on the transfer path.** `askTransfers` builds `crossing := map[lineKey]int{}`
  every tick while transfers run (sim/transfers.go:592), and `g.lines(...)` is called twice per transfer.
  It matters only with backups in flight (BenchmarkTickCapsRestoring); use a reused slice indexed by line.
- **P5. The growth path is not designed yet (high, strategic).** Per-tick cost is linear in classes, at
  every tick, whatever the activity. quality.md §4's own trigger for the quiescent macro-step is "a mean
  tick over 10 µs for a supported topology, or a year-long validation over 10 minutes". The cap scenario
  is a supported topology, at 78 µs, and a 14-day validation of it already takes over 5 minutes. D430
  reads the trigger on the reference scenarios only, which postpones it.
  - x10,000 speed needs ≤ 100 µs a tick, and the cap scenario uses 78% of that budget before v0.8
    (modules) and v0.9 (instances, load balancing) multiply classes.
  - P1-P3 probably buy 1.5-2×.
  - Beyond that, the options are the macro-step (time-model §4.5), or computing the flow only when its
    inputs change materially. Activity moves every tick through `ActivityAt` (customers/segment.go:131), so
    that needs a tolerance or a per-minute activity, which is a model change for the spec.

  Recommendation: profile BenchmarkTickCaps with `-cpuprofile` before P1-P3 to confirm the split above.
  Ask spec-writer to re-read the macro-step trigger against the caps before v0.8's caps are set. Effort:
  profiling 1 hour; P1-P3 2-4 days; the macro-step is a version-sized design.
- ErlangCWait (flow/erlang.go:16) is O(vCPU) with a dependent division chain. That is trivial at the cap
  scenario's 4 vCPUs (testdata/scenarios/valid/caps/scenario.yaml:21-22), but it is worth a cached
  per-(c, a) or iterative-in-a form once sizes reach 64+ vCPUs.

## Ranked findings

| # | Impact | Finding | Recommendation | Effort |
|---|---|---|---|---|
| P5 | high | Hot path linear in classes per tick, cap scenario at 78% of the x10,000 budget, macro-step trigger sidestepped | profile; P1-P3; re-read trigger before v0.8 | 1 h + 2-4 d |
| C1 | med-high | 116 panics, no recover: one game's invariant breach kills the public server | recover in live loop, validator workers, HTTP; route input-reachable panics to g.err | 0.5-1 d |
| S1 | medium | `sim.Game` god-struct: ~65 fields, 673 methods, 19.5k lines flat, every version bolted on | sub-structs with their own methods per subsystem (durability, hardware, customers), Game composing them; start with durability (5.6k lines) | 3-5 d, incremental |
| D3 | medium | Action route decided by type assertions in 4 places, bool-flag union | `Route()` on registry.Action; one switch | 1-2 d |
| D1 | medium | 5 copies of the schema builder, 2 drifted reflection walkers | `internal/jsonschema` | 1 d |
| D2 | medium | Value formatting copied; view.paramValue lacks Boolean (latent panic); type switch in 10 places | canonical forms in registry/money; exhaustive-type test | 0.5-1 d |
| T2 | medium | Snapshot/resume equivalence not swept over goldens | mid-game snapshot+restore per golden case | 0.5 d |
| T1 | medium | 906 private-field accesses in sim tests | test through exported API + per-subsystem accessors | ongoing |
| P1/P2/P3 | medium | per-tick re-validation, O(n²) tree walks, per-class copies of box outputs | layout/variable split, precomputed children, BoxResult | 2-4 d |
| C2 | low-med | money products unchecked in 4+ places; valid scenario can overflow | validator money envelope; checked Mul into g.err | 0.5 d |
| K1 | low-med | object storage decided by kind name in 2 places, by profile elsewhere | use registry.Profile | 1 h |
| T3 | low-med | no fuzz on snapshot decode, flow.Run, session.Act | three fuzz targets | 1 d |
| D4 | low-med | notice kinds listed 3× | derive from registry entry | 0.5 d |
| C3 | low | registry/scenario outside the determinism rules; map-range left to review | add packages; go/types map-range check | 0.5 d |
| L1 | low | registry→customers, sim types leaking through session to live/cli, client links engine, validator reads in sim | re-export from session; move wire types | 1 d |
| D5/D6/D7 | low | duplicated time constants, calendar, checkpoint stride, bill/batch switch, seq-offset packing, byte-compat branches | consolidate at a version boundary, one golden re-record | 0.5 d each |

## What is genuinely good

- Layering holds where it matters: transports never import `sim`, `save` never imports `session`, `flow` is
  a pure function package of 919 lines with 1,780 test lines and 96.4% coverage, documented with its
  symbols (λ, ρ, W_b) next to each field.
- The quality ratchet works: gocyclo > 15 is exactly at the v0.3 baseline (51) after about 13k more lines
  of code; dupl is 0 at 150; vet is clean; mean function length is 14 lines.
- Determinism is engineered, not hoped for: a static rules test with fixtures (detmath/rules_test.go), a
  fixed platform, `detmath.Exp`, the queue derived from state rather than stored (sim/queue.go:63-110),
  every map iteration sorted or order-free, and a hash-covers-every-field test (sim_test.go:362).
- State encoding is extensible: 22 optional sections registered in one list (sim/encode.go:75-78), each
  with present/encode/decode, and decode refuses inconsistent state with named errors
  (TestDurabilityDecodeRefuses, TestTransferDecodeRefuses).
- `session.Act` validates against the availability listing itself (session/act.go:52), so "listed" and
  "accepted" cannot diverge.
- Input handling is bounded everywhere (scenario, save, snapshot, HTTP), atomic writes with cleanup, and
  strict JSON (duplicate keys and case-insensitive names refused).
- Golden replays (30 cases), per-feature resume tests and benchmarks with budgets tied to spec atoms give a
  strong safety net for the refactors above.
