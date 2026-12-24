# v0.6: the owner's brief

The owner's words of 2026-12-23, in two rounds and one ruling, after the
[pre-spec review](pre-spec-review/). Logged as
[decisions](../../decisions.md) D661–D691; this page stays the record of
what was said. The words come first; how they were read is kept apart
below.

## The owner's words, first round

On the review's recommendations (scope, logs and traces, the capacity
estimate): "ok that's what i had in mind. I'll add some infos."

- **The window.** "The whole observability stuff should have it's own
  window (not the side column dedicated to a box's content). what's
  currently displayed on the side column when an item is selected will
  become "selectable" from this new window. (like pinning graphs we want
  to have quickly on hand). never more than 3 graphs should be available
  thusly. managing observability capacities should be done on that new
  window (installing new "monitoring" softwares or abilities)."
- **Alerts.** "they can be set through this window on each graph / data
  displayers. For example a player may set an alert (warning, with no
  effect) if avg cpu(5m) > 80% and an error (reduce speed to 1x) if it
  goes beyond 95%. i expect that some alerts should be able to trigger
  effects (restarting a server, flushing some cache/logs, etc) to be
  evaluated if its needed."
- **Logs and traces.** "right now should remains "lightweight": just a
  number of error, warning. (types and more details on logs/traces when
  we begin working properly on the software side of things in a later
  version, don't remember which v0.8 maybe ?)"
- **The capacity estimate.** "purely playerland (nothing from the engine
  side compute it). I believe we will have soon (v0.7 ?i'm not sure),
  interaction from the player on the decision board of the company, this
  is where it will be used."
- **Where monitoring comes from.** "i'm open to suggestions: bought,
  services, handmade, each has its own benefits and problems."

## The owner's words, second round

Questions were put back to them, with proposed answers. The numbers are
the owner's; the subject beside each is our note of what it answered.

- **The board meeting.** "i was pretty sure that board meeting (and
  ability for the player to influence the software side of things) to
  occur in v0.7."
- **The rest of the readings.** "agreed for the rest."
- **1, pinned graphs.** "i would say that each box could have it's own
  selection of pinned graphs. We could have a "default pinned" option
  that would propagate the pinning to everyone."
- **2, alerts that act wait for a later version.** "yes"
- **3, the board meeting's version.** "remind me (with one liner) what's
  on the roadmap."
- **4, the three sources of monitoring, as described below.** "agreed."

Then, shown the roadmap and offered v0.7.3: "board meeting then comes to
v1.x".

Asked what software bought for one of the player's boxes watches (O97),
(a) every box connected to it or (b) only the box it is on: "a".

On the structural design's calls, the window in the map's place, the
Alerts tab moved into it, "connected" as any path along the map's lines,
and three additions to the growth rules, all as recommended: "ok agreed;
just keep track of game's method number, i don't want to have it explode
again (or any other packages for that mater)." Then: "ensure that keeping
track of this is bundled into the quality gate".

On five questions, each with a recommendation: "agreed".

1. The history file may go from 64 to 128 MiB.
2. The calls made in the master spec. Calls 1, 2, 5, 6, 7, 9, 19 (its
   prices) and 20 were put in plain words; for the others the owner was
   pointed to the table (its section 17).
3. The size limits become a rule for every version.
4. The screens' code gets the same size check, folder by folder.
5. Two or three people play before v0.6 is built; the owner finds them.

The master spec as a whole was not approved by this; it was the same day,
below.

## The owner's word on the specimens

Asked to approve the master spec, the specimens and two recommendations
together (changing the default pins leaves customised boxes alone, with a
separate "Apply to all boxes"; a box on the map shows its pinned
figures): "approved". Logged as D689 to D691.

## What "agreed" covered, second round

- **The three sources.** *Handmade*: scripts, free, few figures, running
  on the box they watch and dying with it; today's free CPU and memory
  are this level. *Bought*: software on the player's own box, many
  figures, cheaper over time, an upfront price and a setup time, using
  that box's capacity and failing with it. *Service*: hosted by a
  provider, quick to start, surviving the player's failures, able to
  check from outside, a monthly bill growing per box, the provider having
  outages of its own.
- **Alerts:** a warning notifies and leaves the speed alone; a critical
  alert drops it to x1; averages over a period.
- **Logs and traces:** counts of errors and warnings; the detail in v0.8.
- **The capacity estimate:** out of v0.6; the player gives it, the engine
  computes nothing, and it is used at the board meeting.
- **The review's other recommendations:** today's metrics and alerts stay
  free; paid monitoring can be stopped at any time; a figure that stops
  arriving shows as stopped, its alert not as "resolved", and never the
  cause; a data loss the player is told about drops the speed to x1.
- **The scope:** request and disk figures, an outside check, buying and
  cancelling, alerts on backups, the backup overview, no map editing.

## How it was read

Readings beyond the owner's words, marked as such in the decisions:

- The limit of three graphs is per box (D662).
- The owner's "error" alert is named *critical*, the trade's word; an
  error is a log level (D663).
- The warning and critical levels are free, like today's alerts (D668).
- A told data loss drops the speed once and does not hold it (D670).
- Timed silences and forecasts, which nobody asked for, are not in v0.6
  (D661).
- What waits for the board meeting goes to v1.x with it: the capacity
  estimate, a say on pricing, offers the player is only consulted on. The
  say in the service's architecture stays in v0.8 (D671).

## Not said


- Whether a short explanation of a finished game comes before v1.0.
- What else is open is on [the version's page](README.md).
