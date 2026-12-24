# v0.6 pre-spec review: the structure

Status: the architect's review for the owner, 2026-12-23, on `main` at
4ee5aff7. A review, not a design: nothing here is decided. Findings are
numbered A1 to A19, calls C1 to C7.

## Summary

- **What was written for v0.6 is half out of date.** v0.5.2 made it easy
  to show one more figure, provided the figure is free, exists from the
  start and never goes away. v0.6 needs figures that are bought, installed
  during play, and lost when the machine that collects them stops. The
  code has no place for that.
- **Four findings block the spec** (A1 to A4): a new sensor is given free
  to every box; no single place decides what the player may see, and a rule
  outlives the sensor it relies on; most of the promised figures are not
  part of the saved game; half their names cannot be used in an alert rule.
- **v0.6 needs a structural design** after your spec session and before
  the master spec is consolidated.
- **One preparatory change comes first,** behaviour unchanged: six openings
  (section 6). I recommend making it v0.6's first wave.
- **Keep v0.6 before v0.6.1,** if what is not monitored costs nothing and
  sensors stay at one reading a minute (C3, C4).
- **You have seven calls to make** (section 7); C1 to C4 come first.

## How to read the evidence

**Verified** means read in the code at the line given, or run. **Inferred**
means my reasoning from it. "Probe" is a trial on a scratch copy of the
code, outside the repository. Paths are from the repository's root; `sim/`
stands for `internal/sim/`.

## 1. Findings

### Blocks the spec

**A1. A new box sensor is given free to every box, in every game.**
Verified. `buildSensors` adds every registered sensor to every box
(`sim/state.go:343-353`, `sim/boxes/boxes.go:357`); no scenario names it,
nothing buys it. Probe: registering one more sensor gave its figure to the
player on both boxes of `first-server` and changed the state's hash, because
the readings are written in the boxes' own section
(`sim/boxes/boxes.go:295`). So "monitoring options are new sensors" does not
hold as written: every golden replay would move, and nothing would be sold.
The hardware sensor is closer (granted per site by the scenario) but is also
fixed at the start, and a site's hardware counts as known as soon as it names
*any* sensor (`sim/site/known.go:99`), so a second kind of hardware sensor
would reveal what the first one sells.

**A2. No single place decides what the player may see, and a rule outlives
its grant.** Verified.

- Each source hides its own figures. Three of seven do (boxes, hardware,
  disks: `sim/monitoring_sources.go:154,171,188`). The market, books,
  workloads and flow sources ignore the player flag (`:67,139,205,229`).
  That is harmless today, because their technical figures are never granted.
  They are the very figures v0.6 sells.
- Judging a rule reads the value without asking whether it is still granted
  (`sim/monitoring/alerts.go:187`). Probe: a rule set while its figure was
  granted still fired, with the real value, after the grant was withdrawn.
- Such a rule also makes the snapshot unreadable: loading checks every rule
  against the current view (`sim/monitoring/codec.go`, `CheckRules`;
  `sim/decode.go:194`). The game then replays in full. Inferred from the
  code; the same family as ISS-019.

Nothing in today's game withdraws a grant, so neither is a live bug.

**A3. Most of the figures v0.6 would sell are not in the saved game.**
Verified. A box's calls, response time, busy share and memory, and a
journey's response time, are the *last tick's* outputs, written beside the
state and outside its hash (`sim/decode.go:22-68`). STABLE atom
`specification_observable_names` ("Freshness") promises that alert rules
depend on the state alone. A sold figure therefore needs its own minute sum,
saved. What is summed today:

| Figure | Summed over the minute? |
|---|---|
| Per box: busy, memory | yes (`sim/tick.go:426-448`) |
| Per journey: requests, Apdex, errors | yes (`sim/market/segments_minute.go:208-216`) |
| Per workload: rate, success | yes, as an output (`sim/monitoring_sources.go:205`) |
| Response time, of anything | **no** |
| Per call (a lane on a line): anything | **no**; only the author's stream adds it up |
| Disk busy share (`<box>.io`) | **no**; computed each tick as `IOUtilisation`, unclamped |
| Percentiles (p95, p99) | **no**; the flow computes means, and `detmath` has only `Exp` |

`extension-points.md`'s "error and latency SLIs from the minute integrals"
is right for errors and wrong for latency.

**A4. Half the names v0.6 needs cannot be written in an alert rule.**
Verified by probe. A condition's name takes one dot at most
(`sim/monitoring/conditions.go:112-117`), so `shop.checkout.rate` and
`data.ledger.backup_age` are refused as malformed. Three-part names already
exist for the author (448 of the cap scenario's 1,336), and no conditional
event can watch them either. Names carry no kind: `app.cpu` says neither
"machine" nor "software", which the owner's ruling D407 asks for. See C1.

### Settle before the build plan

**A5. The list of figures is fixed in five places.** Verified. Built once
(`sim/state.go:326`); the histories (`internal/session/history.go:54`); the
stream's opening message (`internal/stream/frames.go:102`); the snapshot,
refused when the names differ (`internal/session/snapshot.go`, `decodeOwn`);
the UI, which reads the list from that opening message
(`web/src/components/RuleForm.vue:67`). There is one precedent for a figure
that appears in play: a segment opened by an offer is listed from the start
and hidden until active (`sim/monitoring/observables.go:59`). It covers
everything the scenario can name in advance (O52, bought sensors). It cannot
cover a part ordered in play, whose id is invented then
(`sim/site/orders.go:326`, O45), nor a backup policy the player names.

**A6. The sampling rate is deduced from who grants the figure.** Verified,
`internal/stream/frames.go:104-118`: granted by a sensor means read once a
minute. Moving `app.response` from "author only" to "sold" would silently
change the author's stream from per tick to per minute. Finer resolution
also meets the alert step (`sim/monitoring/alerts.go:168`), the history and
the minute sums. See C4.

**A7. Buying something for the whole company has no route.** Verified. An
action acts on a box, an offer, a policy or the hardware
(`internal/registry/route.go`). A company-wide tool and the capacity
estimate act on none. The manual calls a fifth route a structural change.

**A8. A collector on a `server` box has no disk to fill.** Verified: disk
space belongs to databases and object storage
(`internal/content/server.go:12`, `sim/disks/disks.go:279-315`). Logs that
fill a disk need a database or a NAS, or a change to the server kind. The
list of what keeps bytes on a disk is also closed inside durability
(`sim/durability/holders.go`), as the manual says.

**A9. An agent's resident memory opens two owners.** Verified: a box's idle
memory is its kind's, read by the flow (`sim/traffic/traffic.go:517`) and by
the coordinator (`sim/tick.go:446`). An agent's CPU work and the memory its
calls hold need no opening: they are a call tree, like a workload.

**A10. Who may call whom is fixed at build.** Verified: `buildReach` runs
once (`sim/site_joins.go:47-76`). An agent installed in play that sends to a
collector on a site needs its possible callers listed from the start, or the
list recomputed.

**A11. "What a firing alert does" is decided in the live server.** Verified.
The engine reports only that *some* alert fired
(`sim/monitoring/alerts.go:181`); the server treats every firing,
unacknowledged alert as holding the speed (`internal/live/game.go:547-560`)
and as waking the wait (`internal/live/wait.go:118`). An alert policy that
keeps the speed must be the engine's, carried with the alert's state.

**A12. The capacity estimate meets a frozen event book.** Verified. An offer
that opens when a figure crosses a fixed number works today by wiring alone
(`sim/schedule.go:241-262`). Three things do not: it fires once and is never
judged again; it compares with a fixed number, not with another figure; a
push's size is fixed at load. The market also keeps which events are
announced ahead (`sim/market/push.go:176-184`), relying on events being only
appended, a rule `EventBook`'s comment still does not state
(`sim/market/names.go:123-126`). See C6.

**A13. The ceilings leave no room on five types.** Verified in
`tools/quality/type-exceptions.txt`: `sim.Game` 58 methods and 25 fields
(lease, D650), `live.Game` 45 and 23, `session.Session` 57, `view.Document`
35 fields, `validate.Run` 32 fields. Each is at its ceiling. v0.6 is likely to
touch all of them, so each new piece goes on a type of its own. For `Game`, a new
embedded struct takes the `monitoring` field and the new subsystem's.

**A14. The browser sorts figures by the shape of their names.** Verified:
`web/src/condition.ts:113-135,455-467` and
`web/src/components/rail/box/context.ts:29-30` (`cpu`, `mem`, `disk` written
out). `<box>.disk` still falls under "other", so the form does not offer "no
data" on it. Every v0.6 figure would. The state document also carries box
metrics as whole numbers only (`internal/view/view.go:262`), and the units
are percent, count, money and number: no duration, no rate.

### Minor

- **A15.** `meterBox` decides in the coordinator which boxes count as up
  (`sim/tick.go:426`), against `growth.md` §4. Its rule belongs lower before
  more figures copy it.
- **A16.** A box's calls and response are found by scanning every call in
  the game (`sim/monitoring_sources.go:273`). On the cap scenario, reading
  all author-only figures once took 407 µs, about 7 µs a tick if done each
  minute. Minute sums (A3) remove it.
- **A17.** The screens are refreshed from hand-kept lists of notices
  (`web/src/stores/game.ts:150-205`); only the hardware has a revision
  number. Installing or losing a sensor needs one too.
- **A18.** The limit of 32 rules is written twice
  (`sim/monitoring/alerts.go:15`, `internal/httpapi/documents.go:276`).
- **A19.** `first-server`'s tick was 7.9 % over v0.5.0 on a busy machine,
  and the re-measure on an idle one was waived (v0.5.2 release notes).
  v0.6 needs that figure as its starting point.

## 2. The claims, one by one

| Statement | Where | Verdict | Evidence |
|---|---|---|---|
| Monitoring options are new sensors | `specs/visibility-and-availability.md:87` | **Wrong** for anything bought | A1 |
| "The view code does not change" | same, `:90` | **Wrong** | A5, A6, A14; `internal/view/view.go:753` also names `cpu` and `mem` |
| A sensor produces data only while what it runs on is up | same, `:85` | **True** for the one box sensor; there is no notion of running elsewhere | `sim/boxes/boxes.go:252` |
| Alert rules can only watch the player's view | same, §2 | **True when the rule is set,** not afterwards | A2 |
| Sensors at finer resolution | `specs/extension-points.md:26` | **Outdated** | A6 |
| "Error and latency SLIs from the minute integrals" | same | **Half wrong:** errors yes, latency no | A3 |
| Must not hard-wire the drop to x1 outside the alert step | same | **Already broken** in part | A11 |
| The estimate rests on "a conditional timing or an offer generator" | same | **True** for the first, limited; the second does not exist | A12 |
| Format 1 holds through v1.0 | same, `:104` | **Outdated:** the v0.8 row brings format 2 (D501). v0.6 itself needs optional blocks only | table row v0.8 |
| "A monitoring option is a `Source`" | `specs/versions/v0.5.2/design.md:530` | **Too short:** a `Source` answers one figure. It has no price, place, health or grant | `sim/monitoring/monitoring.go` |
| Cut 6 as built: `monitoring` imports no subsystem, sources are adapters | `specs/architecture.md` §3.7 | **True** | `internal/deps_test.go` |
| "In the player view a source answers no data where the player cannot reach the figure" | `specs/architecture.md:949` | **True for three sources of seven** | A2 |
| Two joins are not wiring alone | `specs/architecture.md:1092`, `docs/adding-a-subsystem.md:280` | **True, incomplete** for v0.6 | A1, A2, A5, A7 |
| Seams for later versions | `specs/architecture.md` §7 | **Gap:** no line for v0.6 | read |
| A new system shows figures by implementing an interface | `specs/growth.md` §6 | **True** for figures fixed at build | A5 |
| The log collection example | `docs/adding-a-subsystem.md` | **Sound,** with three omissions: the collector's disk (A8), figures that must be saved (A3), `sim/boxlife` in its imports to know the collector is up | read |
| `EventBook`'s comment is owed | `specs/versions/v0.5.2/README.md:22` | **True,** still not written | A12 |
| The lease on `sim.Game` | D647, D650 | **True:** 58 and 25, nothing may be added | A13 |
| v0.5 reads backups per box only | `docs/roadmap.md:430` | **True of the screens only:** the state document already lists every policy and copy | `internal/view/durability.go` |

**The global review's "In v0.6" list** (`specs/versions/v0.5/global-review.md:307`):

| Item | Today |
|---|---|
| The debrief | Not built. Events' outcomes are kept; customers lost per incident are not |
| Per-box sensors "on figures the flow already computes" | Outdated: they are last-tick outputs (A3) |
| The view supplies kinds' groups, labels, order | Still open (A14) |
| The store's revision counters | Still open, hardware apart (A17) |
| Split durability, engine and UI | **Done** (`sim/durability`, `web/src/durability/`) |
| Start splitting `sim.Game` | **Done,** down to the lease |
| Bug 1, the alerts listing leaked hidden values | **Fixed** (`internal/httpapi/documents.go:311-315`) |

## 3. The demands, walked through the code

"New subsystem" means one new package for what the player buys: which tools,
on what, running where, what they ingest, whether they are up. It would sit
above the flow, the disks and the boxes' life. Today's `monitoring` package
stays below as the list of figures and the alert engine. This split is my
inference; the design would test it.

| Demand | Owner | Wiring alone | To open |
|---|---|---|---|
| Sensors bought and installed in play | new subsystem | scenario block, action port, save part appended last | A1, A2, A7 |
| Figures that appear or vanish (O45, O52) | `monitoring` | O52: yes, listed from the start and hidden | O45: the list grows (A5) |
| Finer resolution | the minute sums' owner | — | A6, six places |
| Golden signals per box | `traffic` or a small meter type | saturation (busy, memory) | latency, traffic and errors need saved minute sums (A3) |
| Per-endpoint and lane metrics | same | errors and Apdex per journey | response time and per-call sums; names (A4). Lanes have a `monitored` flag nothing sets (`internal/view/lanes.go:42`) and no field for a figure |
| `<box>.io` | same | computed each tick | a clamped minute sum |
| Logs | new subsystem | the manual's own example | disk holders (A8) |
| Traces | same | each call's response is computed | per-call sums; anything the player *searches* is a new channel to the screen (C7) |
| Cost per host | new subsystem | `ledger.ServiceFee` through `month()` and `comingFees` | — |
| Cost per GB ingested | same | — | a new ledger kind in `ledger` and `books.Month` |
| Monitoring that runs somewhere and loads its machine | same | load as call trees, own flow group last; `boxlife` says if it is up | A9 for resident memory, A10 for sites |
| ... and fails with it | same | history and charts already show "no data" | the single gate (A2) |
| External probes | same | a call tree from outside, its result read back | — |
| Alert policies and silences | `monitoring` | a new optional save part | A11 |
| Alerts on backups | durability's reads, an adapter in `sim` | age, outcome and shipping are all readable | names (A4). By data (`data.ledger`) the list is fixed; by policy it grows (A5) |
| The capacity estimate | the coordinator's own small type, or the market | the figure; a scenario's offer that watches it | A7, A12 |
| The overview of backups | none | the data is already served | the 3-2-1 judgment belongs on the server |
| Naming the target by kind and id | `monitoring` | ids of boxes, segments, parts and sites are unique together (`internal/scenario/semantics.go:196`) | A4. In v0.8 a module and its machine may both want the id `app` |

**The player/author separation as figures multiply.** It holds today: the
view, the stream, the history and the alert check all read the grant. It
will not hold by itself in v0.6, because hiding is repeated per source and
forgetting it fails silently (A2). With one gate in `monitoring` (granted
now, reachable by the player, its collector up), a new source cannot leak. A
test can then close each gate in turn and read every figure.

**Server, stream, API and UI store.** The layers are sound: the transports
never see the engine, and frames, history and alerts are generic by name.
Four things change: each figure is described by the server (target kind and
id, metric, unit, sampling, group, label), so the UI and playtester stop
parsing names; units gain duration and rate; the list can grow while a
stream is open (a message, or a refreshed opening list); a revision number
says what the player's monitoring changed.

## 4. Cost, saved state, determinism

**Per tick.** Records from v0.5.2's last gate, and today's probes with other
work on the machine, so indicative only:

| Scenario | v0.5.2 gate | With four sums per call added (probe) |
|---|---|---|
| `first-server` | 388 ns | within the noise |
| `api-gateway` | 1,813 ns for the test one | the played one: about +80 ns on 1,770 (4 to 5 %) |
| the caps | 80.9 µs | about +2 to 3 µs on 78 to 83 (3 %) |

- The live game keeps x10,000 up to 95 µs a tick (`specs/quality.md` §4). The
  caps have about 12 to 17 µs left.
- A call class costs about 50 ns a tick (75 µs over 1,536 calls). Agents on
  64 boxes, two calls each, would add about 6 µs. Inferred.
- So v0.6 fits before v0.6.1, on three conditions: unmonitored things cost
  nothing; sums are kept only for what is monitored; a bench scenario with
  everything monitored is added with its own budget.
- **The order still makes sense.** v0.6 adds the per-minute sums v0.6.1 must
  preserve. The reverse would optimize a loop about to change. But a reading
  taken every tick would forbid v0.6.1's best option, running the flow less
  often when nothing changes. Hence C4.

**Memory.** Verified arithmetic: a figure's 14 days of minutes take 24 bytes
each, 0.48 MB. The caps' 183 player figures make 84 MB of the 200 MB budget;
granting all 1,336 would make 616 MB. The snapshot grows alike. The number of
sold figures needs a cap, or a shorter history. Ten-second samples multiply
by six.

**Saved state.** One new optional part, last: tools, places, minute sums,
ingest of the month, silences, the estimate. Readings stay out of the boxes'
section and new sums out of the main minute section, so games without
monitoring keep every byte. Saves owe no compatibility before v1.0 (D302),
but unchanged goldens are the cheapest proof that nothing else moved. The
save document's schema does not change; the scenario's, API's and stream's
do.

**Determinism.** No new randomness is needed. The risk is A3: a rule that
reads an unsaved figure gives a different game after a reload.

## 5. Verdict: is a design phase needed?

**Yes.** v0.6 adds a subsystem, changes who decides what is visible, changes
a public naming, and touches five types at their ceilings. The project's own
manual asks for a design in that case. In order:

1. Your spec session settles the scope (O6, O45, O52, O64) and calls C1 to
   C4.
2. The structural design (`design.md`): the new subsystem's borders, the
   gate, the minute sums' owner. Two probes: a sensor bought and lost in
   play through save and reload; the caps with everything monitored.
3. The master spec is consolidated on it, then the build plan.
4. The preparatory change (section 6), then the features.

## 6. What must be made joinable first

One change of its own, no behaviour changed, goldens identical, in order:

1. **The gate.** One question asked in `monitoring` before any figure is
   read, for the view, the rules and the history (A2). *Done when* a test
   closes it on every figure and none answers.
2. **Figures that describe themselves:** target kind and id, metric, unit,
   sampling, in the engine, API, stream and UI; the name's grammar (A4, A6,
   A14). *Done when* the UI no longer reads a name's shape.
3. **Sensors apart from boxes:** being registered no longer means being
   installed (A1). *Done when* registering a test sensor moves no golden.
4. **Minute sums with an owner:** `meterBox`'s rule moved lower, a home for
   per-call and per-box sums, saved in their own part (A3, A15, A16).
5. **The small openings:** the disk holders' list, a usage charge in the
   ledger, a company route for actions (A7, A8), `EventBook`'s comment.
6. **The list that may grow,** only if C2 says so (A5).

Riskiest first inside v0.6: 1, 2 and 4 carry the version; 5 is routine.

## 7. Your calls

**C1. How is a watched thing named?** An alert rule stores this name; so do
scenarios, saves and the playtester's instructions.

| Option | For | Against |
|---|---|---|
| a. Today's short names, more dots allowed; the kind given beside the name | cheapest, nothing renamed | in v0.8 the machine `app` and the module `app` collide |
| **b. Old names stay; new families start with their kind,** as `data.<id>` already does, and the kind and id are also given beside | ready for v0.8, no rename now | two styles side by side |
| c. Rename everything with its kind | one style | breaks scenarios, rules and texts for no gain now |

*Recommended: b.* Blocks: rules, history, screens, O64. Reversing: costly;
every saved rule, scenario condition and text that quotes a name.

**C2. May the list of figures grow during a game (O45, O52)?**

| Option | For | Against |
|---|---|---|
| a. No: all possible figures listed at the start, hidden until bought | small; settles O52 and bought sensors | a UPS bought in play can never be watched |
| **b. As a, and the list may also grow at its end,** never shrink or reorder; "gone" means hidden | settles O45; v0.8 and v0.9 need it | five places to open, once |
| c. Fully dynamic | nothing foreseeable needs it | histories and rules lose their fixed place |

*Recommended: b.* v0.6 rewrites these places anyway. Blocks: preparatory
step 6, alerts on policies. Reversing: a to b later means opening the same
code twice; b to a is cheap.

**C3. Where does monitoring run?**

| Option | For | Against |
|---|---|---|
| a. Always outside, at a provider | simplest; only a price | loses the lesson "monitoring fails with what it watches" |
| b. Always on one of the player's boxes | the full lesson | no way to teach the outside view |
| **c. Both:** a hosted tool (price, no load) or one run on a box (load, disk, fails with it) | the trade-off itself is the lesson | the validator and screens cover two cases |

*Recommended: c,* the load written as ordinary calls, without a resident
memory cost in v0.6 (A9). Also settle whether alerts stop when the tool that
raises them is down. Blocks: the new subsystem's design. Reversing: a to c
later adds state and load to a built subsystem, moderate.

**C4. How fine is "finer resolution"?**

| Option | For | Against |
|---|---|---|
| **a. One reading a minute, plus the minute's peak** | fits every existing part and v0.6.1 | a 20-second spike shows as a peak, not a curve |
| b. Every 10 seconds for some tools | closer to real tools | six times the history; alert step, history, stream and charts reopened |
| c. Every second | the most detail | breaks the memory budget, constrains v0.6.1 |

*Recommended: a.* It changes a written promise, so it is yours. Blocks: the
minute sums, the budgets. Reversing: a to b later is a contained but wide
change; b to a removes something players bought.

**C5. Where does the preparatory change go?** Either v0.6's first wave, or a
small release before it (as v0.5.1 and v0.5.2 were). *Recommended: the first
wave,* with its own gate: it is far smaller than v0.5.2 and only v0.6 gives
it a purpose. Blocks: the build plan. Reversing: free until it starts.

**C6. How does the capacity estimate bring marketing pushes?** Either the
game master writes offers that open when the estimate passes a level (a), or
the engine invents pushes sized on the estimate (b). *Recommended: a.* It
needs one figure, one action and at most a repeatable condition; b opens the
event book, the market and a new random stream. Blocks: that feature only.
Reversing: a to b is an addition; b to a drops saved state.

**C7. Are logs and traces something the player reads, or figures and a
bill?** Reading and searching them is a new channel through the engine, API
and screens, with text to generate and store. *Recommended: figures, causes
and the bill in v0.6* (for a trace: where a request's time goes, call by
call). Blocks: O64's answer for logs and traces. Reversing: adding text
later is an addition; removing it wastes a large part of the version.

O6 (are basic alerts free?) has no structural weight: a limit on the number
of rules, or a gate on them, both fit.

## 8. Corrections proposed, none applied

| File | Correction |
|---|---|
| `specs/visibility-and-availability.md:87-91` | replace "The view code does not change" and "new sensors": a tool grants figures while owned and up, through one gate |
| `specs/extension-points.md:26` | v0.6 row: latency has no minute sum; the drop to x1 also lives in the live server; resolution per C4 |
| `specs/extension-points.md:104` | format 1 through v0.7; format 2 at v0.8 (D501) |
| `specs/versions/v0.5.2/design.md:530` | none: a closed document. The v0.6 design states the fuller rule |
| `specs/architecture.md:949` | name the three sources that hide by reach, and say the others do not |
| `specs/architecture.md` §7 | a v0.6 seam line, and the joins of A1, A2, A5 and A7 beside the two listed |
| `docs/adding-a-subsystem.md:276` | a figure an alert may watch must come from saved state |
| `docs/adding-a-subsystem.md:280` | the same extra joins; the example gains `sim/boxlife` and a collector with a disk |
| `specs/growth.md` §6 | after v0.6's design, with the owner's sign-off: figures that come and go, and the one gate |
| `docs/roadmap.md:430` | the state document already gives every policy; the screens do not |
| `sim/market/names.go:123` | the comment owed on `EventBook` |

## 9. Notes for the other two reviews

**For spec-writer**

- When a tool goes down, a "CPU above 80" alert *resolves*, since a
  threshold on "no data" is false. Is that what the player should see?
- What happens to a rule whose sensor is removed: refused, kept and silent,
  or deleted?
- Percentiles do not exist in the engine (A3). Either means and peaks, or
  new mathematics in the flow.
- Alerts on backups: name the data rather than the policy, as D407 asks.
- The debrief needs customers lost per incident, which nothing records.
- A data loss still neither slows the game nor wakes the wait
  (`internal/live/wait.go:118-138`), as the global review noted.
- The lexicon has no entry for golden signals, RED, log, trace, percentile,
  ingest or (monitoring) agent. Its "probe" means a design trial, which
  clashes with v0.6's external probe.
- An atom at STABLE, `specification_observable_names`, fixes today's list,
  order and grants; v0.6 revises it.

**For ux-writer**

- The rule form and the box gauges know `cpu`, `mem` and `disk` by name
  (A14). Labels, groups and order should come from the server.
- The lanes' empty reading slots exist, but the API has no field behind them.
- Any figure can be "not bought", "tool down", "box unreachable" or "no data
  yet". Today all but the first look the same, on purpose.
- The overview of backups needs no new engine data.
- The cap scenario alone has 183 figures to choose from in the rule form.

## 10. Not checked

- No whole test suite, no `make bench`, no idle machine: the timings are
  indicative.
- The snapshot failure in A2 and the agents' cost in section 4 are inferred,
  not run.
- The validator, the command line and the game master's skills were not
  walked beyond their limits and imports.
- No survey of comparable applications: that belongs to the design phase.
