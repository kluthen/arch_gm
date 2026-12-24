# Architecture

The code's architecture as it stands, where every build plan starts and
which the chunks that change it keep current
([how build plans use it](README.md#how-build-plans-use-the-architecture-document),
D560). Current state only; reasons cited by decision ([decisions.md](decisions.md)).
The repository, tooling, build and game image are in
[repository-and-build.md](repository-and-build.md); the behaviour is in
the master specs under [versions/](versions/README.md).

## 1. The shape

One Go module, one binary (D4): `cmd/archgm` calls `internal/cli`, the
command line, validator, replayer, benchmark and server, with the
browser UI built in (`internal/webui`). Every engine package is under
`internal/`. Three layers:

- **Simulation** computes game state, or the scenario's values it starts
  from: `sim`, `flow`, `customers`, `ledger`, `money`, `rng`, `detmath`,
  `calendar`, `registry`, `content`, `scenario`, `hardware`. No goroutine,
  wall clock, `math/rand`, `math.Exp` (`detmath.Exp` instead) or `unsafe`.
- **Presentation** computes what a client is shown, or the validator's
  report, from the state: `view`, `avail`, `session`, `stream`,
  `validate`. The same arithmetic rules, goroutines and clock aside.
- **Transport** carries it and computes no game quantity: `live` (the
  games held, their pacing by the wall clock, the wait), `httpapi`,
  `client`, `cli`, `webui`. The UI (`web/`) renders what the server
  sends, a kind from what the server says about it. `save`, `version`
  and `jsonschema` are shared formats, in none of the three (§2).
  `internal/detmath/rules_test.go` lists both sets and checks their rules;
  every package under `internal/sim/` is a simulation package by itself,
  found in the tree, not listed.

## 2. Packages and their direction

Bottom to top. `internal/deps_test.go` lists, per package, the internal
packages its non-test files may import, and fails on any other import or
on an unlisted package. A package is named by its full path under
`internal/` (`sim/boxes`), so an import of a nested package is checked as
one of any other. Only `sim` and the packages under it list a package
under `internal/sim/`: every other package, `view`, `session`, `avail`
and `validate` included, reaches the engine through `sim` alone, and a
package under `sim` lists only the ones below it.

- **Leaves:** `detmath`, `rng`, `money`, `calendar`, `version`,
  `jsonschema` (the schema builder), `webui`. **Models:** `flow`
  (`detmath`), `customers` (`calendar`, `detmath`, `money`), `ledger`
  (`calendar`, `money`); none imports `registry`.
- **Under `sim`, three leaves** (`internal/sim/`, named by full path):
  `sim/codec` (the canonical encoding's `Encoder` and `Decoder`; no
  state, no owner; imports nothing of the engine), `sim/notice` (the
  notice types and the `Outbox`; imports the standard library only) and
  `sim/clock` (the `Clock`, its start and end instants; imports
  `calendar`). `sim` keeps `Notice`, `NoticeKind`, `Severity`, `Field`
  and the severities reachable by aliases; the notice kinds' constants
  and their list `NoticeKinds` are declared in `sim`, typed by the
  leaf's `Kind`. `encoder`, `decoder`, `errDecode` and `clock` are
  aliases of the leaves' names, `MaxTicks` declared again from
  `clock`'s. The helper `seconds` (a duration in whole seconds) is
  `clock.Seconds`, the one copy, which every package calls there.
- **Under `sim`, the site hardware** (chunks 12 and 23, v0.5.2): `sim/site`
  (the front `Hardware`, its eleven inner types and its `View`, §3.2; imports `hardware`, `money`, `registry`, `rng`,
  `scenario`, `boxes`, `books`, the codec, `clock` and `notice`). `sim`
  keeps its public types (`PartStatus`, `ShopModel`, `OwnAction`,
  `Location`, `Doer`, `Delivery`, `Supplier`, `SupplierRef`, `Ticket`,
  `ArrayState`) by aliases (`site_aliases.go`), and its constants (the
  array states, the supplier kinds, the notice kinds it emits, `outside`
  and the part kinds) declared again from the package's.
- **Under `sim`, the two lowest subsystems** (chunk 11, v0.5.2):
  `sim/boxes` (the `Fleet`, `StateCode` and `DecodeState`; imports
  `detmath`, `flow`, `scenario`, the codec and the registry) and
  `sim/books` (the `Books`, its `TickCash`, `Month` and `BillTally`;
  imports `boxes`, the `ledger`, `money`, `scenario` and the codec). `sim`
  holds them as `Game`'s
  `fleet` and `books` fields and keeps `SensorObservables` and the action
  kinds reachable by an alias and constants declared again. Each has a
  test seam in `force.go`: `Force…` methods, plain assignments for the
  tests that force a state; a guard test (`forces_test.go`) fails on a
  call of one from any non-test file.
- **Under `sim`, the disks and a box's life** (chunk 13, v0.5.2):
  `sim/disks` (the `Disks`; imports `flow`, `ledger`, `scenario`, `boxes`,
  `site`, the codec and `detmath`) and `sim/boxlife` (the `Boxlife`, its
  `RecoveryKind` and `Settled`; imports `registry`, `boxes`, `site`,
  `disks`, the codec and `clock`). `sim` keeps their names it uses by
  aliases and constants declared again (`disk.go`, `boxlife.go`), and
  holds each in `Game`'s embedded `durabilityState` struct. Each has its test
  seam in `force.go`, guarded like the others.
- **Under `sim`, the flow's plan and the workloads** (chunk 17, v0.5.2):
  `sim/traffic` (the `Traffic`, its `Handle`, `Group`, `CallTree` and
  `PathStep`, the layout; imports `flow`, `registry`, `scenario`, `boxes`,
  `boxlife`, `disks`, `site` and the codec) and `sim/workloads` (the
  `Workloads`, their `Workload` and `ThirdParty`; imports `calendar`,
  `customers`, `detmath`, `flow`, `registry`, `scenario`, the codec and
  `traffic`). `sim` keeps `pathStep` and `handle` as aliases of traffic's
  (`state.go`) and names the rest in full.
- **Under `sim`, the minute's figures** (chunk 5, v0.6): `sim/figures`
  (the `Figures`; imports `registry`, `boxes`, `boxlife` and `traffic`).
  It sits above `traffic`, `workloads`, `durability`, `market` and `books`,
  and never imports `monitoring`: a figure is not a tool.
- **Under `sim`, durability** (chunk 20, v0.5.2): `sim/durability` (the
  `Front`, its nine types, the `View`; imports `calendar`, `detmath`,
  `flow`, `ledger`, `money`, `registry`, `scenario`, `boxes`, `books`,
  `boxlife`, the codec, `clock`, `disks`, `notice`, `site` and `traffic`,
  never `sim`). `sim` keeps its public types (`PolicyInfo`, `Estimate`,
  `RestoreOutcome`, `RestoreView`, `CopyInfo`, `RunInfo`, `LossRecord`
  and the rest of the views' types) by aliases (`durability_aliases.go`),
  its notice kinds and shipping states declared again from the package's,
  and `EgressFreeGB` as a function calling it. `Game` holds the front as
  one field of the embedded `durabilityState` struct, beside the disks and
  `boxlife`.
- **Under `sim`, the market** (chunk 29, v0.5.2): `sim/market` (the
  `Market` front, its five types, the views, the seam; imports `calendar`,
  `customers`, `detmath`, `flow`, `ledger`, `money`, `registry`, `rng`,
  `scenario`, `books`, the codec, `clock`, `notice` and `traffic`, never
  `sim`; `rng` is allowed to it and to `site` only). `sim` keeps the public
  types and constants the packages above name (`Receivable`,
  `AccountOutcome`, `AccountStatus`, `OfferStatus`, `RenewalDraw`, the offer
  statuses, the account outcomes and the market's notice kinds) by aliases
  and declarations (`market_aliases.go`); `OfferInfo` embeds the market's and
  adds the effects' words. `Game` holds the front as the field `market`. The
  market reads the events and writes the validator's reads only through two
  ports `sim` implements (`market_events.go`: `market.EventBook`,
  `market.Reads`).
- **Under `sim`, monitoring** (chunk 24, v0.5.2): `sim/monitoring` (the
  alert engine, the observables' list and the conditions; imports
  `calendar`, `money`, the codec and `clock`, never `sim`, a subsystem or a
  model package). `sim` keeps `Value`, `ObservableInfo`, the alert and
  condition types and their constants by aliases (`monitoring_aliases.go`);
  `Game` holds the front as the field `monitoring`.
- **`registry`**, the framework (entries, parameter specs, the action
  route): `calendar`, `money`, `rng`, and `customers` for its interfaces'
  signatures, the one known exception to "registry imports no model
  package" (named in `deps_test.go`).
- **`content`** (the entries): `registry`, `customers`, `money`.
  **`hardware`** (the catalogue): `registry`, `calendar`, `money`.
  **`scenario`** (format, loader, schema): `registry`, `customers`,
  `hardware`, leaves. **`sim`**: the models, `registry`, `scenario`,
  `hardware`, leaves. `sim` and `content` never import each other: the
  simulation calls the entries only through the registries' interfaces.
- **Above `sim`:** `view`, `avail`, `validate`, `session`. `session` uses
  `save` for the save document and the snapshot file; `save` imports
  only `jsonschema` and `version`.
- **Above `session`:** `live`, which imports no `sim`; the transports
  `httpapi` and `stream`, above `live` and `session`, never import `sim`;
  `client`, the player's HTTP client.
- **`cli`** at the top: `client` for the player's commands, `session` for
  the author's and headless ones, `content` to build the registry set;
  it still imports `sim` in `bench.go`, `catalog.go` and `replay.go`.
- No import cycle (the compiler). The intent: the atoms
  `specification_package_dependencies` and `module_internal_packages`.

## 3. The game

`sim.Game` is the **coordinator**. It holds the scenario, the registry
set, the clock and tick, the status, the error that made the game
unusable; the queued player actions, the notice outbox (`noticeOutbox`,
below), the daily
checkpoints; the state encoding and its list of optional sections; the
validator's records; the final tick's failures; its own types (below); the
phase order; `entryGame` and `effectGame`, the adapters of the
registry's ports (`ports.go`, §7); and the entry points (`Step`, `StepOn`,
`Queue`, `QueueAlert`, `Encode`, `EncodeOutputs`, `Hash`, `TakeNotices`,
`TakeAlertChanges`, `Checkpoints`, `Tick`, `Now`, `EndTick`, `Ended`).
The reads of `session`, `view`, `avail`, `content` and `validate` are not
declared on it: they are promoted from the join types and the packages'
views (below). An effect
spanning subsystems stays on the coordinator in a fixed order; a box's
change of state is `boxlife`'s (§3.1). `New`'s builders are free
functions, called in one order (`state.go`).

The **outbox** is `sim`'s own type around `notice.Outbox` (`notices.go`):
it holds the wording of the coordinator's notice kinds (game started,
billing, action started and completed, objective met and failed, game
ended), each handed the tick. `Game` holds it in a named field, so no
caller outside `sim` can emit; `notice` knows no kind's wording.

**The coordinator's own types** (chunk 27, MS §10.4), rules of the game
rather than of a subsystem, each with its state and its receivers, handed
pointers to what it reads or writes once, at build (`bindOwnTypes`,
`state.go`, calling each one's constructor), never `Game`. Each is a named
field; what is read from outside `sim` is on a small reads type over it
(`scheduleReads`, `objectiveReads`, `availabilityReads`), embedded in
`packageViews`, so callers read `Game` as before. These are no package's
`View`, but the ownership table's `view` record holds them to the view rule
(below). Each of the three is an owner marked split: its file reaches
neither `Game` nor another owner's unexported field, so the registrations
of their state sections, which take the game, are in `conditions.go` (the
background events' in `state.go`).

- `schedule` (`schedule.go`), a field: the events with their drawn ticks,
  outcomes and conditionals' progress, their state sections, the
  conditionals' judging, the draw of a drawn duration, and the added account
  a decoded state names. By pointer it is the market's `EventBook`, so an
  event added after build is seen (spec D641). It reads the boxes, the site,
  the disks, durability's front, the market's view and monitoring. Its one
  read from outside `sim` is `Events`.
- `objectives` (`objectives.go`): each objective with its mode and
  status, their building, the ones offers add, their judging on a tick's
  state and their state sections. It reads the schedule, the market's view,
  the books, durability's front and the tick; the one thing it writes
  outside itself is an added cash objective's floor, to the books. The
  coordinator's `checks` keeps what a judgment brings: the notices, the
  failures and the end.
- `availability` (`availability.go`): the actions and each box's
  sizes, their build, the unlocks, the reads (copies of the state's lists)
  and the section's encoding, reading the scenario and the boxes' ids.

**The join types** (chunk 30, spec D644, D646): two read-only types for the
reads that join several owners or need the coordinator's own state, never
made on a quiet tick (the coordinator itself calls a few: a hardware action's
doer, an alert rule's condition check, a drawn failure's effect, the monthly
batch's `ServiceFees`). `playerReads` (`player_reads.go`), for `view`, `session`,
`avail` and `content`: the upcoming cash and the next cash check, the
expense lines, the segments' statuses, the calls and their rates, a box's
cause and its storage charge, the player's site, trip and doers, the spares,
the ticket terms, the observables' values, the alert conditions' checks,
`HasDurability` and `Offers` with each offer's effects in words.
`resultReads` (`result_reads.go`), for `validate` and the end's result:
`Result`, `CustomerStateHash`, `ServiceFees`, the class and box loads and
the ablation's reads. Each holds pointers to the subsystems, to their views
or to `Game`'s own fields (the tick, the queued actions, the optional
sections, the validator's records), never `Game`: these point into the
game, safe because a `Game` is never copied. Both are owners marked split
and under the view rule. `CustomerStateHash` writes through an encoder of
its own, with the customer sections' list (`customerSections`,
`validator_reads.go`) naming each section's encoding over the market's save
parts, the one the save's section calls. Recording a drawn failure is a
write and stays on `Game`. `Game` embeds one struct, `gameReads`
(`views.go`): the two join types and, a level below them, `packageViews`,
bound once, at build.

The adapters hold the game, as the coordinator's types: a method of theirs
is one command, what it decided being its owner's (the draw of a duration
the schedule's, a console's answer the site's).

Eleven subsystems are packages under `sim` (v0.5.2 chunks 11 to 13, 17,
20, 24 and 29; v0.6 chunk 5): `boxes`, `books`, `site`, `disks`, `boxlife`,
`traffic`, `workloads`, `durability`, `market`, `monitoring` and `figures`
(§2); no subsystem
is left in `sim`, whose types are the coordinator's (the events, the
objectives, the availability, the adapters, the joins). Those eleven are
**extracted**: a
named field of `Game`, pointer receivers only, no pointer to the game,
reaching another subsystem only through what it is handed. Two embedded
structs of `Game` (`internal/sim/subsystems.go`) group subsystems' fields:
`durabilityState` holds the disks (`disk`), durability's front
(`front`) and `boxlife` (§3.1, §3.3; D605, D608), each a package's
type with its code in its package; the flow's working values are
`traffic`'s, its `Traffic` a field of the embedded `flowPlan` with the
`workloads` and the `figures` (§3.6), which the others reach through its
handles. A third,
`stateEncoding` (`state.go`), holds the encoder and the optional sections the
game has. `Game` declares 56 methods and 25 fields, over both limits (§8) by
the owner's temporary lease until v0.8 (spec D647, D650): no new declared
method, and within the limits before v0.8 closes.

**The views** (chunk 26, spec D612, D630, D638, D643). Each package that
holds state the coordinator reads has one type `View`, a value with no
exported field and no method that changes anything: `boxes`, `books`,
`boxlife`, `disks`, `monitoring` (`view.go`), `durability`
(`durability_view.go`, `reads.go`), `market` (`market_views.go`) and `site`
(`view.go`); `traffic` and `workloads` have none, no read of the game
answering from either alone. `Game` embeds them through one struct,
`packageViews` (`views.go`, itself in `gameReads`), under unexported aliases,
so a package's reads are `Game`'s without a forward and callers outside
`sim` read as before; they are bound once, at build, and hold pointers into
the game; the coordinator's own types' reads are among them. The site's
and the market's views embed one read-only value view per inner type with
reads, so those reads are promoted too. `views_test.go` fails on a name two
views or two join types promote, or that a join type or a shallower
declaration hides, but for `Segments` and `Offers`, where `playerReads`'
reads hide the market view's getters. A view
gives no pointer to, and no slice or map of, its package's state: a slice is
cloned, an anniversary segment's groups are a value, a journey's path is read
step by step. The ownership check holds every type named `View` or ending in
`View`, and those the table's `view` record names (the two join types and
the three reads types), to it (`tools/quality/ownership/views.go`): no
write, down every call in its package, and no state handed out; a call
through an interface or a function value, and a value stored into an element
or a field of a local, are its stated limits. Three reads pass by those
limits with a map or a slice of the game's own inside the value they return,
which callers only read: `ObjectiveTerms` (each objective's `Params`),
`Offers` (each effect's `Params`) and the offers' `Terms` (the event's
effects). A read that needs more than its
package (`Reading`, `Value`, `InPlayerView`, `OmniscientValue` and
`TicketTerms`, which take the tick;
`Offers`, which adds the effects' words; the site's joins) is on a join type.

### 3.1 The boxes: `boxes.Fleet` (`sim/boxes`), and their life: `boxlife` (`sim/boxlife`)

`boxes.Fleet` owns the boxes, their lookup by id, the sizes, the sensors,
the boxes' minute sums (`minutes.go`), which it hands out by value alone:
`figures` feeds them by one command, `AddTick` (§3.6). Needs no other
subsystem; handed the catalogue's sizes and the components registry at
`Build`, the metering order per call. A box's state is assigned by one
method, `SetState` (the state and a new generation), whose only caller is
`boxlife`; loading a
save sets it in `Decode`, and `StateCode` with its inverse `DecodeState`
is the one number of a state each way. Beside it, `Await` (the pending
completion), `EmptyQueue`, `Bill`, `RunBilled`, `Completion` and `Due`
serve `boxlife`'s commands; the reads (`Count`, `ID`, `State`, `Size`,
`Pending`, `Profile`, `BoxSpec`, `Stores`, ...) serve everyone; the
ones the tick makes for every box (`BoxSpec`, `CurrentSize`, the size a
box runs at, and `Readings`) are read in place, never written through. The
`Force…` methods of `force.go` are the tests' seam (§2). State: section 3,
the boxes' part of 5.

`boxlife` (`sim/boxlife`, v0.5.2 MS §6.2) decides each box's state: one command per row
of the box-state table, each with its guard (a panic) and a new
generation and a move of its revision (`Rev`, which also moves on a
recovery record's change and the region outage's start, end and load,
for the flow's marks, §3.6): `Change` (command or fault, from any state but restoring;
ends a boot, empties the queues), `Complete` (from down for an
auto-recovery, restarting or resizing, when due; ends a boot, keeps the
queues, else `Change` to down when the box cannot run), `StartRecovery`
(from any state but restoring; empties the queues), `EndRecovery` (from
restoring to down or the state before; empties the queues, down when up
and unable to run), `EndDataRestore` (from restoring to up; neither
empties the queues nor checks the box can run). It answers `Runs`,
`Serves`, `FlowServes`, `ReachedByCallers`, `RegionBlocks`, `HasPower`,
`Encrypted` and `Restoring` (with `Rev`, which the marks read), and
`PlayerReaches`, the site hardware's `Reacher`
(§3.2). It receives the site hardware's facts about a box (§3.2):
`Settle` (its equipment changed: a restoring box returned as "a restoring
box changed" for durability; down when it cannot run; booting when it was
down for want of a power supply, returning "the swap booted the box" when
the player's swap did it), `PowerBack` (booting, unless up, restoring or
encrypted) and `ReinstallEnded` (booting when down and able to run, and
telling the site hardware when the boot ends, `AwaitBoot`). It owns the
recovery records (`recoveryState`:
encryption, the image restore or reinstall in progress, the state before)
and the cloud region's outage, taken from durability, and writes them as
its two parts of the `durability` section. Handed at build and held, it
calls downward only: `*boxes.Fleet`, `*site.Hardware` (`EndBoot`,
`AwaitBoot`, `Runs`, `Reached`, `PlayerReaches`, `Place`, `SiteBox`, the
power), `*disks.Disks` (`DropIO`); and `clock.Seconds`. Loading its records, it is handed the coordinator's
`hasImage` as a function, for that call only. Its field sits in the
embedded `durabilityState` struct (`subsystems.go`), so `Game` keeps its 25
fields (D605). It is marked done in
the ownership table (`tools/quality/ownership/owners.txt`), with
`boxlife.go` and `force.go` its files: the coordinator reaches its
records through its methods only. Its kinds (`RecoveryKind` and its
constants, `Settled`) live in the package; the test seam
(`ForceRegionUntil`, `ForceEncrypted`, `ForceReinstall`) is in
`force.go`. The coordinator keeps what crosses further: the notices, the
restore's abort, and `changeBox`, a thin delegation to it.

### 3.2 The site hardware: the front `site.Hardware` and its inner types (`sim/site`)

A package of its own (chunk 12), split into types by cut 5 (chunk 23).
The **front**, `Hardware` (`front.go`), owns the inner types and nothing
the types own; it holds the facts and the table of instants and replans.
The inner types, each holding its own fields and its own reads, commands,
instants, saved part and force methods, are:

- `Shop` (`shop.go`): the scenario's models and the shop's price, lead
  time, mark and reason now (`ChangeModel`, `UnlockModels`);
- `Parts` (`parts.go`, `parts_codec.go`): the part list, each part's
  model, generation, failure and fee, and each box's power supplies and
  disks; `Arrays` (`arrays.go`): the site boxes' arrays, their level,
  members in sync, loss and capacity, and the replacement of a disk
  (`Arrays.ReplacePart`); `Inventory`
  (`inventory.go`), which holds no state: what the part list says by kind,
  model and place;
- `Power` (`power.go`): the sites' power and network state, where each
  box stands (`Place`), and what runs;
- `Reach` (`reach.go`): what the network gear lets through, each box's
  reach flag and the reach's revision;
- `Work` (`rebuild.go`): the player's rebuilds and reinstalls on an array
  and the boot that follows, and an array's state and rates, which read
  the work in progress (`ArrayState`, `ArrayRates`);
- `Orders` (`orders.go`): the shelves, the orders in transit, the lines
  subscribed and the player's swaps and installs of spares;
- `Tickets` (`tickets.go`): the suppliers and the repair tickets;
- `Player` (`location.go`): the player's place, their trip and the
  actions waiting for its arrival;
- `Known` (`known.go`): what the player can know of the hardware, its
  projection and `hardware_rev`;
- `View` (`view.go`), which holds no state: the one read type, embedding one
  read-only value view per inner type with reads (`ShopView`, `PartsView`,
  `InventoryView`, `ArraysView`, `PowerView`, `ReachView`, `WorkView`,
  `OrdersView`, `TicketsView`, `PlayerView`, `KnownView`), each holding its
  type unexported.

The front gives each inner type (`Shop()`, `Parts()`, …, `View()`); what
lies above commands through the inner type that owns the state (spec D631),
and reads through it or the view; the read-only callers
(`player_reads.go`, `result_reads.go`, `observables.go`,
`durability_view.go`) read through the view.
The package holds the facts' vocabulary (`facts.go`: `Fact`, `FactKind` and
its seven kinds, `NoticeFact`; `ThenAction` in `location.go`); the joins that read it
together with the boxes, the segments, the actions or the notices stay in
`sim` (the reads in `player_reads.go`, the commands in `site_joins.go` and
`site_joins_view.go`), and
the hardware section is `sim`'s `hardwareSection`, calling the front's
`Encode` and `Decode`, each inner type writing and reading its own part.
For the tests only, `Forces` (`force.go`) gives the types that have
`Force…` methods, the D611 seam, held by `TestNoGameCodeCallsAForce`. The
front exports the `Instant` the queue ranks (`Due`, `Apply`), and `Reacher`.

An inner type reads a sibling through a concrete pointer handed when the
game is built and changes a sibling's state only through the sibling's own
methods (spec D628); none points back at a type that points at it. The
direction is: `Shop`; `Parts` (reads `Shop`); `Arrays` and `Inventory`
(read `Parts`, `Shop`); `Power` (`Parts`, `Arrays`, `Inventory`); `Player`
(`Parts`, `Power`); `Reach` (`Inventory`, `Power`, `Player`); `Work`
(`Parts`, `Arrays`); `Tickets` (`Parts`, `Arrays`, `Inventory`, `Power`,
`Shop`); `Orders` (`Shop`, `Parts`, `Arrays`, `Inventory`, `Power`,
`Player`, `Tickets`); `Known` (`Parts`, `Power`, `Player`, `Reach`,
`Work`, `Orders`, `Tickets`). Where a command crosses a knot, the front
runs it: `FailPart` fails the part, then turns its site off when the part
is a UPS failing on battery, then records the data lost when its array
is lost.

Owns, through the inner types, the hardware state (parts, arrays, power,
the shop, reach, the player's place and trip, spares, orders, lines,
suppliers, tickets, the known-state projection), and itself its next
instant. Handed at build, read only, to the types that read them: the
scenario's hardware block and boxes, the seed, the clock, `*boxes.Fleet`,
the part kinds' and actions' registries, the segments' ids (which a part
installed in play does not take, `NewPartID`); `*books.Books` for trips
and purchases, per call (`AddCash`, `Ledger`). Its instant kinds are a
table, `hardwareKinds` (`due`, `apply`, `next`), each row calling the inner
type that owns the kind. State: the `hardware` section.

It calls nothing above it (v0.5.2 MS §6.1). A command changes the
equipment and records **facts** (`facts.go`), in the order they happened,
in one slice it keeps and reuses (`facts`; a quiet tick records none and
allocates nothing): a box's equipment changed (with whether it was down
for want of a power supply and whether the player's swap made the
change), power back for a box, an array's data lost, a reinstall ended, a
notice, the player arrived with the actions waiting, a part failure to
record for the validator. The coordinator takes them (`Facts`) and, once
handed on, drops them (`Forget`); then the site **replans** (`Replan`:
the reach flags, then the next instant); where it sets the reach flags
its reach's revision moves (`Reach().Rev`), which the flow's marks
compare before the next run (§3.6).
The coordinator's table is in `sim`'s `facts.go`: `routes` by the site's
fact kinds and `returns` by what `Boxlife.Settle` returns (its own type,
`boxlife.Settled`: "a restoring box changed" for durability, "the swap booted the
box" for the site; spec D610). A receiver's nested command calls
`afterSite` in the middle of its loop; that is safe only because the
arrival fact is the last one the player's arrival (`Player.apply`) records, an order the move
keeps. What its former ports answered: whether a box runs or is encrypted,
decided by `boxlife` as it receives the fact; the player's own action
(`OwnAction`) and a new part's id (`NewPartID`), inside it; a console's
answer, checked by `Hardware.RebuildArray` itself (`ConsoleAnswers`,
handed the `Reacher`), which returns its own reason, and by
`Hardware.Answers`, what the player's restart asks of a box; the player's reach, by its one-method interface
`Reacher`, which `boxlife` answers, handed per call to `MarkUnseen` and
`KeepKnown`, asked once a minute.

### 3.3 Durability: `durability.Front` (`sim/durability`)

The disks are `disks.Disks` (`sim/disks`, v0.5.2 MS §5.2), held in the
`durabilityState` embedded struct, that owns each box's disk state (data sizes
with the KB written in the minute, I/O queue backlogs, the stored total
per box, object storage's GB-days of the month) and saves its two parts,
`io_backlog` and `data`. It holds no index into the flow's input. Every
write goes through a command: `KeepIO`
and `DropIO`, `AddWritten` (the KB one writing class of the tick's flow
wrote at a box, which `traffic` hands it class by class in the input's
order), `GrowData`, `CloseStorageDay`, and `SetDataGB` (a restored
copy's size); the rest is answers (`UsedGB`, `CapacityGB`, `Full`,
`IoRates`, `Gauge`, `DataIndex`, `DataGB`, and so on), `Input` among
them: a box's disk figures set in a flow box its caller builds, never the
flow's input itself. The
two saved parts are free functions of the package (`EncodeIO`,
`DecodeIO`, `EncodeData`, `DecodeData`, `AnyData`, `codec.go`), the
sections' wrappers staying in `sim`'s
`disk.go`; the gauge is given as a percent and a flag, `sim` making the
`Value`; the test seam is `force.go`. It is handed `*boxes.Fleet` and
`*site.Hardware` at build and calls them downward only (the site's array
through `Work().ArrayRates` and `Arrays().ArrayCapacityGB`); nothing below
calls it.
The stored totals are recomputed by the disks from their holders
(`holder.go`): `disks.Holder` is an interface the disks define, one
method, `Hold`, through which a holder adds what it keeps on each box
into a `disks.Stored`; `disks.AskHolders`, a free function (no method on
`Disks`), clears every total and asks the holders in the order given,
which fixes each sum to the last digit (v0.5.2 MS §7.4). Whichever
holder changes asks them (`holders.ask`, `holders.go`, a struct of the
front's holding the disks and the four holders as interface values set
once at build, so no allocation per ask), in the fixed order copies,
transfers, tests, logs; the copies, the transfers and the shipping are
holders themselves (`copies.Hold`, `transfers.Hold`, `shipping.Hold`,
the last reading the policies' settings and the estimates' source box),
and so are the restores for the restore tests (`restores.Hold`: a running
test's copy and log on its box). The disks import nothing of durability.
The data's losses and whether their RPO and RTO failed are durability's
(`dataLoss`, one per data in the front's `records.loss`, written by the
losses, `losses.go`). The
ownership table marks `disks` done, with the package's files.

Durability owns the backups' records (`records`, `front.go`, embedded
in the front),
nine types' side by side (v0.5.2 MS §8), each an owner of the ownership
table, which holds them apart inside the package (v0.5.2 chunk 20 moved
them to `sim/durability`, each marked done with its files). Six were split
(chunks 18, 19a), each its logic's type, its records' types and the files of its
functions, its records' fields touched by nobody else. Each of the six
is a struct of the front's (`Front`, `front.go`, held in the
embedded `durabilityState` struct beside the disks and `boxlife`), bound once
at build (`Front.Build`, each type's own `bind`) to a pointer to its
records in the front's `records`, the records of the others it reads, the types it calls
down to, and concrete pointers to the lower things it reads (`Lower`, which `sim`
fills:
the clock and tick, the scenario and registry, `disks.Disks`,
`boxes.Fleet`, `site.Hardware`, `books.Books`, `traffic.Traffic` and its
transfers group, `boxlife.Boxlife`, the outbox), never the game: the
**policies** (`policies`, over `policyList`, a list of `policyState`
with its `runReport`s; `policies.go`: the settings, the schedule, the
run reports, `set_policy` applied and `backup`'s checks; it calls down
to the transfers, the shipping and the media when a change stops a run),
the **copies** (`copies`, over `copyList`, a list of `copyState`;
`copies.go`: the copies kept, their retention, lock and test outcome, a
run's chain, a removable disk's copy through the media's choice), the
**estimates** (`estimates`, no records, reading the policies' and
copies'; its results `Estimate` and `TargetEstimate`; `estimate.go`: the
sizes and durations of a run and a restore, the source and target boxes
and their rates), the **transfers** (`transfers`, over `transferList`, a
list of `transfer`, and `transferBook`, the sequence number, the free
egress used, the trees in the flow's plan, the relayout flag and the
tick's line crossings; `transfers.go`, `transfer_trees.go`,
`transfer_codec.go`), the **media** (`media`, over `mediumList`, a list
of `medium`; `media.go`, `couriers.go`: the removable disks, their
rotation and the couriers) and the **shipping** (`shipping`, over
`shipList`, a list of `shipState` with its `logDay`s; `continuous.go`: a
continuous policy's log, waiting and shipped, and what ransomware and the
region's outage do to it; it starts its standing transfer through the
transfers). The calls among them run one way: the policies call the
transfers, the shipping, the media and the copies' records; the copies
call the media and the estimates; the shipping calls the transfers and
the estimates; the transfers ask the media (which disk takes a copy) and
the estimates, read-only, and nothing above them. A run's leg that ends
or fails is not handed on by the transfers: they return it as a
`legOutcome` (moved whole, failed, or the run ended past its last
target), and the front's `handOn` hands it on in today's order: a leg
moved whole to the copies (`copies.make`), then to the transfers' next
leg or, when no disk takes the copy, the leg failed; a failed leg to the
transfers' `legFailed` (the next target from the first, or the run
ended); an ended run to the media (`carryRun`), then the policies
(`endRun`, its report). What the transfers ask of what they do not hold
goes through an interface they declare (`transferAsks`): a restore leg's
asked rate and read class (the restores'), a standing transfer's asked
rate (the shipping's), and whether a broken backup is on what a policy
protects (the losses'); the front's `frontAsks` answers it, each ask by
the type's own method. What a standing transfer shipped the transfers do
not hand on: after `transfers.move`, the front's `move` reads it back
(`transfers.shippedKB`), in the visiting order, and hands it to the
shipping (`shipping.ship`, with whether a broken backup is on the
policy's data), then `shipping.shipped`.
The saved transfers' checks
against their source's records run where the decoder holds both
(`Front.checkTransferSource`, `parts.go`, handed to `transfers.decode`: a
run's by `checkPolicyTransfer` over the policies' records, a restore's
by `checkRestoreTransfer` through the restores' reads). The nine reads `view`,
`session`, `avail` and `validate` make of the six (`RunReports`,
`Policies`, `CheckPolicyAction`, `CheckBackup`, `Copies`, `Estimate`,
`Runs`, `Disks`, `Window`) are the package's `View`'s (`reads.go`), which
`Game` embeds. The others reach a record through its read
methods (`Policy()`, `Set()`, `GB()`, and so on, declared in its owner's
file) and change it through its owner's commands (`copyList.retain`,
`copyList.setTest`, `transfer.setWaiting`, `transferBook.number`, and so
on). The ownership check refuses, in a split or done owner's files, any
declaration that names or reaches the coordinator's types (`Game`,
`entryGame`, `effectGame`; the table's `coordinator` record, spec D622).
The **restore choices** (`restoreChoices`, no records, reading the
policies', copies', logs', removable disks' and losses' records;
`restore_choices.go`: a restore's request read and checked
(`restoreReq`), the copy it names found, the restore planned from it or
refused, the removable disk holding a copy) and the **restores**
(`restores`, over the restores in progress and their outcomes,
`[]restoreState` and `[]restoreOutcome`; `restore.go`: a restore from its
start to its outcome, its phases, legs, way and asked rate, the restore
tests a policy is due, its part of the section) are types of the front
too (chunk 19b), bound by `Front.Build` the same way, never handed the
game. A restore's record (`restoreState`, `restore_state.go`, at most 20
fields) holds its phase state (`restoreStage`: the phase, the start's end
tick, whether the copy is paused), its leg state (`restoreLegs`: the GB
the copy and the log legs move) and its way state (`restoreWay`: the
log's target, whether a dump's, the carried removable disk), each with
its logic on its own receiver and no pointer outside durability's types;
the restores read the site, the boxes and the disks and hand each the
values it needs, and the restores' encoder and decoder write them field
by field in the order the record had (chunk 28). The restores call the choices, the transfers, the estimates and
the media; the choices call the shipping (a window), the estimates and
the media (a disk's trip), never the restores: whether a restore runs on
the box a request restores into is handed to the choices' `refusal` and
`plan` as a flag (`busy`). Planning a restore's time and way
(`restoreChoices.expectedEnd`, `nominalMBs`) receives a description of
the restore (`restorePlan`, copied out of its record by
`restoreState.describe`, with what its current phase's transfer still
moves), never the running record (`specification_sim_restore_description`).
What the restores and the choices ask of what they do not hold goes
through one interface the restores declare (`restoreAsks`): the
recovery's reads (`hasImage`, `downForRecovery`, `needsSwap`,
`reinstallView`), a site box's console (`ConsoleAnswers`), and the writes
`actionFailed`, `beginReinstall`, `enterRestoring`, `leaveRestoring`,
`bootAfterRecovery` (the recovery's and the site's) and `cover`,
`uncover`, `coverLosses`, `revealBroken` (the losses'); the front's
`frontAsks` answers it: the recovery's asks by the recovery, the losses'
by the losses, handed a description of the restore (`lossCover`, copied
out of its record by `restoreState.lossCover`: its data, its copy's
point, whether it is partial, none for a test or an image restore), never
the record; the two site joins through `SiteAsks`, an interface the front
declares (`ConsoleAnswers`, `ActionFailed`), answered by the coordinator's `durabilitySite`
(`site_joins.go`), which holds the game and no durability rule.
The site's other reads (`SiteBox`, `OwnWorkInProgress`,
`ArrayLost`, `RemakeArray`), the disks' (`CapacityGB`, `UsedGB`,
`StoredOn`) and the notices (the outbox) are reached through `lower`'s
concrete pointers. The five reads of the restores and the
choices (`RestoreOutcomes`, `RestoreRunning`, `HoldsData`, `Restores`,
`CheckRestore`) are the view's too. The
**losses** (`losses`, over each data's loss records, the broken backups'
states and the shocks waiting for the customers' minute; `losses.go`: a
loss recorded, covered, settled and judged by the data's tier, the
broken backups, the losses' part of the section) and the **recovery**
(`recovery`, no records, boxlife holding them; `recovery.go`: the restore
button's image restore and reinstall, and what fails them, the restores'
owner's) are types of the front too (chunk 19c). The restore choices'
request (`restoreReq`) and the restore's description (`restorePlan`)
cross the choices and the restores with exported fields; the restores
make a restore's record (`restores.plan`) from what the choices find,
size and refuse. The losses, the restore choices and the restores were
split at chunks 19b and 19c, and all nine are done (chunk 20). The **front** (`Front`, `front.go`) holds the records, the
nine types, the recovery, the view, the holders, its asks and `lower`,
and no game; it runs the run phase's durability in today's order
(`Front.Phase`): the region's outage ended and the due losses settled
every tick, then its has-work test (`hasWork`), the month's charge, the
transfers moved whole handed on, the couriers, the restores
(`restores.phase`), the reinstalls (`recovery.phase`), the runs due, the
tests (`restores.tests`) and the ways (`settleWays`). The knot is held
there: a restore covers, uncovers and settles the losses through its asks
as it starts and ends, and a loss event aborts a restore through the
recovery (`recovery.failInto`). The front hands a re-save on
(`Front.Resave`: the policies apply it, then the losses end the revealed
broken backups) and runs durability's two routines, ransomware and the
region's outage (`Front.Ransomware`, `Front.RegionOutage`, the outage's
state changed through `boxlife`); the registry's port (`entryGame`'s
`Ransomware`, `RegionOutage`, `DeleteData`, `BreakBackup`, `ports.go`)
only calls them, through the front's exported calls (`coordinator.go`). The **view** (`View`, `durability_view.go`, `reads.go`) is
a type with no state of its own, holding the front, whose exported
methods are the reads `Game` promotes and the coordinator calls (`ViewOf`). The front's
and the view's files (`front.go`, `coordinator.go`, `reads.go`,
`parts.go`, `presence.go`, `names.go`, `holders.go`,
`durability_view.go`, `front_seam.go`) are the package's, listed by no owner: they hold no
game and reach the types through their methods. The tests reach the
types through the front's one test method, `Front.Seam()`, which returns
the seam (`Seam`, `front_seam.go`, holding the front and nothing else):
the ten types' accessors, the transfers', restores' and losses' own seams
among them, and the two forces (`ForceStartRun`, `ForceHoldersAsk`), so
the front declares no accessor or force (chunk 28). What stays in `sim` of
durability is `Game`'s one field, the section's registration
(`durabilitySection`, `durability.go`: what makes it present and its
calls of `Front.EncodeParts` and `DecodeParts`, the parts and their byte
order being the package's, `parts.go`), the coordinator's answer to the
front's asks (`durabilitySite`, `site_joins.go`), the aliases
(`durability_aliases.go`) and the embedded view; the disks' reads the
tests make (`usedGB`, `capacityGB`, `ioRates`) are in `export_test.go`,
`HasDurability` in `player_reads.go`. The front, the losses and the restores
call the six through their methods; the front, the losses and the
recovery call the restores' (`restores.phase`, `tests`, `way`, `start`,
`abort`, `at`) and the choices' (`copyDisk`, `fullCopy`). The restores,
the recovery and the losses are in their own files.
Durability describes each transfer to the flow's plan as one-step trees in
`traffic`'s transfers group (`transfer_trees.go`): its read class at the
source and its write class at the target, each once, when the transfer
enters the visiting order (`transfers.insert`, from a run's leg, a
restore's leg and a continuous policy's shipping) and when the
`durability` section has been read, after its last part (`transfers.trees`, the trees
inserted after those of the transfers before it, so the group is the
visiting order, spec D606); it keeps the handles beside the transfers
(`transferBook.flows`, one per transfer in the same order, with the
rate asked and moved), asks each tree its rate (`Ask`), reads what was
admitted (`Result`) and removes the trees, once, when the transfer ends
(`transfers.end`). The trees are never marked: a transfer settles its way
itself (`wayFails`). A transfer's start or end sets the transfers'
relayout flag, which only the transfers name: the layout step reads and
clears it through `takeRelayout`, beside `NeedsLayout` (a transfer
without a tree sets it too), the layout clears it the same way, and the
durability phase's has-work test reads it through `layoutPending`. The boxes'
recovery records and the region's outage are `boxlife`'s (§3.1), which
durability's restores, recovery and losses call at the same points as
before (a restore's start and end, a recovery's failure, ransomware, a
region outage). The hardware does not call durability or `boxlife`:
what it has to say it records as facts, which the coordinator hands to
them (§3.2); durability calls the hardware (`RemakeArray` when a
reinstall or an image restore ends, and its reads of parts, arrays and
reach), tells `traffic` each data's lost share on its box whenever its
losses change (`tellLost`: a loss started or dropped for the cap, the
losses a restore gave back, a save's), and `boxlife` calls the hardware
(`EndBoot`, `AwaitBoot`, `Runs`), downward. Durability reads the
hardware through `Lower`'s pointer and reaches the flow only through its
trees' handles: no slots exist. Of the 22 ports D572 counted against
un-embedding it, none remains a call back into the game: the lower
things are `Lower`'s concrete pointers, the two site joins `SiteAsks`
(above), and the entry points the coordinator calls are the front's
exported methods (v0.5.2 chunks 19, 20; D572, D577, D623).
State: the `io_backlog`, `data` and `durability` sections; the
`durability` section is a list of parts (§6).

### 3.4 The market: `market.Market` (`sim/market`) and its types: signals, segments, accounts, pushes, offers

The market is five types and a front in the package `sim/market` (spec
D622, D637): `signals`, `segments`, `accounts`, `pushes` and `offers`, each a
done owner in the ownership table. Inside the market a type reads and commands a sibling through
a concrete pointer handed at build and changes another type's state only
through that type's methods (spec D628); `segments` holds no pointer to any
market type; a pair that would point at each other goes through the front.

- `signals` (`signals.go`) owns each delayed_signals segment's delay lines
  (by segment index), the company's mentions (`social`) and the support
  tickets, social spike and refund notices. It reads the segments (a pointer,
  read only), damages the reputation on a spike, and books the refunds
  (`*books.Books`). State: the `signals` section.
- `segments` (`segments.go`, `segments_minute.go`, `segments_codec.go`) owns
  the segments (`segment`, its `journey`s and their minute integrals), the
  company's reputation, the minute's satisfaction, churn and acquisition of a
  segment, the minute's demands of the journeys (handed `*traffic.Traffic`),
  the minute integrals, the bills (monthly and anniversary), the
  customers_lost and customers_won notices. State: section 4, the segments'
  part of 5, the optional sections `segments_active`, `segments_memories`,
  `reputation`, `anniversary`, the segments' parts of `gates` (the blocked
  requests) and of the outputs (the last minute).
- `accounts` (`accounts.go`, `accounts_step.go`, `accounts_codec.go`) owns
  each contract segment's accounts (`contract`, `account`), the renewals
  decided in the tick, the tick the contract step is next due at, the terms,
  invoices (into `*books.Books`), receivables and the account notices. It reads the
  segments and hands each its figures (customers, users, MRR). State: the
  `contract_accounts` section; the `contract_invoices` section is the books'
  list, checked here.
- `pushes` (`push.go`, `push_codec.go`, `push_objective.go`) owns the running
  marketing pushes in start order (`push`), the prospects not won of the
  pushes the objectives name, the pushes' visitors, minute integrals,
  conversion, announcements (event-class queue entries derived from the events:
  it keeps the indexes, in file order, of the events announced ahead and not
  conditional, taken at the hand-over, derived and never encoded, and reads
  those and every event added since, live, so a tick with none reads no event)
  and notices. It reads the segments, and the offers that started some
  (the push an accepted offer's start_push starts), through pointers; a
  customers_won from a push goes through the segments' methods. State: the
  `marketing_pushes` and `push_prospects_lost` sections and the running count
  the `gates` and `back_edges` sections write.
- `offers` (`offers.go`, `offers_codec.go`) owns the offer list (`offer`):
  opening, answering and lapsing, the offers' notices, their ids and terms, the
  delayed pushes accepted offers start (queue entries), and the offers'
  save and its checks. It reads the segments (an effect's segment id). An
  accepted offer's effects are the coordinator's (`effects.go`); the
  coordinator answers (`market_calls.go`). State: the `offers` section.
- the type `Market` (`market.go`, `market_front.go`, `market_views.go`,
  `market_save.go`, in `sim/market`) is the front: it holds the five in unexported fields
  (`sig`, `segs`, `acc`, `psh`, `ofr`; the coordinator reaches none of
  them, and none of their methods: spec D636), hands each its ports once at
  build (`Open`, `HandEvents`: the scenario and registry set read only, a
  copy of the clock, `*books.Books`, the notice outbox, the validator's
  reads, the events read only, never grown) and the pointers it reads, and
  writes the minute's order once (`SegmentsMinute`): the reputation recovers,
  then each active segment in scenario order lives its whole minute through
  the stage table (satisfaction, signals, churn, acquisition, conversion of
  a push's visitors; free functions on the front, not methods), so what one
  segment's stage does to the reputation reaches the later segments the same
  minute. It also holds the checks that read several types: after every
  section is read, the segments' active flags and the accounts the accepted
  offers brought. The signals, the accounts and the pushes read the
  segments, the pushes read the offers (the offers read no push), and the
  accounts hand the segments their figures, through pointers handed at
  build; the segments hold no pointer to any of them. What the coordinator
  asks of the market goes through three kinds of entry, 27 methods of the
  front in all:
  - the commands, in the tick's order: `Ask` (the pushes' arrivals, then the
    segments' demands), `AddMinute` (the pushes', then the segments'
    integrals: disjoint state, the traffic's results read only),
    `RecordMinute` and `ResetMinute` (the conditionals read the minute's
    integrals between them), `ContractStep`, `Announce`, `LapseOffers`,
    `SettleAnniversary` (the anniversary groups' bills, the groups settled),
    `StartPush`, `EndPushes` (a push's copies in the flow's plan, in the
    group handed), `ReceiveOffer`, `AnswerOffer`, `OfferAccepted`,
    `AddAccount`, `ActivateSegment`, `BeginTick`, `SegmentsMinute`, and the
    build's `Open`, `HandEvents`, `BuildSegments`, `AddTrees`,
    `PlanContract`, `BuildInvoices`, `BuildLost`, `CheckBroughtSegments`;
  - the reads, through one read-only value view per inner type, which
    `market.View` embeds and gives (`Signals()`, `Segments()`, `Accounts()`,
    `Pushes()`, `Offers()`; `ViewOf`, `market_views.go`; the front has no
    getter): a view hides its pointer, and `SegmentsView.Seg(i)` gives a
    `SegView`, and a `SegView` a `JourneyView`, values of the same kind.
    `SegView.Groups()` is a copy of an anniversary segment's groups
    (`HasGroups()` says whether it has any), put by value in
    `ledger.ComingGroups`, and `JourneyView.Step(i)` reads its path one step
    at a time. A view is its type's owner's in the ownership table;
  - one save-parts entry, `Save()` (`SaveParts`, `market_save.go`): the pair
    of an encoder and a decoder of each of the market's parts, which the
    coordinator lists in the save's section order (`market_sections.go`),
    the market's parts of `gates` and `back_edges` (the running pushes'
    count, the blocked requests) among them. The accounts' decoding is
    handed `AddedAccountOf`, keyed by a segment's id (spec D628).
- The market's exported reads are promoted from `market.View`, but `Offers`,
  which adds each offer's effects in words (`effectInfos`, the effects
  registry's text; `player_reads.go`); the coordinator's save wiring of its sections is
  `market_sections.go`; the layout of the flow's trees (the segments') is the
  coordinator's, in `flow_layout.go`, a push's copies the pushes' own
  (`pushes.addTrees`); a push's start and end and an offer's answer, which
  touch the game, are the coordinator's, in `market_calls.go`. Per call:
  the tick, `*traffic.Traffic` (`pushes.arrivals` asks each push's copies
  their arrivals, `addMinute` reads their results, through the handles),
  durability's shocks per segment, the boxes' lookup. A segment's journey and
  a push hold their trees' handles (`journey.tree`, `push.trees`). State:
  section 4, the segments' part of 5, nine optional sections
  (`segments_active` to `anniversary`), and its parts of `gates` (the
  running pushes' count and the blocked requests) and of `back_edges` (the
  count).
- The tests' handles on the inner types are one entry, `market.SeamOf(*Market)`
  (`market_seam.go`, on the model of `site.ForcesOf`; no non-test file calls
  it, `TestNoGameCodeCallsAForce`): `MarketSeam`, whose handles return
  values and whose `Force…` methods are the only writes a test makes of a
  market state (customers, satisfaction, the social signal, the pipeline
  trace, which rewrites a table every game shares: the tests using it do not
  run in parallel).

### 3.5 The books: `books.Books` (`sim/books`)

Owns the ledger, the next billing and the daily batch's tick, the expense
and payroll lines, the lines offers added, the tick's cash checks, the
receivables. Opened from the scenario and a `ledger.Config`; per call the
coordinator hands it the month's inputs (segments' bills, service fees,
storage bills), the anniversary bills and the paying of an invoice (a
function), and turns the tally it returns into the billing notice.
State: section 6 (handed `*boxes.Fleet`), `daily_batch`, `contract_invoices`.

### 3.6 The flow plan: `traffic` (`sim/traffic`), the `workloads` (`sim/workloads`) and the `figures` (`sim/figures`), in the embedded `flowPlan`

`traffic` (v0.5.2 chunks 14 and 17, MS v0.5.2 §7.2) is a package under
`sim`, holding no pointer to the game, its `Traffic` the field `traffic`
of the embedded struct `flowPlan` (`subsystems.go`), which also holds its
groups and the boxes' metering order (the coordinator's), the `workloads`
and the `figures`. A source describes each of its call trees once
(`traffic.CallTree`: Apdex threshold, timeout, path, whether
its classes give the boxes their own fields, whether its first step
makes no call, an internal workload's) and gets a handle:
`Add(group, tree)` (at the group's end) or `Insert(group, at, tree)` (at
a place of it, the transfers'), `Require(h, of)` (h gated by of's success),
`Remove(h)` (a handle removed twice panics; a removed tree's back-edge
slots are never reused), `SetOn(h, on)` (laid out from the next
layout), `Ask(h, demand)` (straight into the input at
the tree's place, gated through the chain; returns the demand blocked),
`Result(h)` (its output, nil when not laid out), `Classes(h)` (its
classes in the input, read only). `Add` copies the tree's path and marks
each step's back edge on the copy from the layout `traffic` keeps at
`Build` (`Layout.backEdge`): one allocation at build or a push's
start, and no source's slice is written (spec D618). `Add`, `Remove`
and a `SetOn` that changes a tree make the plan stale (`NeedsLayout`).
`traffic` holds, per tree, its
place in the input, its gate's shared success (1 at `Add`) and the
offset of its back-edge values in one array of its own (`vals`), and the
flow's input and outputs, the boxes' order (`order`, from the layout,
`layout.go`), each box's index and where its own fields are read
(`BoxOut`, a pointer into the outputs), the back-edge classes
(`backRef.slot`, an index into `vals`), the gate trees and the writing
classes (`writeRef`, with each box's flag that one is at it), flat lists
laid out with the input. `traffic` alone writes the input: `Run` fills,
in place, each reached box's entry through the concrete pointers it is
handed at `Build` (`*boxes.Fleet`, `*boxlife.Boxlife`, `*disks.Disks`;
no interface, no coordinator adapter): the box's size, spec and backlog
from `boxes`, its resident memory from `BoxReads` (below), whether it
serves from `boxlife`, its disk's figures set by `Disks.Input` in the entry handed for that one call, which keeps no
pointer to it), marks the classes when an input of the
marks moved, feeds the back edges, runs `flow.Run`, keeps the back edges
and the gates' success. A reader that needs a box's input reads a value
(`BoxInput`). After the run it hands back each box's queue and its
disk's queue (`BoxOut`, which the coordinator keeps in `boxes` and
`disks`) and its writes (`Written`, through `Disks.AddWritten` per
writing class, in the input's order). Its saved parts are free functions (`codec.go`: `EncodeSuccesses`, `DecodeSuccesses`, `EncodeBacks`, `DecodeBacks`,
which `sim`'s `gates` and `back_edges` sections call part by part).

**The reads per box** are on a small type of their own, `BoxReads`
(`box_reads.go`, `BoxReadsOf`), held to the view rule, so that `Traffic`
gains no method. `Resident(b)` is the one place a box's resident memory is
worked out, today its base size: the run fills the flow's input from it,
and `figures` asks it for a box that is up and serves nobody. It answers
for every box, one no class reaches included, which has no entry in the
input.

**The marks** (MS v0.5.2 §7.1) are `traffic`'s alone (`marks`, in
`marks.go`): each laid-out tree's classes, a call unreached when its
box is restoring or its caller cannot reach the box, a class's lost
share its box's. They read the site (`*site.Hardware`: `Reach().Rev()`, `Reach().CallReaches`;
nil without callers to check) and the boxes' life (`*boxlife.Boxlife`:
`Rev`, `Restoring`; nil without hardware or backups) through the
concrete pointers handed once at build (`MarkFrom`, the coordinator's
`markFrom`, a function `New` calls after the site's reach, the disks and
durability are built, not inside `traffic.Build`: whether a pointer is
nil depends on all three), and each box's lost share, which durability
tells it (`SetLost`), with no interface or adapter between (spec D620).
`Run` marks only when a
layout made new classes, a lost share moved, or either revision moved
since it last marked; a quiet tick compares two numbers. No other code
writes a class `Classes` returns.

`sim` registers the groups at build in today's order (`buildOrder`):
the segments' journeys (all, active or not; each segment tells
`traffic` its trees are on while it is active, `treesOn`, at build, at
its activation and when the `segments_active` section is read), the
running pushes' copies (added at a push's start and when
the `marketing_pushes` section is read, removed when it ends), the
workloads, the transfers' classes (durability's, §3.3, in its visiting
order). `traffic` holds no list of sources and names no transfer.
`layoutFlow` (the coordinator, `flow_layout.go`) has `traffic` reach and lay
out the groups' trees in group then source order, then index the
classes. It runs at one place in
the tick, the run phase's layout step (`layoutStep`, §4), when the plan
is stale or a transfer started or ended; outside a tick, once when the
game is built and once when a save is loaded, before its outputs are
read. A box's own fields come from the first segment's,
workload's or transfer's tree crossing it, in that group order, never a
push's copy. The readers of a tree's place or result (the observables,
the join types' reads, the transfers) reach it through its
handle. `traffic` reaches the subsystems through the concrete pointers
to `boxes`, `boxlife` and `disks` it is handed at `Build` (the fill and
the writes) and to the site and the boxes' life (the marks). State: its parts of `gates`
(the segments' then the pushes' gate successes) and `back_edges` (the
segments', the pushes', the workloads' values); the `workloads` section
is the `workloads` package's (below); `gatesSection` and `backEdgesSection`
stay in `sim` as the coordinator's list of parts (`gates` is traffic,
market, traffic, market; `back_edges` is traffic, market, traffic,
traffic). Marked done in the ownership table.

`pathStep`, a call tree's step, is `traffic.PathStep` (its fields
exported, `Back` set by traffic); `traffic.CallerBox` is the box a step is
called from, which the marks, the workloads and the
coordinator's site joins call; `traffic.StepCosts` gives a step its costs
beyond CPU, for a journey's and a workload's alike. The layout (`Layout`,
`NewLayout`, `HasCycle`) is in `layout.go`.

**The workloads** (`sim/workloads`, chunk 17) hold the scenario's workloads
and third parties, with their drivers, their call trees' handles, the
minute's sums and the third parties' lost events. Built by `sim` from the
scenario (`Build`, with the boxes' lookup and the segments' ids, from
which the package keeps `segByID`), their trees added to `traffic` as the
workloads group (`AddTrees`). Per tick `Arrivals` asks each driver and
gives `traffic` the demand, reading the segments through `workloads.Segments`
(activity and active customers by index; defined by the package,
implemented by the coordinator's `gameSegments`); `AddMinute` and `Minute`
keep the minute's sums. The observables' reads (`Rate`, `Success`, `Last`)
are registered by `sim` (`workloads_game.go`); the state section and the
saved outputs are the package's free functions (`codec.go`), the section
registered by `sim`. A workload's caller is `traffic.CallerBox`; its back
edges are set by `traffic` through the handle.

**The figures** (`sim/figures`, chunk 5 of v0.6) add each tick to the
minute's sums of the boxes. `Figures` is handed `*boxes.Fleet`,
`*boxlife.Boxlife` and `*traffic.Traffic` once, at `Build`; per call, the
tick and the metering order. It holds the rule that says whether a box is
up for its minute: not under an image restore or a reinstall; else when
the run had it serving, with its busy share and its memory's; else when its
state is up or restoring, idle at its resident memory. It feeds the
fleet's sums (`Fleet.AddTick`), whose section of the save has not moved,
then has the fleet check them. It has no state of its own yet.

### 3.7 Monitoring: `monitoring` (`sim/monitoring`)

`monitoring.Monitoring` owns the observables' list and its lookup, whether a
tick and a minute have run, the alert rules and their outbox, the
conditions' syntax and judgement, and the rules' section of the encoding
(`Encode`, `Decode`). It imports no subsystem: a figure is read through
`monitoring.Source`, one method, `Read(Ref, at) Value`, a `Ref` being the
source's own numbering of its figures (kind, index, position). A source is
not told who reads it. Handed once by `Open`: the one question it asks of
what lies above, whether a segment is active.

It is also the gate (`access.go`): the one place that decides how a figure
reaches the player. Every figure is registered with its grant and its
`monitoring.Access`, one method, `Answer(Ref, at) Answer`; a grant without
an access, or an access without a grant, panics, so the game is not built.
The answers, best first: `Arriving`, `NothingToMeasure`, `Stopped`,
`NoReadingYet`, `NotMonitored`.

- **The player's read**, `Read(i, at) (Value, Answer)`, answers "not
  monitored" without asking for a figure nothing grants or of a segment not
  active; else asks the access, and reads the source on `Arriving` alone: no
  value there is `NothingToMeasure`. An access never gives that one.
- **The game's own figures** (customers, money, tickets, social mentions)
  take the access `Own`, which always arrives and holds no state; one of
  them can be registered with no other, nor `Own` with any other figure.
- **A sensor's figure** takes `sensorAccess` (`monitoring_sources.go`): it
  arrives when the player reaches what the sensor runs on and the source has
  a reading; else the clock says "no reading yet" before the game's first
  minute has ended, "stopped" after.
- **In the player view** (`InPlayerView`) is any figure whose answer is not
  "not monitored": what is listed, what a new rule may watch (`CheckPlayer`)
  and what the history serves. A rule whose figure is not monitored keeps
  its state and is not judged. A save's rules are checked for a figure that
  something grants, of an active segment, monitored or not (`CheckRules`).
- **The omniscient read**, `OmniscientRead(i, at) Value`, reads the source
  alone: for the author, the validator and the scenario's events, whose
  conditions `CheckOmniscient` checks.

Outside `sim`, the reads are `playerReads`' `Reading` (value and answer),
`Value` (the value alone) and `OmniscientValue`. `view`'s `readInt` panics on
a figure that does not arrive; `session.Holds` takes the player's read for a
figure in the player view, the omniscient read for any other. The state's
and the result's account of customers won and lost is not a figure and does
not pass the gate. `internal/session/player_figures_test.go` walks every way
a figure reaches the player, the gate open and closed, against a table of
grants written by hand.

The sources are adapters in `sim` (`monitoring_sources.go`), each over one
subsystem's reads and deciding nothing, because their figures come in the
subsystems' own types: the market (customers, segments, reputation,
signals), the books (cash, unbilled), the boxes (sensor readings, backlog),
the flow's outputs (a box's and a journey's figures of the last tick), the
hardware sensors, the disks (a percent and a flag, `sim` builds the `Value`)
and the workloads. `observables.go` lists them, in the fixed order, with the
source, the grant and the access of each; `monitoring_aliases.go` keeps
`Value`, `Answer`, `ObservableInfo` and the alert and condition types
reachable in `sim`. The alert step, the conditional events and `QueueAlert`
stay on the coordinator; `Observables`, `Lookup`, `Alerts` and `SpeedHolds`
are `monitoring.View`'s. State: section 10, written by `Monitoring.Encode`
from the coordinator's `encode`.

The alert rules are a type of their own, `rules` (`rules.go`), embedded in
`Monitoring`: the rules, their alerts' states and the outbox of changes. It
holds no figure and no pointer back: `Monitoring.Apply` and `Evaluate` hand
it `figures`, the one read it asks for. Which rules hold the speed is its
answer, `SpeedHolds`, on their states alone; `live` takes that list through
the session and keeps only the acknowledgements and deletions accepted
during the tick.

## 4. The tick and the queue

`Game.step` runs tick `t` in layers, each reported to the layer hook
(`Layer`: queue, flow, minute, checks, alerts, day):

1. First: the last tick's cash checks, opened offer and renewals
   forgotten; counting objectives' counts taken; object storage's day.
2. **Queue:** the entries due at `t` applied in queue order, the actions
   cleared, offers lapsed; then the run phase (`runPhase`): durability's
   (`Front.Phase`: the region's outage ended and the losses due settled,
   then, with work, egress at a month's start, transfers finished, each handed on
   by the front as it ends, couriers arrived, restores (`restores.phase`),
   recovery, policy runs, their outcomes handed on the same way, and tests
   (`restores.tests`); then each transfer's way settled (a restore's by
   `restores.way`), a failed leg handed on), the pushes no
   visitor is left of ended, then the tick's one layout (`layoutStep`),
   when a tree was added, removed or switched on or off or a transfer
   started or ended since the last.
3. **Flow:** pushes' and segments' demand, workloads' and transfers'
   arrivals asked of their trees; then `traffic`'s run: the boxes'
   inputs filled, the classes marked when an input of the marks moved
   (§3.6), one `flow.Run`, back edges and gates kept; then each box's
   backlog and I/O queue kept, then, after that loop over the boxes,
   each out-of-memory box restarted (a kill touches only its own box and
   announces nothing), the writes handed to the disks, the transfers
   moved, the minute integrals (`addMinutes`: the market's, the boxes' by
   `figures`, the workloads') and the usage meters advanced. Then the
   hardware's known state followed.
4. **Minute** (a minute's last tick): the segments' minute, copies
   expired, continuous shipping, data growth, sensor readings, unseen
   hardware marked, the minute recorded, workloads, conditional events,
   sums reset.
5. **Checks:** objectives and bankruptcy; a failure ends the game.
6. **Alerts** (while the game runs): the rules evaluated.
7. **Day** (a day's last tick, after the tick): the state hash recorded
   as a checkpoint.

**The queue** (`queue.go`) is derived from the state each tick (`due`),
never stored or encoded. An entry is `{kind, seq, gen}`; its kind gives
its class and rank (`entryKinds`). Classes in order:
**billing** (the contract step; the month's billing or the daily batch),
**completion** (a box's own, `boxlife`'s, then the hardware instants: power, ticket,
delivery, arrival, rebuild, failure), **event** (an announcement and a
firing at rank 0, then an offer's push), **action** (player and alert
actions, in queueing order). Entries sort by class, rank, sequence,
generation, then kind. Tick 0's non-action entries run when the game is
built (`opening`).

**A command of the site hardware** (a hardware instant, an entry's
hardware surface, a hardware action) is followed by the coordinator's
`afterSite` (`facts.go`): it takes the facts the command recorded, in
order, and hands each to its receiver by the fixed table `routes`, the
row chosen by `routeFact` from the fact alone (no access to the game or
any subsystem's state): a box's change, power back and a reinstall's end
to `boxlife`; an array's data lost to durability (`Front.ArrayLost`); a
notice to the outbox; the player's arrival to the coordinator, which
applies the waiting actions one by one, each through the player's entry
for its kind; a failure to record to the validator's reads
(`recordFailure`). What a receiver returns is a fact for the same table:
"a restoring box changed" to durability (`Front.SettleRecovery`), "the swap
booted the box" to the site hardware (`Work.MarkPlayerBoot`). **The hand-on
rule:** everything a receiver returns is handed on, in order, before the
next fact is taken (an array lost while its box restores: the restore
failed, then data lost). A receiver may run a command of its own (an
action on arrival); its facts are handed on first. Then the site
replans once, its reach's revision moving where it set the reach flags;
the next run's marks see it.

## 5. Actions: the route

A player action goes from `client` or the UI through `httpapi` and
`live` to `session.Act`, checked against the listing (`avail`), then
`Game.Queue`. `registry.RouteOf` decides once what it acts on, from its
capabilities, in the precedence offer, policy, hardware, box
(`registry/route.go`); `avail`, the scenario's checks and `sim` read that
route. `sim.queuedAction` is a tagged union on it plus `routeAlert`, the
simulation's own. In the queue phase `Game.apply` sends an alert action
to monitoring; an answer to the coordinator's `answerOffer` (the
market's offer, then the offer's effects); a hardware action to the
coordinator's `applyHardwareAction` (the site hardware, the books, the
entry's `ApplyOn`; each command of the site hardware's followed by its
facts handed on, §4; `rebuild_array`'s console checked by the site
hardware itself (`site.Hardware.RebuildArray`), which returns its own
reason, `unreachable` included, for an action that fails); a policy action to durability's front (`Front.BackupNow`) or
the front's re-save (`Front.Resave`: the policies apply it, then the
losses end the revealed broken backups); a box action to its entry's `Apply` through
`entryGame`.

## 6. State

`Game.Encode` (`encode.go`) is the canonical encoding, written with
`codec.Encoder` and read with `codec.Decoder` (`internal/sim/codec`):
integers and
floats as 64-bit little-endian, a byte per boolean or enumeration,
strings and lists by length. Ten sections in fixed order (header, clock,
boxes, segments, minute integrals, ledger, events, objectives, the final
tick's failures, alerts), then the **optional sections** the game has,
in one registration list (`optionalSections`): which ones is fixed from
the scenario at build; an absent one writes nothing; a new one is
appended last. The order is the coordinator's; most bodies are their
subsystem's methods, the alerts' and a few one-field sections inline. A
section may be written by several owners in turn, each its part with no
header, in the section's byte order: `io_backlog` and `data` are
`disks`' (`sim/disks`'s codec, `disk.go`'s wrappers); `durability`'s holds `boxlife`'s two
parts, the region outage's end after the broken backups and the recovery
records last, after the free egress used. `durability`'s parts are a list
(`durabilityParts`, `sim/durability/parts.go`), each written and read by the type
that owns what it holds, in today's byte order: the policies'
(`policies.go`), the copies' (`copies.go`), the transfers' next sequence
number (`transferBook`'s, `transfer_codec.go`), the restores' and outcomes (the restores', `restore.go`), the
transfers in progress (`transfer_codec.go`), the losses and shocks
(`losses.go`), the logs (`continuous.go`), the removable disks and trips
(`couriers.go`), the broken backups (`losses.go`), `boxlife`'s region
outage, the transfers' free egress used (`transferBook`'s,
`transfer_codec.go`), `boxlife`'s recovery records.
Its reader empties the built game's durability first and, after the last
part, describes the transfers' trees and asks the stored totals' holders
once. `gates` is `traffic`'s
segments' successes, the market's count of running pushes, `traffic`'s
pushes' successes, the market's blocked requests; `back_edges` is
`traffic`'s segments' values, the market's count, `traffic`'s pushes'
and workloads' values.
`Game.Hash` is the encoding's SHA-256. `EncodeOutputs` carries what the
views read of the last tick and minute that the state leaves out (D120).
`sim.Restore` builds the game from its scenario, decodes both, and
requires the state to encode back to the same bytes.

A **snapshot** (`session.Snapshot`, a file `save` writes beside the
save) is a load cache: the state and outputs at the last checkpoint and
the session's own part (notices journal, alert log, minute histories);
an invalid one is ignored and the save replayed in full.

## 7. Extension points

- **A new subsystem:** the steps, files and checks are the manual
  [adding a subsystem](../docs/adding-a-subsystem.md), the rules
  [growth.md](growth.md). `Game` is at its ceilings (§3), so it joins an
  embedded struct, not `Game` itself. Two joins still open an existing
  package: bytes kept on a box's disk (the list of `disks.Holder`s asked
  is durability's own, §3.3) and a charge of a new kind (`ledger`,
  `books.Month`).
- **The registries:** sixteen in `registry.Set` (components to workload
  drivers), filled by `content.Register`. A new kind is an entry in
  `content` and, where it needs one, a capability interface in
  `registry`.
- **The registry's ports (`ports.go`):** `registry.Game` is five named
  ports (`BoxesPort`, `HardwarePort`, `DataPort`, `CustomersPort`,
  `PlayerPort`), so an entry asks for the one it needs; its method set is
  the sum of theirs. `entryGame` (the five) and `effectGame`
  (`registry.EffectGame`) are the adapters in `sim`: each method is one
  command of one subsystem, then its facts handed on (`afterSite`), and
  decides nothing. The effect kind `unlock_actions` is declared once,
  `scenario.EffectUnlockActions`; `sim` and `durability` name it. A read
  added to the site's parts goes on `Inventory`, never on `Parts`.
- **Where a kind is resolved:** components when the boxes are built,
  part kinds when the hardware is, events, objectives and segment models
  at build, an action's entry and route when it is queued; the entry is
  kept with what it resolves. Hardware instants: `hardwareKinds`. The
  site hardware's facts: the coordinator's table `routes` (`facts.go`),
  one row per fact kind, its receiver and its hand-over; a new fact kind
  adds its row.
- **Seams (MS v0.5.1 §13, renumbered by D573, D574; the engine's
  decoupling, durability's ports and the flow's slots, comes first, in
  v0.5.2, D577):**
  - expandability (v0.7.2): one resolution point per kind at build, the
    resolved entry kept, the hardware kinds' table kept a table;
  - moving boxes (v0.7.1): a box's site is read through
    `Hardware.Power().Place` (`Power`'s `siteOf` read nowhere else), except
    whether a box is owned, read from the scenario: the ledger's flag, set
    at build, and `view`'s costs; the flow's
    layout is recomputed by `layoutFlow` at the run phase's layout step,
    and the calls' reach marked again when the site's revision moved
    (§3.6); new state goes in an optional
    section appended last; durability's ports come first, in v0.5.2
    (D572, D577);
  - the tick cost (v0.6.1): the segments, the pushes, the workloads and
    the transfers ask through `traffic`'s handles, straight into the
    input at the tree's place. `layoutFlow` lays out the trees and empty
    box slots; `traffic`'s run fills the boxes' values each tick in its
    own loop, in place in the same input, through its concrete pointers
    to `boxes`, `boxlife` and `disks`.

## 8. Coding rules

In [`CLAUDE.md`](../CLAUDE.md), "Coding rules": size, dependencies,
architecture (this document kept current in the same change),
responsibility, kinds, duplication, errors, tests; the checked figures
are `make quality`'s ([quality.md](../docs/quality.md)).

Two Go checks are tests, with their lists committed beside them: the
per-type limits (40 methods, 20 fields) in `tools/quality/shape`, with
the exceptions in `tools/quality/type-exceptions.txt`, and the ownership
check in `tools/quality/ownership`, with its table
`tools/quality/ownership/owners.txt`: no function touches an unexported
field of a type another owner holds, for the owners marked split or done,
and no declaration in a split or done owner's files names or reaches the
coordinator's types (its `coordinator` record, spec D622); it also holds
the view types to the view rule (§3, "The views"). A package absent from
the table is held to nothing but that rule.
Both lists are shared: a chunk that cuts a type or an owner edits them in
its own commit.

A third shared list, `tools/quality/package-sizes.txt`, holds the planned
size of `sim.Game`, of every Go package and of every folder of `web/`;
`make quality` and `make quality-chunk` fail when one is outgrown
([quality.md](../docs/quality.md), "The size budget"). `shape` and ESLint
measure, `tools/quality/sizes.mjs` compares and prints what the plan
changed since `main` (`report.mjs`, the ratchet, shares only `files.mjs`
with it); `shape` reads the views
`Game` may embed from the ownership table.
