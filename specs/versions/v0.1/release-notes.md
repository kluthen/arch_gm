# arch_gm v0.1: release notes

v0.1 is the headless foundation: no UI yet. It proves the whole chain on
the simplest possible game: a scenario written by the game master is
validated, played live and blind by the playtester through the API, and
replayed identically from its save (master spec §1).

Release gate run on 2026-12-09, on `v0.1-rg` cut from `main` at 39f425e
(all nine waves merged). The owner's end review (G6) and the merge into
`main` are still to come.

## What v0.1 does

- **The engine.** One tick is one game second. Every tick runs the same
  steps in the same order, so a game is deterministic: the same scenario
  and the same player actions always give the same game, down to a state
  hash checked at the end of every game day. Money is kept in whole
  micro-units, never in floating point. x86-64 Linux only.
- **The simplest catalogue and customer model.** One customer segment,
  one application server, one database; the player can restart a box,
  resize it and set alert rules. A crash event, at a fixed time or drawn
  in a time window. Customers have a satisfaction that falls fast on bad
  service and recovers slowly; unhappy customers churn and stop bringing
  new sign-ups. Customers pay monthly; hosting and other expenses are
  paid monthly; the game is lost at bankruptcy (cash below the allowed
  overdraft).
- **Live play.** A local server runs games at x1, x10, x100, x1000 or
  x10,000, or "run until" (as fast as the machine allows, up to an alert
  or a date). There is no pause: leaving the game is the only way to stop
  its clock, and it resumes where it was left, also after a server
  restart. The server writes each game's save after every accepted
  action, on leave, at every game day's end (with a snapshot, so the game
  loads without replaying from the start), at the end and on shutdown.
- **Alerting.** The player sets alert rules on the free basic metrics
  (cpu, memory, no data) and on business figures (customers, cash). A
  firing alert notifies the player and drops the speed to x1, and holds it
  there until the player acknowledges or deletes it.
- **Two ways in.** `archgm game …`, the player's command-line client of
  the server; `archgm author …`, which steps a save file at full speed
  with no server, for the game master and the tests. The player view
  shows only what the player could know; the omniscient view is for
  authors only.
- **The scenario contract.** A versioned YAML format with a generated
  JSON Schema, and a validator that checks it in seven stages: parse,
  schema, references, the idle and healthy runs, each event firing, each
  event felt or unnoticed as it declares, and determinism.
- **The LLM agents** (Claude Code, on the host): the game master writes
  scenarios; the playtester plays them live and blind through the
  player's client; a playtest launcher gives it a server of its own and
  writes the verdict.
- **The first scenario**, `scenarios/first-server/`: Atelier Planning, a
  scheduling service for small architecture practices around Lyon; 10
  customers at EUR 39 a month, EUR 600 in the bank, six weeks from Monday
  8 February 2027; a night crash nobody notices and an office-hours crash
  customers feel. Win: stay in business until 22 March 2027 with at least
  eight customers.
- **The game image**: a Dockerfile that builds the whole game into a
  16 MB image serving it with one command.

## Build and start the game image

The release ships the Dockerfile, not an image: build it yourself.
Nothing is published to a registry. The image is linux/amd64 only.

```sh
docker build -t arch_gm .
docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm
```

The server listens on `127.0.0.1:8765`. Play from the host with the
client (`make build` gives `bin/archgm`), whose default server is that
address:

```sh
bin/archgm game new first-server      # prints the game's id
export ARCHGM_GAME=<that id>
bin/archgm game join                  # the clock starts at x1
bin/archgm game state
bin/archgm game actions
bin/archgm game leave                 # the clock stops
```

Or use the image's own client: `docker exec <container> archgm game …`.

**On another host port**, tell the server its public address, or it
refuses the client (`forbidden_origin`); then point the client at it:

```sh
docker run --rm -p 127.0.0.1:9000:8765 -e ARCHGM_PUBLIC_ADDR=127.0.0.1:9000 -v archgm-data:/data arch_gm
ARCHGM_SERVER=http://127.0.0.1:9000 bin/archgm game list
```

Stopping the container (`docker stop`) is a normal shutdown: every game's
save is written, and a new container on the same `archgm-data` volume
reloads the unfinished games. The image does not include author mode (no
`--author`), the playtest launcher or the LLM agents: those need Claude
Code on the host.

## Measured figures

Machine: armenelos, AMD Ryzen 5 PRO 8640HS (12 threads), Go 1.27.5
(linux/amd64, `GOAMD64=v1`), 2026-12-09 03:02–03:04 UTC. Load average
(1 minute) 1.35 to 1.93 during the runs, falling after the whole-game
fuzzing. Budgets from master spec §17.4.

| What | Budget | Measured |
|---|---|---|
| Mean tick, v0.1 topology (`archgm bench`, the first scenario, six weeks) | ≤ 2 µs (ceiling 10 µs) | 169.5 ns (scenario fixture: 166.4 ns; Go benchmark `BenchmarkTick` 173.3 ns, 0 allocations) |
| Per layer, ns per tick | — | queue 25.6, flow 170.1, minute 4.5, checks 23.9, day 0.0 (timed through a hook, so slower than the plain run) |
| Idle run of a six-week scenario (3,628,800 ticks) | ≤ 10 s | 0.615 s |
| Full validation of the first scenario | ≤ 60 s | 3.33–3.41 s (3 runs) |
| Load and resume from a snapshot | ≤ 1 s | 22.1 ms at day 60, 22.9 ms at day 366 (snapshots of 3.25 MB) |
| Full verified replay of a 60-day game, no snapshot | ≤ 15 s | 1.03 s |
| Live game, achieved speed at x10,000 | ≥ 95% of target | 100.0% (9,999.9 ticks/s); with one subscriber at a 1-minute cadence 100.0%. x1, x10, x100, x1000 also 100.0% |
| A player's request in a live game, at any speed | ≤ 50 ms | median 0.11–0.21 ms from x1 to x10,000, 12.3 ms at max speed; slowest 27.6 ms (at max speed, waiting for the running batch) |
| Memory, one-year game held by the server | ≤ 200 MB | 8.0 MB in use on the heap (Go runtime total 47.4 MB, process 35 MB) |

At this cost a tick is twelve times under its 2 µs target, so the
quiescent macro-step stays unbuilt (master spec §17.4).

Commands: `make bench` and `bin/archgm bench <scenario>`; `archgm validate`
timed; `go test -run '^$' -bench 'LoadFromSnapshot|FullReplay' -benchtime 3x
./internal/session`; `ARCHGM_M4A=1 ARCHGM_M4A_SECONDS=10 go test -count=1
-v -run TestM4aAchievedSpeeds ./internal/stream/`; `ARCHGM_M4B=1 go test
-count=1 -v -run TestM4b ./internal/httpapi/`.

## The first scenario and the first playtest

**The game master's run** (chunk 30): one round of `claude -p --agent
game-master`, 50 turns, 2 min 47 s, **$1.18** (Claude Code's
`total_cost_usd`, 1.1842). The scenario passed the validator at its
first hand-over: the night crash unnoticed (0 customers lost), the day
crash felt (11 lost), the idle run lost with 2 customers. Two warnings,
for the owner to judge: resizing is pointless here (the server's cpu
peaks at 22%), and the runway at zero customers (8.6 months) is longer
than the game, so bankruptcy cannot happen.

**The playtest** (chunk 31, `bin/playtest first-server`, 5 games
allowed): **viable**. One game played, **won blind**: 10 customers
became 13, cash ended at EUR 969, the lowest balance was EUR 600. Before
speeding up, the playtester set eight alert rules, among them "no data"
on both boxes; both crashes woke it through the app's "no data" alert
and it restarted the app within about a minute, losing no customer. It
read only its own briefing and played only through the player's client.
11 min 31 s of real time. Its won game is the reference solution; both
saves replay with verification (42 daily checkpoints match).

**The playtest's cost is an estimate, not a recorded figure** (spec
D168): v0.1's launcher writes the session's output as plain text,
without Claude Code's cost. The estimate comes from the session record
Claude Code keeps on disk (`~/.claude/projects/…/<session>.jsonl`): the
token usage of its 20 API calls (claude-opus-5-5), each counted once,
summed and priced at the API list prices:

| Tokens | Count | Price per million | Cost |
|---|---|---|---|
| input | 42 | $4.00 | $0.0002 |
| cache writes (1-hour) | 25,602 | $8.00 | $0.205 |
| cache reads | 385,044 | $0.20 | $0.077 |
| output | 5,331 | $20.00 | $0.107 |
| **total** | | | **about $0.39** |

(Priced as 5-minute cache writes, $5.00 per million, it would be $0.31;
the record marks them as 1-hour.) From v0.2 the launcher records the
session's cost itself.

## Known limits (master spec §22)

- **Not built yet, by design:** any UI (v0.2); realistic cash timing and
  the full customer model (v0.3); bought monitoring (more sensors, alert
  policies, timed silences, forecasts: v0.6); a quiescent macro-step,
  until a measurement needs it; an OpenCode version of the agents; a
  game-only distribution of scenarios; a published game image; the
  launcher recording the playtest's cost (v0.2).
- **One platform:** x86-64 Linux only. A save is not promised to replay
  identically on another processor type.
- **Nothing is sealed:** whoever runs the game, on the host or in the
  image, can read its scenarios, and so its events.
- **The playtester's blindness** rests on its own server, its settings
  and its instructions; the server's saves (which embed the scenario) are
  on the same machine, outside its sandbox.
- **One player per game** holds only between cooperating clients: there
  are no accounts.
- **No inactivity timeout:** a game whose player goes away without
  leaving keeps running.
- **First-guess customer defaults** (satisfaction fall and rise times,
  churn rates, the starting satisfaction), to be calibrated after more
  playtests.
- **Open for v0.2:** how the UI tells the player an alert is firing, and
  whether closing the UI leaves the game.
