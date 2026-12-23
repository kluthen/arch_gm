# Engine API, CLI, HTTP and the state stream

Status: draft v15 (2026-12-23, §3's conditions as built and v0.6's
rulings, "From v0.6"); v14 (2026-12-14, object storage has no `cpu`/`mem`
metric, spec D529); v13 (2026-12-09, v0.3's additions, §9, spec D201); v12 (2026-12-09, v0.2's release gate: the accepted origins
follow the accepted hosts, and the UI's files are served at any address,
D194; the v0.2 master spec §6 states it); v11 (2026-12-09, wave 7: a playtest server's game from a
body naming no source; a refused creation's codes; a stream's cadence
bounds; `wait` and the stream lift both deadlines; `forbidden_for_player`
the command line's own; local times in `game state` only among the
player commands; the game's end in the live log: D146–D148, D150); v10 (2026-12-09, a player command's game found by a prior
listing; the server's own error codes; `until` at or before the game's
time refused: D143, D144); v9 (2026-12-08, money stop conditions judged after a cash
batch too; the list documents; deleting a game; wave 6's live and
stream calls: D137–D141); v8 (stop conditions checked in a view by the
session, judged at each minute's end and level-triggered; the author
commands' documents, local times, `--param`: D134–D136); v7 (the live
stream built in `stream`, `run --view`, CLI durations, a refused
condition: D128–D130); v6
(`game_ended`'s result in the player
view, history's dating, `step`'s ticks, `replay --json`: D121, D122,
D124; the session's reads and `game_ended`'s result: D117, D118; the server inside a container: D76;
earlier, second review settled: D55, D62, D64).
Feeds the master spec §14; the master spec is authoritative.

The game runs live in a server, at a speed the player sets, and the
player's command-line client is a thin client of that server (D41). One
API, one set of JSON documents, three layers:

- **`internal/session`**, the deterministic game: every operation on a
  game, and the only code that moves its clock, through `step`
  (§1);
- **`internal/live`**, the live driver inside `archgm serve`: it paces
  `step` against the wall clock, and handles joining and leaving, the
  speed, alerts' drop to x1 and the blocking wait (§2–4);
- **the author path**, `archgm author`: commands that step a save file
  at full speed, for the game master, the validator and the tests, never
  for a player (§8).

Every client goes through the session and the view: the CLI, the HTTP
server, the stream and the playtester. The CLI's `--json` output and the
HTTP bodies are the same documents. Every document carries `"api": 1`;
its JSON Schemas are generated from the Go types into `schema/` like the
scenario's.

## 1. Session operations

| Operation | Does | Notes |
|---|---|---|
| `new(scenario)` | a game at tick 0 | loads and checks the scenario (validator stages 1–3) |
| `load(save)` | replays a save to its tick | verifies checkpoints ([saves-and-replay.md](saves-and-replay.md)); starts from a valid snapshot when one is given ([saves-and-replay.md](saves-and-replay.md) §4) |
| `state(view)` | the current view | [visibility-and-availability.md](visibility-and-availability.md) |
| `history(view, observable, from, to)` | a series | a series for every player observable, business figures included, one sample per minute (a business figure's value at the minute's end), 14 days (D112), in either view; any other observable is refused with `unknown_observable`; `from` and `to` are instants and select the samples in [`from`, `to`) (D118); a sample is dated at its minute's start and holds the value at the minute's end, so a `to` at the current instant includes the latest complete minute (D122) |
| `actions(view)` | the available actions | [visibility-and-availability.md](visibility-and-availability.md) §3 |
| `act(kind, target, params)` | accepts an action for the current tick | stamped `n`, applied in tick `n`'s queue phase ([engine.md](engine.md) §3); returns "accepted, stamped tick `n`", or `action_unavailable` / `invalid_params` / `already_pending` (D55) |
| `alert_set(rule, condition)`, `alert_delete(rule)`, `alert_ack(rule)` | the alert actions | §3; stamped and logged like `act` |
| `alerts(view)` | the alert rules and their alerts | §3 |
| `check_condition(view, condition)`, `holds(condition)` | checks a condition on an observable in a view; judges a checked one on the current values | §8's stop conditions; refused as `alert_set` refuses; no game time moves (D134) |
| `notices(since)`, `ledger(since)`, `alert_log(since)` | the journals | `since` is a tick: the entries at or after it (D118) |
| `step(ticks, stop_on_alert)` | runs up to that many ticks | `ticks` at least 1 (0 is refused, `invalid_params`; D122); stops early, after the tick, when the game ends, or when an alert fires if `stop_on_alert` is set; returns why it stopped |
| `result(view)` | the end-of-game result | once ended; before, there is none: a client gets `null`, not an error (D118) |
| `save()` | the save document | [saves-and-replay.md](saves-and-replay.md) |
| `stream(view, cadence)` | the message stream | §7 |

`step` is the only way game time moves: the live driver calls it in
batches paced by the wall clock, the author path calls it at full speed.
The session itself never reads the wall clock.

Errors are JSON documents with a stable `code`, a `message` for people,
and a `path` where it applies. Nothing is coerced: a bad parameter is an
error, not a default. A `game_ended` error also carries `result`: the
game's result in the player view, as `result(player)` gives it (D117,
D121). The operations that change a game take no view, in the CLI or
over HTTP; an author reads the omniscient result with `result`.

## 2. Live games in the server — D41, D42

`archgm serve` holds games in memory, each driven by one goroutine that
owns its session; every request on a game is serialised through it.

### Creating a game

- `POST /v1/games {scenario: "<id>"}` creates a game from
  `scenarios/<id>/scenario.yaml` under the server's scenarios root
  (`--scenarios`, default `scenarios/`). A player names a scenario by its
  id, never by a file path (D46). An author may also send a scenario
  document or a save document ([§6](#6-http)).
- **A playtest server** also takes a body naming no source, `{}`, and
  creates a game of its one scenario: that is what `game new` without an
  id sends. Any other server refuses `{}` `invalid_request`, as every
  server refuses a body naming several sources (D146).
- **A refused creation** (D148): an id the server does not hold is
  `invalid_params`, path `scenario` (on a playtest server, any id but its
  own); an invalid scenario document or save is `invalid_params`, path
  `scenario_document` or `save`; a scenario document over 1 MiB is
  `too_large`, path `scenario_document`. A scenario under the scenarios
  root that fails to load is the server's own fault: `internal_error`,
  logged.
- The new game gets an id `<scenario-id>-<n>` (`n` counts from 1 in the
  server's data directory) and status `stopped`: **it waits for its
  player to join.**

### Joining and leaving

- **One player per game.** `join` starts the clock: status `running`, at
  x1. A game always resumes at x1, whatever speed it had when it was
  left (D42). Joining a game that has a player is refused
  (`already_joined`).
- **`leave` is the only way to stop the clock** (concept notes C31).
  Status goes back to `stopped`, the speed is forgotten, and the server
  writes the save. The game resumes exactly where it was left, at the
  next `join`.
- **A game nobody has joined takes no action.** Reads are answered (a
  returning player sees where the game stands), but actions, alert
  actions and speed changes are refused (`not_joined`).
- **No inactivity timeout.** A joined game runs whether or not any
  client is connected, polling or waiting: a player's thinking time,
  human or agent, does not stop the clock. A client that disappears
  without leaving leaves the game running.
- **The server keeps its games** in its data directory (`--data`,
  default `.archgm/`, git-ignored). On start it reloads every unfinished
  save there (a verified replay, [saves-and-replay.md](saves-and-replay.md)
  §2), each `stopped` until its player joins. A server restart is
  therefore a leave. A save that cannot be read or verified is reported
  in the server's log and left as it is (D139).

### Speed and "run until"

`PUT speed` sets the speed of a running game:

| Speed | Meaning |
|---|---|
| `1`, `10`, `100`, `1000`, `10000` | that many game seconds per real second; x1 is real time and the minimum |
| `max` with `until` | **run until:** as fast as the machine allows until an alert fires, the `until` bound (an instant, or `month-end`, the default), or the end of the game. At the bound the speed returns to x1. |

- **There is no speed 0** and no pause (concept notes C31): a request
  for any value off this ladder is refused (`invalid_speed`).
- While an alert is firing and unacknowledged, any speed other than x1
  is refused with `speed_held`, its message listing the alerts that
  hold it (§3; D139).
- A speed change on a game that is not running is refused
  (`not_joined`, `game_ended`).
- `max` with an `until` instant at or before the game's time is
  refused (`invalid_params`, path `until`): a run until always runs at
  least one tick. `month-end` is always after it (D144).
- **Speed is not game state.** It is not in the save or the state hash,
  and it never changes what a given action log produces
  ([engine.md](engine.md) §7).

### The live loop and how actions are stamped

The game's goroutine runs ticks in **batches**: each batch runs the ticks
the target speed owes since the last one, then serves the requests that
arrived meanwhile, then sleeps to hold the speed. **Every batch stops
after 10 ms of real time,** at any speed (D62): at `max` it runs as many
ticks as fit, and at a ladder speed the machine cannot hold, the ticks
it owed and could not run are dropped from what it owes, never caught up
later in a burst. The game then runs slower than its target, and the
achieved speed (ticks per real second over the last second) shows it.

- **A player request is applied between two batches,** at the tick the
  game is then at: an action, or an alert action, is checked and
  accepted for that tick, stamped with it, and applied in its queue phase
  at the start of the next batch ([engine.md](engine.md) §3). Which tick
  an action lands on depends on real time; the save records it, so the
  game replays exactly.
- **A batch stops early** after the tick at which an alert fires (the
  speed drops to x1 before any further tick), the game ends, or a
  run-until bound is reached.
- Reads (state, history, journals) are served between batches too, so a
  client always sees the state between two ticks.

### Saves written by the server

The server writes a game's save, atomically (write then rename), to
`<data>/games/<game-id>.save.json`:

- when the game is created, so a game nobody has joined yet survives a
  restart and its id is not given again (D139);
- after every accepted player action, alert actions included;
- on `leave`;
- at every daily checkpoint ([engine.md](engine.md) §6), with the day's
  snapshot beside it ([saves-and-replay.md](saves-and-replay.md) §4);
- when the game ends;
- on a normal shutdown (an interrupt or terminate signal): the server
  leaves every running game, writes its save, and records the leave in
  its live log with the reason `shutdown` (D62).

If the server process dies without a normal shutdown, the game resumes
from its last save, at most one game day earlier than where it was.

Beside each save the server appends a **live log**
(`<data>/games/<game-id>.live.ndjson`): every join, leave and speed
change (the player's, the drop to x1, a run-until bound), and the
game's end, each with its tick and the real time. The end line (event
`end`, status `ended`, reason `ended`) carries no result, which the save
records (D139): it closes the last running span, so the real time
played counts up to the end (D150). It is not game state and not part of the save; the
playtest launcher reads it ([agents.md](agents.md) §3).

## 3. Alert rules — D43

The player's own alerts, on what the player can see (concept notes C32,
C33). They watch the free host metrics, the hardware sensor's figures
where a site has it, and the business figures. What v0.6 changes is
under "From v0.6" below.

### Rules

An **alert rule** has an id chosen by the player (an identifier,
[scenario-format.md](scenario-format.md) §3) and a condition:

| Condition | Form | Example |
|---|---|---|
| threshold on a metric | `<box>.cpu`, `<box>.mem` (a server or a database; object storage has neither, v0.5 MS §21.1) or `<box>.disk` (a box that holds data), then `<`, `<=`, `>` or `>=`, then an integer percent | `app.cpu>80`, `db.disk>=90` |
| no data | `<box>.cpu`, `<box>.mem` or `<box>.disk`, then `=nodata` | `app.cpu=nodata` |
| customers | `customers` or `<segment>.customers`, an operator, an integer | `customers<9` |
| signals | `<segment>.tickets` or `social`, an operator, an integer | `social>=3` |
| money | `cash`, `mrr`, `<segment>.mrr` or `unbilled`, an operator, an amount | `cash<100.00` |
| hardware code | `<part>.status`, `<box>.array` or `<site>.power`, then an operator and an integer code, or `=nodata` | `db.array>=1` |

- A condition may name only an observable in the player's view
  ([visibility-and-availability.md](visibility-and-availability.md) §2),
  so an alert never reveals hidden state.
- A threshold compared with "no data" is false: a box that crashed
  resolves its `cpu>80` alert and fires its `cpu=nodata` one.
- A game holds at most 32 rules.

### Evaluation

Rules are evaluated in the last step of a tick, after the game checks,
while the game is still running ([engine.md](engine.md) §3): at every
tick that ends a minute (sensor samples, customer counts, unbilled
hosting), at every tick with a cash batch, and at the tick a rule is
created (against the current values). Evaluation reads only the player
view's values, and its result is game state, in the state hash.

### States

The **alert rule** is the condition the player sets; the **alert** is
its state:

| State | Entered when | Effect |
|---|---|---|
| `resolved` | the rule is created; its condition is false at an evaluation | none; it can fire again |
| `firing` | its condition becomes true at an evaluation | notify the player; drop the speed to x1 |
| `firing`, acknowledged | the player acknowledges a firing alert | no more notifications; no longer holds the speed; it cannot fire again until it has resolved |

Deleting the rule removes it and resolves its alert; setting it again is
the player's decision. There is no timed silence: silences are a feature
of bought monitoring tools, in a later version (D661).

**When an alert fires** it enters the alert log (`alert_log`) and the
stream (an `alert` message, §7). In a live game the speed drops to x1 at
the firing tick, and a blocked `wait` returns (§4). On the author path,
`run` stops on it when asked (§8).

**The speed stays at x1 while any alert is firing and unacknowledged.**
Acknowledging it or deleting its rule releases the speed as soon as the
alert action is accepted, before the tick it is stamped with runs
(D139); it does not restore the previous speed, which the player sets
again.

### From v0.6 (ruled 2026-12-23, not built)

- **Levels** (D663): an alert is a *warning* (notifies, the speed
  unchanged) or *critical* (notifies, drops the speed to x1 and holds it
  as above). Details, with averages and stopped figures: the
  [v0.6 master spec](versions/v0.6/master-spec.md) §9.
- **Averages** (D663): a condition may watch a figure's average over a
  period, such as the CPU's over 5 minutes.
- **A figure that stops** (D669): a rule whose figure stopped arriving
  says so; its alert is not `resolved`.
- **A data loss the player is told about** (D670) drops the speed to x1,
  once, without an alert rule, and ends the wait.
- An alert triggers no action (D664); its shape leaves room for one.

### The alert actions

`alert_set {rule, condition}`, `alert_delete {rule}` and
`alert_ack {rule}` are **player actions**: stamped with the tick they
apply at, recorded in the save's action log, replayed exactly. They are
**always available**: they belong to the engine, not to the action
registry, so a scenario neither lists nor removes them, and without them
nobody could play at speed. The actions listing
([visibility-and-availability.md](visibility-and-availability.md) §3)
lists the scenario's actions on the map; the player reference documents
the alert actions.

Rejected, not logged: `invalid_condition`, `unknown_observable` (not in
the player's view), `rule_exists` (delete it first), `too_many_rules`,
`no_such_rule`, `not_firing` (acknowledging an alert that is not firing
or is already acknowledged), `already_pending` (another alert action on
the same rule was accepted for this tick, [engine.md](engine.md) §3).

### Notices are not alerts

A **notice** is a message the game itself sends (customers lost, a bill,
an action finished): the player does not define notices, and a notice
never changes the speed. An **alert** comes only from a rule the player
set. A player who wants to be woken when customers leave sets a rule on
`customers`.

## 4. The blocking wait — D44

`wait(timeout, since)` blocks until the first of:

| Reason | When |
|---|---|
| `alert` | an alert is firing and unacknowledged, or an alert fired since `since`, even one that has resolved since; at once if either already holds |
| `ended` | the game has ended; at once if it already has |
| `until_reached` | a run-until bound was reached since `since` |
| `stopped` | the game is not running (nobody joined, or the player left); at once |
| `timeout` | the real-time timeout elapsed: default 60 s, at most 300 s |

**`since`** is a game tick (D62): by default, the tick the game was at
when the previous `wait` on this game returned (the server keeps it per
game; before any wait, the tick of the last join). So an alert that
fired and resolved while the player was busy between two waits is never
missed: the speed has dropped to x1 for it, and the next wait returns at
once and says so.

It returns the reason, the tick, the game time, the speed, the alerts
firing, and every alert change (fired, resolved, acknowledged, rule
deleted) and notice since `since`. The timeout exists because an agent's
shell gives up after a few minutes; a wait that times out changes
nothing, and the game keeps running. **Waiting never holds the clock:**
the game runs at its speed whether anyone waits or not.

## 5. CLI — D41, D45

### Player commands: a thin client of the server

```
archgm game new      [<scenario-id>]                         create a game, print its id
archgm game list
archgm game join
archgm game leave
archgm game speed    1|10|100|1000|10000|max [--until <instant>|month-end]
archgm game wait     [--timeout <duration>] [--since <tick>]
archgm game state    [--json] [--view player|omniscient]
archgm game actions  [--json]
archgm game act      <kind> [<target>] [--param k=v]...
archgm game alert    set <rule> <condition> | delete <rule> | ack <rule> | list
archgm game history  <observable> [--from <instant>] [--to <instant>]
archgm game notices  [--since <tick>]
archgm game ledger   [--since <tick>]
archgm game result
```

- **Each command is one HTTP request,** preceded by one `GET /v1/games`
  when the CLI has to find the game itself (below; D143); the CLI holds
  no game state and writes no file.
- `game new` without a scenario id sends a body naming no source, `{}`,
  which only a playtest server accepts, creating a game of its one
  scenario ([§2](#2-live-games-in-the-server--d41-d42)); any other
  server refuses it `invalid_request` (D146).
- **The server** is `--server <url>`, else `ARCHGM_SERVER`, else
  `http://127.0.0.1:8765`. **The game** is `--game <id>`, else
  `ARCHGM_GAME`, else the server's only unfinished game (`stopped` or
  `running`), read from the games listing; with none, or more than one,
  the command is a usage error (exit status 2) naming the unfinished
  games, and sends nothing else.
- `game speed max --until` an instant at or before the game's time is
  refused `invalid_params`, path `until`, as `PUT speed` refuses it;
  `author run`'s `time=` refuses the same instant `invalid_condition`,
  as it refuses any stop condition (D144).
- Under `ARCHGM_PLAYER_ONLY=1` the CLI refuses `--server` (the address
  comes from `ARCHGM_SERVER`, set by the playtest launcher, and without
  it the command is refused rather than sent to the default address),
  the omniscient view, and every author and headless command but
  `version`; these refusals are `forbidden_for_player`, exit status 1,
  with the error document on standard output under a player command's
  `--json`. It is the command line's own code: the CLI refuses before
  sending anything, and no server response carries it (D148).

### Author commands: stepping a save file — D45

```
archgm author new      <scenario.yaml> --save <game.json>
archgm author state    <game.json> [--json] [--view player|omniscient]
archgm author actions  <game.json> [--json]
archgm author act      <game.json> <kind> [<target>] [--param k=v]...
archgm author alert    <game.json> set <rule> <condition> | delete <rule> | ack <rule> | list
archgm author advance  <game.json> <duration>
archgm author run      <game.json> --until <condition> [--until ...] [--view player|omniscient]
archgm author history  <game.json> <observable> [--from <instant>] [--to <instant>]
archgm author notices  <game.json> [--since <tick>]
archgm author ledger   <game.json> [--since <tick>]
archgm author result   <game.json> [--view player|omniscient]
```

Each loads the save, replays it to its tick, does one thing, and writes
the save back (write then rename). Time moves only through `advance` and
`run`, at full speed, so an author can reproduce a game tick for tick.
`author new` removes any snapshot left beside its save by an earlier
game. A `--param k=v` value is read as JSON when it parses, else as a
string; a value of the wrong type is then refused `invalid_params`
(D136).

### Headless tools

```
archgm validate <scenario.yaml> [--json] [--write]
archgm schema   [scenario|save|api|stream|validation-report]  print a JSON Schema
archgm catalog  [--audience gm|player] [--format md|json]
archgm replay   <game.json> [--verify] [--rerecord] [--events] [--stream <out.ndjson>] [--cadence <duration>] [--view ...] [--json]
archgm bench    <scenario.yaml> [--days <n>]
archgm serve    [--addr 127.0.0.1:8765] [--public-addr <host:port>] [--data .archgm] [--scenarios scenarios] [--author] [--playtest <scenario-id> --max-games <n>]
archgm version
```

A `<duration>` on the command line (`advance`, `run`'s `for=`,
`--cadence`, `--timeout`) is written as a scenario's duration is
([scenario-format.md](scenario-format.md) §3), in whole seconds: `90s`,
`1h30m`, `3d` (D130).

Default output is short readable text for an agent or a person;
`--json` gives the API documents: an author command prints the document
its HTTP route returns, a journal entry being the stream message's
content with `tick` and `time`, `act` and the alert actions `{api,
tick}`, `advance` and `run` the step's report `{api, reason, ticks,
tick, time, status, notices}` (D136). In text, times print in UTC and in
the segments' local time, once per distinct offset (the state
document's `utc_offset`), in every author command and in `game state`;
the other player commands print UTC only, each being one request when
only the state document carries `utc_offset` (D147). JSON times are UTC
only. Exit status: 0 success, 1 rejected (unavailable action, bad
parameter, held speed, game already ended), 2 usage, I/O or connection
error.

## 6. HTTP

```
POST   /v1/games                          {scenario: "<id>"} → {id}   (a playtest server also {}; authors also {scenario_document} or {save})
GET    /v1/games                          the server's games (below)
GET    /v1/games/{id}                     state       ?view=
POST   /v1/games/{id}/join
POST   /v1/games/{id}/leave
PUT    /v1/games/{id}/speed               {speed: 1|10|100|1000|10000|"max", until?: <instant>|"month-end"}
GET    /v1/games/{id}/wait                ?timeout=&since=
GET    /v1/games/{id}/actions
POST   /v1/games/{id}/actions             {kind, target, params}
GET    /v1/games/{id}/alerts              the rules and their alerts
POST   /v1/games/{id}/alerts              {rule, condition}
DELETE /v1/games/{id}/alerts/{rule}
POST   /v1/games/{id}/alerts/{rule}/ack
GET    /v1/games/{id}/history/{observable}?from=&to=
GET    /v1/games/{id}/notices?since=   /ledger?since=   /alert-log?since=   /result
GET    /v1/games/{id}/save                authors only
GET    /v1/games/{id}/stream              text/event-stream   ?view=&cadence=
DELETE /v1/games/{id}
```

**The games listing** gives, per game in creation order: `id`;
`scenario` (`{id, title}`); `status` (`stopped`, `running` or `ended`);
`tick` and `time`, where the game stands; and `outcome` and `reason`,
`null` until the game ends, then the result's. Nothing else of the game
or its scenario (D112).

**The lists** are documents, never bare arrays (D138): `{api, tick,
<name>: [...]}`, `tick` being where the game stands when read; the
journals `notices`, `ledger`, `alert_log` (the next read's `since` is
this `tick`), each entry with its `tick` and `time`; the rules
`alerts`. `history` is `{api, observable, unit, samples}`.
`DELETE /v1/games/{id}` returns `{api, id}`: it removes the game in any
status, its stream subscribers closed without `end`, its save, snapshot
and live log removed, nothing written; a playtest server refuses it
(`playtest_limit`); the id is not given again while the server runs
(D140).

**Refusals** are the session's error documents, with an HTTP status set
by their code. The server adds three codes of its own (D143):
`no_such_game` (404), a game id it does not hold, or a deleted one;
`shutting_down` (503), a request reaching a game after the server's
shutdown began; and `internal_error` (500), a failure that is no
refusal, which the server also logs. A refused creation's codes are in
[§2](#2-live-games-in-the-server--d41-d42). `forbidden_for_player` is
not among the server's codes: it is the command line's own
([§5](#5-cli--d41-d45), D148).

### Local only, and guarded — D46, D76

The server has no accounts in v0.1 (one local player), and every game is
played through it, so it guards what it can:

- **Loopback by default.** It binds to `127.0.0.1`; another address needs
  an explicit `--addr` and prints a warning. **Inside a container** (the
  game image, [repository-and-build.md](repository-and-build.md) §7) the server binds the
  container's own interface (`--addr 0.0.0.0:8765`), since the host
  reaches it only through a published port, and the container is
  published on the host's loopback only (`-p 127.0.0.1:8765:8765`): the
  loopback rule then holds at the host. Publishing it on another
  interface exposes it, as a non-loopback `--addr` does outside a
  container.
- **The public address** is the one clients use to reach the server:
  `--public-addr`, else `ARCHGM_PUBLIC_ADDR`, else the bound address.
  It differs from the bound address only behind a published port; the
  game image sets it to `127.0.0.1:8765`.
- **Host and Origin are checked** on every request: the `Host` header
  must name the public address or `localhost` with its port, and an
  `Origin` header, when present, must be the origin of one of those
  (`http://` and the public address, or `http://localhost:<port>`;
  v0.2, D194). Anything else is refused (`forbidden_origin`). This stops another web
  page from sending requests to the server (cross-site request forgery)
  or reading its answers through a rebound domain name (DNS rebinding).
  From v0.2, a server that serves the UI answers a `GET` or `HEAD` for
  a path outside `/v1/` (the UI's public, read-only files) without
  these checks, so a page opened at a wrong address can show its own
  Wrong address explanation (D194; v0.2 master spec §6).
  Request bodies must be `application/json`.
- **Scenarios by id only** for players: the server never opens a file
  path a client sends.
- **`--author`** turns on what only an author may do: the omniscient
  view, downloading a save (a save embeds the scenario, events included),
  and creating a game from a scenario document or a save. Without it,
  those are refused (`author_only`).
- **`--playtest <scenario-id> --max-games <n>`** is the playtest
  launcher's server ([agents.md](agents.md) §3): player access only
  (`--author` cannot be combined with it), one scenario, at most `n`
  games created, and no game deleted (`playtest_limit`).

**Server-sent events, not WebSocket** (D25), for the stream: the stream
only flows from server to client, actions are ordinary POSTs, SSE needs
no dependency, reconnects natively, and passes proxies. A reconnected
stream starts afresh, at `hello` with `seq` 1: the server keeps no past
messages to resume from, so it ignores `Last-Event-ID`, and the client
catches up from the state and the journals (`since`) (D113). The message format is
transport-neutral, so a WebSocket transport can be added beside it if
the UI needs one.

### Limits — D64

Every input is bounded before it is read, so a malformed or hostile
request cannot exhaust the server:

- **Request bodies** are capped with `http.MaxBytesReader`: 64 KiB, and
  16 MiB for an author's game created from a scenario or save document.
  A larger body is refused (`too_large`).
- **Files** are size-checked before parsing: a scenario at most 1 MiB, a
  save at most 16 MiB ([scenario-format.md](scenario-format.md) §1,
  [saves-and-replay.md](saves-and-replay.md) §1).
- **JSON bodies and documents** are decoded with unknown fields refused
  and anything after the document rejected (`invalid_request`).
- **The HTTP server** sets a read-header timeout (5 s), a read timeout
  (30 s), a write timeout (30 s), an idle timeout (120 s) and a header
  size limit (64 KiB). Two responses lift the read and the write
  deadlines for themselves: `wait` extends both to its own timeout plus
  30 s, and the stream clears both, since a stream stays open for as
  long as its subscriber reads. The read deadline must move too: once it
  passes, the server cancels the request's context, which would end a
  `wait` or a stream at 30 s (D148).

## 7. The state stream — D26

The stream is a sequence of JSON messages, the same over SSE
(`event: <type>`, `id: <seq>`, `data: <json>`) and in an NDJSON file (one
message per line). It is rendered through a view, like everything else.

| Type | When | Content |
|---|---|---|
| `hello` | first | api version, game id, scenario id and title, start, end, view, the list of observables in the view |
| `frame` | each cadence interval | the span (`from_tick`, `to_tick`), time, status; per box and observable `{min, max, mean, last, samples}`: `samples` counts the minute samples in the span, the four values aggregate them, each `null` for no data; a span that closes no minute (`samples` 0, as most live frames at low speed) repeats the latest sample, so `null` there means that sample was "no data", never that no minute ended (D113); business figures (customers, MRR, cash, unbilled); live games add `speed: {target, achieved}` |
| `notice` | each notice | the notice |
| `action` | each applied action, alert actions included | the log entry |
| `alert` | each alert change: firing, resolved, acknowledged, rule deleted | the rule, the new state, the observed value, the tick |
| `ledger` | each cash entry | the entry |
| `speed` | live games: each change of status or speed (join, leave, the player's change, the drop to x1, a run-until bound) | status, target speed, reason |
| `end` | once | the result |

Every message has `seq` (from 1, per stream) and `tick`. Within one
tick: `action`, `ledger`, `notice`, `alert`, the `frame` that tick
closes, `end` (by type, not the tick's steps). A box's observables are
aggregated over the span's minute samples, the business figures taken
at its end, the omniscient flow quantities over its ticks; a frame
ending before the first minute has every aggregate `null`, `samples` 0
(D141).

- **Frames carry the span's aggregates, not the last state** (min, max,
  mean, last), so a short outage between two frames is not lost at high
  speed (time-model §4.6).
- **Cadence:** headless streams (`archgm replay --stream`) send a frame
  every `--cadence` of game time (default 1m; at least 1s; without
  `--stream` a usage error, D141). A headless stream is a
  pure function of the save, the view and the cadence (it has no `speed`
  messages), so it is golden-tested. A live stream sends a frame about
  every 100 ms of real time while the game runs (at the end of the
  first batch at least 100 ms after the previous frame, D141), unless
  its subscriber asks for a `cadence` (D62; at least 1 s and at most a
  day of game time, else `invalid_params`, path `cadence`, D148): then
  its frames are cut at the same
  game-time boundaries as a headless stream's, by the same code, and the
  two streams carry the same messages apart from the live-only `speed`
  messages and the frames' `speed` field. That is how the live stream is
  tested against the headless one ([quality.md](quality.md) §1).
- **The omniscient view's frames** add the flow quantities per tick
  aggregated over the span, per box state, satisfaction and accumulators.
- **Observers (online stage)** are more subscribers to the same live
  stream, in the player view; **replay viewers** read
  `replay --stream` output or its HTTP equivalent, with their own speed
  and seeking. A slow subscriber never slows the game: each subscriber has
  a bounded buffer, and one that falls behind is dropped and must
  reconnect.
- **The live stream is built in `stream`** (D128), from what the live
  driver offers its observers on the game's goroutine: the game after
  every tick it runs, each change of status or speed with its reason,
  and the real time of each batch from the driver's clock. `live` never
  imports `stream` ([repository-and-build.md](repository-and-build.md) §1), only `live`
  reads the wall clock, and a game with no subscriber has no observer
  to call.

## 8. The author path: stepping and its stop conditions — D45

Under a live clock an action lands on a tick that depends on real time,
so neither a test nor the game master can reproduce a game by playing it
live. The author path steps instead: `archgm author advance` runs a given
duration, and `archgm author run` runs until a stop condition holds,
both at full speed over a save file. Tests also replay hand-written
action logs (saves written by hand, [saves-and-replay.md](saves-and-replay.md)
§3). Stepping is never offered to a player: the server has no stepping
endpoint, and the player-only CLI refuses `author` commands.

**Stepping runs past a firing alert** (D62). An alert fires on the
author path as it would live (it enters the alert log, and its state is
game state), but nothing drops a speed there: `advance` runs its whole
duration whatever fires, and `run` stops on an alert only when `alert`
is one of its conditions.

`run` stops after the first tick at which any condition holds, and
always when the game ends:

| Condition | CLI form | Evaluated |
|---|---|---|
| a game instant | `time=2027-01-20T12:00:00Z` | at that tick |
| a duration from now | `for=6h` | |
| end of the current day / month | `day-end`, `month-end` | at 00:00 UTC |
| a notice of at least a severity | `notice>=warning` | as notices are emitted |
| an alert fires | `alert` | at alert evaluation |
| a metric threshold | `app.cpu>80`, `db.mem>=90` | at each minute's end |
| a metric gap | `app.cpu=nodata` | at each minute's end |
| customers | `customers<9`, `customers>=20` | at each minute's end |
| money: cash, MRR, unbilled hosting | `cash<100.00`, `unbilled>=500.00` | at each minute's end and after each tick with a cash batch (D137) |
| any observable (omniscient view) | `journey.apdex<0.85` | at each minute's end |

`run` judges its conditions in the view `--view` names, the player view
by default ([visibility-and-availability.md](visibility-and-availability.md)
§1; D129). In the player view a condition reads only player observables;
in the omniscient view it may read any numeric observable
(`journey.apdex<0.85`, `bakeries.satisfaction<0.7`). `run` returns the
stop reason, the tick, and the notices emitted since it started. A
condition outside these forms, or naming an observable outside the view,
is refused as an alert condition is (`invalid_condition`,
`unknown_observable`) before any tick is stepped, and the save is left
unchanged (D130).

Conditions on an observable take the alert conditions' forms and limits;
a number-unit observable (omniscient only) takes a decimal limit,
compared exactly with the value against the nearest binary64. The
session checks them in the view and judges them with the alert rules'
own code (D134). They are judged where alert rules are evaluated: at
each minute's end, and conditions on money (`cash`, `mrr`, `unbilled`)
also after each tick with a cash batch, since billing runs in the tick
that starts at 00:00 UTC on the 1st, the first of a minute (D137); they
are level-triggered (one already true stops the run at the first point
it is judged at which it still holds); a run steps at least one tick, so `time=` at or
before the game's time and `for=` under one second are refused (D135).

## 9. v0.3: what the API gains (D201)

All additive: **`api` stays 1**. The state document gains v0.3's player
view (visibility-and-availability §4); the listing gains `target_kind`
and the offer actions; the notices gain their kinds with fields; frames
carry the new observables; alert rules may watch `<segment>.tickets`,
`social` and `<segment>.mrr`. The player's CLI acts on an offer as on a box
(`archgm game act accept_offer big-deal`). Refusal codes unchanged: an
answer to a closed offer is `action_unavailable`.

An offer opening drops the speed to x1 (reason `offer`, in the `speed`
message), and the blocking wait gains the reason `offer`
([opportunities-and-events.md](opportunities-and-events.md) §7, D219).
