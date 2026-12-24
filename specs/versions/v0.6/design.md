# v0.6 phase 2: the structural design

Status: **approved by the owner, 2026-12-23**, with one condition: the
size of `Game` and of every package is tracked, in the quality gate
(§5.1). It holds the owner's rulings since: D693, D697 and D701–D705
(2026-12-24). Designed on `main` at 4ee5aff7. It rests on [map.md](map.md),
on the rulings D661–D671 and on [the probes of cut 0](probes.md). The owner
has also ruled O97: **one installation, on a box the player chooses,
watches every box connected to it; when that box dies, everything it
watched goes dark.** Built so far: cut 0 (§9).

## 1. What you decided

Four calls, each costly to change once built. All four were ruled as
recommended.

| # | Question | Options | Ruled | It blocks | Changing your mind later |
|---|---|---|---|---|---|
| **S1** | **How is a watched thing named?** Alert rules, scenarios and saves store this name. Today: `app.cpu`. | **a.** Same short names, more dots allowed. Cheapest; but in v0.8 a machine `app` and a software module `app` would share a name. **b.** Old names stay; new figures start with what they watch: `box.app.requests`, `journey.shop.checkout.latency`. Two styles side by side. **c.** Rename everything. One style; every scenario and rule rewritten for no gain now. | **b** | every new figure, the alert form, the history | Costly: every rule, scenario and text that quotes a name |
| **S2** | **May new figures appear during a game?** Example: a UPS (battery) ordered in play. Today it can never have a graph or an alert. Bought monitoring works under both answers. | **a.** No: only what the scenario lists at its start. Smaller. **b.** Yes: a new figure is added at the end of the list; one that goes away is hidden, never erased. One more piece of work, late in the version. | **b** | alerts on parts ordered in play and on backup policies the player creates | a to b later: the same five places opened twice. b to a: cheap |
| **S3** | **How often does monitoring read?** An earlier text promised finer readings for some tools. | **a.** Once a minute, for everything. A 20-second spike is averaged away; the minute's highest value can be added later. **b.** Every 10 seconds for some tools: six times the history, which is already near its limit, and alerts, history and charts all reworked. | **a** | the sums, the history, what products promise | a to b: wide work. b to a: takes away something players bought |
| **S4** | **How much slower may a fully monitored game be?** Tried with four figures on every box: the smallest game about a quarter slower (0.4 to 0.5 millionths of a second per tick, for 2 allowed); the largest allowed game 0 to 12 % slower, near its limit. | **a.** Today's limits hold with everything monitored, and a game that buys nothing is no slower. **b.** Looser limits until v0.6.1 (the tick cost). **c.** Do v0.6.1 first. | **a** | the version's release measure | Moderate: a looser limit is hard to win back |

**"Connected"** is also ruled: any path along the map's lines, while the
network lets the tool reach the box. **When a site is cut off,** what is
read by software installed there goes silent unless the player is on that
site; a rented service stays readable from anywhere (D702, §3.2).

**Defaults,** approved with the design:

- Tools for sale are an optional part of a scenario. No existing scenario,
  save or golden replay (recorded reference game) changes unless its
  author adds them.
- The preparation (cuts 0–4) is part of v0.6, not a release of its own.
- Alert rules belong to the game and are free (D668). They survive the
  tool that feeds them; only the figures stop.
- An existing rule is a critical alert, as it behaves today.
- An average is written in the condition: `avg(app.cpu,5m)>80`.
- A provider's service is not hit by a cloud region's outage, unless its
  product says so (one yes/no per product).
- The history is stored in less space, and only for figures that were
  monitored at least once (§3.5).

### 1.1 Verdict on the draft master spec, 2026-12-23

**STRUCTURE OK, with corrections to the text.** The spec's calls fit the
design, and you have since accepted all of its §17. Two parts of the design
were too costly at the largest size and are corrected here (§3.3, §3.5).

**You ruled a: the history file's limit goes from 64 to 128 MiB.** It is
the file that lets a game load without being replayed. Only a very large
game comes near it.

| Option | Largest game, everything monitored | You give up |
|---|---|---|
| **a. Raise it to 128 MiB** (ruled) | 111 MiB file, 122 MB of memory for the 200 allowed | up to 111 MiB of disk for each such game |
| b. Keep 64 MiB, keep fewer days for bought figures | about 5 days instead of 14 | long graphs |
| c. Keep 64 MiB, drop figures | the box figures fit; the journeys' and the outside check's do not | what customers got |

**What was checked**

| | Result | How |
|---|---|---|
| Figures at the largest size (64 boxes, 96 journeys, 16 data) | 183 today; the spec adds 280 on boxes, 288 on journeys, 192 for the check, up to 48 on backups: **about 990** | counted; 820 added figures used below |
| History as stored today | about 324 MiB and 480 MB: does not fit | computed |
| At 9 bytes a reading, this design's first idea | 174 MiB, 189 MB: does not fit | measured on made-up data |
| At 5 bytes for sold figures, 9 for the others | 111 MiB, 122 MB; read back in 0.05 s | measured on made-up data |
| Speed: all the spec's sums and checks | 3.4 to 3.8 µs a tick at the largest size, about 4 % of 84; 0.13–0.15 µs on `api-gateway`; 0.04 µs on `first-server` | measured alone |
| Speed: each check as requests of its own, as first designed | largest size 98–118 → 181–186 µs, for 100 allowed: **breaks S4** | measured, busy machine |
| The check read from its journey instead | same answer and response time as its own requests, with and without customers, a box up or down, on 4 journeys | measured |

- **Speed should fit at the largest size,** if the check is read. The
  margin is thin, and only an idle machine settles it: 84 µs plus 4, plus
  what the tools themselves cost, for 100 allowed.
- **"Loads within 1 s" is not true today at the largest size.** A load
  also replays the time since the last game midnight, up to 23 hours: about
  7 s at 84 µs a tick (computed). The 1 s is measured on a small game.
  v0.6 adds about 0.05 s to it.
- Not counted: hardware statuses. The largest test scenario has no site.
  Under 128 MiB there is room for about 180 more figures.

**The spec's calls, one by one**

| Call | Fits? |
|---|---|
| A journey is watched through its entry box | yes; simpler than a coverage of its own |
| Slow requests logged by the entry box | yes; the flow already computes what is needed, one small function opens it |
| "No requests" as a state | yes; a fifth answer of the gate (§3.1) |
| Hardware sensor sold per site | yes; opens `site` by one command. Its own cut, last (§9), so it can leave the version if you say so |
| Which lines connect | yes; it is what the probe did. A spare box no call uses can carry a tool: tried |
| "Restore tested" in the overview only | yes; removed from §3.7 |
| 3-2-1 counts | yes; a read joining several systems, never on `Game` |
| 128 rules, averages | yes; at most about 70 KB more saved state (computed) |

## 2. The target

### 2.1 Five rules

1. **One gate.** `monitoring` alone says how a figure reaches the player.
   Everything the player gets passes it: screens, rules, history, stream.
2. **A figure is not a tool.** `figures` adds up what happened; `tools`
   says who is watching; `monitoring` lists, gates and judges. None of the
   three does another's job.
3. **What an alert can read is saved.** Never the last tick's results.
4. **What nobody watches costs nothing.** No sum is kept for it. A
   scenario event's condition on a sold figure watches it from the start,
   for the engine alone (D703): buying monitoring never changes the story.
5. **The engine decides what an alert does;** the live server only paces.

### 2.2 The components

| Component | One responsibility | State it owns | Saved in |
|---|---|---|---|
| `sim/figures` (new) | adds up, over the minute, what each watched box and journey did | the current minute's sums, the last minute's readings: requests, errors, response time, disk busy share, logged errors and warnings | the new part, second half |
| `sim/tools` (new) | the monitoring the player bought: which product, where it runs, what it watches, whether it is working | per tool: product, its box or "service", ready time, monthly fee fixed at purchase, provider outage's end; per watched thing: read at least once, read last minute | the new part, first half, appended last, only in scenarios that sell tools |
| `sim/monitoring` (grows) | the list of figures and their descriptions, the gate, the rules | as today, plus per rule: its level, "its figure stopped"; when it averages, its last readings and whether its first minute is partial | its section 10; the readings only for rules that average |
| `sim/boxes` (shrinks) | the boxes and their free basic sensor | as today | unchanged |
| `sim/traffic` (three small openings) | every request | as today | unchanged |

The three openings in `traffic`: reads per box, on a small read type of
its own; a command that sets a box's extra resident memory, like the
existing `SetLost`; one more group of requests, registered last, and in
every game, one that sells nothing included. Only the command goes on the
type `Traffic`, which has 39 methods and stops at 40.

The read type gives two things, each built with its first caller. At cut 2,
a box's resident memory (§3.2). At cut 5, the requests at one box over the
tick, as the figures of master spec §5.1 and §5.3 need them; it leaves out
those that cannot reach the box, which the flow still offers it: a box cut
off shows 0.

### 2.3 The graph

One valid order, low to high; calls go down it only:

```
clock, codec, notice, monitoring
  → boxes → site, disks → boxlife → traffic → workloads, durability, market, books
  → figures (reads traffic, boxlife, boxes)
  → tools   (commands figures, traffic; reads boxlife, site, boxes; charges books)
  → the coordinator (builds the adapters between monitoring and the rest)
```

`monitoring` still imports no system. `tools` and `figures` do not import
it: the coordinator's adapters join them, as for today's seven sources.

### 2.4 Interfaces or direct references

| Boundary | Form | Why |
|---|---|---|
| `monitoring` asks for a value (`Source`) | interface, exists | many implementations; once a minute |
| `monitoring` asks how a figure arrives (`Access`) | new interface, one method | many implementations; once a minute |
| `figures` → `traffic`, `tools` → `figures`, `traffic` | direct | runs every tick; one implementation |
| buying, cancelling, a provider's outage | one new port, `MonitoringPort`, one command each | the rule for all content |

## 3. The knots

### 3.1 The gate (A2, D669)

Every figure is registered with its access; leaving it out for a granted
figure, or giving one to a hidden figure, makes the game refuse to start. A player's read
returns a value **and** how it arrives:

| Answer | When | Shown to the player |
|---|---|---|
| not monitored | no tool covers it | no graph; a tool could show it |
| no reading yet | covered, never read: setup, first minute | waiting |
| stopped | read before, not now | stopped; cause never given |
| nothing to measure | read, but no request in the minute | "no requests" |
| arriving | the last minute was read | the value |

- Several tools on one box: the best answer wins. Best first: arriving,
  nothing to measure, stopped, no reading yet, not monitored.
- **How the answer is made.** `Access` is asked for a figure (the same
  `Ref` its `Source` gets) and a tick, and gives an answer, never a value.
  It never says "nothing to measure". When it says "arriving", the gate
  reads the source: a value is "arriving", no value is "nothing to
  measure". With any other answer the source is not read. A figure nothing
  grants, or of a segment not yet active, is "not monitored", without
  asking. The answers' order in the code is this table's, so the best of
  several is the greatest.
- **A free or sensor figure keeps no memory of having been read,** so the
  clock decides. Its `Access` says "arriving" only if the player can reach
  it and its reading exists. Otherwise it says "no reading yet" before the
  game's first minute has ended, "stopped" after, even on a box down since
  the start. It never gives "nothing to measure".
- **"Has no data" is judged on the answer, not on a missing value** (MS
  §9.3): on a figure something grants, it holds on "stopped" alone. On
  "nothing to measure", "no reading yet" and "not monitored" it is false.
  The free figures behave as today, since "no reading yet" is their first
  minute. An author's `run until` uses the same judgement; on a hidden
  figure, which has no answer, it holds when there is no value, as today.
  Built in cut 5 with the first figure that can give those answers.
- **A rule is judged on "arriving", "nothing to measure" and "stopped"
  alone.** On "not monitored" and "no reading yet" it keeps its state: a
  tool bought again, still in setup, must not resolve an alert that no
  reading has cleared.
- **The game's own figures** (customers, money, tickets, social mentions)
  always arrive: their access cannot be closed. The documents' account of
  customers won and lost is not a figure and does not pass the gate.
  Acceptance is therefore shown with the gate closed on every figure but
  the game's own (D704). A reader inside the engine that needs a figure
  fails loudly when it does not arrive; it never takes 0.
- **Who grants each kind of figure** (the game, a named sensor, a product,
  nobody) is also written by hand in a test's table, never read from the
  registration: a wrong grant, or a figure without a row, fails.
- Sources lose their `player` flag. The omniscient read is a separate
  method of `Monitoring`, beside the player's read, for the author, the
  validator and scenario events. It reads the source alone and ignores
  whether a reading arrives. A sold figure that neither a tool nor a
  scenario condition watches reads "not monitored" there too, without a
  value; an author's `run until` on one is refused `not_monitored`, since
  it would never stop.
- **The gate asks `tools`, never `figures`' watch count.** A scenario
  condition also watches (§3.2), and the player must not learn of it.
- **An author's `run until`** may watch, in the omniscient view, a figure
  the player's read no longer gives. It takes the player's read for a
  figure in the player's view, as today (a box out of the player's reach
  has no data there), and the omniscient read for any other. Tried: with
  the player's read alone, `journey.apdex<0.85` never stops. From cut 5 the
  judgement is told the run's view: in the omniscient one, a sold figure
  the player does not monitor takes the omniscient read; in the player's,
  never: cancelled during the run, it is "not monitored" and no condition
  on it holds, "has no data" included.
- **"Has no data" on a sold figure only an event's condition watches**
  never holds: the engine's own count cannot stop. An author's `run until`
  that asks it is refused `not_monitored` at the start, in either view, as
  for a figure nothing watches: the run would go to the game's end. A
  threshold on it is accepted in the omniscient view. A figure whose tool
  is still in setup is monitored, so both are accepted.
- "Nothing to measure" comes from the figure, the other answers from the
  tool. A threshold is then false, so an alert resolves; it is not
  "stopped", which never resolves one. A backup's "no policy" is the same
  answer with other words.
- A rule on a figure whose tool was cancelled keeps its state and is not
  judged. **Loading a save must check that the rule's figure can be the
  player's, not that it is monitored now:** the probe showed that otherwise
  the snapshot is refused. It can be when something grants it and its
  segment, if any, is active; a rule on a hidden figure, or on a segment
  not yet active, could never have been set, so the save is refused. The
  grant is what may give the figure in this scenario, fixed when the game
  is built and never what covers it now, so a cancelled tool changes
  nothing. A segment never stops being active today; a version that lets
  one stop must relax this check with it. Setting a new rule still requires
  a monitored figure.

### 3.2 Watching: `figures` and `tools`

- A tool covers its boxes from the end of its setup. `tools` tells
  `figures` to watch or stop watching a box; a count per box lets tools
  overlap.
- Each minute, for each covered box, a reading arrives if the tool is
  working, the player reaches its host (a service: always), the network
  joins the host and the box, and the box was up for part of the minute.
  - "The player reaches its host" is `boxlife`'s `PlayerReaches`, the test
    the free figures use: a player on the cut-off site still reads it
    (D702). A cloud region's outage cuts it as it cuts the free figures.
  - "Joins" is asked about both ends. The flow's own reach asks about the
    called box's site alone, which would let a tool on a cut-off site read
    the others.
  - Readings missed during a cut stay a gap; they are never filled in.
- **A scenario event's condition on a sold figure** (D703): when the game
  is built, and again after loading, the coordinator tells `figures` to
  watch each box or journey a condition names, for the whole game. It is
  derived from the scenario, so nothing more is saved, and it alone gives
  the figure no history. The validator accepts the condition only if the
  scenario sells a product that gives the figure (D706); otherwise the
  figure is unknown. So the save part stays absent where nothing is sold.
- **On one of the player's boxes:** working means that box is up. Its load
  is one more set of requests on its own box, in proportion to the boxes
  it watches, plus resident memory. It is modelled as one step on the host,
  so it needs no list of allowed callers (A10) and cannot create a loop in
  the paths. Its request is marked as coming from inside: a cut of its site
  does not stop it. Tools' requests sit in the order of purchase, never in
  the order setups end, or a reloaded game drifts.
- **A service:** no load, a monthly fee; working unless its provider is
  out. It does not depend on the player's boxes nor on where the player
  is, but still cannot read a box cut off from the outside. An outage is
  of one product and leaves the others working; a cloud region's outage
  reaches only a product that says so.
- `meterBox`'s rule ("is this box up for its sums") moves out of the
  coordinator into `figures`, which feeds the fleet's existing sums by a
  command. That command replaces the fleet's `Minute`, which hands out its
  storage: `Fleet` is at 40 methods and gains none. The saved bytes do not
  move.
- **A box's resident memory is worked out in one place,** `traffic`'s read
  per box: its base size, plus from cut 5 its tools' memory. The flow's
  input is filled from it, and `figures` asks it for a box that is up but
  serves nobody. It answers for every box, one no request reaches included,
  which has no entry in the flow's input. If `figures` took the base size
  itself, the gauge of a host cut off would drop.
- **"Connected" is one function** in `tools`, computed from the lines the
  scenario declares between boxes, and not saved, so v0.7.1 (moving boxes)
  only recomputes it. A service's boxes are the player's list, and saved.
- **A journey is watched through its entry box** (the first it calls): no
  coverage of its own.
- **Logged errors and warnings** need care in three places. A request the
  entry box refuses is both its own failure and its journey's: count it
  once. A call that fails because its data was lost fails at that box: it
  counts, though the box admitted it. The slow share is a function `flow`
  exports beside the Apdex, never a second formula.

### 3.3 The outside check

**Read, not sent.** Each tick the flow works out, for every journey, the
share that gets through and the response time, customers or not. The check
adds these up over the minute and judges them. The result is the same as
sending a request (measured), it costs almost nothing, and sending one for
each journey would nearly double the largest game's cost. One request a
minute is no load worth modelling, so it loads no box and counts in no
customer's experience.

A journey's path starts outside, so a site cut off gives "no answer"
(tried, at 3 a.m. with no customer included). A journey of a customer segment not yet active is
not computed, so it has no check. The check belongs to a service tool: a
check run from inside is not an outside check.

### 3.4 Alerts, the speed and the told data loss

- Level and "stopped" are two spare bits of the byte that already holds a
  rule's state, critical being zero: today's rules keep the same bytes.
- A figure that stops never resolves its alert. A "no data" rule fires on
  a stop alone (§3.1), which on the free figures is today's behaviour.
- The engine reports the rules that hold the speed: critical, firing, not
  acknowledged. It reads the rule's state alone: a rule no longer judged,
  its figure not monitored, still holds. The live server drops its own test and keeps only the
  acknowledgements accepted during the tick.
- An action (D664) is later one more field of the rule, run by the
  coordinator through the existing ports.
- **A told data loss** stops a run the way an opened offer does: durability
  reports "told this tick", the coordinator hands it on, the live server
  drops to x1 once and the wait gives the reason. It holds nothing.
- **When several things fall on one tick,** the reason given is the first
  of: critical alert, data loss, warning, offer (D697, D705). A warning is
  a reason for a `wait` only, never for the speed. The live server's wait
  looks at alerts first today and knows no levels: it must tell a
  critical one from a warning.
- An average keeps the rule's last readings (60 at most), saved. It starts
  when the rule is set, so its first period can differ from an average
  read on the graph. **A reading is kept at the minute's end alone:** rules
  are also judged when cash moves, and a reading kept there would count
  its minute twice. A rule set in mid-minute saves a mark that its first
  minute is partial and does not count.

### 3.5 The history

Each figure takes 0.48 MB of memory and 0.33 MiB of snapshot today. Store
a reading as its value and one byte for its state, in two widths: 5 bytes
for sold figures (about 7 digits, more than any screen shows), 9 for the
others, since money must stay exact. Keep a ring only for figures
monitored at least once, match a snapshot's figures by name, and check the
limit when writing. The limit rises to 128 MiB (ruled, §1.1). A
snapshot is a cache: changing it loses nothing.

**The past outlives the monitoring** (MS §7.5). The history read asks
whether the figure is or ever was monitored, never whether it is now alone:
monitored now with no minute ended yet, the series is empty. A figure cancelled gives its past, then minutes "not
monitored". A sold figure never monitored is refused `not_monitored`; a
hidden one, or one of a segment not yet active, stays
`unknown_observable`. The ring starts on the player's read, so a figure
only a scenario condition watches has none. This passes no value round the
gate: each minute was stored as the gate gave it.

On loading, the list of figures is grown (parts added in play) **before**
the snapshot's figures are matched; otherwise the snapshot is refused and
the game replayed whole.

Measured in cut 0 on the largest scenario, 990 figures, 14 days full: the
game holds 113 MiB (118 MB) in memory and its snapshot is 109.6 MiB. **The
200 MB limit is on what the game holds between ticks.** Writing also holds
the snapshot itself for that moment, about 223 MiB in all (computed); that
peak is recorded beside it, without a limit.

Alerts and averages read the engine's own saved value, never this rounded
copy.

### 3.6 Figures that describe themselves

The engine sends, per figure: what it watches (kind and id), the metric,
its label, unit, group, display order, how often it is read, whether it
can stop. Units gain duration and rate. The metrics are one closed table
in `monitoring`. A condition's name may have as many dotted parts as these
names have; today's reader stops at one dot. A `monitoring_rev` number in
the stream tells the screens to reread. The window has its own document in the API, since the main one is
at its ceiling. No screen reads a name's shape any more.

### 3.7 Backups

Figures per data set (age of the newest copy, last run, shipping) are read
from durability's records, which are saved already: no new sum, one
adapter. Data sets are listed in the scenario, so these need no growing
list. Whether a restore was tested, and the 3-2-1 counts, are in the
overview only; the counts join data, places and sites, so they go on a
read-only type of the coordinator's package made for joins.

### 3.8 The hardware sensor for sale

`site` keeps the list of sites its sensor covers, fixed at build today. It
gains one command, "this site is covered or not", called by `tools` when
the sensor is ready or stopped, and again after loading: `tools` saves the
purchase, `site` saves nothing more. The document's statuses follow from
it. The figures do not: they are registered at the start wherever the
sensor is granted or sold, and the gate opens them. The two change
together. On site without a working sensor, the player sees the statuses
in the document, and the figures stay "not monitored".

## 4. The tick and the save

| Step | Today | v0.6 |
|---|---|---|
| Player's actions | set, acknowledge, delete a rule | also buy and cancel a tool |
| Before the network plan | end of pushes | also: tools whose setup ends start watching (one comparison on a quiet tick) |
| Asking for load | journeys, pushes, workloads, transfers | then tools, **last** |
| After the flow | `meterBox`, `addMinute` in the coordinator | `figures` adds the tick for watched things |
| Minute | sensors, market, workloads, the scenario's conditional events, the minute's sums emptied | after the workloads, `figures` closes the minute, then `tools` settles what arrived; **then** the conditional events, so that they judge the minute just ended; then the sums emptied |
| Alerts | "one fired" | "these hold the speed"; "a loss was told" |
| Month | fees | also the tools' fees, like today's service fees |

**The save.** One optional part, appended last: `tools`, then `figures`. On
load, the watch counts (from the tools, and from the scenario's
conditions) and the tools' requests, in the order of purchase, are rebuilt
before the network plan is laid out once, as for pushes.

| | What changes | When |
|---|---|---|
| Existing scenarios | nothing | |
| Golden replays | nothing in the preparation (cuts 0–4). The D669 rule moved none (§10). Streams and results gain fields in the later cuts. The alert log's new entries, "stopped" and "read again", can move the three goldens that hold alert rules, and recorded games whose rule watches a box that went down | cuts 5, 6 |
| Players' saves | the action to set a rule gains a level; old ones read as critical. Saves are disposable until v1.0 | cut 6 |
| Snapshots | rebuilt once | cut 4 |

## 5. Inside the larger parts

| Package | Types (estimate) |
|---|---|
| `tools` | `Tools` (list, commands), `coverage` (what each watches, readings that arrived), `load` (requests and memory), `view`, `codec`: about 500 lines |
| `figures` | `Figures`, `boxSum`, `journeySum`, `view`, `codec`: about 300 lines |
| `monitoring` | the rules leave `Monitoring` for a type of their own, `rules`, with the averages; the list and the gate stay |

### 5.1 The size budget

The owner's condition: "just keep track of game's method number, i don't
want to have it explode again (or any other packages for that mater)", and
"ensure that keeping track of this is bundled into the quality gate".

**In plain words.** Every Go package, and every folder of the screens'
code, gets a planned size for each step of v0.6, and `make quality` fails
when one goes past it by more than a small margin. This holds for every
later version too (`growth.md` §2). Only you raise a planned size. `Game` has no margin, and the three
ways of growing it without its method count moving are counted too. The
check runs since cut 0; the ways round it found at wave 1's review are
closed at wave 2's start (D701, "Ways round" below).

**`sim.Game`, measured at 4ee5aff7.** Its own methods are only part of the
picture, so the check holds six figures (the fields count twice, as
declared and with the embedded groups opened):

| Figure | Today | After cut 1 | 2 | 3–4 | 5 | 6–8 | 9 = end |
|---|---|---|---|---|---|---|---|
| Own methods (ceiling 58) | 58 | 58 | **56** | 56 | 56 | 56 | **56** |
| Fields (ceiling 25; 31 with its embedded groups opened) | 25 / 31 | 25 / 31 | 25 / 32 | 25 / 32 | 25 / 33 | 25 / 33 | 25 / 33 |
| Methods it gets by embedding its read-only views | 196 | 197 | 198 | 200 | 207 | 209 | 210 |
| Code handed the whole `*Game`: 19 functions, 54 function literals | 73 | 73 | 73 | 73 | 75 | 75 | 75 |
| Methods on small types that hold `*Game` | 43 | 43 | 43 | 43 | 44 | 44 | 44 |

The rises: one new save part (2 literals), one port accessor, two new
systems, and the reads the screens need. Methods got by embedding anything
other than the read-only views: none today, none allowed.

**Packages, functions / lines.** "Functions" counts methods and free
functions together, so turning one into the other hides nothing. Tests and
generated files are out. "Today" is measured; the rest is my estimate, a
plan and not a promise. Blank means unchanged.

| Package (methods today) | Today | Cut 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 |
|---|---|---|---|---|---|---|---|---|---|---|
| `sim` (245) | 290 / 6691 | 296 / 6790 | 292 / 6750 | 297 / 6850 | | 306 / 7050 | 308 / 7100 | 311 / 7160 | 313 / 7220 | 317 / 7300 |
| `sim/monitoring` (36) | 47 / 773 | 52 / 860 | 54 / 890 | 62 / 1060 | | | 78 / 1350 | | | 82 / 1420 |
| `sim/figures` (new) | – | | 8 / 140 | | | 22 / 330 | | 24 / 360 | | |
| `sim/tools` (new) | – | | | | | 38 / 560 | | 50 / 740 | | |
| `sim/traffic` (44) | 55 / 922 | | 57 / 970 | | | 58 / 990 | | | | |
| `sim/boxes` (57) | 61 / 491 | | 61 / 500 | 63 / 530 | | | | | | |
| `sim/books` (29) | 32 / 380 | | | | | 35 / 430 | | | | |
| `sim/durability` (480) | 523 / 7681 | | | | | | 525 / 7720 | | 534 / 7930 | |
| `sim/site` (350) | 373 / 4964 | | | | | | | | | 375 / 5000 |
| `flow` (0) | 31 / 922 | | | | | 32 / 940 | | | | |
| `registry` (53) | 95 / 3452 | | | | | 101 / 3600 | | 103 / 3650 | | |
| `scenario` (201) | 261 / 6995 | | | | | 273 / 7300 | | 277 / 7390 | | |
| `content` (201) | 315 / 5163 | | | | | 323 / 5330 | 324 / 5350 | 330 / 5500 | | |
| `session` (76) | 98 / 1864 | | | 100 / 1900 | 112 / 2080 | 118 / 2180 | 119 / 2200 | | | 120 / 2230 |
| `live` (70) | 82 / 1865 | | 81 / 1860 | | | | 84 / 1910 | | | |
| `view` (13) | 70 / 2778 | | | 74 / 2880 | | 82 / 3080 | 83 / 3110 | | 88 / 3230 | |
| `stream` (25) | 54 / 1535 | | | 57 / 1610 | | 58 / 1630 | | | | 60 / 1670 |
| `httpapi` (45) | 84 / 2956 | | | 85 / 2990 | | 88 / 3090 | 89 / 3110 | | | |
| `client` (27) | 33 / 407 | | | | | 34 / 425 | | | | |
| `cli` (33) | 157 / 4412 | | | | | 160 / 4490 | 161 / 4510 | | | |
| `validate` (35) | 101 / 3572 | | | | | 107 / 3760 | | 108 / 3790 | | |
| `avail` (1) | 20 / 688 | | | | | 24 / 840 | | 26 / 890 (estimate) | | |
| `save` (7) | 30 / 804 | | | | 34 / 860 | | | | | |

Cut 10 (the hardware sensor) brings: `sim/tools` 53 / 790, `sim/site`
379 / 5080, `sim` 318 / 7320, `content` 332 / 5540, `avail` 27 / 910
(estimate). Everything else stays as after cut 9, `Game`'s six figures
included.

`avail` at cut 5 is not a guess: the offer the Monitoring screen needs,
written on a scratch copy, came to 24 / 841 (O105).

Every other package stays at its size today; `sim/market` (492 / 5142) is
the largest of those. `tools/quality/shape`, which holds the size check
itself, is planned at 33 / 799, measured with that code in (D693).

**Types near a limit** (40 methods, 20 fields), measured. The existing
check says nothing until 41:

| Type | Methods / fields today | In v0.6 |
|---|---|---|
| `scenario.semantics` 67 / 5, `scenario.decoder` 46 / 2 | listed exceptions | no rise: the tools' block has its own types |
| `session.Session` 57 / 12, `live.Game` 45 / 23, `view.Document` 0 / 35, `validate.Run` 3 / 32 | listed exceptions | no rise: new code on types of its own |
| `boxes.Fleet` 40 / 5, `boxlife.Boxlife` 40 / 6, `site.Parts` 40 / 14 | full | no rise (§3.2) |
| `traffic.Traffic` 39 / 18 | one left | 40 / 19 at cut 5, then full |
| `durability.View` 39 / 1, `durability.restores` 39 / 20 | | `View` 40 at cut 8, then full; `restores` no rise |
| `market.accounts` 39 / 9, `market.pushes` 39 / 12, `market.segments` 38 / 7, `market.offers` 36 / 8 | | no rise |
| `httpapi.Server` 38 / 9 | | 39 at cut 5 |
| `durability.losses` 37 / 11, `durability.transfers` 35 / 18 | | `losses` 38 at cut 6 |
| Fields only: `scenario.Scenario` 20, `hardware.Model` and `durability.restoreState` 19, `flow.BoxOutput`, `registry.Value`, `durability.TransferRec`, `sim.resultReads`, `sim.SegmentStatus`, `view.Segment` 18 | | `Scenario` is full: the products for sale go in its `Catalogue` ("what can be bought"), so it gains none |

**The screens' code, functions / lines, per folder.** "Today" is measured
on `web/` at 4ee5aff7; the rest is my estimate from ux-writer's design.
Blank means unchanged; cuts 1, 2 and 4 change nothing.

| Folder | Today | Cut 3 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|
| `src` (its own files) | 356 / 7599 | 362 / 7700 | 372 / 8050 | 380 / 8250 | 382 / 8330 | 384 / 8420 | 385 / 8440 | 385 / 8460 |
| `src/api` | 49 / 543 | 50 / 560 | 53 / 610 | 54 / 620 | | | | |
| `src/chart` | 5 / 175 | | 8 / 240 | | | | | |
| `src/components` | 425 / 7761 | | 433 / 7920 | 441 / 8080 | | | | |
| `src/components/map` | 260 / 4987 | | 268 / 5110 | 270 / 5140 | | | | |
| `src/components/observability` (new) | – | | 110 / 2500 | 165 / 3500 | 180 / 3800 | 205 / 4250 | 208 / 4310 | 211 / 4380 |
| `src/components/rail` | 331 / 5450 | | | **294 / 4830** | | | | |
| `src/components/rail/box` | 81 / 1516 | | 93 / 1720 | | | | | |
| `src/durability` | 77 / 1238 | | | | | 81 / 1310 | | |
| `src/observability` (new) | – | | 30 / 420 | 36 / 500 | 40 / 560 | | | |
| `src/stores` | 74 / 1197 | 75 / 1215 | 79 / 1290 | 81 / 1320 | | | | |
| `src/views` | 77 / 1976 | | 79 / 2010 | | | | | |
| `scripts` | 3 / 93 | | | | | | | |
| `web/`'s own top-level files, the size rule in (D693) | 11 / 302 | | | | | | | |
| **All** | **1749 / 32837** | | | | | | | **2051 / 39065** |

- **What the two new folders hold.** The window, its graphs, alerts,
  backups and monitoring sections in `components/observability`; pins,
  figure states and purchases, without any drawing, in `observability`. The
  Alerts tab moves out of the side column at cut 6, so `rail` shrinks.
- **Why functions.** The screens have few classes, so "methods" says
  nothing. Counted: every function with a name, and every computed value
  (`computed`), which is how a Vue component hides logic. Small functions
  written in place, inside a call, are not counted: they follow style, not
  size.
- **Why lines.** A Vue file is also a template and styles, which have no
  functions. Blank and comment lines count, as everywhere in the gate.
- **The one to watch** is `stores/game.ts` (60 functions, 1,005 lines): it
  is the screens' `Game`. What v0.6 adds goes in `observability`; the
  folder's row leaves it 7 functions.
- No new file may pass 600 lines: that check exists already.

**How the gate checks it,** for Go and the screens together:

- **One file of limits,** `tools/quality/package-sizes.txt`: the three
  tables above, one row per package or folder and one column per cut, and
  two lines naming the current cut, one for Go and one for `web/`. The
  engine reaches cut 6 a wave before the screens; with a single line,
  either `rail` or `sim/monitoring` would fail in between (D693).
- **Two existing tools measure.** `tools/quality/shape` for Go. ESLint for
  `web/`, through one small rule written in `web/eslint.quality.config.js`:
  no new dependency.
- **One existing tool compares,** `tools/quality/report.mjs`, so the rule
  is written once for both languages. At 600 lines it is full: the size
  part moves to `tools/quality/sizes.mjs` before anything is added.
- `make quality` and `make quality-chunk` both check **every** row, not
  only the changed ones: two parallel chunks can each fit and not fit
  together. Reading `Game`'s embedded methods needs type information; my
  measure took 5 seconds.
- **It fails when** a package or folder passes its planned size plus the
  margin; one has no row, or a row matches nothing; one of `Game`'s six
  figures passes its plan; `Game` gets a method by embedding something
  other than its read-only views.
- **Ways round, closed since cut 0:** every committed code file under
  `web/`, tests apart, must be in a measured folder, whatever its
  extension; `src` may not import from `tests/`; a committed Go file
  outside `cmd`, `internal` and `tools` fails.
- **Ways round, closed at wave 2's start (D701).** Each was planted in a
  copy and passed the check:

  | Way round | What closes it |
  |---|---|
  | Go code under a `testdata/` folder, imported by real code | a measured file, tests apart, that imports a path containing `/testdata/` fails |
  | A hand-typed "Code generated … DO NOT EDIT" header, the easiest way | a generated Go file not on a named list fails; none is committed today |
  | `web/` code importing a file outside `web/`, which the build ships | any relative import that leaves `web/` fails |
  | The import rule silenced by an ESLint comment | a suppressed message of that rule fails |
  | A `.vue` script block whose `src` points elsewhere | the same rule reads that `src` |
  | A type holding `Game` through another struct, a slice or a map; a function taking `...*Game` | the measure looks through them. The holders still count 43, so no plan rises for them |
- **It prints a table** each time: figure, plan, difference, largest type
  or file, `sim.Game` first, then the rest, those over plan at the top.
- **It announces every change of the plan** (D701): each figure raised,
  row added or removed, and "current cut" line moved, against the merge
  base with `main`. It prints and does not fail: it cannot know who
  approved.

**The margin, the same for both: 2 functions or 2 %, and 60 lines or 3 %,
whichever is larger.** So 2 and 60 in a small package, 10 and 230 in `durability`: a
fix with its helper and comments fits, a feature does not. My judgment,
not a measure. `Game` has none, because a fix in it can move code out.

**Who may change the file.** Lowering a figure: anyone. Moving a "current
cut" line, forward only: the first chunk of that cut that changes that
side, Go or `web/`. Raising a figure, or adding a
package or folder that is not in these tables: the owner. As with
`type-exceptions.txt`, the tool cannot tell who edited the file, so it
announces every raised figure, and the wave gate names each to the owner.

**At each wave gate** the wave report carries the table against the
figures before cut 0, and names each package over its plan, even inside
the margin, with the reason. That goes to the owner before the merge.
Growing for a good reason is not a fault; growing unnoticed is.

**Planted faults,** each shown to fail in the tool's tests: a function too
many and a file too long past the margin; a package without a row; a row
without a package; a method, a field, a function taking `*Game`, a literal
taking it, a method on a type holding it, one more each; a method on an
embedded group that is not a view. For the screens: a named function and a
computed value too many; a template too long; a folder without a row; a
row without a folder; a code file with an extension nobody measures; an
import from `tests/`. And one that must pass, on each side: a small fix
inside the margin. From wave 2's start, also each way round of the table
above, and a raised figure that must be announced.

The rules as a builder needs them are in
[docs/quality.md](../../../docs/quality.md), "The size budget".

**Left open at wave 2's gate,** each a deliberate act a reviewer sees, and
not worth a raise of `shape`'s row: in `web/`, an asset named by `new URL`
or a `<template src>` / `<style src>` that leaves the folder; a function
taking `[]*Game`. An edit to the margin, the generated-file list or
`type-exceptions.txt` is not announced: the wave gate reads their diff (M3).

**Not covered:** code that reaches `Game` through an interface or a stored
function, which the ownership check and review still watch; and in `web/`,
the texts of `glossary.json` and the one style sheet, `styles.css`.

## 6. A new system, walked through

*Certificates that expire* (an example, not a proposal). It has its own
package and state. For its figure "days left" it writes one adapter: the
value, and an access that is free, or asks `tools`. It adds a line to the
metrics table. Name, unit, graph, alert, history and pinning then follow,
with no change in `monitoring`, `tools`, `figures` or the screens.

**Fits without opening another part:** a new product, a new figure of an
existing system, a new kind of watched thing, a new source of figures.

**Does not fit:** a figure from something the flow does not know (slow
requests per box opens `flow`); readings under a minute; reading the text
of logs (v0.8); tools that depend on one another.

**Against `growth.md`:** no rule broken. Three additions, signed off with
this design and made there: the one gate (§3), alerts read saved state
only (§5), a figure's description and a list that only grows (§6).

A fourth, signed off the same day and made in its §2: a size ceiling for
every package and every folder of the screens' code, in every version.

Also owed once built, not now: `architecture.md` §3.7 rewritten, a section
for each new package, §4 (tick), §6 (save, snapshot), line 949, a v0.6
line in §7. `docs/adding-a-subsystem.md`: the access and description of a
figure, "saved state only", the group registered last, and the route for
actions on no particular box.

## 7. What the open product questions need

The structure takes any answer to these; they stay the master spec's.

| Question | What it needs from the structure |
|---|---|
| "Connected" (ruled, §1) | one function. One effect to write down: backup storage has no line on the map, so it is not watched (its backups are, by §3.7) |
| O52, O64, O98–O100, cancelled tools | answered by the draft master spec (D676–D683); each fits (§1.1) |
| Handmade monitoring | nothing: it is what every box already shows |

## 8. What it makes easier

- **v0.6.1, tick cost:** sums add up, so they still hold if the flow runs
  less often.
- **v0.7, random events:** a provider's outage is already an event.
- **v0.7.1, moving boxes:** what is connected is recomputed, not saved.
- **v0.7.2, expandability:** a kind brings its metrics as table lines.
- **v0.8, modules:** a module is a new kind of watched thing; names have
  room for it (S1 b); logs gain detail behind the same counts.
- **Automated remediation:** a field on a rule that already has its level
  in the engine.

## 9. The order of the cuts

Riskiest first. If a condition is not met, work stops and comes to you.

| Cut | What | It worked when |
|---|---|---|
| **0. Size check first, then guards and probes** (built) | the first chunk, before any other v0.6 code: package sizes in `make quality` (§5.1). Then tests that pin: the last group of requests, to whose list the tools' group is added at cut 5; what reaches the player; a snapshot over the limit reported when written. Probes of what §10's prototype had not tried, thrown away after. At wave 2's start, before cut 1's code: the ways round the size check closed (D701) | each test fails on a planted fault |
| **1. The gate** | access and status in `monitoring`; every player read through it | closed on every figure but the game's own (D704), nothing answers; every golden identical |
| **2. Who adds up, who holds** | `figures` with `meterBox`'s rule; `traffic`'s read of a box's resident memory; the engine says what holds the speed | goldens identical; `Game` at 56 methods |
| **3. Figures describe themselves** | description, names, units; box sensors apart from boxes; screens stop reading names | registering a test sensor moves no golden; no name parsed in `web/` |
| **4. The history** | less space, by name, limit raised to 128 MiB and checked when writing | the largest scenario with 990 figures, 14 days full: within 200 MB held, the snapshot's own copy while writing apart; its snapshot written, accepted and read back within 1 s, the replay since midnight apart |
| **Stop 1: end of the preparation** (cuts 0–4) | no visible change | you see: nothing moved, the measured cost, and the size table |
| **5. The first tool** | buying, setup, load, death of its box, cancelling, fee, save; request and disk figures | saved and reloaded in setup, in mid-minute, dark and cancelled, the game goes on identically; a scenario event on a sold figure fires on the same tick whether or not the player monitors it, and after a reload (D703); S4's limits hold |
| **Stop 2: the first tool, played** | one tool in one test scenario | you play: buy it, lose its box |
| **6. Alerts** | levels, averages, stopped, told data loss | a stopped figure resolves nothing; a warning leaves the speed alone; a told loss drops it, and is a `wait`'s reason ahead of a warning (D705) |
| **7. Services and the outside check** | service, provider's outage, check | the check fails when the journey does, with no customer online; with a site cut off, a service still reads the others while software installed there is silent, unless the player is on site (D702) |
| **8. Backups' figures** | the adapter, their alerts | a missed backup fires an alert |
| **9. The growing list** | parts added in play | a UPS bought in play, on a site whose hardware is watched, has a status and an alert, through save and reload |
| **10. The hardware sensor for sale** | `site`'s one command, the product | bought, it shows exactly what a granted one shows, through save and reload; not bought, nothing moves |
| **Stop 3: before release** | cost measured on an idle machine | S4's limits hold, everything monitored |

The window is built from cut 5 on, after your review of its specimens.

## 10. Checked by probe

Tried on a scratch copy of the code, since removed. Prototypes: the gate,
`tools` and `figures`, about 400 lines.

| Tried | Result |
|---|---|
| The gate on all player reads | works; all goldens identical. Closed on every figure of four scenarios, nothing leaked. A planted leak was caught (152 failures) |
| D669, a stopped figure never resolves its alert | the golden set, the whole-game set and all 20 recorded playtest games replay identically |
| A tool bought, in setup, working, its box dead, a service added, the service's provider out, both cancelled | each gave the expected answer. A box still up kept its free figures while its bought ones went dark; the firing alert stayed firing |
| Saved and reloaded during setup and in mid-minute | same state afterwards |
| Reloaded after cancelling a tool a rule relied on | **refused**: the fix is in §3.1 |
| Tools' requests before the transfers instead of last | the saved state changes and **no existing test notices**: cut 0 writes that test |
| An outside check at one request a minute | gives a result at 3 a.m. with no customer; fails when the path's first box is down. Too costly at the largest size, and equal to reading the journey (§1.1) |
| Everything monitored, cost per tick | `first-server` 0.40 → 0.51 µs; `api-gateway` 1.81 → 1.93–1.97 µs; largest 84 → 84–94 µs. Short runs, machine in use: an order of size, not a release measure |
| History's size | 183 figures: 60.1 MiB, loads. 439: 143.8 MiB, refused |
| A new package not declared | the existing direction and ownership checks fail, as they should |

**Tried in cut 0** ([probes.md](probes.md) has each result and its limits):
resident memory given to a box; the compact history; the growing list;
averages over a period; moving `meterBox`; the engine-side hold; the told
data loss; a provider's outage as a scenario event; the reload after a
cancelled tool, with §3.1's fix; tools across sites with real hardware; the
pause of the largest snapshot. All work; what they taught is in §3 and §4.

**Read in the code, not run:** the minute's order of §4 with a scenario
condition on a sold figure watched from the start (D703). The probe saw
only the fault it corrects: the event never fired without monitoring.
**Not tried at all:** a site without the hardware sensor, and two parts,
in the growing list; a part that is gone, since nothing in the game removes
one; an outage of one product among several, or one that a region's outage
reaches; a third site.

## 11. What I do not know

- The true cost on an idle machine. `first-server` was already 7.9 % over
  v0.5.0 and never measured again on one (A19). Stop 3 depends on it.
- The largest scenario's margin: 84 µs for 100 allowed, but one run on a
  busy machine gave 139 µs with nothing monitored.
- The cost of a scenario condition on a sold figure: nothing without one;
  with one, a small fraction of §1.1's 3.4–3.8 µs (computed).
- How large the hardware's share of the history gets: the largest test
  scenario has no site. A free figure takes 9 bytes a reading, and 990 of
  them would not fit under 128 MiB.
- Whether the pause at each game midnight is felt in a live game. On a
  quiet machine the longest was 0.29–0.31 s with 990 figures, against
  0.21–0.33 s today, and it comes back every 8.6 s at x10,000. If it is
  felt: write the file outside the game's lock, not tried.
- The same pause and the 223 MiB peak on the VPS: not measured. A small
  server must have that memory free.
- What load and memory make a tool a real choice for the player: balance,
  for the master spec and playtests.
