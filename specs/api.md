# Engine API, CLI, HTTP and the state stream

Status: draft v1

One API, one set of JSON documents, three ways in (D24):

- a Go package, `internal/session`, that every client goes through;
- the **CLI**, `archgm`, stateless and file-backed: the test agent, the
  GM, the validator, scripts;
- a **local HTTP/JSON server** with a server-sent-events stream,
  `archgm serve`: the v0.2 UI, and later observers.

The CLI's `--json` output and the HTTP bodies are the same documents.
Every document carries `"api": 1`; its JSON Schemas are generated from the
Go types into `schema/` like the scenario's.

## 1. Session operations

| Operation | Does | Notes |
|---|---|---|
| `new(scenario)` | starts a game at tick 0, paused | loads and checks the scenario (validator stages 1–3) |
| `load(save)` | replays a save to its tick | verifies checkpoints ([saves-and-replay.md](saves-and-replay.md)) |
| `state(view)` | the current view | [visibility-and-availability.md](visibility-and-availability.md) |
| `history(view, observable, from, to)` | a series | player view: minute samples, 14 days |
| `actions(view)` | the available actions | §3 of the same document |
| `act(kind, target, params)` | applies at the current tick | stamped `n`; returns the action's notice, or `action_unavailable` / `invalid_params` |
| `advance(duration)` | runs that many ticks | stops early if the game ends |
| `run(conditions)` | runs until a condition holds | §4 |
| `notices(since)`, `ledger(since)` | the journals | `since` is a tick |
| `result(view)` | the end-of-game result | only once ended |
| `save()` | the save document | [saves-and-replay.md](saves-and-replay.md) |
| `stream(view, cadence)` | the message stream | §6 |
| `set_speed(s)` | live sessions only | §5 |

Errors are JSON documents with a stable `code`, a `message` for people,
and a `path` where it applies. Nothing is coerced: a bad parameter is an
error, not a default.

## 2. CLI — D24

```
archgm validate <scenario.yaml> [--json] [--write]
archgm schema [scenario|save|api|stream]          print a JSON Schema
archgm catalog [--audience gm|player] [--format md|json]
archgm game new <scenario.yaml> --save <game.json>
archgm game state    <game.json> [--json] [--view player|omniscient]
archgm game actions  <game.json> [--json]
archgm game act      <game.json> <kind> [<target>] [--param k=v]...
archgm game advance  <game.json> <duration>
archgm game run      <game.json> --until <condition> [--until ...]
archgm game history  <game.json> <observable> [--from <instant>] [--to <instant>]
archgm game notices  <game.json> [--since <tick>]
archgm game ledger   <game.json> [--since <tick>]
archgm game result   <game.json>
archgm replay <game.json> [--verify] [--stream <out.ndjson>] [--cadence <duration>] [--view ...]
archgm bench  <scenario.yaml> [--days <n>]
archgm serve  [--addr 127.0.0.1:8765] [--allow-omniscient]
archgm version
```

**Stateless and file-backed.** Each `game` command loads the save, replays
it to its tick, does one thing, and writes the save back (atomically:
write then rename). The save file *is* the game; there is no hidden server
state, two commands never race on memory, and every command is a replay,
so the test agent exercises determinism on every call. The cost is a
replay per command, bounded in [quality.md](quality.md) §4; if the
measurement says it is too slow, a state snapshot cache comes in.

**One command at a time per save:** a command takes an exclusive lock
file beside the save (`<save>.lock`) and refuses to run if another holds
it, so two commands cannot silently overwrite each other's actions.

Default output is short readable text for an agent or a person;
`--json` gives the API documents. Times print in UTC and in the segment's
local time. Exit status: 0 success, 1 rejected (unavailable action, bad
parameter, game already ended), 2 usage or I/O error.

## 3. HTTP — D25

`archgm serve` holds games in memory, each driven by one goroutine that
owns its engine; requests are serialised through it.

```
POST   /v1/games                     {scenario: <path or document>} | {save: <document>}  → {id}
GET    /v1/games/{id}                state       ?view=
GET    /v1/games/{id}/actions
POST   /v1/games/{id}/actions        {kind, target, params}
POST   /v1/games/{id}/advance        {duration}
POST   /v1/games/{id}/run            {until: [...]}
PUT    /v1/games/{id}/speed          {speed: 0|1|10|100|1000|10000|"max", until?: [...]}
GET    /v1/games/{id}/history/{observable}?from=&to=
GET    /v1/games/{id}/notices?since=   /ledger?since=   /result   /save
GET    /v1/games/{id}/stream         text/event-stream   ?view=&cadence=
DELETE /v1/games/{id}
```

- **Local only in v0.1:** it binds to the loopback address by default and
  has no authentication (one local player). Binding elsewhere needs an
  explicit `--addr` and prints a warning. Accounts are the online stage's.
- The omniscient view is refused unless the server was started with
  `--allow-omniscient`.
- **Server-sent events, not WebSocket,** for the stream: the stream only
  flows from server to client, actions are ordinary POSTs, SSE needs no
  dependency, reconnects natively (`Last-Event-ID` is the message
  sequence number), and passes proxies. The message format is
  transport-neutral, so a WebSocket transport can be added beside it if
  the UI needs one.

## 4. Run conditions — D24

`run` (and a live session's `speed ... until`) stops after the first tick
at which any condition holds. It always stops when the game ends.

| Condition | CLI form | Evaluated |
|---|---|---|
| a game instant | `time=2027-01-20T12:00:00Z` | at that tick |
| a duration from now | `for=6h` | |
| end of the current day / month | `day-end`, `month-end` | at 00:00 UTC |
| a notice of at least a severity | `notice>=warning` | as notices are emitted |
| a metric threshold | `app.cpu>80`, `db.mem>=90` | at each minute sample |
| a metric gap | `app.cpu=nodata` | at each minute sample |
| customers | `customers<9`, `customers>=20` | when the count changes |
| cash | `cash<100.00` | after each cash batch |

**Conditions only read observables in the caller's view** (D24). A
player watching `app.cpu=nodata` is doing what a player staring at the
gauge would do; they cannot watch latency they have not bought. This is
what lets the test agent play a six-week scenario in a few dozen
commands instead of polling. v0.6's alert rules are the persistent,
live-play form of the same conditions, and buying monitoring widens what
they can watch. Whether one-off watches on the free basic metrics stay
free once v0.6 makes alerting something the player buys is open (O6).

`run` returns the stop reason, the tick, and the notices emitted since it
started.

## 5. Live sessions — D35

A live session (HTTP) runs on its own: the session loop runs ticks in
batches and sleeps to hold the target speed, and measures the achieved
speed (ticks per real second over the last second). It starts paused,
pauses when the game ends or an `until` condition holds, and accepts
actions while running (stamped at the tick in progress when they arrive,
which is the next tick boundary). Speeds: 0 (paused), 1, 10, 100, 1000,
10,000, `max`. No speed drop on alerts in v0.1 ([engine.md](engine.md)
§7).

## 6. The state stream — D26

The stream is a sequence of JSON messages, the same over SSE
(`event: <type>`, `id: <seq>`, `data: <json>`) and in an NDJSON file (one
message per line). It is rendered through a view, like everything else.

| Type | When | Content |
|---|---|---|
| `hello` | first | api version, game id, scenario id and title, start, end, view, the list of observables in the view |
| `frame` | each cadence interval | the span (`from_tick`, `to_tick`), time, status; per box and observable `{min, max, mean, last}` over the samples in the span, or `null` for no data; business figures (customers, MRR, cash, unbilled); live sessions add `speed: {target, achieved}` |
| `notice` | each notice | the notice |
| `action` | each applied action | the log entry |
| `ledger` | each cash entry | the entry |
| `end` | once | the result |

Every message has `seq` (from 1, per stream) and `tick`.

- **Frames carry the span's aggregates, not the last state** (min, max,
  mean, last), so a short outage between two frames is not lost at high
  speed (time-model §4.6).
- **Cadence:** live sessions send a frame about every 100 ms of real
  time; headless streams (`archgm replay --stream`) every `--cadence` of
  game time (default 1m). A headless stream is a pure function of the
  save, the view and the cadence, so it is golden-tested.
- **The omniscient view's frames** add the flow quantities per tick
  aggregated over the span, per box state, satisfaction and accumulators.
- **Observers (online stage)** are more subscribers to the same live
  stream, in the player view; **replay viewers** read
  `replay --stream` output or its HTTP equivalent, with their own speed
  and seeking. A slow subscriber never slows the game: each subscriber has
  a bounded buffer, and one that falls behind is dropped and must
  reconnect.
