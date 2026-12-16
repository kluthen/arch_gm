# v0.5.2 phase 1: the engine's coupling as measured

Status: **reviewed by the owner** (2026-12-15), with the additions marked
in §4.2 C and §10; §6 rows 1 and 3 amended by the owner's ruling of
2026-12-16 (spec D592), rows 9–14 by the owner's ruling of 2026-12-16
on chunk 5 (spec D600), rows 5–8 by its extension to chunk 4 (spec
D602). Phase 1 of the
[brief](fable-brief.md): what `internal/sim` is today, no design. Code
measured: `main` at 120b56f4. Phase 2 is [design.md](design.md).

## 1. What it shows

1. **State is mostly owned already; calls are not.** The site hardware
   writes no other subsystem's state. Durability writes four fields of a
   box and nothing else outside itself. Most foreign writes are the flow
   plan's: 20 into the market's journeys and pushes, 13 into durability's
   transfers and disks.
2. **Eight subsystems form one cycle, but three are in it only because of
   where helper functions sit.** With those helpers counted apart, the
   boxes, the books and monitoring leave it. What stays is the site
   hardware, durability, the flow plan, the market, and the functions
   that join several of them (§4).
3. **The hardware/durability cycle is thin on one side.** Durability reads
   the hardware widely (21 functions read parts, arrays and models). The
   hardware calls durability directly in two places only, and reaches it
   indirectly through four coordinator functions (§4.2).
4. **Durability is not one responsibility.** It is eight groups of state
   (236 of `Game`'s 485 methods), and those eight form a cycle of their
   own (§5.1). Extracting it whole would give a type of over 200 methods.
5. **`siteHardware` and `market` have the same problem inside:** ten of
   the hardware's eleven groups form a cycle, as do the market's five.
6. **The tests are a larger cost than recorded:** 1,499 test lines reach
   private fields, not about 900 (§8).

## 2. How it was measured, and its limits

A type-checked reading of the package (`go/types`), not a text search:
per function, each field read or written, each call, calls through
`hwPorts` and `obsPorts` resolved to `Game`'s methods. Each state field
was assigned to a group by hand, and each function to the group whose
responsibility it serves, which is often not its file's.

- A count is of distinct *function, target* pairs, not of executions.
- A write through a stored pointer is not seen. One matters:
  `backRef.val` points into the market's journeys and pushes and into the
  workloads, and `keepBackEdges` writes through it every tick.
- Calls from a registry entry back into the game are seen at
  `entryGame`, not inside `content`.
- Assigning a function to a group is a judgment. Totals move by a few
  with another reading; the cycles do not depend on it.

Spot checks by text search (box state writes, copy list writes,
`remakeArray`, `touchKnown`) agreed with the tool.

## 3. The types today

`internal/sim`: 20,447 non-test lines, 14,965 test lines.

| Type | Methods | Fields | What its methods serve |
|---|---:|---:|---|
| `Game` | 485 | 25 | durability 236, coordination 60, the flow plan 41, hand-offs and joins for the hardware 40, the boxes 16, objectives 12, joins 11, monitoring 11, the market 10, notices 10, validator reads 10, events 8, encoding 7, availability 6, the books 6, the result 1 |
| `siteHardware` | 132 | 10, and `hardwareState` 27 | eleven groups (§5.2) |
| `market` | 118 | 17 | five groups (§5.3) |
| `entryGame` | 29 | 8 | the registry's port into every subsystem |
| `monitoring` | 22 | 12 | observables, alert rules |
| `fleet` | 21 | 5 | the boxes |
| `books` | 11 | 9 | the ledger, billing, cash checks |

Over the 20-field limit: `hardwareState` 27, `Game` 25, `restoreState` 24.

140 of `Game`'s methods are exported; 68 are one line.

### State, and where it is saved

| Owner today | State | Save section |
|---|---|---|
| boxes | `box`, sizes, sensors, `boxMinute` | 3; part of 5, in the flow plan's metering order |
| site hardware | parts and arrays; models and shop; sites' power; callers, reach flags; player's place and trip; spares, orders, lines; work; suppliers, tickets; known state | `hardware`, one section for all |
| durability | disks and data; policies and copies; continuous shipping; removable disks and couriers; transfers; restores; recovery records; losses, broken backups, region outage | `io_backlog`, `data`, `durability` (one section for seven groups) |
| market | segments, journeys; accounts; signals, reputation; pushes; offers | 4, part of 5, nine optional sections |
| flow plan | flow input and outputs, orders, indexes, back edges; workloads, third parties | `gates`, `back_edges`, `workloads` |
| books | ledger, billing instants, receivables | 6, `daily_batch`, `contract_invoices` |
| monitoring | observables, alert rules | 10 |
| coordinator | clock, events and conditionals, objectives, availability, queue, notices, checkpoints | 1, 2, 7, 8, 9, and their optional sections |

**Sections that cross owners.** `gates` and `back_edges` are the flow
plan's, but their values live on the market's journeys and pushes.
Section 5 interleaves the market and the boxes. `offers` carries
objectives. Decoding `segments_active`, `marketing_pushes` and
`durability` lays the flow out again.

## 4. Coupling between subsystems

Rows use columns. Each cell: writes / reads of the other's fields /
calls. The coordinator's side (phases, events, objectives, entries,
encoding) is left out: it may call everything.

| from \ to | boxes | hardware | durability | flow plan | market | books | monitoring | joins |
|---|---|---|---|---|---|---|---|---|
| boxes | | | | | 3/0/0 | | | |
| hardware | 0/59/0 | | 0/0/2 | 0/0/1 | 0/2/0 | 0/4/2 | 0/0/1 | 0/0/3 |
| durability | 4/123/29 | 0/69/24 | | 0/1/5 | 5/4/0 | 0/4/2 | 0/0/1 | 0/0/9 |
| flow plan | 1/8/1 | 0/1/5 | 13/38/20 | | 20/124/10 | | 0/3/1 | |
| market | 0/2/0 | | 0/0/1 | 0/0/3 | | 0/6/1 | | |
| monitoring | 0/17/0 | 0/16/7 | 0/0/2 | 0/10/2 | 0/32/2 | 0/1/0 | | |
| joins | 0/6/0 | 0/16/15 | 0/0/4 | | | | | |

**Joins** are eleven `Game` methods that answer one question from several
subsystems: `runs`, `serves`, `flowServes`, `reachedByCallers`,
`PlayerReaches`, `answers`, `consoleAnswers`, `BoxCause`, `hasPower`,
`needsSwap`, `arrayLost`.

### 4.1 Cycles that are only a matter of placement

All eight are in one cycle. Counting these apart takes the boxes, the
books and monitoring out of it, and ends the pairs durability/market,
boxes/market and flow plan/monitoring:

- `pathStep`, the shape of one call of a journey. It is declared with the
  market's segments, but 19 flow plan functions use it, and durability
  (`stepCosts`) and the boxes (`ioStep`) build values of it.
- Small value helpers: `intValue`, `floatValue`, `seconds`, `appendNew`,
  `callerBox`.
- `workloadValue`, `addWorkloadObservables` and `OwnAction`, which answer
  monitoring's questions from other subsystems' state.

### 4.2 The cycles that are real

```mermaid
graph LR
  HW[site hardware] -->|"encrypted, arrayLostData"| DUR[durability]
  DUR -->|"parts, arrays, reach; remakeArray"| HW
  HW -->|runs, PlayerReaches, consoleAnswers| J[joins]
  J -->|power, arrays, reach| HW
  J -->|encrypted, regionBlocks| DUR
  DUR -->|serves, hasPower, arrayLost| J
  HW -->|markReach| FL[flow plan]
  FL -->|callReaches, callers| HW
  DUR -->|markReach, layoutFlow| FL
  FL -->|transfers and disks, read and written| DUR
  MK[market] -->|gateShare, layoutFlow| FL
  FL -->|journeys and pushes, read and written| MK
  classDef n fill:#fff,stroke:#333,color:#111
  class HW,DUR,J,FL,MK n
```

**A. Hardware and durability, through a box's life.** The substantive
one. From the hardware to durability:

| The hardware calls | Where | What it reaches in durability |
|---|---|---|
| `encrypted` | `powerReturns` | the recovery record |
| `arrayLostData` | `failPart` | a loss recorded, its notice |
| `settleBox` (coordinator) | 6 places: a part failed, repaired, replaced or installed, a site off, a rebuild failed | a restore or reinstall aborted: transfers, losses, outcomes, notices |
| `changeBox` (coordinator) | `powerReturns`, `endReinstall` | the disk's I/O backlog dropped |
| `runs` (join) | `endReinstall` | the recovery record |
| `PlayerReaches`, `consoleAnswers` (joins) | `markUnseen`, `rebuildArray` | the region outage |

From durability to the hardware there is **one change**, `remakeArray`,
called when a reinstall or an image restore ends (2 places). The rest is
reading: disk capacity and speed, line rates, removable disks, power,
reach, site of a box. So the hardware changes a box while in the middle
of its own change, durability reacts, and reads back hardware state that
is already partly updated.

**B. Hardware and durability to the flow plan: marks on call classes.**
`markReach` (with `markLost` and `markRestoring`) has nine callers. It
recomputes the classes' `Unreached` and `Lost` marks from state. No
function of `sim` reads those marks; they are there for `flow.Run`.

**C. Flow plan and market: journeys.** A segment's journey holds both what
the customers want (rate, weight, requirements) and the flow plan's
working values (`out`, `back`, `success`, `beta`, `blocked`, the minute's
`e`, `xe`, `errE`). 18 flow plan functions touch `journey`, against 8 of
the market's.

One write is invisible in the matrix of §4. `layoutBackEdges` stores in
each `backRef` the address of a slot that belongs to someone else: a
journey's `back[k]`, a push's `back[journey][k]`, a workload's `back[k]`.
Each tick `feedBackEdges` reads through that address and `keepBackEdges`
writes through it. That slot is saved state (section `back_edges`), so
the flow plan rewrites the market's saved state every tick without naming
the market. A refactor that copies or moves a journey while a `backRef`
still points at the old slot would lose the write without an error.

**D. Flow plan and durability: transfers.** Seven functions (124 lines)
turn transfers and disks into flow classes and read the result back. Each
tick: durability says what it asks, the flow runs, what was moved is
written into the transfers. The dependency is both ways in the code but
one way at each moment of the tick.

C and D are exchanges across one tick: last tick's output feeds this
tick's input. B is a notification. Only A is two subsystems changing each
other inside one event.

### 4.3 Who writes state it does not own

| Writer | Writes |
|---|---|
| flow plan | 12 fields of journeys and pushes; transfers' `kb`, `egressKB`; durability's `flows`, `relayout`, `writes`, `writeBox`; a disk's `ioBacklog`; allocates `boxMinute` |
| durability | a box's `state`, `gen`, `own`, `pending` (`finishRestore`) |
| coordinator | the same box fields and `backlog` in `enterRestoring` and `leaveRestoring`; `backlog` after the flow; a segment's `asum`, `activity`; durability's `shocks` cleared; monitoring's two "has run" flags; `books.cash` |
| registry entries (`entryGame`, `effectGame`) | shop prices and marks; the copy list, encryption, region outage, broken backups; unlocked actions and sizes; added objectives |

A box therefore changes state by **four routes**: `fleet.change`,
`fleet.complete`, `enterRestoring`/`leaveRestoring`, and `finishRestore`'s
own assignment. Only `fleet.change` refuses a restoring box.

## 5. Inside the three large ones

### 5.1 Durability: 273 functions, about 3,600 lines

| Group | Functions | Lines | Uses |
|---|---:|---:|---|
| restores | 61 | 926 | every other group |
| policies, copies, estimate | 48 | 812 | every other group (it holds the save section for all) |
| losses, broken backups, region outage | 38 | 407 | disks, copies, shipping, restores, recovery |
| transfers and the run phase | 31 | 366 | every other group |
| recovery records | 22 | 185 | restores |
| removable disks and couriers | 20 | 257 | copies |
| continuous shipping | 18 | 259 | copies, transfers, losses |
| disks and data | 18 | 228 | one scenario check in policies |
| views | 17 | 174 | reads all |

What ties them together:

- **`restock`, 19 callers.** It recomputes what is stored on each box from
  copies, transfers, restores and shipping. Any change to one of the four
  calls it.
- **`runPhase`** drives losses, couriers, restores, recoveries, policies
  and tests from the transfers' file.
- **Restores and recovery** share one lifecycle: an image restore writes
  the recovery record, and aborting either goes through both.
- **`policyIndex`**, a lookup used by five groups.
- **The save section:** `encodeDurability` and `decodeDurability` sit with
  the policies and call the other groups.

The disks and data group is close to a leaf: the only call it makes into
another group is one scenario check.

### 5.2 Site hardware: 216 functions, about 2,300 lines

Groups: parts and failures 30, orders and spares 30, tickets 33, work on
arrays 26, the player's place 22, known state 21, views 16, power 14,
reach 12, shop 7, the instants' table 5. All but the shop are in one
cycle. Two things hold it:

- **`plan`,** called by 14 functions after a change: it recomputes the
  reach flags, then the next instant over every group.
- **The build and the save section** sit with the parts and call every
  group.

Otherwise the groups mostly read parts; few write each other: work
changes arrays, tickets and orders replace or install parts.

### 5.3 Market: 154 functions, about 2,000 lines

Groups: accounts 41, offers 38, segments 32, pushes 30, signals 13. The
shared core is the segment: every group writes or reads it. Offers is the
group that reaches furthest (accounts, pushes, segments), because an
accepted offer's effects land there.

## 6. The order of effects a cut must keep

The tick's phases are in [architecture.md](../../architecture.md) §4.
Below that, these orders show in notices, in the ledger or in the state,
and each crosses a subsystem boundary.

| # | Where | Order |
|---|---|---|
| 1 | `changeBox` | the hardware's end of boot, then the box. The box (`fleet.change`) and its I/O backlog (`dropIO`) **commute**: `fleet.change` writes only the box and the fleet's sizes; `dropIO` zeroes the box's I/O backlog and reads no box field; the backlog is read only by `diskInput`, `keepIO` and the codec. The swap passes the suites |
| 2 | `failPart` | part failed and array lost; the box settled (a restore aborted, its notice); **then** the data lost, its notice; then the plan |
| 3 | `powerOff`, `powerReturns` | power off: the site's power first, then its boxes in scenario order, each seeing the new power. Power back: the site's power and its boxes **commute**: `powerReturns` reads the old state before its write in either order; the boxes' path (`endBoot`, `fleet.change`, `dropIO`) reads none of the site's power fields, which a box reads only from its boot's end on, a later tick. The swap passes the suites |
| 4 | `endReinstall` | array remade, notice, can it run, the box changed, then the box's new `pending` read back into the work record |
| 5 | `beginRestore` | record, recovery record, box restoring, losses covered, restock, expected end read, notice |
| 6 | `finishRestore` | record gone, restock, box up, the copy's test, broken backup revealed, data size, losses settled, outcome, notice |
| 7 | `Ransomware` | copies, logs; per box: encrypted, restore failed, box down, notice; then per data: lost, notice |
| 8 | `RegionOutage` | notice; restores failed per box; losses; copies; logs |
| 9 | `runPhase` | losses and the outage's end; egress of the month; transfers finished; couriers; restores; recoveries; runs started; tests; ways settled; layout |
| 10 | three scans (`settleWays`, `finishTransfers`, `restorePhase`) | start again from the first item when an item leaves the list |
| 11 | after `flow.Run` | back edges, gates; per box: backlog, I/O backlog, out-of-memory kill; writes; transfers; minute sums; meters |
| 12 | minute | segments, copies expired, shipping, data growth, sensors, unseen boxes, minute recorded, workloads, conditionals, resets |
| 13 | transfer sequence numbers | taken by shipping, runs and restores from one saved counter, so their order is state |
| 14 | ledger entries | booked at the moment of the event by trips, orders, hands, couriers, egress, refunds |

The two orders marked **commute** have no order test (spec D592); the
proofs are in the [wave log](wave-log.md), wave 1, "Chunk 3, the
senior's resume".

**Rows 9–14: rules, or accidental** (spec D600, under spec D597). Of
these rows, an order is pinned only when it decides a rule of the game
(an outcome, what is lost, what is charged), and what chunk 5 had
already pinned is kept: row 9's couriers before restores and restores
before runs (with row 13's restore leg), row 11's backlog and I/O
backlog before the out-of-memory kill, row 12's close before grow,
sensors before conditionals, clear after sample, reset after segments
and record; and row 9's `chargeEgress` before `finishTransfers` (a
finished transfer's owed egress is charged), by a surgery test. Every
other order of rows 9–14 is accidental: a cut may change it, the
goldens re-recorded by the golden procedure; it has no order test and
no commute proof. Which those are, each with why it decides no rule, is
chunk 5's list in the [wave log](wave-log.md), wave 1.

**Rows 5–8: the same rule** (spec D602, extending spec D600 to chunk
4). Of these rows too, an order is pinned only when it decides a rule
of the game, and what chunk 4 pinned or proved to commute is kept;
every other order is accidental, with no order test and no proof. Chunk
4's four orders whose proofs left `disk.stored` written by both sides
(rows 7.1, 7.2, 8.3, 8.4: `restock` rebuilds it whole from the final
state, no reader between) decide no rule and are listed there as
accidental, in the [wave log](wave-log.md), wave 1, "Chunk 4
completed".

**An order test's expectation never moves with the goldens** (spec
D603): a cut that would change an order an order test pins stops.

**Timing that is free.** The `Unreached` and `Lost` marks are only an
input of `flow.Run` (§4.2 B), so when they are recomputed before it is not
visible.

**Timing that is not.** The stored sizes (`restock`) and the hardware's
reach flags are also derived, but are read in the middle of the same
phase, by the next transfer's room check and by `wayFails`.

**Random draws.** Part failures, rebuilds and outage durations each draw
from a stream keyed by its subject, so moving them between types shifts
nothing. The contract accounts' renewal streams keep a position, so their
order per account matters.

**Hot path.** Crossed for each box on each tick: `flowServes` (boxes,
hardware, region outage), `diskInput` (disks, and the hardware's arrays
for capacity), `keepIO`, `meterBox` (recovery records). MS v0.5.1 §4 asks
for concrete types there, not interface calls.

## 7. The surface above and the package boundary

- 140 exported methods. By name match, upper bounds: `view` uses 77,
  `session` 38, `avail` 27, `validate` 26.
- **Neither guard sees nested packages today.** `deps_test.go` lists only
  `internal/*` and cuts an import at its first `/`, so `internal/sim/x`
  would be an unchecked part of `sim`. The determinism rules test names
  its packages by hand. Both need a change if the design uses nested
  packages.
- The encoder and decoder are private to `sim` and used by every owner of
  a section.

## 8. The tests

334 tests; 50 of 51 test files are inside package `sim`.

| | |
|---|---|
| Lines reaching a private field | 1,499 (2,201 expressions) |
| of which writes (a state forced by the test) | 148 |
| Calls to unexported functions | 423 |
| Calls to exported functions | 1,529 |
| Most reached | market 615 field accesses, durability 589, coordinator 283, boxes 259, hardware 252 |
| Heaviest files | `losses_test.go`, `sim_test.go`, `restore_test.go`, `transfers_test.go` |

Splitting packages would make each of these lines cross a boundary or
move with its subject. Reads of the scenario, registry set, tick and
clock, about 260 accesses, are not about any subsystem's state.

## 9. Where the records and the code differ

| Record | Code |
|---|---|
| About 900 private reads in the tests (D551) | 1,499 lines |
| 22 ports for durability, whole (D572) | Same picture, counted differently. The number is high because it counts eight groups at once, and because the joins count as calls back |
| `hardware_rev` moves on every change the player can see | It stays stale after an image restore ends: [ISS-013](../../../issues/ISS-013_20261215_hardware_rev_stale_after_recovery.md), shown by a temporary test. Found here, not caused by v0.5.1's split as far as I checked: not traced to a commit |

ISS-013 matters to this release: the fix changes saved state, so a
byte-identical refactor must reproduce the defect, or the fix be its own
change. The owner's call, in phase 2 at the latest.

## 10. What phase 2 has to answer

1. Who owns a box's life, so that a hardware change and a recovery meet in
   one place (A).
2. What durability is cut into, given `restock` and the shared
   restore/recovery lifecycle.
3. Where a journey's flow values live (C), and what the transfers exchange
   with the flow (D). v0.6.1 depends on both.
4. Whether the hardware's and the market's groups become types, or their
   shared core (parts, segments) is cut out first.
5. The four questions the brief reopens: packages, tests, the gates'
   measure, `siteHardware` and `market`.

Added by the owner at the review:

6. The registry's port. `entryGame` (29 methods) and `effectGame` (9) are
   how an entry of `content` changes the game, and they write into every
   subsystem (§4.3). v0.7.2 builds on this port.
7. One guarded route for a box's change of state, in place of the four of
   §4.3.
8. Which boundaries are interfaces and which are concrete pointers, and
   why (MS v0.5.1 §4: no interface call per box or per class).
9. How a later system joins without reopening the existing ones (the
   brief's property 7).
10. ISS-013 is fixed after v0.5.2, as its own change (the owner's ruling).
