# arch_gm v0.6 — master spec: observability and alerting

Status: **approved by the owner, with the specimens** (2026-12-23, spec
D689). Written from the owner's rulings and, where
they left a point open, from calls made in their stead and since accepted,
all listed in section 17 and marked *(call)* in the text. The owner's
rulings of 2026-12-24 are written in (D696, D697, D699, D702 to D705), with
two calls to review (D706, D711).
Figures marked *(tuning)* are starting values for scenarios and playtests
to correct.

Companions: the [structural design](design.md), approved by the owner,
which says how the engine is organised for this and is not repeated here;
the [personas](../../personas.md); v0.2's
[access model](../v0.2/access-model.md), which v0.6 keeps (section 14);
the [lexicon](../../../docs/lexicon.md); the design set in
[`ui_ux/`](../../../ui_ux/README.md).

**This document adds to the master specs of [v0.1](../v0.1/master-spec.md)
to [v0.5](../v0.5/master-spec.md), which stay authoritative for all it
does not change.** Nothing described here is built.

## 1. Purpose and objective

Until now everything a player can see is free, and it is little: each
box's CPU, memory and disk usage, and what customers do. A service can be
slow or failing while every box looks healthy. **v0.6 lets the player buy
the means to see, choose where those means run, and set alerts that match
how serious a thing is.**

What the player learns:

- seeing costs money, and what to watch is a choice;
- a calm CPU does not mean a healthy service: a busy disk, slow requests
  or a dead internet line show elsewhere;
- monitoring runs somewhere: on a box of one's own it costs capacity and
  goes dark with that box; at a provider it costs every month and has
  outages of its own;
- silence is not good news: a figure that stopped arriving is not a
  problem solved;
- an alert that can wait is not one that must wake you.

## 2. Scope

**In:**

- request figures, disk activity, counts of logged errors and warnings,
  and an outside check (section 5);
- monitoring bought and stopped during a game, from three sources
  (sections 6 and 7);
- what a figure says when it is missing (section 8);
- alert levels, averages over a period, alerts on figures that stop
  (section 9);
- figures and alerts on backups, and the overview of every policy
  (section 10);
- a data loss the player is told about drops the speed (section 11);
- the observability window, and up to three pinned graphs per box
  (section 12);
- the size check in the quality gate (section 15).

**Out:** editing the map; alerts that act by themselves (restart a
server, flush a cache), for which a rule leaves room; the text, types and
causes of logs and traces, which come with v0.8; timed silences and
forecasts, later; the capacity estimate, which goes with the board
meeting to v1.x; percentiles (the engine has averages); readings finer
than a minute; prices per gigabyte of logs.

## 3. Personas and goals served

The personas are unchanged: U1 Learner (primary), U2 Teacher-Author, U3
Curious Player.

| Goal | What v0.6 brings | Served |
|---|---|---|
| U1.G1 See why a service fails: the cause, and what customers felt | graphs read against each other: requests, response time, errors, disk | more fully; the cause itself is still explained after the game only |
| U1.G2 Practise trade-offs under real constraints: money, time, incomplete information | which source, on which box, for which boxes; what deserves to wake you | full |
| U1.G3 Learn from a finished game | the graphs stay readable at the end | partial: the post-mortem stays v1.0's |
| U2.G1 Get a scenario for a stated lesson by describing it | the game master sells monitoring, sets its price, scripts a provider's outage | full |
| U2.G2 Trust a scenario before students see it | validator warnings; two lines of play compared (section 13) | full |
| U2.G3 Show a game to a group | two graphs over the same hour, on a projector | partial, as before |
| U3.G1 A game with stakes that explains itself | each graph says the question it answers | full |

**Tension settled for this scope.** Going blind in silence (U1.G2)
against U1's boundary, a game that feels unfair: the game says that a
figure stopped, never why, and says at purchase which box the monitoring
runs on and that it goes dark with it.

## 4. Words

The lexicon is authoritative. The terms this document leans on:

- **handmade**, **bought monitoring**, **monitoring service**: the three
  sources; an **installation** is one purchase of either of the last two;
- **host**: the box an installation of bought monitoring runs on;
- **watched**: a box or a journey an installation reads;
- **entry box**: the first box a journey calls;
- **outside check**; **disk busy share**; **logged error**, **logged
  warning**;
- **warning alert**, **critical alert**: never "a warning" alone where a
  logged warning or a notice could be meant.

## 5. The figures

One reading a minute for every figure, kept 14 days from its first
reading, at the largest size too. A reading is the minute's average or
count.

**Visitors a marketing push brings count** like customers in every figure
of a box and of a journey *(call)*: they are real requests.

### 5.1 On a box, sold

| Figure | Name | What it is | Unit |
|---|---|---|---|
| Requests | `box.<id>.requests` | calls arriving at the box, from customers, internal traffic and third parties | per second, one decimal |
| Error rate | `box.<id>.errors` | share of those calls the box itself refused or failed, a call that fails because its data was lost included | percent, one decimal |
| Response time | `box.<id>.latency` | average time a call spends in this box, its waits included, the boxes it calls excluded | milliseconds |
| Disk busy share | `box.<id>.io` | share of the disk's capacity for reads and writes in use, at most 100; boxes with a disk queue only | percent |
| Logged errors | `box.<id>.log_errors` | section 5.3 | per minute |
| Logged warnings | `box.<id>.log_warnings` | section 5.3 | per minute |

### 5.2 On a journey, sold

`journey.<segment>.<journey>.requests`, `.errors`, `.latency`: the whole
journey as its customers get it, every box included; requests that time
out count as errors. **A journey is watched when its entry box is**
*(call)*: the software there is what sees the whole answer.

There is no total over all journeys *(call)*, and no figure per lane: a
lane goes on showing that it exists, marked not monitored. `requires`
and a journey's weight are never shown.

### 5.3 Logged errors and warnings *(call)*

Counts only. No text, no type, no cause.

- **A logged error:** a call the box refused or failed itself, lost data
  included. The entry box also logs each request of its journeys that
  failed further on or timed out. A request the entry box refuses itself
  is one error, not a second one as its journey's failure.
- **A logged warning:** a request answered, but slower than its journey's
  Apdex threshold. It is logged **by the entry box**, the one place where
  a slow journey is known: the engine has no slow requests per box, only
  per journey. Other boxes log no warnings: the figure does not exist for
  them.
- Internal traffic and third parties have no threshold, so they produce
  errors and no warnings.
- A box that is down logs nothing: its count stops, it is not zero.
- Traces add no count of their own before v0.8.

### 5.4 The outside check

For each journey whose entry box a service watches, whether a request made
from outside the company would be answered, and how fast, every minute, at
every hour, customers or not. It is read from what the engine already
computes for the journey; nothing is sent, so it loads no box and counts
in no customer's experience. It does not go through a journey's
prerequisites (login is checked as a journey of its own). A journey of a
customer segment not yet active has no check.

- `check.<segment>.<journey>.answer`: 0 answered, 1 no answer. "No
  answer" when, over the minute, at least half of the requests made would
  fail.
- `check.<segment>.<journey>.latency`: milliseconds, no value while there
  is no answer.
- **An unreachable site gives "no answer",** not a missing figure: that
  is what customers get. The site's box figures stop at the same time,
  unless the player is on that site (section 6 says which go on; spec
  D702).

### 5.5 Free

Everything free today stays free: CPU, memory and disk usage, business
figures, signals, alert rules, both alert levels and averages. New and
free: the figures on backups (section 10), the backup tool's own reports.

### 5.6 Names

Existing names stay as they are. A new figure starts with the kind of
thing it watches, then its id. The server describes each figure (what it
watches, label, question, unit, group, order, whether it can stop,
whether it can be averaged); no client reads the shape of a name.

A figure for something that appears during a game joins the end of the
list: in v0.6, the status of a part ordered in play, on a site whose
hardware is watched or whose sensor is for sale ("not monitored" until it
is bought). A figure that goes away is hidden, never erased.

## 6. The three sources

| | Handmade | Bought | Service |
|---|---|---|---|
| What it is | the scripts already on every box | software installed on a box the player chooses | monitoring hosted by a provider |
| Shows | CPU, memory, disk usage | everything of 5.1 and 5.2 | the same, and the outside check |
| Watches | its own box | the host and **every box connected to it** | the boxes the player lists |
| Pays | nothing | an upfront price | a monthly fee per box listed |
| Ready | from the start | after its setup | sooner |
| Costs its box | nothing | CPU and memory, growing with the boxes watched | nothing |
| Goes dark | with its box | **all of it, when the host is down** or the player cannot reach it | when the provider has an outage |

- **Bought and service show the same figures** *(call)*, sold whole and
  not figure by figure: the choice is about money, capacity and what
  survives a failure.
- **Handmade is what every box already has** *(call)*: nothing to
  install, nothing to stop.
- **Connected** means joined by any path along the map's lines, whichever
  way calls go. A watched box is read only while the network lets the
  installation, or the provider, reach it.
  - **Software installed on a box shows its readings only while the player
    can reach that box,** as for the free figures; a service can be read
    from anywhere (spec D702). So when a site is cut off, what is installed
    there goes silent, unless the player is on that site. A service cannot
    read the boxes of the site cut off, wherever the player is. Minutes
    missed stay a gap: they are not filled in later.
  - The lines that count *(call)* are those the scenario declares between
    the company's boxes, **whether or not a call uses them**. Customers and
    third parties are not a way through: two boxes that only share their
    customers are not connected.
  - So a spare box kept for monitoring, which the trade recommends, works
    if the game master gives it a line. The map then draws that line,
    although no call follows it. A box with no line watches itself only.
- **Backup storage** has no line on the map, so software on another box
  does not watch it. It does not need to be *(call)*: what matters of it
  is whether the backups are there, which section 10 shows for free. A
  service can be bought for a storage box only if one of 5.1's figures
  exists for it; otherwise it is not offered, and the box is not marked as
  missing something.
- **The hardware sensor** is sold as well *(call)*: per site, its own
  product, giving exactly what a scenario's grant of it gives today
  (every part, array and power status of the site). Scenarios that grant
  it still do, free. If the version runs long, this is the first thing to
  leave it.

## 7. Buying, running and stopping

### 7.1 Buying

- **For sale only where the scenario sells it.** An optional block of the
  scenario lists its products, with prices, setup, load and which of them
  a cloud region's outage reaches. Without it nothing is sold and nothing
  changes: every existing scenario, save and recorded game stays as it is.
- **Bought monitoring:** the player picks the host, a server or a
  database. Before confirming, they see the price, the setup time, the
  boxes it would watch and the CPU and memory it would use there. At most
  one installation per host; a second one, on another box, is allowed and
  is how one watches the watcher.
- **A service:** the player lists the boxes. Watching more boxes later is
  another purchase; a box already watched by the same product is refused.
  *(call)*
- At most 16 installations at once. *(tuning)*
- **Too little cash never refuses a purchase** (spec D696): it goes through
  and is booked, as a hardware order is, and the usual cash checks follow.
  A balance below the overdraft is bankruptcy.
- Where two installations read one figure, it arrives as long as either
  reads it.

### 7.2 Starting values *(call, tuning)*

| | Bought | Service | Hardware sensor |
|---|---|---|---|
| Price | $180 once | $15 per box per month | $50 per site, once |
| Setup | 1 day | 15 minutes | 1 day |
| CPU on the host | 2 % of one core, and 1 % per box watched | — | — |
| Memory on the host | 512 MB, and 64 MB per box watched | — | — |

- **Source.** $15 is the lower end of a market leader's infrastructure
  price per host in the project's
  [cost research](../../../docs/research/costs-and-hosting.md) §2.9 ($15
  to $18). **The other figures have no source:** they are set so that the
  choice is real. $180 is twelve box-months, so on six boxes buying pays
  for itself in two months, on two boxes in six. The memory takes about
  900 MB of a 2 GB server for six boxes: affordable, and felt.
- The game master sets all of them per scenario; these are the defaults.

### 7.3 Money

- An upfront price is booked when bought, as a ledger line of its own.
- A service is a service fee: at purchase, the share of the month left;
  then on each 1st, for the month starting. The price is fixed at
  purchase.
- **Stopping** is possible at any time and takes effect at once. Nothing
  is refunded *(call)*: neither the upfront price nor the month begun.
  Installing again is paid again.

### 7.4 Running

- During its setup an installation reads nothing. Its load on the host
  begins with the setup's end.
- The host down, restarting, out of memory, encrypted or being restored:
  everything the installation watched stops. It resumes by itself when
  the host serves again; it is not lost with the host's data. *(call)*
- Too little memory on the host is the player's risk: the purchase shows
  the figure and does not refuse it.
- **A provider's outage** is an event the game master scripts, on a
  product, for a duration. No notice announces it. A cloud region's
  outage reaches a provider only if its product says so; by default it
  does not.

### 7.5 After stopping

Its figures become "not monitored" unless another installation reads
them. Their past readings stay readable, up to 14 days. Rules and pins on
them are kept; the rules are not judged (section 9.3).

## 8. What a figure says

| State | When | Words |
|---|---|---|
| Not monitored | nothing reads it | "not monitored" |
| No reading yet | watched, never read: setup, first minute | "no reading yet" |
| Reading | the last minute was read | the value; zero is a value |
| **Nothing to measure** | it is read, but the minute had no request, so no response time and no error rate exist | **"no requests"** *(call)* |
| Stopped | read before, not now | "stopped", with its last reading |

- **"No requests" is not a stop:** monitoring works, and the requests
  figure beside it reads 0. The graph's line breaks there without the
  marking of a gap that failed.
- **Where several installations read one figure, the best answer shows,**
  best first: a reading, nothing to measure, stopped, no reading yet, not
  monitored.
- **The game never says why a figure stopped.** A crashed box, a site cut
  off, a dead host and a provider's outage read the same. A figure whose
  installation the player stopped is "not monitored", not "stopped".
- The free figures keep today's behaviour; only the word changes.

## 9. Alerts

### 9.1 Levels

- **Warning:** notifies; the speed does not change.
- **Critical:** notifies, drops the speed to x1 and holds it there until
  acknowledged, resolved or its rule deleted.
- **A rule has one level** *(call)*. A graph's form may take a warning
  value, a critical value or both; both make two rules, each listed,
  acknowledged and deleted on its own, and each counted in the limit. The
  owner's example is two rules: `avg(app.cpu,5m)>80` as a warning,
  `avg(app.cpu,5m)>95` as critical.
- A rule given no level is critical, as every rule acts today.
- A warning **does not stop a "run until"**, and **does end a `wait`**
  *(call)*: `wait` is how the command-line player is notified.
- The limit rises from 32 to 128 rules a game *(call, tuning)*: 64 boxes
  with two rules each.
- A rule's level is not edited: it is deleted and set again, as its
  condition is today.

### 9.2 Averages

- `avg(<figure>,<period>)`, with 5, 15 or 60 minutes *(call)*, then a
  comparison as today. For figures read as a quantity on a box or a
  journey; not for money, customers, signals, statuses, backups or the
  check's answer.
- It is the plain average of the minutes' readings, each minute counting
  the same.
- **It is first judged once its period has passed since the rule was
  set** *(call)*: one bad minute is not a bad five-minute average.
- Minutes with no reading or no requests are left out. With none left, a
  threshold is false.
- Comparisons on an error rate take one decimal; the other new figures
  take whole numbers, requests one decimal.

### 9.3 A figure that stops

- **Its alert never resolves because of it.** A rule not firing says that
  its figure stopped, with the last observed value. A firing one stays
  firing, and a critical one goes on holding the speed until acknowledged
  *(call)*. The next reading decides again.
- A rule on an average follows its figure: when the last minute did not
  arrive, it is stopped, whatever older minutes say.
- **Going blind is silent** unless a "has no data" rule watches for it.
  That rule fires on a figure that stopped; not on one with no reading
  yet, with no requests, or no longer monitored *(call)*. On the free
  figures it works exactly as today.
- "No requests" makes a threshold false, so such an alert does resolve.
- A new rule can be set only on a figure that is watched, one still in its
  setup included; otherwise it is refused `not_monitored`. A rule whose
  figure is no longer monitored keeps its state, says so, and is not
  judged; a critical one that was firing holds the speed until
  acknowledged or deleted.
- The alert log records a figure stopping and being read again, for each
  rule concerned.

### 9.4 Room for later

A rule may one day carry an action to run when it fires. v0.6 has none,
and offers none.

## 10. Backups

### 10.1 Figures, free, by data *(call)*

Named by the data they protect and not by policy, since what the player
fears for is the data:

| Figure | Name | What it is |
|---|---|---|
| Age of the newest copy | `data.<id>.backup_age` | minutes since the point in time of the newest copy; for a continuous backup, since the last instant it can restore to |
| Last run | `data.<id>.backup_run` | 0 succeeded, 1 failed, over the data's policies: 1 when any policy's last run failed |
| Shipping | `data.<id>.backup_shipping` | 0 shipping, 1 stopped; only with a continuous policy |

- With a policy and no copy yet, the age counts from the policy's
  creation. With no policy there is nothing to measure: "no policy".
- They repeat what the backup tool reports. **A copy known to be bad does
  not count;** one that is secretly unusable does, since the tool does not
  know. A good age is not a tested backup.
- They never stop: they are reports, not readings of a box.
- Alert rules may watch them, at either level.

### 10.2 The overview

Every data, its policies, their last and next runs, copies, places and
proof, on one screen, read only. Free.

### 10.3 The 3-2-1 rule *(call)*

For each data, the server gives three counts; the screen shows them
beside 3, 2 and 1, without a verdict or a colour:

- **Copies:** the live data, plus each place holding at least one copy of
  it. Fourteen nightly copies in one bucket are one.
- **Kinds of media,** the live data's included: a server's or database's
  disks, a network storage box, object storage, a removable disk.
- **Off site:** places, other than where the live data is, holding a
  copy. A place is a site, or the cloud. **The cloud is one place:** the
  game has one region, and its outage can take the data and its copies
  together. So a company wholly in the cloud reads 0 off site until a copy
  stands on a site. A removable disk counts where it is.

Copies known to be bad are left out; server images are not counted.

## 11. A data loss the player is told about

When the notice that data was lost is given, the speed drops to x1 on
that tick, once, and a `wait` or a "run until" ends, with the data loss as
its reason. It holds nothing: the player may speed up at once, as after an
offer *(call)*. Several losses on one tick make one drop; a critical alert
on the same tick takes precedence and holds as usual. When several fall on
one tick, the one reason given, for the speed and for the `wait` alike, is
the first of: critical alert, data loss, offer (spec D697); the offer
keeps its notice and its badge. A warning alert never gives the speed's
reason; for the `wait` it ranks after the data loss and before the offer
(spec D705), and the answer lists the alert either way. A silent loss
changes nothing and stays silent.

## 12. The observability window

ux-writer's design is the reference
([screens/observability](../../../ui_ux/screens/observability/handoff.md),
[screens/alert-rules](../../../ui_ux/screens/alert-rules/handoff.md),
[screens/backup-overview](../../../ui_ux/screens/backup-overview/handoff.md),
[flows/watch-and-pin](../../../ui_ux/flows/watch-and-pin/handoff.md)).
What the product requires:

- **A third view beside Boxes and Lanes,** in the map's place, holding the
  graphs, the alerts, the backups and the monitoring. The side column's
  Alerts tab moves into it; an alert that fires still shows, and is
  acknowledged, from everywhere.
- **Alerts are set on a graph** or in the alerts section.
- **Pinned graphs:** each box has up to three, shown in the side column,
  and a default selection holds for every box without its own. Pins are
  the player's display, not part of the game or its save.
- Changing the default leaves boxes with their own pins alone; a separate
  "Apply to all boxes" replaces them (spec D690).
- **A box on the map shows its pinned figures.** The default pins are CPU,
  memory and disk usage, so the map looks as today until the player
  changes them (spec D691).
- **Monitoring:** what is for sale and what each source shows, watches and
  costs, before paying; what is installed, on which box, watching which,
  ready when, costing what; installing and stopping. The host is named
  here, and nowhere when things go dark.
- Everything is reachable by the command line too: figures with their
  state, products, installations, buying and stopping.

The owner reviewed and approved the specimens (spec D689).

## 13. Scenarios, validator, playtest

- **At least one new scenario** plays v0.6 and is validated and
  playtested. The game master writes it. It must show:
  1. a failure the free figures do not show, that bought figures do;
  2. a real choice between bought and service, neither being always
     right;
  3. a host that goes down at least once in a way the player can meet,
     with everything it watched going dark;
  4. a use for a warning and for a critical alert;
  5. two lines of play on the author's path: without monitoring it costs
     the company clearly more than the monitoring's price; with it, the
     harm is less. Both sources can win.
- **A performance scenario:** the largest map allowed, everything
  monitored.
- **An event's condition may name a sold figure.** It fires on the same
  tick whether or not the player bought monitoring (spec D703).
- **Validator.** New checks: the products' values; an outage event naming
  a product sold; an event's condition on a sold figure, refused as an
  unknown figure unless the scenario sells a product that gives it *(the
  architect's call, for the owner's review; spec D706)*. The existing warnings on a box or a line nothing uses
  stay silent for a box that can host monitoring and its line, in a
  scenario that sells bought monitoring. New warnings: a price above the starting cash; bought
  monitoring that no host could use to watch another box. The idle player
  buys nothing, so its run is unchanged.
- **The game master's catalogue** gains the products, the outage event and
  tuning notes on section 7.2; **the player's reference** gains the
  figures, levels, averages, states, buying and stopping, and the advice
  to set a "has no data" rule on what one buys.

## 14. Access

No new kind of user. The player buys, stops, sets alerts; someone
watching a game reads everything the player view holds and changes
nothing; the author's omniscient view sees every figure the engine keeps.
A sold figure that neither an installation nor an event's condition
watches is not kept: it reads "not monitored" there too, and an author's
"run until" on it is refused `not_monitored`. So is a "run until" that
waits for "has no data" on a figure only an event's condition watches, in
either view: the engine's own count never stops, so the run would go to
the game's end *(the architect's call, for the owner's review; spec
D711)*. The game master decides what is for sale. The player view never holds a figure nothing reads, one that
only an event's condition watches included: every client gets figures
through one gate, the engine's.

## 15. Structure, size and cost

The [design](design.md) is binding for the components, the gate, the save,
the order of the cuts and its stops for the owner. What the owner ruled
with it:

- **Names:** old ones stay, new ones start with what they watch.
- **The list of figures may grow** during a game, at its end only.
- **One reading a minute** for everything; the earlier promise of finer
  readings is withdrawn.
- **Speed:** today's limits hold with everything monitored, and a game
  that buys nothing is no slower.
- **History:** the limit of the file that keeps it goes from 64 to 128 MiB,
  so that the largest game, fully monitored, keeps its 14 days (about 111
  MiB). Rejected: about 5 days of bought figures, or no history for
  journeys and the outside check.
- **Loading a game:** v0.6 promises only that the history is read back
  within a second. A load also replays the game since its last midnight,
  up to 23 hours: about 7 seconds at the largest size, today as after v0.6
  (computed, not measured).
- **Size, the owner's condition:** "just keep track of game's method
  number, i don't want to have it explode again (or any other packages for
  that mater)", and "ensure that keeping track of this is bundled into the
  quality gate". So the number of `sim.Game`'s methods and the size of
  every package are checked by `make quality`, which **fails** when they
  are exceeded: it is not a report to read. The limits, their margin and
  the mechanism are the [design](design.md#51-the-size-budget)'s. It is the
  version's first piece of work, before any other v0.6 code. **The screens'
  code gets the same check, folder by folder, in that same piece of work,**
  and the size limits are a rule for every version, not for v0.6 alone.

**Existing parts most at risk:** the network flow (its order of
computation is in every saved state); the alert rules and their saved
state; the snapshot, near its size limit; the live server's hold on the
speed; the screens that recognise figures by their names. The design names
the guard for each.

**Why these structural choices** *(in short; the design argues them)*:
one gate, because hiding a figure source by source fails silently; sums
kept only for what is watched, so that unbought monitoring costs nothing;
tools apart from figures, so that a new product or a new figure is an
entry and not a change; saved state only behind an alert, so that a
reloaded game plays the same.

## 16. Definition of done

1. The size check exists in `make quality` before any other v0.6 code, for
   the engine's packages and for the folders of the screens' code (`web/`);
   each of its rules is shown to fail on a planted fault; every later
   chunk passes it; every wave gate runs it and tells the owner, before
   the merge, of any package or folder over its plan, even within the margin.
2. Every existing scenario plays as before, and recorded games replay
   identically, but for the changes the design lists; a game that buys
   nothing is no slower. **One expected difference:** the alert log's new
   entries, "stopped" and "read again", can change recorded games that
   hold alert rules, in their saved state and stream. Such a game may be
   recorded again only when a comparison shows those entries to be the
   only difference: same alerts firing at the same instants, same
   customers, same money. Each one is listed with that proof.
3. Each figure of sections 5 and 10 reads as defined, checked against
   the engine's own quantities; a figure nothing reads reaches no client,
   shown by closing the gate on every figure but the game's own.
4. Bought monitoring and a service can each be bought, run, go dark, come
   back and be stopped, with the money of section 7.3; a game saved in
   setup, mid-minute, dark and stopped goes on identically once reloaded.
5. The host's death stops all it watched and nothing else; the free
   figures of boxes still up go on.
6. The outside check says "no answer" when its journey fails, with no
   customer online, and when a site is cut off.
7. The five states of section 8 are told apart everywhere a figure shows,
   and no cause is given.
8. A warning leaves the speed alone; a critical alert holds it; a stopped
   figure resolves no alert; averages follow section 9.2; both levels on
   one graph work as two rules.
9. A backup missed fires an alert set on its age; the overview gives the
   three counts of section 10.3.
10. A told data loss drops the speed once and ends a wait; a silent one
    does not.
11. A part ordered in play, on a watched site, has its status and can
    carry an alert, through save and reload.
12. The window, the pins and the monitoring section are built from the
    specimens the owner approved, usable by keyboard, with the command
    line able to do the same.
13. The speed limits hold on an idle machine with everything monitored.
14. The scenario of section 13 is validated and playtested; both lines of
    play are on record.
15. Schemas, references and catalogue regenerated; lexicon and declared
    intent in line.

## 17. Calls made in the owner's stead, accepted

Accepted by the owner on 2026-12-23. Calls 1, 2, 5, 6, 7, 9, 19 (its
prices) and 20 were put to them in plain words; for the others they were
pointed to this table. Each may still be changed. The costliest to
reverse once built come first.

| # | Call | Instead of | Changing it later |
|---|---|---|---|
| 1 | A journey is watched when its entry box is | journeys sold apart; or watched when any of its boxes is | costly: coverage, prices, every screen that says why a journey is dark |
| 2 | A slow request is logged by the entry box only | opening the network computation to know slow requests per box; or no logged warnings | costly towards per box |
| 3 | A rule has one level; two values make two rules | one rule holding two thresholds | costly: saved rules, the log, the API |
| 4 | Backup figures are named by data | by policy | costly: every rule and text that quotes a name |
| 5 | Bought and service show the same figures, sold whole; only the service has the outside check | each shows what the other lacks; or figures sold one by one | moderate: products are lists of figures |
| 6 | The cloud is one place in the 3-2-1 rule, so an all-cloud company reads 0 off site; the live data is one of the three | cloud storage beside a cloud database counts as off site | cheap: a count |
| 7 | The hardware sensor is sold, per site | it stays the scenario's only | cheap to drop, moderate to add later |
| 8 | A stopped figure's critical alert goes on holding the speed until acknowledged | it lets go | cheap |
| 9 | "No requests" is a state of its own, and lets an alert resolve | read as stopped, or as zero | moderate: every screen |
| 10 | An average is first judged after one full period; 5, 15 and 60 minutes | judged from the first minute | cheap |
| 11 | "Has no data" fires only on a figure that stopped | also before the first reading | cheap |
| 12 | A warning ends a `wait`, not a "run until" | neither, or both | cheap |
| 13 | A told data loss drops the speed once and holds nothing | it holds like a critical alert | cheap |
| 14 | No refund when stopping; an installation survives its host's restore | a share returned; reinstalled by hand | cheap |
| 15 | A service's list of boxes grows by another purchase | an action to edit the list | cheap to add |
| 16 | Handmade monitoring is what every box has; nothing to install | scripts the player writes for more figures | cheap to add |
| 17 | Backup storage is not watched itself; its backups are | every storage box joined to the map | moderate |
| 18 | A line connects even when no call uses it; customers and third parties never connect | only lines a call follows, which leaves a spare monitoring box blind | cheap: one function |
| 19 | The starting prices, setup and load (7.2); 128 rules; 16 installations | other values | cheap: values |
| 20 | Visitors brought by a marketing push count in box and journey figures | customers only, which would leave a push's load unexplained | cheap |

## 18. Open, and left to later


**For the build to settle, within the design:** the points the design
lists as not probed; the true speed on an idle machine, unknown until
measured, and the condition for release.

**Unanswered by the owner, outside this version:** a short explanation of
a finished game before v1.0.

**Whenever people are available:** two or three play the game
([what to observe](player-sessions.md)). The owner finds them; the build
does not wait. What they show may change words, prices or figures here,
for the parts not yet built.

**Known simplifications:** an average weighs a quiet minute like a busy
one; a call's failure is counted by each box that logs it; the check
passes or fails by the minute; bought monitoring loads its host evenly,
without peaks.

**Later:** alerts that act; silences and forecasts; logs and traces in
detail (v0.8); figures per lane; percentiles; changing an installation's
boxes; monitoring of monitoring by a chain of tools.
