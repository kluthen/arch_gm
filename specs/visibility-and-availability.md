# Visibility and availability

Status: draft v5 (2026-12-23, §2's sensors as built, v0.6's rulings in
§6); v4 (2026-12-09, v0.3's player view, §4); v3 (2026-12-08, a segment's UTC offset in the player
view: D136); v2 (live play and alerts). Feeds the master
spec §13; the master spec is authoritative.

Two filters stand between the engine's state and any client. **Visibility**
decides what a client can see; **availability** decides what it can do.
Both are applied by the engine, once, for every client (CLI, HTTP, stream,
playtester), so what the API offers is exactly what a player has: no
more, no less.

## 1. Views — D23

A **view** is a projection of the full state. v0.1 has two:

| View | Who uses it | Sees |
|---|---|---|
| `player` | a human player, the playtester, (later) observers | §2 |
| `omniscient` | the validator, the GM while tuning, tests, debugging | everything, including the event schedule and every flow and customer quantity |

The player view is the default everywhere. The omniscient view must be
asked for explicitly (`--view omniscient`). **The server enforces it:**
it refuses the omniscient view unless it was started with `--author`,
and never in playtest mode ([api.md](api.md) §6). The CLI refuses it
too when the environment variable `ARCHGM_PLAYER_ONLY=1` is set (the
playtest launcher sets it).

## 2. The player view in v0.1

**Visible:**

- the calendar time and tick, the game status, the speed (target and
  achieved) and what holds it at x1;
- the scenario's title and briefing (which describes the company), its
  objectives and their status;
- the architecture: boxes (id, kind, label, size and its specs), lines,
  segments (id, label, price, UTC offset; D136);
- the catalogue entries the scenario makes available, with prices;
- each box's metrics from its sensors: `cpu` and `mem` per minute, or
  "no data", with 14 days of history;
- what the player started: an action's progress ("app restarting, up at
  10:42:30"), the action log;
- customers (count, per segment and in total), monthly recurring revenue
  (count × price), cash balance and the unbilled hosting of the current
  month, each with 14 days of history like the box metrics (D112); the
  ledger;
- what the scenario fixes of its economy: the recurring expense lines
  (id, label, monthly amount) and the overdraft, in the state document's
  `costs` object (`recurring_expenses`, then `overdraft`). They are
  scenario constants, not observables: no alert rule watches them (D111);
- notices ([catalogue.md](catalogue.md) §7);
- the player's alert rules, their alerts' states and the alert log
  ([api.md](api.md) §3);
- the available actions (§3); at the end, the player result.

**Hidden:** whether a box is up or down unless the player's own action
is in progress on it; request rates, latency, errors, Apdex, backlogs,
memory beyond the sensor's percentage; satisfaction and the customer
accumulators; the activity tables and journey parameters (the briefing
may describe them in words); the events, their timing, `gm_notes`, the
seed.

**Absent data is data.** A box that crashed shows "no data" from the
first full minute it is down. That is the one hint v0.1 gives of a crash,
and it is honest: the basic metrics agent runs on the box and dies with
it (the lesson v0.6 develops: monitoring that fails with what it watches).
A player who sets an alert rule on "no data" is woken by it; the player
reference teaches that, without naming any scenario
([agents.md](agents.md) §4).

### Observables and sensors

Every quantity a view can show is an **observable** with a stable name:
`<box>.cpu`, `<box>.mem`, `<segment>.customers`, `customers` (all
segments), `mrr`, `cash`, `unbilled`; the omniscient view adds names such
as `<box>.backlog`, `<segment>.satisfaction`, `journey.apdex`. The player
view contains an observable only if something grants it:

- **business observables** (cash, ledger, customers, MRR, notices, time)
  are granted to the player by the game itself;
- **technical observables** are granted by **sensors**, which are
  registry entries. There are two: `host_metrics_basic`, on every box,
  free, granting `cpu` and `mem` at one-minute resolution and, from v0.5,
  `disk` on a box that holds data; and, from v0.4, `hardware_health`,
  granted by the scenario site by site (§5).

A sensor has its own health: it produces data only while what it runs on
is up and the player can reach it. The set of observables is fixed when
the game starts. v0.6 changes that: §6.

Alert rules ([api.md](api.md) §3) can only watch observables in the
player's view, so an alert never reveals hidden state. In v0.1 they can
watch every player observable with a value: the box metrics, the
customer counts, MRR, cash and the unbilled hosting.

## 3. Availability — D22

The actions offered are the intersection of three layers:

1. **Engine:** the action registry of this build.
2. **Scenario:** `availability.actions` lists the action kinds this
   business can use, and `availability.sizes` the sizes each box may be
   resized to. Nothing is available unless listed. This is where the GM
   says "no SLO mechanics for a ten-customer shop".
3. **Game state:** each action's precondition on the current state
   ([catalogue.md](catalogue.md) §3).

**Rule: a precondition may only depend on what the player can see.**
Otherwise the list of actions would leak hidden state (a "restart"
appearing only when a box is down would announce the crash, and one
disappearing while a box restarts after running out of memory would
announce that). v0.1's preconditions depend only on the player's own
action in progress (D53).

**Availability is game state,** initialised from the scenario. v0.1 never
changes it during play; v0.3's events and accepted opportunities will
**unlock** entries by changing it, which needs no change to the listing.

### The listing

`actions` returns, for the player:

```json
{
  "api": 1,
  "tick": 1234567,
  "actions": [
    {"kind": "restart", "target": "app", "label": "Restart App server", "params": {}},
    {"kind": "resize", "target": "app", "label": "Resize App server",
     "params": {"size": {"type": "enum", "values": [
        {"id": "vm-2", "vcpu": 2, "ram_mb": 4096, "disk_gb": 80, "price_per_month": "30.00"}]}}}
  ],
  "more_locked": true
}
```

- An entry's `label` is words, never the action's id ("Rebuild array
  of App server", "Accept offer: …"; v0.4 MS §10, D392).
- Unavailable actions are **absent**, whatever the layer that removed
  them.
- `more_locked` is true when the engine knows action kinds the scenario
  does not enable: the single inert "more options locked" entry the UI
  shows.
- **Once the game has ended the listing is empty** (`actions` `[]`,
  `more_locked` false), whatever the three layers say: an ended game
  takes no action. An action or an alert action submitted to an ended
  game is refused with `game_ended`, before the listing is checked
  (D115).
- Submitting an action not in the current listing is rejected with
  `action_unavailable` and changes nothing; it is not logged.
- The alert actions are not in the listing: they are always available
  and belong to the engine, not to the scenario ([api.md](api.md) §3).

## 4. v0.3: what the player view gains (D207, D208, D212)

- **Segments:** kind, label, customers (accounts for `contract`), MRR;
  per account: label, users, contract value, term, renewal date,
  invoicing, payment terms. A segment declared `active: false` is
  absent until activated.
- **Signals** (business observables, granted by the game): `<segment>.tickets`
  and `social`, with history; alert rules may watch them, and each
  segment's MRR `<segment>.mrr` likewise.
- **Offers:** the open offers, their text, effects and deadline; the
  answered ones in the log.
- **Cash timing:** receivables and the upcoming 30 days
  ([economy.md](economy.md) §5.6).
- **Objectives** with their `on` or `during`.
- **Hidden** (added): `P`, `G`, `R`, reputation, renewal probabilities,
  the signals' delay lines, prospects not yet converted, the conditional
  triggers and background schedule.
- **Omniscient observables** (added): `<segment>.remembered`,
  `<segment>.worst`, `<segment>.grievances`, `reputation`,
  `<segment>.<journey>.apdex`, `.rate`, `.error_rate`; `journey.*` stays
  for a scenario of one segment with one journey.

**Availability changes during play:** the scenario layer is game state,
initialised from the file and widened by accepted offers' unlock
effects. The listing's entries gain `target_kind` (`box` or `offer`);
`accept_offer` and `decline_offer` are listed per open offer.

## 5. v0.4: sites and hardware (D276, D277)

- **Player view gains:** the sites; the player's location; the asset
  inventory (parts with install and expected retirement dates, spares,
  orders, tickets); part statuses, arrays and power where known; the
  shop. See [sites-and-hardware.md](sites-and-hardware.md) §10.
- **A status is known** only on an attended site (the player there, or
  remote hands) or through sensor `hardware_health`; otherwise it is
  "not known", never "working".
- **No data** from a box the player cannot reach, as from a crashed box.
- **Preconditions** still depend only on what the player can see: any
  part may be swapped or ticketed whatever its hidden status; outcomes
  come back as notices.
- **Hidden** (added): failure instants, URE draws; the omniscient view
  shows them, and why each site box does not serve.
- **The shop's marks** replace the listing's single size enum for site
  hardware: `shown`, `more` with a reason, `hidden` (owner's ruling
  D296).
- **Suppliers and repair tickets** (D298): the company's suppliers and
  every repair ticket with its status, in the player view (master spec
  §12.2).

## 6. From v0.6 (ruled 2026-12-23, not built)

- **Three sources of monitoring** (D667):

  | Source | For | Against |
  |---|---|---|
  | Handmade: scripts on the box they watch | free | few figures; dies with its box |
  | Bought: software on one of the player's boxes | many figures; cheaper over time | an upfront price and a setup time; uses that box's capacity and fails with it |
  | Service: hosted by a provider | quick to start; outlives the player's failures; can check from outside | a monthly bill growing per box; the provider has outages of its own |

  Software on one box watches every box connected to it (D672); bought and
  service show the same figures (D676). In full: the
  [v0.6 master spec](versions/v0.6/master-spec.md) §5–§8.
- **What is free stays free** (D668): today's CPU and memory are the
  handmade level.
- **Bought and stopped during a game** (D661, D667), so figures appear and
  disappear in play: the list grows at its end, and what goes away is
  hidden (D673).
- **A figure that stops arriving** shows as stopped; the game never says
  why it stopped (D669).
- **New figures** (D661, D665): requests, how busy a disk is, an outside
  check, backups, and counts of logged errors and warnings.
