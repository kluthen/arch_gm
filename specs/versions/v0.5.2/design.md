# v0.5.2 phase 2: the engine's design

Status: **for the owner's approval** (2026-12-15). Phase 2 of the
[brief](fable-brief.md), from the [map](map.md). No code has changed. Names
of packages and types are proposals; the boundaries are the design.

## 1. What you decide

Each of these is expensive to undo once built. The section gives the
options and the reasons.

| # | Question | Recommendation | § |
|---|---|---|---|
| 1 | One `sim` package, or one package per subsystem | One package per subsystem, under `internal/sim/` | 9.1 |
| 2 | Who may change a box's state | One new subsystem, `boxlife`, by one guarded route | 3 |
| 3 | Where the flow's working values live | All in `traffic` (the trees, their places, gates' success, back-edge values); the market keeps none; the groups and the metering order stay the coordinator's (D616) | 4 |
| 4 | Durability: one package or several | One package of nine types with a front and a view; disks and recovery records leave it | 7.1 |
| 5 | `siteHardware` and `market` | Split along their groups, each in its own package, after the durability cut | 7.2 |
| 6 | The tests' private reads | A mix, in two steps, never in the same commit as a code move | 9.2 |
| 7 | What "split done" means at a gate | Limits per type with named exceptions, and no total | 9.3 |
| 8 | `Game`'s 140 exported methods | Reads come from read-only views embedded in `Game`; callers do not change | 9.4 |

## 2. The target

### 2.1 Four rules

1. **A subsystem is a package.** It owns its state, alone changes it, and
   alone writes and reads its part of the save.
2. **Calls go down.** A subsystem may call those below it in §2.3, never
   one above. What it has to say upward it **returns**, and the
   coordinator hands it on.
3. **Upward, a subsystem may only ask.** Where a lower one needs an answer
   from above, it is handed a small interface, none of whose methods
   changes the game.
4. **The coordinator decides order and nothing else.** A condition on
   game state in the coordinator is a sign the rule belongs lower.

### 2.2 The subsystems

| Package | Its one responsibility | State it owns | In the save |
|---|---|---|---|
| `codec`, `notice`, `clock` | Three leaves: write and read encoded values; hold the notices in order; turn ticks into dates | the outbox | (the format) |
| `boxes` | Records what each box is: state, size, queue, readings | boxes, sizes, sensors, minute sums | section 3, part of 5 |
| `books` | Keeps the company's money | ledger, billing dates, receivables | section 6, `daily_batch`, `contract_invoices` |
| `site` | Simulates the equipment on the company's sites, and where the player stands | parts, arrays, power, network, shop, orders, tickets, work, trip, known state | `hardware` |
| `disks` | Says what each box's disk holds, how fast it is and how full | data sizes, disk queues, stored totals, object storage's month | `io_backlog`, `data` |
| `boxlife` | Decides each box's state, and answers whether it can run, serve and be reached | recovery records (reinstall, image restore, encryption), the cloud region's outage | two parts of `durability` |
| `traffic` | Turns every call tree into the flow's input, runs the flow, hands each source its result | flow input and outputs, layout, marks, gate results, back-edge values | `back_edges`, most of `gates` |
| `workloads` | Produces the load that no customer journey produces | workloads, third parties | `workloads` |
| `market` | Simulates the customers: who they are, what they ask for, whether they stay | segments, accounts, signals, pushes, offers | section 4, part of 5, its optional sections |
| `durability` | Protects the data: copies it, moves the copies, restores it, judges what was lost | policies, copies, transfers, shipping, media, restores, losses | the rest of `durability` |
| `monitoring` | Reads the game's figures and raises the alerts | observables, alert rules | section 10 |
| `sim` | Decides the order: the tick, the queue, the hand-offs | clock's tick, queue, events, objectives, availability, checkpoints | the other sections, and their order |

`flow`, `ledger`, `customers`, `scenario` and `hardware` (the catalogue)
stay as they are, below all of these; `registry` too, except that its game
interface is cut into named ports (§6). `site` is named so as not to
collide with the catalogue.

### 2.3 The graph

An arrow means "imports and calls". Leaves and the models below `sim` are
left out, as is `sim` itself, which is above all and may call all.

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

Every package may also use any package further down its own arrows. Read
bottom to top, one valid order is: boxes, books, site, disks, boxlife,
traffic, workloads, market, durability. Each arrow points from a later name
to an earlier one, so there is no cycle. `monitoring` imports none of them:
they hand it what to read (§2.4). With packages, Go refuses to compile a
cycle, so this stays true without a reviewer.

### 2.4 Which boundaries are interfaces, which are concrete pointers

**The rule: concrete pointers downward, always. An interface only where a
lower subsystem needs something from above, and only on paths that do not
run per box or per call class in a tick.** An interface call cannot be
inlined and can force an allocation; MS v0.5.1 §4 forbids it in the flow's
loops.

| Boundary | Kind | Why |
|---|---|---|
| `traffic` → `boxes`, `site`, `disks`, `boxlife` | concrete | per box per tick: can it serve, its disk's speed, its queue |
| `market`, `workloads`, `durability` → `traffic` | concrete | per journey or transfer per tick: ask, then read the result |
| anything → `books`, `notice` | concrete | one implementation, no reason to hide it |
| `boxlife` → `site`, `boxes`, `disks` | concrete | the box's change of state needs all three, in a fixed order |
| `site` asks whether the player reaches a box | interface `site.Reacher`, 1 method | the answer depends on the region's outage, which is above; asked once a minute |
| `disks` asks who stores bytes on a box | interface `disks.Holder`, 1 method | copies, transfers, restores and logs are above; asked when one changes, not per tick |
| `monitoring` reads a figure | interface `monitoring.Source`, 1 method | seven subsystems provide figures; read when a rule or a screen asks |
| `content`'s entries change the game | the interfaces of `registry` | already so; `content` must not import `sim` (§6) |
| a workload's driver reads the customers | `registry`'s existing interface | already so |

Each interface is declared by the package that uses it, as `CLAUDE.md`
asks. `hwPorts` (14 methods) and `obsPorts` (5) disappear.

## 3. Cut A: a box's life, and the hardware/durability cycle

### 3.1 How the cycle is broken

Today the hardware, in the middle of changing a part, calls out to settle
the box; that can abort a restore; durability then reads the hardware it
was called from. Read closely, the call out is already the **last** thing
the hardware does to its own state, except in a few places where a notice,
a ticket's status or a work record follows. So the hardware can finish
first and report:

```go
// in site: a command changes the equipment and notes what happened, in order.
func (h *Hardware) FailPart(part int) (effect bool)
func (h *Hardware) Facts() []Fact // what the commands since the last call mean for others
func (h *Hardware) Replan()       // reach flags, then the next instant
```

The coordinator takes the facts in order, then replans:

| Fact | Handed to |
|---|---|
| a box's equipment changed | `durability` if the box is restoring, else `boxlife`; if the player's own swap made it boot, `site` is told |
| power is back for a box | `boxlife`, which skips an encrypted box |
| an array's data is lost | `durability` |
| a reinstall has ended | `boxlife`, which boots the box if it can run and tells `site` when the boot ends |
| a notice | the outbox |
| the player arrived, with these actions waiting | the coordinator, which applies them one by one |

The facts sit in one slice that is reused, so a quiet tick allocates
nothing. What became of the hardware's 14 ports:

| Port today | Becomes |
|---|---|
| `settleBox`, `changeBox`, `arrayLostData`, `notify`, `recordFailure` | facts |
| `entryFor` | gone: the arrival fact carries the waiting actions, which the coordinator applies through the player's entry for each; a line installs inside `site` (spec D609) |
| `runs`, `encrypted` | decided by `boxlife` when it receives the fact |
| `markReach` | gone: `traffic` sees that `site`'s reach has changed (§4.1) |
| `OwnAction` | answered inside `site`, which has the box and its own work |
| `newPartID` | inside `site`, given at build the ids the scenario uses |
| `consoleAnswers`, `actionFailed` | checked before `site` is called; `site` returns its own reason |
| `PlayerReaches` | the read-only `site.Reacher` |

In the other direction, `boxlife` keeps calling `site.RemakeArray` when a
recovery ends. That points down, so it is allowed.

### 3.2 One guarded route for a box's state

Apart from loading a save, `boxes` has one method that assigns a box's
state, and `boxlife` is its only caller. Every change is one row of this
table, which writes today's differences down instead of smoothing them,
because each one shows in the saved state:

| Transition | Allowed from | To | Ends a boot | Empties the queues | Checks it can run |
|---|---|---|---|---|---|
| command or fault | any but restoring | down, restarting, resizing | yes | yes | no |
| completion | down (auto-recovery), restarting, resizing, when due | up | yes | no | yes: else the row above, to down |
| recovery starts | any but restoring | restoring | no | yes | no |
| recovery ends | restoring | down, or the state before | no | yes | yes, for up: else down |
| data restore ends | restoring | up | no | **no** | **no** |

Every row gives the box a new generation, so a completion scheduled before
it is ignored. A transition from a state its row does not allow is a bug
and panics, as `fleet.change` does today; on the other rows the guard is
new, behind refusals that already prevent the case. The last row's two
exceptions are today's behaviour. I keep them and name them: whether a box
should come back up without that check is a question for after this
release. A completion from down is a crash's auto-recovery, which puts
the box down with its completion scheduled (spec D604).

### 3.3 Why the order is kept

Rows are the map's §6.

| Row | Why it holds |
|---|---|
| 1 change of a box | the same three steps, now in one method of `boxlife` |
| 2 a part fails | facts in the order "box changed, data lost"; then replan. No test pins this today (§12) |
| 3 power off and back | the site's power is set before the first fact; facts in scenario order |
| 4 a reinstall ends | array remade, then facts "notice, reinstall ended"; `boxlife` gives the boot's end back to `site` |
| 5, 6 a restore starts and ends | stays inside `durability`, which calls `boxlife` at the same points |
| 7 ransomware | one routine in `durability`, which is above everything it touches |
| 8 a region outage | the same |

## 4. Cuts B, C, D: everything that meets in the flow

### 4.1 The marks (B)

Nine places recompute which calls cannot reach their box and which read
lost data. Only `flow.Run` reads the result. `traffic` computes them once,
just before the run, when something they depend on has changed: `site` and
`boxlife` each keep a revision number that `traffic` compares, and
`durability` tells `traffic` the share lost on a box.

### 4.2 Journeys, and `backRef.val` (C)

A source (a segment, a push, a workload, the transfers) describes its call
trees once and gets a handle for each. `traffic` keeps, per tree, all the
flow's working values: its place in the input, its arrivals, its gate's
result, its retry term, and its **back-edge values**.

```go
h := plan.Add(group, tree)       // at build, or when a push or a transfer starts
plan.Ask(h, arrivals)            // each tick
r := plan.Result(h)              // after the run: arrivals, Apdex, errors
```

- A tree's values exist from `Add`, before any layout, because the save
  reads them first.
- `backRef.val`, the stored address into the market's slices, is replaced
  by an index into `traffic`'s own array. `keepBackEdges` then writes its
  owner's state, and no pointer can outlive the slice it points into.
- The gate's shared success (`gateShare`) moves to `traffic` with the
  values it reads. The market keeps `requires` as part of the description.
- The market keeps what it makes of a result: the minute's sums and the
  blocked requests.
- Trees are grouped by source in a fixed order: segments, pushes,
  workloads, transfers. That is today's order of layout, of summation and
  of both save sections.
- Inside a group, the trees are in their source's own order; for the
  transfers that is durability's visiting order, never the order they
  were added in (the [probe](probe-flow.md) §3.1; spec D606).

The plan is laid out again at one place in the tick, when a tree was added
or removed, in place of eight callers.

### 4.3 Transfers (D)

`durability` describes each transfer as a small tree, asks for its share of
the line each tick, and reads what was admitted. `traffic` no longer knows
what a transfer is. It also fills each box's input and, after the run,
hands back each box's queue, its disk's queue and its writes.

**How `traffic` fills a box's input** (decided at chunk 16's stop,
2026-12-16). At the start of its run, `traffic` fills the entry of each
box a class reaches in place, in its own input, reading the boxes, their
life and their disks through the concrete pointers it is handed at build:
a per-box path of the tick, so concrete, never an interface (§2.4).
`disks` sets its own figures (I/O rates and backlog, a full disk, object
storage's latency) in the entry `traffic` hands it for that one call, and
keeps no pointer to it. The coordinator writes none of the input and keeps
no pointer into it; a reader of a box's input reads a value. The run's
writes go to `disks` the same way, by its command per writing class.

The rule that `traffic` alone writes the input exists for two things: one
owner decides what the input holds and when, and no pointer outlives the
slice a layout reallocates (why `backRef.val` went, §4.2). A pointer the
owner passes for one call keeps both. Rejected: an interface on this path
(+15–18 % on first-server, against §2.4); a value built by the coordinator
and copied in (every box written twice, still over 5 %); a cache of the
box facts in `traffic`, refreshed by revision numbers, which would be a
second copy of state `boxes`, `site` and `disks` own, with a revision to
keep for every fact a box's input reads.

Measured on the reference machine, interleaved, four rounds, against the
wave base (314a89b3): first-server 347.5 against 347.2 ns/tick (M0 343.9:
+1.0 %), api-gateway 1643.7 against 1631.6 (+0.7 %); `BenchmarkTick`
347–352 against 329–336, recorded, not gating (spec D607).

### 4.4 Why the order is kept

| Row | Why it holds |
|---|---|
| 9 the run phase | the same sequence, as `durability`'s own phase method; ending the pushes, then the new layout, are the steps after it (spec D619) |
| 10 scans that start again | unchanged, each inside its type |
| 11 after the flow | the same steps. An out-of-memory kill touches only its own box, and nothing announces it, so killing after the loop over the boxes gives the same state as killing inside it |
| 12 the minute | the coordinator's list of calls, unchanged |
| 13 transfer numbers | one counter, in `durability`'s transfers, taken at the same points |
| 14 ledger entries | booked by the same subsystem at the same moment, in `books` |

Two sums must keep their order, since adding decimals in another order can
change the last digit: the flow's classes (§4.2) and the stored total per
box (copies, transfers, tests, logs). `disks` asks its holders in that
order, each adding into the same total.

## 5. The tick and the save

### 5.1 The tick before and after

| Step | Today | After |
|---|---|---|
| 1 start | cash, offers, renewals reset; counts; object storage's day | the same calls |
| 2 queue | entries in queue order; the hardware calls back while it changes | the same entries; after each, the facts are handed on, then `site` replans |
| 3 run phase | durability's phase; layout if a transfer changed | the same phase; then the pushes ended; then the one layout, if any tree changed (spec D619) |
| 4 flow | coordinator fills the input from five subsystems, runs, writes back | each source asks; `traffic` marks, fills, runs, keeps; the coordinator applies the kills; each source takes its result |
| 5 minute | twelve calls | the same calls in the same order |
| 6 checks, alerts, day | unchanged | unchanged |

### 5.2 The save

A section writes no header, only its values, so one section can be written
by several owners in turn without changing a byte. The coordinator's list
becomes a list of **parts**, each with one owner. `durability` becomes:

| Bytes, in today's order | Owner |
|---|---|
| policies and reports; copies; next transfer number; restores and outcomes; transfers; losses and shocks; logs; media and trips; broken backups | `durability` |
| the region's outage | `boxlife` |
| free egress used | `durability` |
| recovery records | `boxlife` |

`gates` is four parts: `traffic` (the segments' gate successes),
`market` (the count of running pushes), `traffic` (the pushes' gate
successes), `market` (the blocked requests); `back_edges` is `traffic`
(the segments'), `market` (the count), `traffic` (the pushes'), `traffic`
(the workloads') (D616); section 5 is
`market` then `boxes`; `offers` is `market` then the objectives. Derived
values (stored totals, layout, next instants) are recomputed once, after
the last part, instead of in the middle of decoding.

## 6. The registry's port

Today `registry.Game` is one interface of 29 methods and `entryGame` one
type that writes into every subsystem. Two changes:

1. **`registry.Game` is composed of five named ports:** boxes, hardware,
   data, customers, player. It keeps the same method set, so no entry in
   `content` changes. An entry can then ask for only the port it needs.
2. **Each port is a small adapter in `sim`:** it calls one command of one
   subsystem, then hands on the facts. It decides nothing. What it holds
   today beyond that moves down: ransomware and the region's outage to
   `durability`, array rebuild checks to `site`.

`effectGame` (an accepted offer's effects) is treated the same way: each of
its nine methods calls one command of `books`, `market`, `site`, the
objectives or the availability.

For v0.7.2, a new hardware kind is handed the hardware port alone. It can
fail or replace a part and cannot reach a copy or an account.

## 7. Inside the three large packages

I sorted the functions of each into the types below and counted the calls
that go against the order listed. "Against" is the work to do: each is a
call to move up into the package's front type, or a helper in the wrong
place.

### 7.1 `durability`: nine types, a front and a view

| Type | Responsibility | Methods today |
|---|---|---:|
| policies | when backups run and what they keep | 12 |
| copies | which copies exist, where, until when, usable or not | 6 |
| estimates | how long and how large a backup or restore would be | 16 |
| transfers | moves bytes between boxes | 23 |
| media | removable disks and who carries them | 18 |
| shipping | sends the log of a continuous backup | 17 |
| losses | what was lost, and whether the targets were met | 37 |
| restore choices | what can be restored, from what, and why not | 26 |
| restores | runs a restore from start to outcome | 26 |
| front and view | the phases' order; the reads | 12 and 15 |

192 uses go against the order, 626 with it. Most are three things:

- `restock` reads four types. It leaves: `disks` asks its holders.
- The save code of every type sits in one function. Each type gets its own.
- 82 are the restores' record read by the code that plans one. Planning
  gets a description of the restore, not the running record.

One real knot is left: a loss aborts a restore, and a restore settles
losses. The losses own the records and the judgment. The front type calls
the restores, then the losses, in today's order.

**Why one package.** Nearly every change here is a transfer, a copy and a
restore moving together; as separate packages, most of their records would
have to be exported to each other. **What I would give up:** the compiler
does not hold these types apart; the check of §9.3 does.

### 7.2 `site` and `market`: along their groups

The durability cut does not reshape either: it only takes away the
hardware's callbacks and the market's flow values. What holds each in one
cycle is mostly its build, save and planning code, which sits with one
group and calls all the others. That code moves to a front type.

| | Types, with methods today | Against / with the order |
|---|---|---:|
| `site` | shop 6, parts 26, power 11, reach 10, work 19, orders 26, tickets 24, the player's place 19, known state 17, view 16, and the front | 78 / 282 |
| `market` | signals 9, segments 25, accounts 36, pushes 24, offers 32, and the front | 25 / 116 |

No type passes 40. `site`'s front runs the facts and the table of instants;
`market`'s runs the minute's stages in order.

### 7.3 The coordinator

`sim` keeps `Game` and a few types of its own, which are rules of the game
rather than of a subsystem: the events' schedule, the objectives, the
availability, the ports' adapters. Each has its own type, so `Game` holds
only the phases, the queue and the save's list.

## 8. A new system, walked through

A hypothetical one, chosen because it touches most seams; it is not a
proposal. **Log collection:** boxes send their logs to a collector box,
which stores them for some days; the provider charges per GB; when the
collector is full, logs are dropped and a notice says so.

| It needs to | It uses | Existing package changed |
|---|---|---|
| own its state | its package `internal/sim/logs`, with its types and tests | none |
| load the network and the collector | `plan.Add` for its trees, `plan.Ask` and `plan.Result` each tick | none |
| take up disk space | implements `disks.Holder` | none |
| know whether the collector serves | `boxlife`, by concrete pointer | none |
| charge money, send a notice | `books`, `notice` | none |
| show "GB stored" and alert on it | implements `monitoring.Source` | none |
| be saved | its own encode and decode, as one part | none |
| let the player set the number of days | an action in `content`, through a port of its own | `registry`: one new port |

**What it is handed at build:** its block of the scenario, and pointers to
`boxlife`, `disks`, `traffic`, `books` and the outbox. Never the game.

**Where it enters the tick:** the flow phase ("ask" after the transfers,
"take results" after theirs) and the minute (drop what is too old).

**Existing files that change,** all lists or wiring:

- in `sim`: the build (one field, one constructor), the tick (three
  calls), the save's list (one part, **last**), the adapter for its port;
- the two guards' lists, `deps_test.go` and the determinism rules;
- outside the engine: `scenario` for its block, `content` for its action,
  `view` for what the screen shows.

**The limit, plainly.** A system that adds load, storage, cost, notices,
figures or its own state fits without opening another. A system that adds a
**new reason for a box not to run or serve** (say, an expired certificate)
must add that reason to `boxlife`, because deciding that is `boxlife`'s one
job. I prefer one known place over a mechanism that lets anyone veto a box:
no system needs it today.

## 9. The reopened questions

### 9.1 Packages

| Option | For | Against |
|---|---|---|
| A. one `sim`, types only (D550) | no test is touched | nothing stops a type from reaching into another: v0.5.1's drift |
| B. one `sim`, plus a check that refuses it | as strict as the compiler; cheapest | a home-made check, which can be edited with the code it checks; 20,000 lines stay one unit to read |
| **C. one package per subsystem** | the compiler refuses cycles and foreign access; each part can be read alone | 244 tests need a change (§9.2); names used across packages become public within `internal/` |

**Recommended: C, reached through B.** Each cut first separates the types
inside `sim`, under the check. Only then does the type move to its package.
If a move fails to compile, the cut was not finished: that is the proof
v0.5.1 lacked. D550's reason, durability writing into the flow's input, is
removed by cut D.

### 9.2 The tests

Measured for this design: 323 of the 331 tests run a whole game. Such a
test cannot live in a subsystem's package, since importing `sim` from there
would be a cycle. 244 of them reach private state, directly or through a
helper, and 66 of those force it.

| Option | For | Against |
|---|---|---|
| move again, mechanically | nothing is rewritten | impossible under C for a whole-game test |
| rewrite all through the public surface | cleanest | rewrites the safety net during the refactor it protects |
| **a mix, in two steps** | the net stays whole while code moves | two passes over the same files |

**Recommended: the mix.** Step 1, types split inside `sim`: the tests only
follow renamed fields, and no assertion changes. Step 2, the move to a
package, in commits that change no logic: reads of private state (178
tests) become calls to the subsystem's read methods, one for one, with the
same expected values. The 66 that force a state are done by hand, each by
playing to that state or testing the subsystem alone. A test that cannot be
converted without changing what it checks is brought to you, not dropped.

### 9.3 When is a split done

Today's gate adds up every type's methods beyond 40, so shrinking one pays
for another. Replace it, for Go types, by four checks with no total:

1. **Per type:** at most 40 methods and 20 fields. An exception is a line
   in a committed list with its reason, and adding one is your decision.
2. **Ownership:** no function touches a private field of another type with
   state. The map's analyzer already computes this; it becomes a test.
3. **Direction:** `deps_test.go` learns nested packages and holds §2.3's
   list. The determinism rules find the engine's packages by themselves.
4. **The coordinator:** nothing below `sim` names `Game`. The compiler
   gives this with packages.

A package that passes is listed as done and may not go back. Function
length, nesting and file length keep their figures as they are.

### 9.4 `Game`'s exported methods

140 methods, half of them one-line reads for the screens and the validator.

| Option | Against |
|---|---|
| keep them as an exception to the limit | `Game` stays the largest type, and each new read adds to it |
| callers ask the subsystem (`g.Site().ArrayState(i)`) | changes four packages and about 1,500 calls in the tests, for a longer name |
| **each package offers a `View`, a read-only type, embedded in `Game`** | embedding hides where a method comes from; two views cannot share a name |

**Recommended: the views.** `g.ArrayState(i)` keeps working everywhere, and
is written and owned by `site`. This is not v0.5.1's embedding: a view has
no exported field and no method that changes anything, so `sim` cannot
reach state through it.

## 10. What it makes easier

- **v0.6.1, the tick cost.** `traffic` is the only writer of the flow's
  input, and layout, marks and per-tick filling are separate steps, so each
  can be skipped when nothing it depends on has changed. The revision
  numbers of §4.1 are that signal.
- **v0.7.1, moving boxes.** A move is one command of `site` that reports
  facts like any other: the box settled, reach recomputed, the plan laid
  out again at its one place. Nothing else stores where a box is.
- **v0.7.2, expandability.** A hardware kind meets one package and one port
  of a few methods (§6), not the whole game.
- **v0.8, the service's architecture.** It separates software from machines.
  `traffic` already holds call trees apart from boxes, and `boxes`, `site`,
  `disks` and `boxlife` are the machine. Placement becomes the map between
  the two, used where a tree is laid out.

v0.6 comes first and gains too: a monitoring option is a `Source`.

## 11. The order of the cuts

Riskiest first. Each has a condition that says it worked; if it is not met,
work stops and comes to you. No cut is dropped or narrowed by a log entry.

| # | Cut | Done when |
|---|---|---|
| 0 | The guards: nested packages, the per-type checks, **a test for each order of the map's §6 that has none** (§12 shows it is needed); the three leaves moved | each new guard is shown to fail on a planted fault, an order test on the reversed order |
| 1 | **A box's life** (§3): facts, the one route, `boxlife`; then `boxes`, `books`, `site`, `disks`, `boxlife` become packages, `site` still whole inside | `site` compiles without importing anything above it, and `hwPorts` is gone |
| 2 | **The flow** (§4): the plan's handles, marks, transfers; `traffic` and `workloads` become packages | no other package names the flow's input; no stored address remains |
| 3 | **Durability's types** (§7.1), then its package | nothing of durability is left on `Game` |
| 4 | The market's types and package | no type over the limit |
| 5 | `site`'s inner types | the same |
| 6 | Monitoring's sources, the registry's ports, the views, the coordinator's own types | `Game` within the limit, or an exception you granted |

Every cut passes the goldens, `check-reports`, the snapshot sweep, zero
allocations per tick, and the bench within 5 % of `main` as measured before
cut 0, not before each cut: small losses must not add up. Cuts 4 and 5 do
not depend on each other.

The old gate's totals will look worse in the middle, as types appear before
`Game` shrinks. With §9.3 in place from cut 0, they no longer decide.

## 12. Checked by probe

Three ideas carry the risk, so I tried each on today's code, with
temporary files laid over the build and nothing changed in the repository.
"The suites" are the tests of `sim`, `save` (the goldens), `session` and
`view`, and `check-reports` is the 8 scenarios' reports.

| Probe | Result |
|---|---|
| **A. Marks computed once, before the flow** | Over 9.2 million ticks of the restore, loss, outage and power tests, the marks were equal to today's everywhere but in two tests, which change private state by hand and skip the recomputing |
| **A2. The layout, too, at one place** | Goldens, reports and the allocation tests identical. One `sim` test fails: it reads a mark between an event and the next tick, which no one else can see. It becomes a check on the next tick |
| **B. Hardware facts settled afterwards** | The `sim` and golden tests pass and the reports are identical |

Two things came out of them that the design now includes:

- **A first version of A2 broke the loading of a save:** a push's gate and
  back-edge values were only allocated by the layout, and the save reads
  them first. So a tree's values exist from `plan.Add`, not from the
  layout (§4.2).
- **The suites do not pin the order inside one hardware change.** I ran
  probe B again with the facts settled in **reverse**, and the `sim` tests,
  the goldens and the reports all still passed. So their agreement with B
  shows little about order. I then wrote a test of four cases (an array
  lost during a restore, a power cut and return, a reinstall to its end, a
  failed rebuild), comparing notices, box states and state hashes at ten
  points. Today's code and probe B are identical at all ten. The reversed
  version differs at one: "data lost" is announced before "restore
  failed". That is why cut 0 writes the order tests first.

Not probed: cut D, the market's values moving to `traffic`, and the cost of
calls between packages.

## 13. What I do not know

- **The cost per tick** of calls that now cross packages. Go inlines small
  ones across packages, but it is measured at each cut, not predicted here.
- **The inner order of `durability`.** The counts of §7.1 rest on my
  sorting of functions into types. The packages' graph does not depend on
  them; the size of cut 3 does.
- **The 66 tests that force a state.** I counted them and did not read each
  one. Some may be testing a state that play cannot reach.
- ISS-013 is reproduced as it is and fixed afterwards, as you ruled.
