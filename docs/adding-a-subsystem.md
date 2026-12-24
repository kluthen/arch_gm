# Adding a subsystem to the engine

How to add a new **subsystem** (a new thing the site runs, stores,
charges or alerts on) to the simulation: the files to touch in order,
what holds each step, and the command that proves it. The rules behind
the steps are in [specs/growth.md](../specs/growth.md), the code as it
stands in [specs/architecture.md](../specs/architecture.md), the words in
the [lexicon](lexicon.md). When this page and a check disagree, the check
wins: correct the page in the same change.

The steps use one example, **log collection**: boxes send their logs to a
collector, which keeps them some days, is charged for what it keeps, and
drops logs with a notice when its disk is full. Nothing of it exists in
the code; `logs` and every name built on it are illustrations.
[The walk-through](#the-example-file-by-file) lists it file by file.

## 0. Does it fit?

- **It adds load, storage, cost, notices, figures or state of its own:**
  it is a new subsystem; go on.
- **It is a new reason for an existing decision** (why a box doesn't run),
  or a new way an owned state changes: it is a change in that state's
  owner, not a subsystem ([growth §7](../specs/growth.md)).
- **It is a new kind of something the registries hold** (an event, an
  action, a part, a workload driver): it is an entry in
  `internal/content`, perhaps with no subsystem at all.

Then, before code: the change's intent goes through `documentalist`
(skill `intent-gating-protocol`), and a version that adds a subsystem
has a structural design (the `architect` agent).

## 1. The package

Create `internal/sim/<name>/`. One package, one responsibility you can say
in a sentence, in the package comment.

| File | Holds |
|---|---|
| `<name>.go` | the front type (`Logs`), its state in unexported fields, its commands and its reads |
| `codec.go` | its save part (step 7) |
| `view.go` | its read-only `View` (step 4) |
| `force.go` | only if tests of package `sim` must force a state: `Force…` methods, which no game code may call (`TestNoGameCodeCallsAForce`, `internal/sim/forces_test.go`) |
| `<name>_test.go` | its tests, driving it through its exported surface |

- Pointer receivers; the zero value is what `Game` holds before `Build`.
- No goroutine, wall clock, `math/rand`, `math.Exp` or `unsafe`, and no
  result that depends on the order of a map. A package under
  `internal/sim/` is checked without being listed, map order apart, which
  is review's: `go test ./internal/detmath -run TestDeterminismRules`.
- A value that can become infinite or NaN is checked with
  `detmath.CheckFinite` and returned as an error, as
  `workloads.AddMinute` does.

## 2. What it may import

Add the package's line to `allowed` in `internal/deps_test.go`, by its full
path (`"sim/logs"`), and its name to `sim`'s own line.

- Below it: the model packages it needs, the leaves `sim/codec`,
  `sim/clock`, `sim/notice`, and the subsystems under it. **Never `sim`**,
  and never a subsystem above it. The compiler refuses a cycle; the test
  refuses the rest.
- `rng` is allowed to `site` and `market` only. A subsystem that must draw
  raises it at design.
- No other package's line gets it: `view`, `session`, `avail` and
  `validate` reach the engine through `sim` alone (step 5), the transports
  not at all.

Proof: `go test ./internal -run TestPackageDirection`.

## 3. Its place in the game

**Building it.** `build` (`internal/sim/state.go`) calls its `Build` or
constructor, which is handed its block of the scenario, the registry set
if it resolves kinds, and pointers to the subsystems below it. Never
`*Game`, and never a function that closes over the game where a pointer
or a small interface does. A pointer may be handed before what it points
at is built; it is read only afterwards. Many pointers go in a struct, as
`durability.Lower`.

**The field.** `Game` is at its ceiling of 25 fields and 58 methods, both
over the limits by the owner's temporary lease until v0.8 (spec D647,
D650), and a ceiling only falls. So a new subsystem adds **no field and no method** to `Game`'s
count:

1. it joins the embedded struct it belongs with in
   `internal/sim/subsystems.go` (`durabilityState`, `flowPlan`), which
   counts as one field; or
2. a new embedded struct takes it **and an existing field of `Game`** with
   it (say `monitoring` and `logs`), so the count stays the same; promoted
   fields leave the existing code (`g.monitoring`) unchanged.

The struct must have its own one-sentence reason to hold those fields
together, and holds fields only, no logic. When neither is honest, the
answer is the owner's grant, not an artificial group. `stateEncoding`
and `gameReads` are the same device for the encoder and the reads.

What `sim` needs around the subsystem is a free function taking the game
(`buildWorkloads(g)`) or a line in an existing phase, not a method.

Proof: `go test ./tools/quality/shape` (also in `make quality`), whose
exceptions are `tools/quality/type-exceptions.txt`. Your own types have at
most 40 methods and 20 fields; over that, split them, don't list them.

## 4. Its reads: the view

In `internal/sim/<name>/view.go`:

```go
// View is the logs' read-only view: it holds no state and changes none.
type View struct{ l *Logs }

// ViewOf gives the logs' view.
func ViewOf(l *Logs) View { return View{l} }

// LogsKeptGB is what collector i keeps, in GB.
func (v View) LogsKeptGB(i int) float64 { return v.l.KeptGB(i) }
```

In `internal/sim/views.go`, three lines: the alias `logsView = logs.View`
(unexported, because two embedded types named `View` don't compile
together and an exported name would be an exported field), the field
`logsView` in `packageViews`, and `logs.ViewOf(&g.logs)` in `viewsOf`, at
the same place in the order. Its exported methods are then `Game`'s, with
no forward written.

- **A promoted name is unique across every view.** Name the subject:
  `LogsKeptGB`, not `Kept`. Generic names are gone or ambiguous already
  (`ID`, `Start`, `Terms`, `Paid`).
- **The view rule.** A view has no exported field, writes nothing, and
  returns no pointer to the state and no slice or map of it: clone it, or
  give a value or a read by index. It binds every type named `View` or
  ending in `View`, and the types the table's `view` record names.
- **What the check cannot see:** a call through an interface or a function
  value, a call into another package, and a value stored into an element or
  field of a local. In those three, the rule is yours to keep.
- A read that needs the tick or a second subsystem is not the view's: it
  goes on a join type, `playerReads` (`player_reads.go`: for `view`,
  `session`, `avail`, `content`) or `resultReads` (`result_reads.go`: for
  `validate` and the result), handed the new pointer at `readsOf`.
- A subsystem nobody outside `sim` reads directly needs no view: `traffic`
  and `workloads` have none.

Proof: `go test ./internal/sim -run 'TestTheViews'` (names, and the views
of a restored game) and `go test ./tools/quality/ownership` (the rule).

## 5. Its names outside the engine

Callers outside name only `sim`. For each exported type they need, an
alias in `internal/sim/<name>_aliases.go` (`type LogStatus =
logs.LogStatus`), and each constant declared again from the package's
(`monitoring_aliases.go` is the model). Alias what is used, not
everything.

## 6. Its owner: the ownership table

In `tools/quality/ownership/owners.txt`:

```
owner logs
type  logs internal/sim/logs Logs collector View
files logs internal/sim/logs/logs.go internal/sim/logs/codec.go internal/sim/logs/view.go
done  logs
```

`type` lists every type holding its state, `files` every file whose free
functions are its own. `split` or `done` holds it to the rules: nobody
else touches its unexported fields, it touches nobody else's, and its files
neither name nor reach `Game`, `entryGame` or `effectGame` (spec D601,
D622). A new package starts `done`, which never goes back.

The coverage check fails on a package under `internal/sim/` that no owner
lists, and prints the records to add; only a package with no state of the
game takes `exempt internal/sim/<name>` instead. It sees the package, not
each type and file in it: that the `type` and `files` lists are complete,
and that the owner is marked `done`, are review's. Proof that it is listed
and passes: `go test ./tools/quality/ownership` (also a hard check of
`make quality` and `make quality-chunk`).

## 7. Its state: the save part

1. In `codec.go`, two free functions, `EncodeState(l *Logs, e
   *codec.Encoder)` and `DecodeState(l *Logs, d *codec.Decoder)`: values
   only, no header; counts the scenario fixes are not written; every value
   read is range-checked with `d.Fail`. `workloads/codec.go` is the model.
2. In `sim`, an `optionalSection` (`logsSection`, as `workloadsSection` in
   `workloads_game.go`): its name, `present` (from the scenario alone:
   the block is there), and `encode` and `decode` calling the two
   functions.
3. **Append it last** to `optionalSections` in `internal/sim/encode.go`.
   The order is the format: never insert, never reorder. A game without
   the block writes nothing, so its bytes and hashes stay as they were.
   `decode.go` reads the same list and needs no change.
4. What the views read of the last tick or minute and the state leaves out
   goes at the end of `EncodeOutputs` **and** `decodeOutputs`
   (`decode.go`), nothing written when absent.
5. Derived values (totals, next instants) are not written: they are
   recomputed once, after the last part is read.

**Tests.** A round trip in the middle of the state's life (`Restore` of
`Encode` and `EncodeOutputs` gives the same game, then the same next day),
and a golden case that uses the subsystem, `testdata/golden/<case>/`, so
that `TestGolden`'s snapshot sweep decodes its section at every
checkpoint: a section no case holds is swept by nothing
([quality.md](quality.md), "Behaviour unchanged").

**Goldens.** Existing cases must not move. A new case is written by hand
(`scenario.yaml`, `actions.json`) and its outputs made by `make golden`,
which rewrites every case: `git diff` must show the new one alone. If an
old one moved, find out why first; a wanted move is a model change, said
in the commit message.

`make generate` afterwards. The save document holds the scenario, the
actions and the checkpoints, not the encoded state, so a new section does
not change `schema/save-v1.schema.json`; the scenario's block does.

Proof: `go test ./internal/sim ./internal/save`.

## 8. Its place in the tick

`Game.step` (`internal/sim/tick.go`) runs fixed layers. Add the call
**after the subsystems already there**, inside the phase it needs:

| It needs to | Where |
|---|---|
| act at an instant of its own | a new entry kind in `queue.go` (its constant, its class and rank in `entryKinds`, its entry in `due`) and its case in `applyDue`; ranked last in its class |
| do work each tick before the flow | `runPhase`, before `layoutStep`, which must see any tree added or removed |
| ask the network for its load | `flowPhase`, before `traffic.Run()` |
| read what its load got | `flowPhase`, after the run; minute sums in `addMinutes` |
| work once a minute | `minutePhase`, after `workloads.Minute()` when the conditional events must see it, and before `schedule.evaluate` |
| charge each month | `month()`, the 1st's inputs (step 10) |

- The order is behaviour. The order tests (`TestSameTickOrder`,
  `internal/sim/order_*_test.go`) must pass unchanged; add a case for each
  order your subsystem depends on. A new entry kind joins
  `TestSameTickOrder`.
- **No allocation on a quiet tick**, and an immediate return when the game
  has none of it. Reuse slices; no interface call per box or call class.
- The coordinator decides nothing: `if` on the game's state in `tick.go`
  belongs in the package.

Proof: `go test ./internal/sim -run 'Order|TestTickAllocs'`, and `make
bench` against the last gate's table in the version's wave log
([v0.5.2's](../specs/versions/v0.5.2/wave-log.md)), on an idle machine,
best of three: a scenario without the subsystem must cost what it did.
The allocation tests run fixtures without your block: add one with it.

## 9. Its load on the network

The flow is `traffic`'s; the subsystem is a **source**, as `workloads`:

1. a group of its own: a field in `flowGroups` (`subsystems.go`),
   registered **last** in `buildOrder` (`flow_layout.go`): the group order
   fixes the order of sums;
2. `AddTrees(tr, group)`: one `traffic.CallTree` per tree, `tr.Add` giving
   the handle it keeps;
3. each tick `tr.Ask(handle, demand)`, and after the run
   `tr.Result(handle)`, nil when the tree is not laid out;
4. a tree switched off is `SetOn(handle, false)`; one gone, `Remove`, once;
5. on a site, its callers are added in `buildReach` (`site_joins.go`), as
   `addWorkloadCallers` does, or its calls are not part of the reach;
6. a tree that can close a cycle saves its back edges in the subsystem's
   own section (`traffic.EncodeBacks`, `DecodeBacks` with its group); one
   gated by another saves its successes the same way.

`traffic` keeps no list of sources and doesn't change.

## 10. What it asks and tells

| It needs to | How |
|---|---|
| read or command a subsystem below | a concrete pointer handed at `Build` |
| ask something of what lies above | a small interface **it declares**, answered in `sim` (`workloads.Segments`, answered by `gameSegments`; `durability.SiteAsks`); none of its methods changes the game |
| tell a subsystem above what happened | return it or record it as a fact, handed on by the coordinator; the one table today is the site's (`routes`, `facts.go`): a new fact kind is a new row |
| tell the player | `Notify` on the `*notice.Outbox` it is handed (`&g.outbox.Outbox`); the kind is a constant of the package, declared again in `sim` and listed last in `NoticeKinds` (`notices.go`), with its entry in `internal/content/notice_kinds.go` and in `TestNoticeKinds` |
| show a figure, or let an alert watch it | a source adapter in `monitoring_sources.go` (one `Read`), its field in `sources` and `sourcesOf`, its `obsKind` last, and its names added **last** in `buildObservables` (`observables.go`), each with what grants it and its access (`granted`: `byGame`, `byNobody`, or a sensor's name with its `monitoring.Access`; one without the other refuses to build). The source answers what the figure is and is not told who reads; whether the player gets it is the access's. A new kind of figure adds its row, by hand, to `grants` (`internal/session/player_figures_test.go`). `monitoring` doesn't change |
| charge the month | the coordinator's `month()` (`tick.go`) adds its bills to the `books.Month`: `ledger.StorageBill` for GB-months, `ledger.ServiceFee` for a flat fee; a fee known ahead is also in `comingFees`, so the upcoming payments show it |
| charge at once | `books.BookOutside`, through the pointer to the books |

**Two joins are not wiring alone yet.** Each opens an existing package;
plan it as its own small change, before the subsystem:

- **Keeping bytes on a box's disk.** The interface is there
  (`disks.Holder`, one method, `Hold`), but the list of holders asked is
  durability's (`durability/holders.go`: copies, transfers, tests, logs of
  continuous backups), and nothing outside durability can start an ask. A
  fifth holder needs that list to be handed holders at build, asked last,
  and an exported way to ask when it changes and once its own section is
  read (it is read after durability's).
- **A charge of a new kind** (per GB received, say) needs a new entry kind
  in `ledger` and `books.Month`, with its entry in
  `internal/content/ledger_entry_kinds.go`.

## 11. What the player does to it

One new port, one adapter:

1. `registry`: an interface (`LogsPort`), one command per method, in a new
   file; `registry.Game` embeds it (`engine.go`).
2. `internal/sim/ports.go`: the methods on `entryGame`, each **one command
   of one subsystem**, then its facts handed on if it has any; the `var _
   registry.LogsPort` line with the others. An adapter decides nothing.
3. `internal/content/<entry>.go`: the entry (parameters, implementation,
   documentation), registered in `register.go`. It calls the port it needs.
   Its route follows from its capabilities (`registry/route.go`): with none
   it is a box action. A fifth route is a structural change, not a step
   here.
4. A refusal at submission is a `registry.RefusingAction`, asking
   `registry.StateView`, which then gains a read.

Proof: `go test ./internal/registry ./internal/content ./internal/sim`,
then `make generate` for the catalogue.

## 12. Outside the engine

- **The scenario's block** (`internal/scenario`): its types, reading,
  checks, canonical form (`canonical.go`) and schema (`schema.go`), each
  rule with its valid and invalid fixture under `testdata/scenarios/`.
  `decoder` and `semantics` are at their method ceilings (46 and 67): read
  and check the block in free functions or a small type of its own, in a
  file of its own. The block is optional, and a scenario without it reads
  as before.
- **The validator** (`internal/validate`): a warning when the block can
  have no effect. `Run` is at its field ceiling.
- **The listing** (`internal/avail`), if an action has choices to offer.
- **The player's and the author's documents** (`internal/view`): an
  optional field, absent without the block. `Document` is at its ceiling of
  35 fields: put the figures in the block they belong to, or group fields
  in an embedded struct, which leaves the JSON as it was.
- **The generated files:** `make generate`, then commit what changed
  (schemas, the catalogue, the player reference, the UI's types, golden
  streams). Never edit them.
- **The screen** (`web/src`): designed first (`ux-writer`, specimens the
  owner reviews), its words in `messages.ts`, its terms in the glossary. A
  kind is rendered from what the server says about it.
- **The game master's skills** (`.claude/skills/scenario-writing`): what
  the block teaches and how to tune it.

A file already over 600 lines (`registry/engine.go`,
`scenario/decode.go`, `scenario/semantics.go`, `view/view.go`) counts each
added line against the ratchet: put new code in a new file.

## 13. The records and the last checks

In the same change: `specs/architecture.md` (the package in §2, the
subsystem's section in §3, the tick in §4, the section in §6), the
lexicon for every new term, the `@spec-link` and `@test-link` tags, and this
page where a step turned out different.

| Command | Proves |
|---|---|
| `make quality-chunk BASE=<branch>` | the ratchet, the per-type limits, the changed packages' tests |
| `make test` | everything, the direction and ownership checks included |
| `make lint` | formatting, `go vet`, the UI's lint |
| `make generate`, then `git status` | the generated files are committed |
| `make check-reports` | the committed validation reports are unchanged |
| `make bench` | the cost per tick, against the last gate's figures |
| `make e2e` | the browser tests, when a screen or the API changed |

## The example, file by file

Log collection, by the steps above. New files first, then the wiring:
no line of the wiring decides anything.

| File | What | Step |
|---|---|---|
| `internal/sim/logs/logs.go` | `Logs`: the collectors, what each keeps per day, the GB-days of the month; `Build`, `AddTrees`, `Ask`, `Take` (what arrived), `Minute` (old days dropped; when the disk is full, new logs dropped and the notice given), `SetRetention`, `Bills`, `Hold` | 1 |
| `internal/sim/logs/codec.go`, `view.go`, `logs_test.go` | its part, its view, its tests | 1, 4, 7 |
| `internal/sim/logs_game.go` | `logsSection`, and what `sim` needs around it | 7 |
| `internal/sim/logs_aliases.go` | the names `view` and `validate` use | 5 |
| `internal/registry/logs.go` | `LogsPort`: `SetLogRetention(box, days)` | 11 |
| `internal/content/set_log_retention.go` | the player's action, a box action on the collector | 11 |
| `internal/scenario/logs.go` | the block: the collector's box, who sends, how much, the days kept, the price | 12 |
| `internal/deps_test.go` | `"sim/logs"`: `ledger`, `money`, `registry`, `scenario`, `sim/boxes`, `sim/clock`, `sim/codec`, `sim/disks`, `sim/notice`, `sim/traffic`; and the name in `sim`'s line | 2 |
| `tools/quality/ownership/owners.txt` | the owner `logs`, `done` | 6 |
| `internal/sim/subsystems.go` | the field, in a group that leaves `Game` at 25; the group `logs` in `flowGroups` | 3, 9 |
| `internal/sim/state.go` | `g.logs.Build(…)` after `buildWorkloads` | 3 |
| `internal/sim/flow_layout.go` | the group registered last, `AddTrees` | 9 |
| `internal/sim/site_joins.go` | the senders added to the boxes' callers | 9 |
| `internal/sim/views.go` | the alias, the field, the binding | 4 |
| `internal/sim/tick.go` | `Ask` before the run, `Take` after it, `Minute`; `Bills` in `month()` | 8, 10 |
| `internal/sim/encode.go` | `logsSection`, last | 7 |
| `internal/sim/notices.go`, `internal/content/notice_kinds.go` | `logs_dropped` | 10 |
| `internal/sim/monitoring_sources.go`, `observables.go` | `<collector>.logs_gb`, last | 10 |
| `internal/registry/engine.go`, `internal/sim/ports.go`, `internal/content/register.go` | the port embedded, its adapter, the entry registered | 11 |
| `internal/sim/durability/holders.go`, `front.go` | **not wiring:** the holders' list opened to a fifth, first and on its own | 10 |
| `testdata/golden/<case>/`, `testdata/scenarios/` | a case that fills the collector, the block's fixtures | 7, 12 |
| `internal/view`, `internal/validate`, `web/src`, the skills | the figures, the warning, the screen, the game master's words | 12 |

Kept at so much per GB and month, it is charged through
`ledger.StorageBill`, as object storage is. Charged per GB received, it
would also open `ledger` and `books` (step 10).
