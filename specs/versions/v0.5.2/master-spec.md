# arch_gm v0.5.2 — master spec: the engine reorganized

**Approved by the owner** (2026-12-15, spec D591); amended by the
owner's rulings on wave 1 (2026-12-16, spec D592, D594, D595: sections
2, 13.1, 14.1, 17; spec D597, D598: sections 2–4, 12, 14, 16–18;
spec D600: sections 14.1, 17; spec D602, D603: sections 4, 14.1, 17,
18; spec D606: section 7.2; spec D609: section 6.1; spec D615: sections 2,
4, 8, 11.2, 16; spec D616, D618: sections 5.2, 7.1, 7.2, 11.2; spec D619: sections
7.1, 7.2, 7.4, 11.1; spec D621: section 4; spec D644: section 10.4).
Written from the approved
[design](design.md) and the owner's rulings on it; the
[coupling map](map.md) is its measured ground, the
[brief](fable-brief.md) its goal and fixed constraints. The
[build plan](build-plan.md) builds from this document. Where this
document and the design differ, this document wins: it carries the
owner's conditions, which amend the design in four places (sections
6.1, 14.2, 14.3 and the new [growth](../../growth.md) document).

This document adds to the v0.1 to v0.5.1 master specs, which stay
authoritative for every behaviour of the game. **v0.5.2 changes no rule
of the game** (an outcome, what is lost, what is charged), save two
known bugs it may fix (section 2): it reorganizes the engine's code so
that later versions cost less and the structure cannot drift back. A
cut may change an accidental order or value where keeping it costs real
work, by section 4's rule (spec D597).

---

## 1. Purpose and objective

v0.5.1 tried to split the game object into seven subsystems and only
partly succeeded: durability (over half of the game object's methods)
stayed embedded, held in a cycle with the site hardware; the extracted
site hardware and market moved methods without splitting
responsibilities (132 and 118 methods); the gate measured a total that
let one type pay for another; the riskiest part came last.

v0.5.2 reorganizes `internal/sim`, and the packages around it where the
cut demands it, so that:

1. each type has one responsibility, stated in a sentence, and all its
   methods serve it;
2. each subsystem owns its state: it alone changes it, and it alone
   writes and reads its part of the save;
3. subsystems talk through small named interfaces or downward calls; no
   subsystem holds the game; the dependency graph has no cycle;
4. the coordinator only decides order: the phases of a tick and the
   hand-offs between subsystems; it holds no domain logic and reads no
   subsystem's state to decide a hand-off;
5. package boundaries reflect the design, and the Go compiler and the
   repository's own tests enforce them;
6. the coding rules' size limits hold per type, with no total that lets
   one large type pay for another;
7. a later system joins as a known, local change (section 15).

## 2. Scope

**In:**

- The engine split into one package per subsystem under
  `internal/sim/`, reached in two steps per cut: types separated inside
  `sim` under the checks, then moved to their package (section 5); or
  the package written fresh from the design (section 12, spec D598).
- One subsystem, `boxlife`, deciding a box's state by one guarded route;
  the site hardware reporting facts instead of calling back; the
  hardware/durability cycle broken (section 6).
- The flow's working values all held by `traffic`; the stored address
  into other subsystems' slices replaced by an index; the marks and the
  layout computed at one place each; transfers described to the flow
  like any other source (section 7).
- Durability as one package of nine types with a front and a view; the
  disks and the recovery records leave it (section 8).
- The site and the market split along their groups (section 9).
- Monitoring's sources, the registry's ports, the read-only views, the
  coordinator's own types (section 10).
- The tests converted in two steps (section 12).
- The checks that say a split is done, replacing the total size figures
  for Go types (section 13).
- Order tests for every cross-subsystem order that no test pins today,
  and a probe of the flow's values before their cut (section 14).
- The growth document, `specs/growth.md` (section 15).
- **Allowed, not planned** (spec D597): a cut may fix two known bugs,
  each the one exception to section 4's stop on a rule of the game,
  each with its failing test first and its golden differences listed.
  No chunk is planned for them; what no cut fixes is fixed after
  v0.5.2, as its own change (the two together if neither is):
  - the stale hardware revision after an image restore
    ([issue](../../../issues/ISS-013_20261215_hardware_rev_stale_after_recovery.md));
  - a rebuild lost to an unreadable sector loses the array without
    losing its data
    ([issue](../../../issues/ISS-014_20261215_rebuild_hit_loses_array_without_data_lost.md)):
    a bug (a lost array loses its data whatever lost it).

**Out:**

- Any change to a rule of the game (an outcome, what is lost, what is
  charged), to the API, to the stream's format, or to a schema other
  than the save's; any UI work. An accidental order or value may move
  by section 4's rule; the save's bytes may change (spec D615,
  section 4).
- Whether a box should come back up after a data restore without the
  "can it run" check (section 6.2, last row): kept as today, a question
  for after this release.
- A registry or plugin mechanism for systems that do not exist yet.
- The tick cost (v0.6.1), moving boxes (v0.7.1), expandability (v0.7.2):
  made easier here (section 15), not built.
- Types outside the engine that are over the size limits: they are
  handled by the opening content of the exceptions list (section 13.1),
  not split here.

## 3. Personas and goals served

No persona goal changes: a player, an author and a playtester see the
same game, with the same rules, outcomes, losses and charges; a replay
or a validation report may differ where a cut changed an accidental
order or value (section 4). The release serves the team that builds the
next versions (v0.6 monitoring, v0.6.1 the tick cost, v0.7.1 moving
boxes, v0.7.2 expandability, v0.8 the service's architecture): each of
those lands in one or two packages instead of the whole game object.

## 4. What stays identical, and how it is checked

At every wave gate and at the release gate.

**What may move (the owner's ruling, spec D597).** Where keeping an
accidental order or value costs a cut real work, the cut may change it,
by the re-record of item 1. A change to a rule of the game (an outcome,
what is lost, what is charged) is still a stop and comes to the owner,
save the two bug fixes of section 2. Determinism, snapshot and resume,
zero allocations per tick and the cost per tick are held as before
(items 2, 7, 8, 9).

**The save's bytes may change (the owner's ruling, spec D615).** No
save compatibility is owed: no saved game has to load across the
change. What holds is the round trip (a save loaded and resumed plays
the same run, item 2) and every other item. The goldens are a separate
check and keep it: a save's bytes that move, move them, and they are
re-recorded by item 1, each difference listed with its cause. Keeping
today's bytes is still preferred where it is cheap.

1. **Golden replays identical, or re-recorded with their causes** (`go
   test ./internal/save -run '^TestGolden$'`): every case's stream,
   save, result and checkpoint hashes, identical to the last committed
   recording. A cut that changes them re-records them (`make golden`)
   in a commit of its own, right after the commit that changed them and
   holding nothing else, its message listing each difference (the case,
   what moved, from what to what) with its cause. The same commit
   rewrites what derives from them or moves with them: the validation
   reports (item 5), the UI's golden streams (item 6), and the values
   other tests pin that the same cause moves, each listed (an order
   test's expectation excepted, item 4). A difference whose cause is
   not found, or that changes a rule of the game, is a stop. The engine
   version's bytes, `0.5.2`, are rewritten in the saves and the
   validation reports by the release's version commit and nowhere else.
2. **The snapshot sweep** inside `TestGolden` passes (every daily
   checkpoint decoded and re-encoded to the same bytes, the stepping
   between checkpoints), re-recorded goldens included, with the restore
   tests of `internal/sim` that hold values no golden case holds (their
   values move only as item 1 says).
3. **The same-tick order test** passes unchanged.
4. **The order tests of section 14.1** pass, each having been shown to
   fail on the reversed order when it was written. A cut that would
   change an order test's expectation stops (spec D603): those orders
   are what a cut, or a package written fresh, is checked against.
5. **Validation reports** (`make check-reports`) identical to the
   committed ones; a report that moved is rewritten in item 1's commit,
   each figure that moved within 1 % of its committed value, scenario by
   scenario, and listed with its cause; one past 1 % is a stop. The
   validator's own tests pass.
6. **Generated files identical:** `make generate`, then `git diff
   --exit-code`; the UI's golden streams, replayed from the golden
   saves, are regenerated in item 1's commit and nowhere else.
7. **The determinism rules** cover every package under `internal/sim/`
   without a hand-kept list (section 13.3).
8. **Zero allocations per tick** (the existing allocation tests).
9. **Cost per tick:** `make bench`, each scenario's mean tick within 5 %
   of the figure measured on `main` **once, before the first cut**, never
   re-measured between cuts, so that small losses cannot add up: that
   revision is the reference, run again beside the wave's, interleaved,
   and never replaced by a later one (a single build moves by code layout
   alone). Best of three at the release gate; one run at a wave gate,
   best of three only when a figure is past the limit. The flow's loops use concrete types,
   never an interface call per box or per call class.
10. **The wire keeps its format:** every string, every field and every
    section in today's order; only values, and the order of entries an
    accidental order sets, move, by item 1. The save's format may
    change (spec D615): its moved bytes by item 1, its generated schema
    by `make generate` in the same change.
11. **The checks of section 13** pass, and `make quality` passes against
    its baseline (its figures other than the two removed by section
    13.1 are held as before).

## 5. The structure

### 5.1 Four rules

1. **A subsystem is a package.** It owns its state, alone changes it,
   and alone writes and reads its part of the save.
2. **Calls go down.** A subsystem may call those below it in section
   5.3, never one above. What it has to say upward it **returns**, and
   the coordinator hands it on.
3. **Upward, a subsystem may only ask.** Where a lower one needs an
   answer from above, it is handed a small interface, declared by the
   lower package, none of whose methods changes the game.
4. **The coordinator decides order and nothing else.** It routes what a
   subsystem returns by a fixed table and reads no subsystem's state to
   do so. A condition on game state in the coordinator is a sign the rule
   belongs lower.

### 5.2 The subsystems

Package names are the design's; the boundaries are what is settled.

| Package (under `internal/sim/`) | Its one responsibility | State it owns | In the save |
|---|---|---|---|
| `codec`, `notice`, `clock` | Three leaves: write and read encoded values; hold the notices in order; turn ticks into dates | the outbox | (the format) |
| `boxes` | Records what each box is: state, size, queue, readings | boxes, sizes, sensors, minute sums | section 3, its part of 5 |
| `books` | Keeps the company's money | ledger, billing dates, receivables | section 6, `daily_batch`, `contract_invoices` |
| `site` | Simulates the equipment on the company's sites, and where the player stands | parts, arrays, power, network, shop, orders, tickets, work, trip, known state | `hardware` |
| `disks` | Says what each box's disk holds, how fast it is and how full | data sizes, disk queues, stored totals, object storage's month | `io_backlog`, `data` |
| `boxlife` | Decides each box's state, and answers whether it can run, serve and be reached | recovery records (reinstall, image restore, encryption), the cloud region's outage | two parts of `durability` |
| `traffic` | Turns every call tree into the flow's input, runs the flow, hands each source its result | flow input and outputs, layout, marks, gate results, back-edge values | its parts of `gates` and `back_edges` (section 11.2) |
| `workloads` | Produces the load that no customer journey produces | workloads, third parties | `workloads` |
| `market` | Simulates the customers: who they are, what they ask for, whether they stay | segments, accounts, signals, pushes, offers | section 4, its part of 5, its optional sections, its parts of `gates` and `back_edges` |
| `durability` | Protects the data: copies it, moves the copies, restores it, judges what was lost | policies, copies, transfers, shipping, media, restores, losses | the rest of `durability` |
| `monitoring` | Reads the game's figures and raises the alerts | observables, alert rules | section 10 |
| `sim` | Decides the order: the tick, the queue, the hand-offs | the tick, the queue, events, objectives, availability, checkpoints; the flow's groups and the boxes' metering order | the other sections, and their order |

`flow`, `ledger`, `customers`, `scenario` and `hardware` (the catalogue)
stay as they are, below all of these, as does `registry`, except that
its game interface is composed of named ports (section 10.2). `site` is
named so as not to collide with the catalogue.

### 5.3 The graph

An arrow means "imports and calls". The leaves and the models are left
out; `sim` is above all and may call all.

```mermaid
graph TD
  DUR[durability] --> TR[traffic]
  DUR --> BL[boxlife]
  DUR --> BK[books]
  MK[market] --> TR
  MK --> BK
  WL[workloads] --> TR
  TR --> BL
  TR --> DK[disks]
  BL --> DK
  BL --> SI[site]
  DK --> SI
  SI --> BX[boxes]
  SI --> BK
  BK --> BX
  MON[monitoring]
  classDef n fill:#fff,stroke:#333,color:#111
  class DUR,TR,BL,BK,MK,WL,DK,SI,BX,MON n
```

A package may also use any package further down its own arrows. Bottom
to top: boxes, books, site, disks, boxlife, traffic, workloads, market,
durability. `monitoring` imports none of them: they hand it what to read
(section 5.4). `internal/deps_test.go` holds this list (section 13.3);
the compiler refuses a cycle.

### 5.4 Interfaces and concrete pointers

**Concrete pointers downward, always. An interface only where a lower
subsystem needs an answer from above, and never on a path run per box
or per call class in a tick** (an interface call is not inlined and can
allocate).

| Boundary | Kind | Why |
|---|---|---|
| `traffic` → `boxes`, `site`, `disks`, `boxlife` | concrete | per box per tick: can it serve, its disk's speed, its queue |
| `market`, `workloads`, `durability` → `traffic` | concrete | per journey or transfer per tick |
| anything → `books`, `notice` | concrete | one implementation |
| `boxlife` → `site`, `boxes`, `disks` | concrete | a box's change of state needs all three, in a fixed order |
| `site` asks whether the player reaches a box | `site.Reacher`, one method | the answer depends on the region's outage, above; asked once a minute |
| `disks` asks who stores bytes on a box | `disks.Holder`, one method | copies, transfers, restores and logs are above; asked when one changes |
| `monitoring` reads a figure | `monitoring.Source`, one method | seven subsystems provide figures; read when a rule or a screen asks |
| `content`'s entries change the game | `registry`'s ports | `content` never imports `sim` |
| a workload's driver reads the customers | `registry`'s existing interface | unchanged |

Each interface is declared by the package that uses it. The site
hardware's ports interface (14 methods) and monitoring's (5) disappear.

## 6. A box's life, and the hardware/durability cycle (cut 1)

Today the site hardware, in the middle of changing a part, calls out to
settle the box; that can abort a restore, and durability then reads back
hardware state that is partly updated. The call out is already, in
nearly every place, the last thing the hardware does to its own state.
So the hardware finishes first and reports what happened.

### 6.1 Facts, and the coordinator's table

A command of `site` changes the equipment and records **facts**, in the
order they happened. After the command, the coordinator takes the facts
in that order and hands each to its receiver by a **fixed table**; it
reads no state to choose. When all are handed on, `site` replans (its
reach flags, then its next instant).

| Fact | Handed to | What it may return |
|---|---|---|
| a box's equipment changed (with whether the player's own swap made it boot) | `boxlife`, always | "a restoring box changed", which the coordinator hands to `durability` (it aborts the restore or reinstall as today); "the swap booted the box", which the coordinator hands to `site` |
| power is back for a box | `boxlife`, which skips an encrypted box | nothing |
| an array's data is lost | `durability` | nothing |
| a reinstall has ended | `boxlife`, which boots the box if it can run and tells `site` when the boot ends (a downward call) | nothing |
| a notice | the outbox | nothing |
| the player arrived, with actions waiting | the coordinator, which applies them one by one | nothing |
| a part failure to record for the validator | the coordinator's part that holds that state today | nothing |

**The hand-on rule.** The coordinator hands on everything a receiver
returns, in the order returned, **before it takes the next fact**. When
an array is lost while its box is restoring, today's order is "the
restore failed", then "data lost"; taking the next fact before handing
on what `boxlife` returned would reverse it.

The facts live in one slice that is reused, so a quiet tick allocates
nothing. What becomes of the hardware's fourteen ports:

| Port today | Becomes |
|---|---|
| `settleBox`, `changeBox`, `arrayLostData`, `notify`, `recordFailure` | facts |
| `entryFor` | gone: the arrival fact carries the waiting actions, which the coordinator applies through the player's entry for each; a line's installation is a command inside `site`, whose reach change it replans |
| `runs`, `encrypted` | decided by `boxlife` when it receives the fact |
| `markReach` | gone: `traffic` sees that `site`'s reach has changed (section 7.1) |
| `OwnAction` | answered inside `site` |
| `newPartID` | inside `site`, given at build the ids the scenario uses |
| `consoleAnswers`, `actionFailed` | checked before `site` is called; `site` returns its own reason |
| `PlayerReaches` | the read-only `site.Reacher` |

In the other direction, `boxlife` calls `site`'s array remaking when a
recovery ends: a downward call.

### 6.2 One guarded route for a box's state

Apart from loading a save, `boxes` has one method that assigns a box's
state, and `boxlife` is its only caller. Every change is one row of this
table, which writes today's differences down rather than smoothing them,
because each shows in the saved state:

| Transition | Allowed from | To | Ends a boot | Empties the queues | Checks it can run |
|---|---|---|---|---|---|
| command or fault | any but restoring | down, restarting, resizing | yes | yes | no |
| completion | down (auto-recovery), restarting, resizing, when due | up | yes | no | yes: else the row above, to down |
| recovery starts | any but restoring | restoring | no | yes | no |
| recovery ends | restoring | down, or the state before | no | yes | yes, for up: else down |
| data restore ends | restoring | up | no | **no** | **no** |

Every row gives the box a new generation, so a completion scheduled
before it is ignored. A transition from a state its row does not allow
is a bug and panics, as the boxes' change does today; on the rows that
had no guard, the guard is new and sits behind refusals that already
prevent the case. The last row's two exceptions are today's behaviour,
kept and named. A completion from down is a crash's auto-recovery,
which puts the box down with its completion scheduled.

### 6.3 Why the order is kept

The numbers are the rows of the map's [order table](map.md#6-the-order-of-effects-a-cut-must-keep).

| Order | Why it holds |
|---|---|
| a box's change | the same three steps (the hardware's end of boot, the box, its disk's queue), in one method of `boxlife` |
| a part fails | facts "box changed", then "data lost", with the hand-on rule; then replan |
| power off and back | the site's power is set before the first fact; facts in scenario order |
| a reinstall ends | array remade, then the facts "notice", "reinstall ended"; `boxlife` gives the boot's end back to `site` |
| a restore starts and ends | inside `durability`, which calls `boxlife` at the same points |
| ransomware; a region outage | one routine each in `durability`, above everything they touch |

## 7. The flow (cut 2)

### 7.1 The marks

Nine places recompute which calls cannot reach their box and which read
lost data; only the flow's run reads the result. `traffic` computes them
once, just before the run, when something they depend on changed (the
four marks, on reach, loss, restoring and a workload's reach, become
`traffic`'s, and no other code writes the call classes):
`site` and `boxlife` each keep a revision number that `traffic` compares,
and `durability` tells `traffic` the share lost on a box. `site`'s moves
at each replan that sets the reach, so at each of its commands: a
revision moved with nothing changed costs one marking, never a missed one.

### 7.2 Call trees, their handles and their values

A source (a segment, a push, a workload, the transfers) describes each
of its call trees once and gets a handle:

```go
h := plan.Add(group, tree) // at build, or when a push or a transfer starts
blocked := plan.Ask(h, demand) // each tick: the share its gate blocked
r := plan.Result(h)        // after the run: arrivals, Apdex, errors
```

- `traffic` keeps, per tree, all of the flow's working values: its place
  in the input, its arrivals, its gate's result, its retry term, its
  back-edge values. The market keeps none of them.
- A tree's values exist from `Add`, before any layout, because loading a
  save reads them first.
- The stored address into the market's and the workloads' slices (a back
  edge's value slot) is replaced by an index into `traffic`'s own array:
  keeping the back edges then writes their owner's state, and no pointer
  can outlive the slice it points into.
- The gate's shared success moves to `traffic`; the market keeps
  `requires` as part of the description, and what it makes of a result
  (the minute's sums, the blocked requests, from what `Ask` returns).
- `Add` copies the tree's path and marks its back edges on the copy,
  from the layout `traffic` keeps, so no source's slice is written by the
  layout (spec D618).
- Trees are grouped by source in a fixed order: segments, pushes,
  workloads, transfers. That is today's order of layout, of summation and
  of both save sections. `sim` registers the groups at build, in that
  order; `traffic` holds no list of sources, so a new source joins by
  being registered, after the existing ones, and changes no existing
  package. The groups and the boxes' metering order stay `sim`'s, not
  `traffic`'s (spec D616).
- Inside a group, the trees are in their source's own order: the
  scenario's for segments and workloads, the running list's for pushes,
  and for the transfers durability's visiting order (start tick, policy
  id, target order, sequence number), never the order they were added
  in. A loaded save lists the transfers in the visiting order, so any
  other order would sum a box's classes differently in a resumed game
  than in the game that went on (§4, item 2; spec D606).
- The plan is laid out again at one place in the tick, the run phase's
  end, after the ended pushes are removed (§11.1), when a tree was added,
  removed or switched on or off or a transfer changed, instead of at nine
  call sites; a segment switching on or off tells `traffic` itself
  (`SetOn`). Outside the tick it is laid out once at build and once after
  a save's last part (§11.2), so the outputs read are the last layout's
  (spec D619).

### 7.3 Transfers

`durability` describes each transfer as a small tree, asks for its share
of the line each tick, and reads what was admitted. `traffic` no longer
knows what a transfer is. It also fills each box's input and, after the
run, hands back each box's queue, its disk's queue and its writes.

### 7.4 Why the order is kept

| Order | Why it holds |
|---|---|
| durability's run phase | the same sequence, as `durability`'s own phase method; ending the pushes, then the single layout, are the steps after it (spec D619) |
| the scans that start again from the first item | unchanged, each inside its type |
| after the flow | the same steps; an out-of-memory kill touches only its own box and announces nothing, so killing after the loop over the boxes gives the state killing inside it gives (pinned by an order test, section 14.1) |
| the minute | the coordinator's list of calls, unchanged |
| transfer sequence numbers | one counter, in `durability`'s transfers, taken at the same points |
| ledger entries | booked by the same subsystem at the same moment, in `books` |

Two sums keep their order, since adding decimals in another order can
change the last digit: the flow's classes (by the fixed group order) and
the stored total per box (copies, transfers, tests, logs: `disks` asks
its holders in that order, each adding into the same total).

## 8. Durability (cut 3)

One package of nine types, a front and a view:

| Type | Responsibility |
|---|---|
| policies | when backups run and what they keep |
| copies | which copies exist, where, until when, usable or not |
| estimates | how long and how large a backup or restore would be |
| transfers | moves bytes between boxes |
| media | removable disks and who carries them |
| shipping | sends the log of a continuous backup |
| losses | what was lost, and whether the targets were met |
| restore choices | what can be restored, from what, and why not |
| restores | runs a restore from start to outcome |
| front; view | the phases' order; the reads |

- The recomputation of what is stored on each box leaves durability:
  `disks` asks its holders (`disks.Holder`), in the fixed order of
  section 7.4.
- Each type writes and reads its own part of the save, in today's byte
  order where that is cheap (section 11.2).
- Planning a restore receives a description of the restore, not the
  running record.
- The one knot left: a loss aborts a restore, and a restore settles
  losses. The losses own the records and the judgment; the front calls
  the restores, then the losses, in today's order.
- Ransomware and the region's outage become routines of `durability`
  (they were held by the registry's port); the region's outage state is
  `boxlife`'s, changed through its command.

**Why one package, not nine:** nearly every change here moves a
transfer, a copy and a restore together; as separate packages most of
their records would be exported to each other. What is given up: the
compiler does not hold these nine types apart; the ownership check of
section 13.2 does.

## 9. The site and the market (cuts 4 and 5)

Split along their method groups, each a type; the build, save and
planning code that today sits with one group and calls all the others
moves to a front type.

| Package | Types | Front |
|---|---|---|
| `site` | shop, parts, power, reach, work, orders, tickets, the player's place, known state, view | runs the facts and the table of instants |
| `market` | signals, segments, accounts, pushes, offers | runs the minute's stages in order |

No type passes the limits of section 13.1. The two cuts do not depend
on each other.

## 10. The coordinator and its edges (cut 6)

### 10.1 Monitoring's sources

Each subsystem that provides figures implements `monitoring.Source`; the
monitoring ports interface on the game disappears.

### 10.2 The registry's port

- `registry.Game` is composed of five named ports: boxes, hardware,
  data, customers, player. It keeps the same method set, so no entry in
  `content` changes; an entry can ask for only the port it needs.
- Each port is a small adapter in `sim`: it calls one command of one
  subsystem, then hands on the facts. It decides nothing. What it holds
  today beyond that moves down: ransomware and the region's outage to
  `durability` (cut 3), the array rebuild checks to `site`.
- The offer effects' port is treated the same way: each of its nine
  methods calls one command of `books`, `market`, `site`, the objectives
  or the availability.

### 10.3 Read-only views

Each package offers a **view**: a read-only type, with no exported field
and no method that changes anything, embedded in `Game`. `g.ArrayState(i)`
keeps working for `view`, `session`, `avail` and `validate`, and is
written and owned by `site`. The per-type limit counts the methods a
type **declares**: a view's methods count for the view, not for `Game`;
each view is a type and is held to the same limit. Two views cannot
share a method name (the compiler would refuse the ambiguity at its
use).

### 10.4 The coordinator's own types

`sim` keeps `Game` and a few types that are rules of the game rather
than of a subsystem, each its own type: the events' schedule, the
objectives, the availability, the ports' adapters. `Game` holds the
phases, the queue, the save's list of parts and the entry points.

The reads that join several owners, which no package's view can answer,
are on **two read-only join types** in `sim`: one for the player's side
(`view`, `session`, `avail`, `content`), one for the validator and the
end's result. Each holds pointers to the subsystems, to their views or
to the coordinator's own field it reads, never `Game`; each is an owner
marked split (section 13.2), so the check refuses any reach to `Game` or
to another owner's private field; each keeps section 10.3's rule: it
changes nothing and returns no pointer. Both are embedded in `Game`, so
callers outside `sim` are unchanged. The notices' wording is on the
notice outbox, and what builds a game is `New`'s own functions.

## 11. The tick and the save

### 11.1 The tick

| Step | Today | After |
|---|---|---|
| 1 start | cash, offers, renewals reset; counts; object storage's day | the same calls |
| 2 queue | entries in queue order; the hardware calls back while it changes | the same entries; after each, its facts handed on (section 6.1), then `site` replans |
| 3 run phase | durability's phase; layout if a transfer changed | the same phase; then the pushes ended; then the one layout, if any tree was added, removed or switched, or a transfer changed (spec D619) |
| 4 flow | the coordinator fills the input from five subsystems, runs, writes back | each source asks; `traffic` marks, fills, runs, keeps; the coordinator applies the out-of-memory kills; each source takes its result |
| 5 minute | twelve calls | the same calls in the same order |
| 6 checks, alerts, day | unchanged | unchanged |

### 11.2 The save

A section writes no header, only its values, so one section can be
written by several owners in turn without changing a byte. The
coordinator's list of sections becomes a list of **parts**, each with
one owner, in today's byte order. Keeping that order is preferred, not
owed (spec D615): a part whose bytes change does so by section 4's
rule, the round trip held. `durability`'s section:

| Bytes, in today's order | Owner |
|---|---|
| policies and reports; copies; next transfer number; restores and outcomes; transfers; losses and shocks; logs; media and trips; broken backups | `durability` |
| the region's outage | `boxlife` |
| free egress used | `durability` |
| recovery records | `boxlife` |

`gates` is four parts: `traffic`, `market` (the push count), `traffic`,
`market` (the blocked); `back_edges` is four: `traffic`, `market` (the
push count), `traffic`, `traffic`; section 5 is
`market` then `boxes`; `offers` is `market` then the objectives. Derived
values (stored totals, layout, next instants) are recomputed once, after
the last part, instead of in the middle of decoding.

## 12. The tests

323 of the 331 tests of `sim` run a whole game, so they cannot live in a
subsystem's package; 244 reach private state, 66 of them to force it.

- **Step 1 (types split inside `sim`):** the tests only follow renamed
  fields; no assertion changes.
- **Step 2 (the move to a package):** reads of private state become calls
  to the subsystem's read methods, one for one, with the same expected
  values. The tests that force a state are done by hand, each by playing
  to that state or by testing the subsystem alone in its package.
- **Or written fresh (the owner's ruling, spec D598).** A cut may write
  its package fresh from the [design](design.md) instead of moving the
  old code, as long as its condition (section 14.3) holds; step 1's
  split inside `sim` may then be skipped for it. The tests are still
  converted first, in a commit of their own, against the old code
  (step 2's conversion, the read methods named as the fresh package
  names them); the fresh package then replaces the old code in a
  commit of its own, the tests following only by the compiler.
- **A test rewrite is never in the same commit as a code move or a
  fresh package replacing the old code.** A pinned value that a cut's
  accidental change moves is updated in section 4's re-record commit,
  with its cause (section 4, item 1); an order test's is not (item 4).
- **A test that cannot be converted without changing what it checks is
  brought to the owner,** not dropped or weakened.
- New tests drive code through its surface (the coding rules).

## 13. When a split is done: the checks

The total-excess figures for Go types (methods per type, fields per
struct) are replaced by four checks with no total. Function length,
nesting and file length keep their ratchet figures, and the UI's figures
are unchanged. The coding rules' "Size" text in `CLAUDE.md` and
`docs/quality.md` say so.

### 13.1 Per type

Every Go type: at most 40 methods it declares and at most 20 fields.
An **exception** is a line in a committed list: the type, the limit it
exceeds, its ceiling and its reason. Adding a line or raising a ceiling
is the owner's decision; lowering a ceiling or removing a line is
anyone's, and a type at or under its limit loses its line.

**Its opening content (the owner's ruling):** every type over a limit
when the check lands is listed at its current count, as a ceiling that
only falls; the aim is for each to go down. In the engine: the game
object (485 methods, as the per-type check counts them; 25 fields),
the site hardware (132 methods), the market (118 methods), the
hardware state (27 fields), the restore
record (24 fields), each line naming the cut that removes it. Outside
the engine: the live game (45 methods, 23 fields), the scenario decoder
(46 methods), the scenario's semantic checks (67 methods), the session
(57 methods), the validator's run record (32 fields), the view's
document (35 fields), each line saying "outside v0.5.2". **The list is
re-evaluated with the owner at the release's close**, whichever cut the
release ends on (section 17, item 14).

### 13.2 Ownership

No function touches a private field of a type with state that belongs to
another owner. A committed table names each owner (a subsystem, or one
of durability's nine types) and the types of state it owns; a test reads
the engine's packages with `go/types` and fails on any function that
reads or writes an unexported field of another owner's type. An owner is
held to this from the chunk that separates it ("split"), and is listed
done once its package passes; a done owner never goes back. Inside one
package (durability's nine types) this test is the only guard.

### 13.3 Direction

`internal/deps_test.go` sees nested packages (today it cuts an import at
its first `/`, so `internal/sim/x` would pass unchecked) and holds the
allowed imports of section 5.3. The determinism rules treat every
package under `internal/sim/` as a simulation package by itself, without
a hand-kept list.

### 13.4 The coordinator

Nothing below `sim` names `Game`. The compiler gives this once the
subsystems are packages.

## 14. The order of the work

### 14.1 Cut 0: the guards, the leaves, the probe

- The checks of section 13.
- **An order test for each cross-subsystem order of the map's
  [order table](map.md#6-the-order-of-effects-a-cut-must-keep) that no
  test pins today.** The existing suites do not pin the order inside one
  hardware change: the facts handed on in reverse order still pass the
  tests of `sim`, `save`, `validate`, `session` and `view`, and
  `make check-reports`. So each order test is shown, when written, to fail
  on the reversed order. **An order proven to commute counts as met and
  gets no order test:** the state each side reads and writes named, the
  two sets shown disjoint, and the swap shown passing the suites. A claim
  without that proof is not met. **For the table's rows 5 to 14, only an
  order that decides a rule of the game is pinned** (an outcome, what is
  lost, what is charged; the orders already pinned are kept): every
  other order of those rows is accidental, left to the goldens under
  section 4, with no order test and no proof; each is listed, with why
  it decides no rule, in the wave log (rows 9 to 14 by spec D600, rows
  5 to 8 by spec D602).
- The three leaves moved: `codec`, `notice`, `clock`.
- **The probe of the flow's values (section 14.2).**

Each new guard is shown to fail on a planted fault.

### 14.2 The probe before the flow's cut

The flow's values moving to `traffic`, with the back-edge slots becoming
indexes (section 7.2), and the transfers described as trees (section
7.3), were not tried on today's code. Before cut 2 starts, a probe tries
them with temporary files laid over the build, nothing committed but
its report: the goldens, the snapshot sweep, the tests of `sim`, `save`,
`validate`, `session` and `view`, `make check-reports`, the allocation
tests and the bench, each difference listed with its cause. If every
difference is one section 4 allows (an accidental order or value with
its cause, the reports within 1 %, determinism, snapshot and resume,
the allocations and the bench held), cut 2 goes on and re-records them
by section 4's rule when it makes the change. Any other difference:
work on cut 2 stops and comes to the owner.

### 14.3 The cuts

Riskiest first. Each has a condition that says it worked; if it is not
met, work stops and comes to the owner. No cut is dropped or narrowed by
a log entry.

| # | Cut | Done when |
|---|---|---|
| 0 | The guards, the order tests, the leaves, the probe (14.1, 14.2) | each guard shown to fail on a planted fault, each order test on the reversed order; the probe reported |
| 1 | **A box's life** (section 6): facts, the one route, `boxlife`; then `boxes`, `books`, `site`, `disks`, `boxlife` packages, `site` still whole inside | `site` compiles without importing anything above it, and the site hardware's ports interface is gone |
| 2 | **The flow** (section 7); `traffic` and `workloads` packages | no other package names the flow's input; no stored address remains |
| 3 | **Durability's types** (section 8), then its package | nothing of durability is left on `Game` |
| 4 | The market's types and package | no type over the limits |
| 5 | `site`'s inner types | the same |
| 6 | Monitoring's sources, the registry's ports, the views, the coordinator's own types (section 10) | `Game` within the limits, or an exception the owner granted |

Every cut passes section 4's checks. While types appear before `Game`
shrinks, the checks of section 13 decide, not a total. A cut may write
its packages fresh from the design instead of moving the old code
(section 12, spec D598); its condition is the same.

**The stop after cut 3.** When durability is off `Game`, work stops and
is reported to the owner before cut 4 starts. If the budget runs short,
cuts 4 to 6 become their own version, with nothing left half done: every
cut ends with its packages whole and every check passing, so the release
can close at the end of cut 3 (section 17).

## 15. Growth

What this structure absorbs, and what it does not, is kept in
[specs/growth.md](../../growth.md), seeded by this release: a new system
that adds load, storage, cost, notices, figures or its own state joins
without opening an existing package; a system that adds a **new reason
for a box not to run or serve** must add it to `boxlife`, whose one job
that is.

## 16. Existing code at risk

- **The save's round trip** across sections written by several owners
  (`durability`, `gates`, section 5, `offers`): the encoder's and the
  decoder's part lists must agree; the snapshot sweep catches a
  mismatch, and the goldens show any byte that moved (spec D615).
- **A re-record hiding a change:** once a cut may re-record the goldens
  (section 4), a change to a rule of the game, or a slip in the save's
  order, could pass as an accidental one. Each difference is listed
  with its cause, a difference with no cause found is a stop, the
  reports are bounded at 1 %, and the order tests and the snapshot
  sweep are never re-recorded.
- **The order inside one hardware change:** pinned only by the order
  tests of cut 0.
- **The back edges' slots:** a refactor that copies or moves a journey
  while a stored address still points at its old slot loses the write
  without an error; cut 2 removes the address.
- **Float sums:** the flow's classes and the stored totals per box keep
  their order of summation.
- **The cost per tick** of calls that now cross packages: measured at
  each wave gate against the figure taken before cut 0.
- **The 66 tests that force a state:** counted, not each read; some may
  test a state play cannot reach (section 12's rule applies).
- **The inner order of durability:** the nine types rest on a sorting of
  functions into types; the packages' graph does not depend on it, the
  size of cut 3 does.
- **Decoding:** derived values recomputed after the last part instead of
  in the middle of decoding; a push's gate and back-edge values must
  exist from `Add`, before the layout (a first probe broke loading a
  save on exactly this).
- **The order tests' own scaffolding:** they read private state through
  helpers; those helpers are converted in step 2 like any other read.

## 17. Definition of done

Through the end of cut 3 (the release's whole content if cuts 4 to 6
become their own version):

1. The checks of section 13 exist and run in `make test-go` or `make
   quality`, each shown to fail on a planted fault; the two total figures
   for Go types have left the ratchet; `CLAUDE.md`'s "Size" rule and
   `docs/quality.md` say so.
2. An order test exists for every order of the map's order table, each
   shown to fail on the reversed order, except an order proven to
   commute and, in rows 5 to 14, an order listed as accidental (section
   14.1); all pass.
3. The probe of section 14.2 was run and reported before cut 2 started.
4. `codec`, `notice`, `clock`, `boxes`, `books`, `site`, `disks`,
   `boxlife`, `traffic`, `workloads` and `durability` are packages under
   `internal/sim/`, importing only as section 5.3 allows; the site
   hardware's ports interface is gone; a box's state is assigned in one
   method of `boxes`, called only by `boxlife`.
5. No package but `traffic` names the flow's input; no stored address
   into another subsystem's slice remains.
6. Nothing of durability is on `Game`; durability's nine types, front
   and view each hold to section 13.1 and 13.2.
7. Every check of section 4 passes on the merged code; every golden
   re-record was a commit of its own listing each difference with its
   cause, no report figure moved past 1 %, and no rule of the game
   changed but by the fixes section 2 allows.
8. `specs/architecture.md` describes the code as built, checked statement
   by statement against it; `specs/growth.md` exists.
9. The engine reports 0.5.2; release notes written.

Cuts 4 to 6 add:

10. `market` and `monitoring` are packages; `site` and `market` are
    split into the types of section 9; no type over the limits.
11. `registry.Game` is composed of its five ports, each implemented by
    an adapter in `sim` that decides nothing; the offer effects' port
    likewise.
12. `Game`'s exported reads come from views owned by their packages;
    `Game` and the coordinator's own types are within the limits, or
    hold an exception the owner granted.
13. The exceptions list holds only lines the owner granted.

At the release's close, whether after cut 3 or cut 6:

14. The exceptions list has been re-evaluated with the owner: each
    line that remains, with its count, its ceiling and what removing it
    would take, put to the owner, and the owner's answer recorded.

## 18. Deferred and open

- The types outside the engine that are over a limit stay on the
  exceptions list (section 13.1) until a release splits them; the
  list is re-evaluated at this release's close (section 17, item 14).
- If the release closes after cut 3, the engine's lines for the site,
  the market and the game object stay, with their ceilings, until the
  version that takes cuts 4 to 6; that version's number is the owner's.
- Whether a box should come back up after a data restore without the
  "can it run" check: after this release.
- The stale hardware revision after an image restore, and the rebuild
  that loses the array without its data: a cut may fix them (section
  2); what no cut fixes is fixed after v0.5.2, as its own change.
- **An order the order tests of section 14.1 pin is never changed by a
  cut** (spec D603): a changed order test stays a stop (section 4,
  item 4); its expectation is never updated in section 4's re-record
  commit.
- No new business intent is expected (the declared intent holds
  business rules here). The architecture atoms that list the packages,
  the determinism rules' sets and the simulation's files are revised
  where a cut changes what they list; the wave preflights confirm it.
