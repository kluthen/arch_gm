# v0.5.2: the probe of the flow's values and the transfers (chunk 6)

Status: **run, reported** (2026-12-16). The probe of
[MS §14.2](master-spec.md#142-the-probe-before-the-flows-cut), before
cut 2 (the flow's cut, chunk 14) starts: definition of done item 3. Its
code was laid over the wave branch `v0.5.2-w2` at 2f5bcfdb in a scratch
worktree, run, and thrown away; this report is all that is committed.

## 1. What was tried

Inside `internal/sim`, no new package, a `traffic` type held by the
flow plan (`g.traffic`), as [MS §7.2](master-spec.md#72-call-trees-their-handles-and-their-values)
and [§7.3](master-spec.md#73-transfers) describe it:

- **Trees and handles.** `Add(group, apdexT, timeout, path, gate)`
  returns a handle; `Remove(h)`; `Ask(h, arrivals)`; the result read
  through the handle (`g.result(h)`). Four groups in a fixed order:
  segments, pushes, workloads, transfers. Each group lists its handles;
  the layout walks the groups in that order.
- **The values in one array.** Per tree, `traffic` keeps its place in the
  input (`out`), its arrivals, its gate's result (`success`, 1 at `Add`),
  and the offset of its back-edge slots in one `[]float64` owned by
  `traffic`. `backRef.val *float64` became `backRef.slot int`;
  `feedBackEdges` and `keepBackEdges` read and write `traffic.vals[slot]`.
  The fields `journey.success`, `journey.back`, `push.success`,
  `push.back` and `workload.back` are gone; the market keeps `requires`,
  `beta` and `blocked`.
- **Values from `Add`.** A segment's journeys and the workloads are added
  once their back edges are marked (`buildOrder`), active or not; a push
  adds its copies when it starts (`startPush`) and when the
  `marketing_pushes` section is decoded, before the `gates` and
  `back_edges` sections read them (design §12's A2 lesson); it removes
  them when it leaves the list. The `gates` and `back_edges` sections
  read and write the values through the handles, the bytes in today's
  order.
- **The layout from the trees.** `layoutFlow` marks the reached boxes,
  lays the input out and lists the back edges from the groups; a
  segment's trees are on while it is active. Each box's own fields are
  read from the first tree crossing it among the segments', workloads'
  and transfers' groups, the pushes' left out as today. The arrivals
  asked are handed to the input in one pass before `flow.Run`
  (`traffic.fill`). The layout is still called from today's eight
  places (the one-place layout was probe A2 of the design).
- **Transfers as trees.** `durability` describes each transfer when it is
  put in the visiting order (`insertTransfer`, replacing the three
  inserts of `startLeg`, `startShipping` and `startRestoreLeg`) and when
  the `durability` section is decoded (after the sort): one tree for its
  read class at the source, one for its write class at the target, each
  one step, as `readStep` and `writeStep` give them. `endTransfer`
  removes them. `askTransfers` asks each tree its rate; `moveTransfers`
  reads what each admitted from its result. The layout no longer calls
  `reachTransfers`, `layoutTransfers` or `transferBoxAt`.
- **Two orders inside the transfers' group:** **D-a**, the order the
  trees were added in; **D-b**, durability's visiting order, the group
  listed again from `g.dur.transfers` at each layout.

Kept as today, for the probe only: each tree's place in the input is
copied back to `journey.out`, `push.out`, `workload.out` and
`g.dur.flows` after each layout, for the nine readers of those places
(the reach and loss marks, the observables, the validator's reads,
`calls.go`). They are outputs, not state; moving them is cut B's and
cut 2's work.

Tests: no expectation changed, no order test touched. Four test files
read a moved value from its new place through four helpers
(`journey.successOf`, `journey.backOf`, `push.successOf`,
`workload.backOf`): `cycles_test.go`, `gates_test.go`,
`workloads_test.go`, `layout_index_test.go` (`g.backs` →
`g.traffic.backs`).

Two instruments, under an environment variable, at each layout: **drift**
compares each transfer's trees with the description its state gives at
that layout (today's code re-describes the transfers at each layout; the
probe describes them once); **order** compares the transfers' group with
the visiting order.

## 2. The results

| Check | D-a (add order) | D-b (visiting order) |
|---|---|---|
| `make check-env` | passes | passes |
| `go test ./internal/sim/...` (order tests, restore tests, allocation tests) | passes | passes |
| `go test ./internal/save` (goldens, snapshot sweep) | passes: every case identical | passes: every case identical |
| `go test ./internal/validate ./internal/session ./internal/view` | passes | passes |
| `go test ./internal ./internal/detmath` | passes | passes |
| `go test ./tools/quality/...` | fails one test: `sim` `Game` 489 methods over its ceiling 485 (§3.3) | the same (490) |
| `make check-reports` | the 8 reports identical | the 8 reports identical |
| allocation tests (`TestTickAllocs`, `…WithHardware`, `…SixBoxes`) | pass, zero allocations | pass, zero allocations |
| drift instrument over `sim` and `save` | no transfer's tree differs from its re-description at any layout | the same |
| order instrument over `sim` and `save` | the add order differs from the visiting order (`TestSetPolicyCreatesChangesDeletes`, tick 0); never in the goldens | n/a: the group is the visiting order |
| state hashes on a fixture with three transfers on one tick, against the unchanged code | differ from tick 1 (§3.1) | identical at ticks 1, 17, 3,600 and 259,200 |
| bench, against M0 | not run | within 5 % on every scenario; api-gateway +4.3 % (§2.1) |

### 2.1 The bench

D-b, against M0 ([wave-log.md](wave-log.md)) and against the unchanged
wave branch built beside it (`base`), each pair run one after the other.
`archgm bench` from a plain `go build` (no UI embedded; `make bench`'s
`build` would have needed the UI's packages installed): the same tick
loop. The machine was shared with chunk 7's checks (load 1.3 to 5.7), so
the first round of three, at load 2 to 5.7, is noisy (first-server base
375.2, probe 376.1; v03 1097.8 / 1112.8; v04 1119.8 / 1142.4;
api-gateway 2009.5 / 2113.6), and the four short scenarios were run
three times more at load 1.2 to 1.7. Best of the three at the lower load
(caps: of the first three, load 1.3 to 2.6), ns per tick:

| Scenario | M0 | base | probe | probe vs M0 | probe vs base |
|---|---|---|---|---|---|
| first-server | 343.9 | 348.3 | 345.1 | +0.3 % | −0.9 % |
| v03-reference | 1060.7 | 1082.7 | 1095.6 | +3.3 % | +1.2 % |
| v04-reference | 1076.9 | 1095.7 | 1098.2 | +2.0 % | +0.2 % |
| api-gateway | 1638.9 | 1644.1 | 1708.8 | +4.3 % | +3.9 % |
| caps | 74361.0 | 77489.8 | 75781.5 | +1.9 % | −2.2 % |

| Go benchmark, best of three | M0 | base | probe | probe vs M0 |
|---|---|---|---|---|
| BenchmarkTick | 346.8 | 340.9 | 355.1 | +2.4 % |
| BenchmarkTickSixBoxes | 1592 | 1593 | 1580 | −0.8 % |
| BenchmarkTickV05Reference | 1667 | 1632 | 1647 | −1.2 % |

Every figure is within 5 % of M0, with zero allocations per tick. One is
not noise: api-gateway is slower than the base in each of the three
pairs at the lower load (1708.8, 1721.0, 1719.3 against 1653.4, 1644.1,
1667.3), about 4 %, most of the margin M0 leaves (§4, item 8).

## 3. Every difference found

### 3.1 D-a: the transfers' classes summed in another order (not allowed)

**Where.** The flow's input lists the transfers' classes in the order
their trees were added; today it lists them in the visiting order (start
tick, policy id, target order, sequence number). They differ whenever a
transfer is put ahead of one already running: policies started on the
same tick are added in the policies' order and visited in their ids'
order, and a further leg or a restore's leg may land anywhere. In the
suites it happens at tick 0 of `TestSetPolicyCreatesChangesDeletes`
(trees added 7 8 9 10 11 12, visited 11 12 7 8 9 10).

**What moved.** On that test's map (three policies, three transfers from
tick 0), `db-auth-1`'s minute memory share sum after tick 0 is
0.6736740788716173 under D-a and 0.6736740788716175 today (2 ulp), so
the state hash differs from tick 1. Its busy share, its backlog and I/O
backlog, every transfer's moved rate and KB left are equal. In this
fixture the sum came back to today's value the next tick; it need not.

**Cause.** The class index lists a box's classes in the input's order
(`indexClasses`), and the flow adds a box's in-flight memory over its
classes in that order: decimals added in another order can change the
last digit (design §4.4).

**MS §4.** An accidental value with its cause is allowed in principle,
re-recorded. But D-a has a second effect: loading a save describes the
transfers after sorting them (`decodeDurability`), so a resumed game
lists them in the visiting order while the game that went on lists them
in the order they were added. From such a save the two would sum in
different orders, and resuming would no longer give the game that went
on: item 2 (snapshot and resume) and the determinism the release holds.
The probe did not catch it happening (in the fixture the only tick whose
sum depended on the order came before any save could be taken), and the
suites do not catch it at all: D-a passes every check above. **D-a is
not allowed; chunk 14 must lay the transfers out in durability's
visiting order.**

### 3.2 D-b: none

With the transfers' group listed in the visiting order, every check is
identical to today: goldens, the sweep, the reports, the restore tests,
the allocation tests, and the state hashes of the D-a fixture at four
points.

### 3.3 Probe artifacts (no difference in the game)

- **Type ceiling.** The probe put its new functions on `Game` (9 added,
  5 removed: 489, then 490 with the instrument), over the ceiling 485 in
  `tools/quality/type-exceptions.txt`. The cut puts them on `traffic`
  and `durability`.
- **A transfer copied by hand.** `TestOrderEgressBeforeFinish` appends a
  copy of a running transfer to `g.dur.transfers`; both carry the same
  handles, so ending both removes the same trees twice. The test passes,
  but the probe's free list then holds a handle twice, and a later `Add`
  could give one slot to two trees.

## 4. Risks for chunk 14 (the flow's cut)

1. **The order inside a group is not in the design.** Design §4.2 and
   MS §7.2 fix the groups' order ("today's order of layout") but not the
   order inside a group. For segments and workloads it is the scenario's,
   for pushes the running list's (added at the end, kept on removal), the
   same as the order they are added in. For the transfers it is the
   visiting order, which the order they are added in is not (§3.1). The
   transfers' group must follow durability's order: `durability` lists
   its trees again in its order when it changes them, or `traffic`
   takes the order from it at layout.
2. **The suites do not pin that order.** D-a passed the goldens, the
   sweep, the reports and every `sim` test. A test like the D-a fixture
   (three policies starting on one tick, the state hash after the first
   tick against the order) would pin it. Whether to add one is the
   driver's call; it changes no existing order test (spec D603).
3. **Removing a tree twice.** `Remove` must fail loud on a handle
   already removed, and tests that build transfers or pushes by hand in
   private state (`TestOrderEgressBeforeFinish`) must go through a
   surface that describes them.
4. **Pushes do not set a box's own fields.** Today a box's backlog,
   I/O backlog and out-of-memory kill are read from the first segment,
   workload or transfer crossing it, never from a push's copy. A cut
   that walks all four groups would read a box crossed only by a push on
   an inactive segment, which today keeps no backlog: a change of value,
   to keep or to bring to the owner.
5. **The places in the input are read in nine places** (marks,
   observables, validator reads, `calls.go`): the probe copied them back
   after each layout; the cut reads them through the handles.
6. **A transfer is described once.** Today it is described again at each
   layout. No transfer's description changed between two layouts in the
   suites (drift instrument), and `readStep` and `writeStep` read only
   fixed facts and the leg's own restore phase, each restore phase being
   its own transfer. A later change that lets a transfer's classes change
   in flight has to describe it again.
7. **Slots are not reused** for a removed tree's back-edge values (a
   push's, on a map with a cycle); tree slots are. Bounded by the pushes
   a scenario can start.
8. **The cost per tick.** api-gateway, the map with the most journeys
   among the bench's, ran about 4 % slower than the unchanged code
   (+4.3 % on M0, the limit 5 %). The probe adds per tick a pass that
   hands the asked arrivals to the input (`traffic.fill`), walks the
   groups' handle lists for the gates, and reaches each tree through its
   handle. Asking straight into the input at the tree's place, and
   walking the gates and back edges from flat lists laid out with the
   input, as today's `backs` is, would take most of that back; the cut
   has little room left on that scenario.
