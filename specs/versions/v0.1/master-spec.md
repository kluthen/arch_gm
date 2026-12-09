# arch_gm v0.1 — master spec: the headless foundation

Consolidated 2026-12-07 from the spec tree's drafts, under the owner's
delegation; **revised 2026-12-08** to apply the owner's rulings (the game
runs live in a server, no pause, player alert rules) and two independent
reviews (the business mechanics and the whole spec); **settled
2026-12-08** on the second global review and the dependency check, and
approved for the build plan under the owner's delegation; **revised
2026-12-08** on the owner's last rulings: one supported platform,
x86-64 Linux, with no ARM support (section 6.5), a development
container, and a Dockerfile for the whole game (sections 5.6, 5.7);
`Exp`'s accuracy test corrected during the build (sections 6.5, 17.1);
the UTC offset made a value of the format (sections 10.3, 11.2) and the
versions given a package of their own (section 5.1), after wave 1;
at wave 3's preflight, `content`'s and `registry`'s imports (section
5.1), the daily checkpoint taken once the whole tick has run
(sections 6.2, 6.3, 6.6) and `base_mem_mb` checked against the sizes'
RAM (sections 11.1, 12.1); at wave 4's preflight, `journey` reserved
as an identifier (section 10.3), the briefing as where the company is
described (section 13.2) and the validation report's schema in
`archgm schema` (section 14.5); at wave 6's preflight, the live stream
built in `stream` (section 14.7), `author run`'s view, the command
line's durations and a refused stop condition (sections 14.5, 14.8),
and an author command's snapshot (section 15.4); at wave 7's
preflight, the server's own error codes (section 14.6), a player
command's game found by a prior listing and an `until` bound at or
before the game's time (sections 14.2, 14.5), and a playtest whose
session ended early (section 16.3); during wave 7, a playtest server's
game created from a body naming no source, the codes of a refused
creation and of a stream's cadence, the deadlines `wait` and the stream
lift, the command line's own `forbidden_for_player`, and local times
printed by `game state` alone among the player commands (sections 14.2,
14.5, 14.6, 14.7), the game's end in the live log (section 14.2) and
the playtest's `briefing.md` written from the scenario (section 16.3);
after wave 8, the playtest's sandbox outside the repository, what its
session is handed, and no MCP server in it (section 16.3), and a
scenario ending after a 1st (section 16.2).
This document is
the authoritative v0.1 specification; the topic drafts it was built from
feed it and no longer override it. Companions: the
[access model](access-model.md) and the
[first scenario's brief](first-scenario.md).

This document is self-sufficient: it carries no reference into the spec
tree's registers. Where it cites the research notes (for example
"simulation-models §8"), those are the notes in `docs/research/`, given
as sources, not as required reading.

## 1. Purpose and objective

arch_gm is a teaching game about service architecture and site
reliability engineering. The player runs an online service that starts
as one server, one database and ten customers. Customers pay while the
service serves them well and leave when it does not; the game is lost
when the cash runs out. An LLM game master writes each scenario (the
company, its customers, the budget, the events to come); from there a
deterministic engine plays it out, live, at the speed the player sets,
and every game replays exactly from its scenario and the player's
actions.

**v0.1 builds the foundation, headless, before any theme:** the engine,
its API, a hardened scenario contract, the game master and its skills, a
playtester that plays through the API like a human player with its own
skills, the simplest catalogue, and the simplest customer model. Its
objective is to prove the whole chain on the simplest possible game:
**a scenario written by the game master is validated, played live and
blind by the playtester through the API, and replayed identically from
its save.**

What the player learns in v0.1: that a server has limits, that crashes
happen, that only the failures customers perceive count, that customers
who suffer leave and take the cash with them, and that seeing a problem
in time takes an alert.

## 2. Scope

**In v0.1:**

- the Go engine: integer tick clock (1 tick = 1 game second), fixed step,
  layered cadences, seeded random streams per source, the arithmetic rules
  that make replays identical on the one supported platform (x86-64
  Linux), the flow model for a
  customer segment → server → database path, the cost per tick measured,
  an action log stamped by tick, golden replays
  (sections 6, 7, 15, 17);
- **live play:** games run in a local server at a speed the player sets,
  from x1 to x10,000 and "run until"; no pause, leaving the game is the
  only stop; joining and leaving; the server writes the saves (sections
  6.7, 14.2);
- **player alert rules** on the free basic metrics and the business
  figures: firing, resolved, acknowledged; a firing alert drops the speed
  to x1 and holds it there until acknowledged; a blocking wait for
  clients (sections 14.3, 14.4);
- the API: a Go session package; a local HTTP/JSON server with a
  server-sent-events stream, guarded against other web pages; a
  command-line client of that server for players; author commands that
  step a save file deterministically, for the game master and the tests;
  read state, act, list available actions, visibility rules, a
  tick-stamped state stream (sections 13, 14);
- the scenario contract: a versioned format, extensible registries,
  availability declarations, a validator that runs the scenario and
  checks every event, loud rejection of anything unknown (sections 10,
  12);
- the simplest catalogue: one self-serve customer segment, one server,
  one database; restart and resize; a crash event, fixed or windowed;
  three objective types (section 11);
- the simplest customer model and economy: satisfaction, churn by cause
  and acquisition for one segment; monthly subscription revenue, monthly
  costs, a starting balance, bankruptcy; money as integers (sections 8,
  9);
- the game master and the playtester as Claude Code agents with skills,
  their references generated from the registries; a playtest launcher
  that gives the playtester a server of its own (section 16);
- the simplest scenario ever, written by the game master, validated and
  playtested (section 18);
- a development container describing the one build environment, and a
  Dockerfile that builds the whole game, scenarios included, into an
  image that serves it with one command (sections 5.6, 5.7).

**Out of v0.1:** any UI (v0.2); accounts, hosting, observers attached to
a live game, an online game master (after v1.0); everything beyond the
simplest catalogue and customer model: several segments or journeys,
contracts, signals such as tickets, opportunities, marketing pushes,
background or conditional events (v0.3); sites and hardware (v0.4);
backups and data (v0.5); bought monitoring: more sensors, alert policies
(what a firing alert does, keeping the speed for instance), timed
silences, forecasts (v0.6); more boxes, load balancers, caches, retries
(v0.7); deploys and maintenance (v0.8); hosting models and rate cards
(v0.9); regions (v0.10); SLI/SLO/SLA (v0.11); third parties (v0.12);
security (v0.13). Where each of these plugs into the v0.1 design is
section 19.

## 3. Personas and goals served

The personas are assumption-based. Their order was settled by the owner
on 2026-12-08: students first, CS teachers second, players at large
third; when their needs conflict, the student's win. Teachers do not
grade with the game. Persona IDs use `U`.

- **U1, the Learner (first):** a computing student or junior
  developer who can build a small web application but has never run one
  in production; on a laptop, alone or in a class session, 30 to 90
  minutes at a time.
- **U2, the Teacher-Author (second):** a computer-science teacher, and
  the owner; know SRE well, want to teach it, comfortable with a
  terminal and Claude Code, unwilling to write engine code per lesson.
- **U3, the Curious Player (third):** a member of the
  public who likes management games; no teacher.

**Goals v0.1 serves:**

| Goal | Served | How |
|---|---|---|
| U2.G1 Get a scenario for a stated lesson by describing it, not by programming it | fully | the game master writes it from a brief (section 16) |
| U2.G2 Trust a scenario before students see it: well-formed, its events land as intended, and it can be won | fully | the validator (section 12) and the playtester's live, blind playtest with a replayable reference solution (section 16) |
| U1.G1 See why a service fails: the cause, and what customers felt | partially | the mechanics exist and are visible through the command line only; the UI is v0.2 |
| U1.G2 Practise trade-offs under real constraints | partially | cash, crashes, resize, and the speed against the alerts, through the command line only |
| U1.G3 Learn from a finished game | partially | exact replay, and a result that shows customers lost by cause and customers not won; the computed debrief is v1.0 |

**Deferred knowingly:** U2.G3 (show a game to a group: the stream exists,
the UI is v0.2) and U3.G1 (a game that explains itself: v0.2 onward).

**Tensions settled for this scope:** v0.1 is terminal-first and serves
the Teacher-Author; nothing in it is offered to the Learner before the
v0.2 UI. Information is hidden from the player by default (seeing costs
money); every hidden cause is to be explained after the game (v1.0's
debrief), not during it.

The playtester and the game master are actors, not personas (see the
access model).

## 4. Glossary

The project's lexicon is the reference for every term; this glossary
follows it.

| Term | Meaning |
|---|---|
| tick | one game second; the engine's only step |
| box | one component on the map: in v0.1 a `server` or a `database` |
| line | a connection a segment's requests flow along: segment to box, or box to box |
| size | a box's hardware: vCPUs, memory, disk and its monthly price |
| segment | a group of customers sharing a price, a usage pattern and a journey |
| journey | what a segment's customer does: a path of steps through boxes, with CPU demand per step |
| Apdex | a standard score of how well requests are served: satisfied requests count fully, tolerating ones half; the per-tick measure of how customers are served |
| satisfaction | a segment's remembered experience, 0 to 1: falls fast on bad service, recovers slowly |
| settle level | where satisfaction settles when the same pattern repeats every day |
| base churn | customers leaving for reasons unrelated to the service's quality |
| customers not won | sign-ups lost because customers were unhappy and did not recommend the service |
| MRR | monthly recurring revenue: what all customers pay per month |
| registry | a list of named, typed entries (components, actions, event kinds, …) that scenarios refer to |
| canonical JSON | the one JSON encoding of a loaded scenario: keys in schema order, defaults filled in (section 10.1) |
| scenario hash | the SHA-256 of a scenario's canonical JSON |
| state hash | the SHA-256 of a game's state encoding; a save's checkpoints carry one per game day (section 6.6) |
| finding | one problem the validator reports at stages 1 to 7, with its code, its path and, for the file stages, its line; a warning is not a finding |
| view | a projection of the game state: `player` or `omniscient` |
| observable | a quantity the game can show a view (`app.cpu`, `cash`), if something grants it |
| sensor | what gives the player a set of technical observables, e.g. basic host metrics |
| no data | a metric that stopped arriving, e.g. because its box crashed |
| notice | a message the game itself shows the player, tick-stamped, with a severity; not an alert |
| alert rule | a condition the player sets on an observable, e.g. `app.cpu=nodata` |
| alert | the state an alert rule produces: resolved, firing, or firing and acknowledged |
| firing | an alert whose condition holds: it notifies the player and drops the speed to x1 |
| resolved | an alert whose condition no longer holds; it can fire again |
| acknowledge | the player's "seen it": the alert keeps firing but no longer notifies or holds the speed, and cannot fire again until it has resolved |
| speed | game seconds per real second: x1 (the minimum), x10, x100, x1000, x10,000; the target speed is the one set, the achieved speed what the machine delivered |
| run until | the fastest speed: as fast as the machine allows until an alert fires, a chosen instant or the end of the month, then x1 |
| joining, leaving | taking a game as its one player, which starts the clock at x1; leaving is the only way to stop it |
| stepping | moving a game on a save file by a duration or to a stop condition; for authors and tests only |
| author path | the `archgm author` commands, stepping a save file at full speed with no server, for the game master, the validator and the tests (section 14.8) |
| stop condition | what ends an author's `run` (section 14.8); a threshold on an observable is checked where alert rules are evaluated (each minute's end, and for money each cash batch) and is level-triggered: one already true stops the run at the next check, where an alert rule fires only when its condition becomes true |
| author | the owner or the game master: writes and checks scenarios, may use the omniscient view |
| playtester | the LLM agent that plays a scenario as a player would, to check it can be won |
| idle run | the scenario played with no player action |
| healthy run | the scenario played with no player action and no event |
| ablation run | the idle run without one given event |
| dodged event | an event that fired without effect because the player, knowing it from an earlier game, acted just before it |
| save | a scenario plus the accepted player actions, stamped by tick, with checkpoint hashes |
| snapshot | a copy of a game's whole state at the end of a game day, kept beside its save so the game loads without replaying from the start; a cache, the save stays the authority |
| reference solution | the playtest's won game kept as the baseline, replayable by anyone |

## 5. Architecture: repository, Go module, binary

### 5.1 Repository layout

```
go.mod                       module github.com/kluthen/arch_gm (go 1.27)
Makefile                     check-env, build, test, golden, generate, lint, bench, whole-game
Dockerfile, .dockerignore    the game image (section 5.7)
.devcontainer/               devcontainer.json, Dockerfile: the development environment (section 5.6)
cmd/archgm/                  the single binary: CLI and server
internal/
  sim/                       clock, tick loop, layer order, queue, state, state hash   (simulation)
  detmath/                   Exp, the platform constraint, the determinism rules' test  (simulation)
  rng/                       xoshiro256**, SplitMix64, streams                          (simulation)
  money/                     micro-unit amounts, exact decimal parsing and display      (simulation)
  flow/                      the flow model                                             (simulation)
  customers/                 segments and their trait models                            (simulation)
  ledger/                    journal, usage meters, billing                             (simulation)
  registry/                  the registry framework: entries, parameter specs, docs
  version/                   the engine and API versions (constants; imports nothing)
  content/                   v0.1's registry entries, one file per entry               (simulation)
  scenario/                  format types, strict YAML loader, canonical JSON, schema generation
  validate/                  validator stages and report                               (presentation)
  view/                      visibility: views, observables, sensors                    (presentation)
  avail/                     availability: the three layers, the listing                (presentation)
  session/                   the game: new, load (the verified replay), act, alert actions, step, journals, snapshot capture and restore, save   (presentation)
  save/                      the save document and the snapshot file: format, strict reading, atomic writing; the golden replay tests
  stream/                    stream messages, NDJSON and SSE encoders                  (presentation)
  live/                      the live driver: games held, join and leave, pacing, speed, the drop to x1, wait
  httpapi/                   the HTTP server and its guards
  client/                    the player commands' HTTP client
  cli/                       the commands: player, author, headless
tools/
  playtest/                  the playtest launcher (Go, not linked into archgm) and its summary
  gen-sources.py             (existing) research sources register
schema/                      generated JSON Schemas (scenario, save, api, stream, validation report)
scenarios/<id>/              GM-written scenarios (section 10.7)
testdata/
  scenarios/                 hand-written fixtures: valid and invalid scenarios for tests
  golden/                    golden replays (section 15.3)
.claude/
  agents/                    game-master.md, playtester.md
  skills/                    scenario-writing/, scenario-catalog/, playtest/, player-cli/
  playtester.settings.json
.github/workflows/ci.yml     every push: the targeted tests
.github/workflows/whole-game.yml   run by hand: the whole-game checks
.archgm/                     the local server's games and saves (git-ignored)
.playtest/                   playtest sandboxes and their servers' data (git-ignored)
CLAUDE.md                    developer-session instructions
docs/  specs/  ui_ux/        input record, spec tree, UI/UX tree
```

- **Packages marked (simulation)** compute game state; **packages marked
  (presentation)** compute what a client is shown, or the validator's
  report, from it. Both are under the arithmetic rules of
  section 6.5, checked by a test in `internal/detmath`. `live`
  reads the wall clock to pace the game and is under neither: it never
  computes a game quantity.
- **Everything is `internal/`** in v0.1: the binary is the only public
  surface. A package moves out of `internal/` only when an outside
  consumer needs it (for instance a Go-side tool of the online stage).
- **Dependency direction:** `sim` knows the model packages; the model
  packages (`flow`, `customers`, `ledger`) know `rng`, `detmath` and
  `money` only, never `registry`; `registry` imports `customers`,
  `money` and `rng` for its interfaces' signatures (the methods the
  simulation calls on the entries), and none of them imports it;
  `content`, the registry entries, knows `registry` and the models it
  wraps (`customers`), with `money` and `rng`; `cli` imports `content`
  to build the binary's registry set, and `sim` never does, nor
  `content` `sim`: the simulation calls the entries only through the
  registries' interfaces (`sim`'s tests may import `content` to play
  the real entries); `view`,
  `avail` and `session` sit above `sim`; `live` sits above `session`;
  transports (`httpapi`, `stream`) sit above `live` and `session` and
  never touch `sim` directly; `session` uses `save` for the save
  document and the snapshot file, and `save` never imports `session`
  or anything above it: replay, checkpoint verification and the
  snapshot's capture, validity check and restore live in `session`
  (the golden tests, an external test package, may import both);
  `cli` uses `client` for the player commands and `session` for the
  author and headless ones. No cycle, checked by the Go compiler and
  kept by review.

### 5.2 One binary

`archgm` is the CLI, the validator, the replayer, the benchmark and the
server (section 14.5). One binary means one engine: the GM's
validator, the playtester's server and the UI's server cannot disagree
about the rules.

### 5.3 Dependencies

Standard library first. v0.1 needs one outside module:

| Module | For | Why not the standard library |
|---|---|---|
| `go.yaml.in/yaml/v4`, v4.0.0 (the YAML organisation's maintained parser; v3 only receives security fixes) | the scenario loader, through its node API, with `WithKnownFields` and the `loaderlimits` plugin's nesting-depth limit (section 10.1) | no YAML in the standard library |

Command-line parsing uses `flag`; HTTP routing uses `net/http`'s
method-and-path patterns; SSE needs nothing. The module passed the
dependency check of 2026-12-08 at this version, and the project's
`.tech` file lists the platform; the check runs again once `go.mod`
exists, on the version it resolved.

**Base images are dependencies too**, pinned by digest and checked like
a module before first use: `golang:1.27.5-trixie` (the official Go
image on Debian 13, linux/amd64) for the development container and the
game image's build stage, and `gcr.io/distroless/static-debian13:nonroot`
for the game image's runtime (sections 5.6, 5.7). A newer Go patch
release moves all three pins (`go.mod`'s `toolchain` line and both
`FROM` lines) together.

### 5.4 Branches

One branch, `main`, in v0.1. db_audit_gm splits `dev` from a `main` game
branch because players play from a clone and must not find the faults; in
v0.1 the only players are the owner and the playtester, and the
playtester plays a game held by a server process outside its sandbox
(section 16.3). The question comes back when scenarios are
handed to students as files (v1.0 at the latest, or the publishing path of
the online stage); it is an open question.

### 5.5 Build and run

- `make build` → `bin/archgm` and `bin/playtest`; `make test`;
  `make golden`; `make generate`; `make lint` (gofmt, `go vet`);
  `make bench`; `make whole-game`.
- The Go version is pinned by `go.mod`'s `go` and `toolchain` lines; CI
  uses exactly that toolchain, since a compiler change may legitimately
  change code generation. **v0.1 pins Go 1.27** (`go 1.27`, and
  `toolchain go1.27.5` at least: 1.27.4 fixes a crash of the HTTP server
  in `http.MaxBytesReader`, which the server relies on, section 14.6;
  1.27.5 fixes two denial-of-service flaws the server reaches,
  CVE-2026-97048 in `mime.ParseMediaType`, which its guards call, and
  CVE-2026-97050 in `encoding/json`, which decodes request bodies).
  Go 1.24 is out of support; 1.26 leaves support when 1.28 ships in
  February 2027, likely during the build. At the first build: run the
  dependency check on the toolchain and the module as resolved in
  `go.mod`.
- Moving to a newer Go during v0.1 is a deliberate change: the golden
  replays must pass unchanged in that change; a change that alters them
  is a model change (section 15.3).
- **One target, checked twice** (section 6.5). The Makefile exports
  `GOOS=linux`, `GOARCH=amd64` and `GOAMD64=v1`, and every target first
  runs `make check-env`, which stops unless the Go in use is `go.mod`'s
  toolchain, the target is linux/amd64 at `GOAMD64=v1`, and both
  Dockerfiles' `FROM` lines name that toolchain's version. And the
  engine does not compile for another target: `internal/detmath`, which
  every engine build includes, carries a build constraint that fails a
  build for another system, architecture or level with a message naming
  the requirement.

### 5.6 Development environment

`.devcontainer/` (`devcontainer.json` and a `Dockerfile`) describes the
one development environment, linux/amd64: the official Go image at the
pinned toolchain (`golang:1.27.5-trixie`, which already carries make,
git and the C compiler the race detector needs), with
`GOTOOLCHAIN=local`, so nothing is downloaded, and `GOAMD64=v1`.

- **It is the single description of the toolchain;** `make check-env`
  holds every other place to its pins: the host (`armenelos`), where
  `GOTOOLCHAIN=auto` fetches go1.27.5 from `go.mod`'s `toolchain` line;
  CI, which installs Go from `go.mod`; and the game image's build stage,
  which starts from the same base image. The `make` targets therefore
  work identically inside the container and on the host.
- **Who runs where.** The build and the tests run wherever `make` is
  called, in the container or on the host. Claude Code runs on the
  host, never in the container: the developer sessions, which work in
  the repository and its worktrees, and the game master and the
  playtester (section 16). The container holds no agent and no
  credential.
- **CI builds it** whenever `.devcontainer/`, `go.mod` or the
  `Makefile` changes, and runs `make check-env` inside it
  (section 17.2).

### 5.7 The game image

`Dockerfile` at the repository root (with a `.dockerignore`) builds the
whole game into an image that serves it. **The release delivers the
Dockerfile, not an image:** anyone builds it locally
(`docker build -t arch_gm .`); v0.1 publishes no image and pushes
nothing to any registry.

- **Build stage:** `golang:1.27.5-trixie`, the development container's
  base; `archgm` built through the Makefile (so `make check-env`
  applies), static (`CGO_ENABLED=0`), linux/amd64, `GOAMD64=v1`.
- **Runtime stage:** `gcr.io/distroless/static-debian13:nonroot`: no
  shell, no package manager, a non-root user. It holds:
  - `/usr/local/bin/archgm`;
  - `/game/scenarios/`: the repository's `scenarios/`, the first
    scenario at least (section 18);
  - `/game/reference/`: the generated references, the player reference
    and the game master's catalogue, and `schema/` (section 16.4);
  - `/data`: a volume, the server's data directory (games, saves,
    snapshots, live logs), writable by the image's user.
- **One command starts it:**
  `docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm`.
  Its default command is
  `archgm serve --addr 0.0.0.0:8765 --data /data --scenarios /game/scenarios`,
  with `ARCHGM_PUBLIC_ADDR=127.0.0.1:8765` (section 14.6). A player
  then plays through the client as on the host: the host's
  `archgm game …`, whose default server address is that one, or the
  image's own (`docker exec <container> archgm game …`). Published on
  another host port, the server needs that address as its public one,
  or it refuses the client's Host (`forbidden_origin`, section 14.6):
  `docker run --rm -p 127.0.0.1:9000:8765 -e ARCHGM_PUBLIC_ADDR=127.0.0.1:9000 -v archgm-data:/data arch_gm`,
  the host's client then given `ARCHGM_SERVER=http://127.0.0.1:9000`.
- **The references are generated in the build stage** by its own
  `archgm catalog`, with `make generate`'s arguments, so they are byte
  for byte the committed ones and the build context holds nothing of
  `.claude/`.
- **Stopping the container is a normal shutdown** (a terminate signal):
  every game's save is written, and a new container on the same volume
  reloads the unfinished games (section 14.2).
- **What stays outside:** author mode (the default command passes no
  `--author`; an author may start the image with it), the playtest
  launcher and the LLM agents, which need Claude Code on the host
  (section 16). Nothing in the image is sealed: whoever runs it can read
  the scenarios, as on the host (section 22).
- **One platform:** the image is linux/amd64 only (section 6.5).

## 6. Engine: clock, layers, determinism

The engine is a deterministic Go library. Given a scenario and an action
log, it produces exactly one game, bit for bit, on the one supported
platform (x86-64 Linux, section 6.5). This
document fixes the clock, the order of work inside a tick, the
randomness, and the arithmetic rules that make that true. The models that
run inside the layers are in section 7,
section 8 and section 9.

### 6.1 Clock

- **One tick is one game second.** The clock is an `int64` tick count `n`
  since the scenario's `start` instant.
- **"The game is at tick n"** means ticks `0 … n−1` have been processed;
  the current game time is `start + n` seconds. Tick `t` covers the game
  interval `[start + t, start + t + 1)`.
- **The calendar is real:** Gregorian, UTC, no leap seconds, derived from
  the tick count with integer arithmetic (Go's `time` in UTC). Customer
  segments carry a fixed UTC offset in whole minutes; there is no
  daylight saving.
- **The scenario's `end` instant** is exclusive: the last tick processed
  is `end − start − 1`, then the end-of-game evaluation runs
  (section 6.3). v0.1 limits a scenario to 366 days
  (31,622,400 ticks).

### 6.2 Layers and cadences

Every layer runs inside the tick; none depends on speed.

| Layer | Runs | Content |
|---|---|---|
| Queue | every tick, first | scheduled entries due at this tick: billing, internal completions (a restart finishing), scenario events, player actions |
| Flow | every tick | section 7: rates, backlog, latency, errors, Apdex, memory; adds to the minute integrals |
| Minute | ticks where `(t + 1) mod 60 = 0` | customer model on the minute's integrals; sensor samples published; minute notices |
| Day | ticks ending on 00:00 UTC | the state checkpoint, taken once the whole tick has run (section 6.3) |
| Month | the Queue entry at the first tick of each calendar month (00:00 UTC on the 1st) | billing (section 9) |

**Slow layers read integrals, not samples.** The flow layer accumulates,
over each minute, the offered requests, the request-weighted Apdex, the
activity sum, and per box the sums used for sensor samples. A 20-second
outage between two minute boundaries is therefore seen in full by the
customer layer and by the sensors.

Rates written per month or per day in a scenario are converted once, at
load, into per-minute or per-tick constants. A month is 30 days for rate
conversion only; billing uses calendar months.

### 6.3 Tick processing order

For tick `t`:

1. **Queue.** Apply every queue entry due at `t`, sorted by
   `(class, sequence)`:
   1. month billing (economy), then the cash checks;
   2. internal completions (restart or resize finished, auto-recovery,
      OOM recovery);
   3. scenario events, in scenario file order;
   4. player actions, in log order.
2. **Flow** for tick `t`.
3. **Minute** layer, if `t` ends a minute.
4. **Day** layer, if `t` ends a UTC day: it marks the tick whose end
   records the day's checkpoint, taken once the whole tick has run
   (below).
5. **Game checks:** objectives dated at the instant `start + t + 1` are
   judged on the state now reached; a failed objective, or bankruptcy
   found in step 1, ends the game at this tick (the game is then at
   `t + 1` with status `ended`).
6. If `t + 1` equals the end tick: end-of-game evaluation
   (section 11.6, objectives) and status `ended`.
7. **Alerts**, if the game is still running: the player's alert rules
   are evaluated (section 14.3) at a tick that ends a minute, a
   tick with a cash batch, and the tick a rule was created. A rule that
   fires stops `step` after this tick when its caller asked for that: the
   live driver always does, the author path only when told to
   (section 14.1).

**The daily checkpoint.** When tick `t` ends a UTC day
(`start + t + 1` is 00:00 UTC), the checkpoint is recorded once every
step of tick `t` has run, the alerts included: it is
`(t + 1, the state hash then)`, `t + 1` being the tick the game is at.
It hashes the state between two ticks, the state a snapshot restores
(section 15.4); a game started at 00:00 UTC records its first at tick
86400. A game that ends on such a tick still records it.

**Action stamping.** A player action submitted while the game is at tick
`n` applies in the Queue phase of tick `n`: it is stamped `n`. The action
log stores that stamp. Replaying the log at the same stamps reproduces
the game. In a live game the clock does not wait for the player:
an action is applied between two batches of ticks, at the tick the game
has reached when it arrives, and stamped with it (section 14.2).
Alert actions (setting or deleting a rule, acknowledging an alert) are
player actions and are stamped the same way.

**An accepted action always applies.** An action is checked when it is
submitted, against the state at tick `n` and the actions already
accepted for tick `n`: at most one action per box, and one alert action
per rule, may be stamped with a given tick, and the 32-rule limit
(section 14.3) counts the rules already set for that tick. A second
action on the same box or rule is rejected (`already_pending`) and not
logged. So an action accepted at submission cannot fail when its queue
phase applies it; `act` answers "accepted, stamped tick `n`", and the
action's notice follows when it applies.

### 6.4 Randomness

- **Generator:** xoshiro256\*\* implemented in the repository, never
  `math/rand`. Bounded integers use Lemire's multiply-and-reject
  method, specified in the implementation and covered by fixed-vector
  tests.
- **One stream per random source.** A stream is keyed by a stable string:
  `event:<event-id>` for an event's timing draw; later versions add
  `background:<id>`, `segment:<id>`, and so on. The stream's state is the
  first four outputs of SplitMix64 seeded with
  `seed XOR FNV-1a-64(key)`. Adding or removing a source never shifts the
  draws of another.
- **The scenario seed** is an integer in `[0, 2^53)` (exact in JSON).
- **v0.1 draws** only one number per windowed event, at load: the event's
  tick, uniform over the window's whole seconds, both ends included. The
  customer model in v0.1 uses no randomness (whole customers leave and
  join through accumulators).

### 6.5 Arithmetic rules (determinism on one platform)

**The engine is built and supported for one platform: Linux on x86-64
(`linux/amd64`), at Go's baseline instruction level, `GOAMD64=v1`.**
The game will be hosted on a server that does not change processor
type, replays are read from that server, and local builds are for
development, on x86-64 machines (sections 5.5, 5.6). Determinism is
promised for one engine version on that platform, on any x86-64
processor; a save is not promised to replay identically on another
processor type (arm64, for instance), and no test runs there.

The rules apply to every package under `internal/` that computes game
state (the **simulation packages**) and to every package that computes
what a client is shown from it, the view, the availability listing, the
session and the stream (the **presentation packages**), whose output
must come out the same, in the same order, on every run. Both sets are
listed in section 5.1.

1. **The build targets `GOAMD64=v1`.** Go's specification lets the
   compiler fuse `x*y + z` into one fused multiply-add, which rounds once
   instead of twice; on x86-64 the compiler emits one only from
   `GOAMD64=v3`. At `v1` it never does, so every float expression is
   computed as written, with no rule on how code is written. A build at
   another level, or for another target, is refused twice (section 5.5).
2. **`Exp` comes from `internal/detmath`, never `math.Exp`.** On x86-64,
   `math.Exp` picks its code when the program starts: with the AVX and
   FMA extensions it uses fused multiply-adds, without them it does not
   (Go's source, checked on go1.27.4 and the pinned go1.27.5), so two x86-64
   machines, or one machine and a virtual machine that hides those
   extensions, can disagree on its last bit. `detmath.Exp` is a copy of
   the standard library's portable `exp`, plain Go with its licence
   notice, so it returns the same bits on every x86-64 processor. No
   other `math` function gives a result that depends on the processor on
   x86-64 (a few pick their code by processor, but every path gives the
   exact result); the models may use them.
3. **Integers for what is counted or paid:** money (micro-units, `int64`),
   customers (`int64`), ticks, durations, usage seconds. Floats hold
   rates, latencies, backlogs, utilisation and satisfaction.
4. **No hidden nondeterminism:** no iteration over maps (sorted slices
   instead), no `math/rand`, no `unsafe`; in the simulation packages,
   also no goroutines inside a tick and no wall-clock reads. The live
   driver, which paces the clock, is outside both sets.
5. **NaN and infinity are bugs.** Each layer checks its outputs; a NaN or
   an infinity aborts the run with the tick, the layer and the quantity
   (fail loud).

**How the rules are checked.** Rule 1 by `make check-env` and the build
constraint (section 5.5). Rules 2 and 4 by a test in `internal/detmath`
that reads the sources of both package sets with the standard library's
parser and fails when one of them imports `math/rand`, `math/rand/v2` or
`unsafe` or calls `math.Exp`, or when a simulation package starts a
goroutine or calls `time.Now`, `time.Since` or `time.Until`. Map
iteration is left to review and to the tests: Go randomises the order
of a map's iteration, so a result that depends on it fails the test
that runs the same game twice in one process and compares the state
hash. The golden replays (section 15.3), at every push, are the
end-to-end check.

Fixed-point arithmetic for all state was considered and rejected for
v0.1: Erlang C, the Apdex exponentials and the customer model would each
need fixed-point implementations, and on one platform with the rules
above floats are deterministic already.

### 6.6 State hash and checkpoints

- The whole simulation state has a **canonical binary encoding**: fields
  in a fixed order, integers little-endian, floats by their IEEE bits.
  Its SHA-256 is the **state hash**. The state includes the player's
  alert rules and their alerts; it does not include the speed,
  which is not game state.
- At the end of every tick that ends a UTC day, once the whole tick has
  run, the engine records a **checkpoint** `(tick, state hash)`, the
  tick being the one the game is then at (section 6.3). Saves carry
  them; replay compares them and names the first diverging day
  (section 15).
- The encoding also decodes: a **snapshot** of the state at a daily
  checkpoint, checked against that checkpoint's hash, lets a save load
  without replaying the whole game (section 15.4).

### 6.7 Speed and pacing

- **Speed is ticks per real second and nothing else**. The ladder
  is x1, x10, x100, x1000, x10,000, and **run until** (`max` with a
  bound: as fast as the machine allows until an alert fires, a chosen
  instant, or the end of the month). Speed never changes the step, and
  the engine never reads the wall clock inside a tick.
- **x1 is the minimum. There is no pause**: the only
  way to stop the clock is to leave the game, which stops it until the
  player joins again. The engine keeps an internal stopped state for
  that, and for headless runs between two calls; no client may set a
  speed of 0.
- **An alert drops the speed to x1**: the batch of
  ticks stops at the tick it fired. While any alert is firing and
  unacknowledged, the speed stays at x1.
- Pacing lives outside the engine, in the live driver
  (section 14.2): it runs ticks in batches of at most 10 ms of real
  time and sleeps to hold the target speed, and reports the target and
  the achieved speed. A machine too slow for the target never catches up
  later: the game runs slower, and the achieved speed shows it. Speed is
  not game state: a given action log produces the same game at any speed.
- Headless runs (the author path, the validator, replay, bench) run at
  full speed, without pacing.

## 7. Flow model (v0.1)

Requests are modelled as rates through boxes, per tick, never as
individual requests. The model is the research recommendation
(simulation-models §8): a fixed-step fluid model, analytical queueing
below saturation, backlog accumulation above it. v0.1 runs it on one
path, customer segment → server → database, but the equations are
written for a journey of any length so later versions add boxes without
changing them.

Notation: one tick is 1 s, so a rate in requests per second is also
"requests this tick". All quantities are `float64` under the arithmetic
rules of section 6.5.

### 7.1 Inputs

| Symbol | Meaning | From |
|---|---|---|
| `N` | customers in the segment (integer) | customer model |
| `r` | requests per second per customer at full activity | journey `requests_per_customer_per_second` |
| `A(t)` | activity in `[0, 1]` for the segment's local hour of week | segment `activity` table |
| steps `i = 1 … k` | the journey's path: step `i` runs on box `b_i`, `calls_i` times per request (`calls_1 = 1`), using `D_i` seconds of CPU per call | journey `steps` |
| `T` | Apdex threshold (s) | journey `apdex_t` |
| `τ_to` | client timeout (s), at least `4T` | journey `timeout` |
| per box `b` | `c_b` vCPUs, `RAM_b` MB, `base_mem_b`, `mem_per_inflight_b` MB, `Qmax_b` requests | its size and component parameters |

v0.1's journey has two steps: the server (`calls = 1`) and the database
(`calls = q`, the database queries per request).

### 7.2 Per tick

```
λ_1 = N · r · A(t)                                  arrivals at step 1 (req/s)

for i = 1 … k:
    b = b_i
    if b is not up:                                 down, restarting, resizing
        e_i = 1;  λadm_i = 0;  R_i = 0;  Q_b = 0;  busy_b = 0
    else:
        μ   = c_b / D_i                             calls served per second
        Q'  = max(0, Q_b + λ_i − μ)                 backlog after this second
        rej = max(0, Q' − Qmax_b);  Q' = min(Q', Qmax_b)
        e_i = rej / λ_i   (0 when λ_i = 0)          share rejected (503s)
        λadm_i = λ_i − rej
        ρ   = λ_i / μ
        a   = min(ρ, 0.99) · c_b                    offered load in erlangs, clamped
        R_i = Q' / μ + ErlangCWait(c_b, a, D_i) + D_i
        busy_b = 1 if Q' > 0 else min(1, λadm_i · D_i / c_b)
        Q_b = Q'
    λ_{i+1} = λadm_i · calls_{i+1}

p_admit = Π_i (1 − e_i)                             0 if any box on the path is not up
R_tot   = R_1 + calls_2 · (R_2 + calls_3 · (R_3 + …))   mean response time
X       = p_admit · (1 − ½·exp(−T/R_tot) − ½·exp(−4T/R_tot))   Apdex of the tick
err     = 1 − p_admit · (1 − exp(−τ_to/R_tot))     error rate (rejections + timeouts)

hold_k = R_k;  hold_i = R_i + calls_{i+1} · hold_{i+1}   time a call holds box b_i
L_b    = λadm_i · hold_i                            in flight at b_i (Little's law)
mem_b  = base_mem_b + L_b · mem_per_inflight_b      MB
```

`exp` is `detmath.Exp`. When `λ_1 = 0` the tick has no exposure: `X` and
`err` are undefined and not used. **When no request gets through**
(`p_admit = 0`, for instance every box on the path down, so `R_tot = 0`),
`X = 0` and `err = 1`, and the exponentials are not evaluated.

**Erlang C wait** (M/M/c, mean wait in queue), for `c` servers, offered
load `a < c` erlangs and service time `D`, computed with the Erlang B
recursion so no factorial is formed:

```
B = 1
for j = 1 … c:  B = a·B / (j + a·B)
C = c·B / (c − a·(1 − B))                           probability of waiting
W = C · D / (c − a)
```

#### What the equations teach

- **The knee.** At one vCPU, `R = D/(1 − ρ)` below saturation: twice the
  service time at 50%, ten times at 90%. More vCPUs (a bigger size) flatten
  the curve at the same utilisation (pooling).
- **Saturation.** When arrivals exceed capacity the backlog grows by
  `λ − μ` each second and adds `Q/μ` of waiting; once the queue is full,
  extra requests are rejected. Latency climbs for seconds before errors
  start, and the backlog drains only once load falls.
- **The dependency.** The server holds each request while it waits on the
  database, so a slow database raises the server's in-flight count and
  memory.
- **A down box fails every request through it.**

#### Documented approximations

- Response time is treated as exponential with mean `R_tot` for the Apdex
  and timeout fractions (exact for M/M/1, an approximation for a path).
- Timed-out requests still count as served work (no wasted work, no
  retries); v0.7 adds retries, timeouts doing wasted work, and load
  shedding.
- Below saturation the formulas give the steady state instantly (no
  warm-up); the clamp at `ρ = 0.99` keeps Erlang C finite and the backlog
  carries overload.
- When a request is rejected at a later step, the earlier steps' work is
  not refunded.

### 7.3 Memory exhaustion (OOM)

If `mem_b > RAM_b` at the end of a tick's flow, the box is killed by the
out-of-memory killer: from the next tick it is `restarting` for its
`boot_time`, its backlog is dropped, and it comes back up empty.
This is invisible to the player except through what it causes (a gap in
the box's metrics, customers' reaction). It gives memory, and so the
RAM of a size, a consequence in v0.1, and it is the first cascade the game
shows: a slow database raises the server's in-flight requests until the
server runs out of memory.

### 7.4 Outputs

Per tick, for the minute integrals (section 6.2):

| Integral over the minute | Used by |
|---|---|
| `E = Σ λ_1` (offered requests) | customer model (exposure) |
| `XE = Σ λ_1 · X` | customer model (minute Apdex `XE / E`) |
| `ErrE = Σ λ_1 · err` | the omniscient view's minute error rate `ErrE / E`; later SLIs (v0.6, v0.11) |
| `Asum = Σ A(t)` | customer model (active time) |
| per box, over the ticks it was up: count, `Σ busy_b`, `Σ mem_b / RAM_b` | sensor `host_metrics_basic` |

Omniscient observables, per tick: `λ_1`, `p_admit`, `R_tot`, `X`, `err`,
and per box its state, `Q_b`, `ρ`, `busy_b`, `L_b`, `mem_b`
(section 13).

### 7.5 Box states

| State | Serves | Billed | Entered by | Left by |
|---|---|---|---|---|
| `up` | yes | yes | start of game; end of a restart, resize or recovery | crash, OOM, restart, resize |
| `down` | no | yes | crash event | auto-recovery → `up` (if the crash has one), restart, resize |
| `restarting` | no | yes | restart action, OOM | `boot_time` elapsed → `up`; a player restart or resize during an OOM restart replaces it |
| `resizing` | no | yes, at the new size | resize action | `boot_time` elapsed → `up` with the new size |

Entering any state other than `up` drops the box's backlog. Each state
change bumps the box's generation counter; a scheduled completion whose
generation is stale is ignored, so a restart issued during an
auto-recovery wait replaces it cleanly. Auto-recovery brings the box
back `up` exactly `recover_after` after the crash; that delay includes
the reboot (the provider or a watchdog restarted it).

## 8. Customer model (v0.1)

The simplest customer model that makes the core loop work: customers who
are served badly grow unhappy, unhappy customers leave and stop paying,
happy customers bring more. It is a strict subset of the research's
proposed model (customer-model research §7): one segment, one journey, a
satisfaction stock, a churn hazard and a steady acquisition rate. No
worst-episode memory, grievances, word-of-mouth diffusion, reputation,
contracts or signals; those are v0.3. Every parameter is scenario data
with an engine default, so the GM can tune without code (roadmap risk:
"the customer model carries the game").

The segment is a **self-serve** segment: small businesses on a monthly
subscription, all with the same price, activity pattern and journey.

### 8.1 State

| Variable | Type | Start | Meaning |
|---|---|---|---|
| `N` | integer ≥ 0 | `initial_customers` | customers |
| `S` | float in `[0, 1]` | `initial` | satisfaction stock |
| `F_base` | float in `[0, 1)` | 0.5 | base churn accumulator (fraction of a customer) |
| `F_dis` | float in `[0, 1)` | 0.5 | dissatisfaction churn accumulator |
| `F_acq` | float in `[0, 1)` | 0.5 | acquisition accumulator |
| `NW` | float ≥ 0 | 0 | customers not won: expected sign-ups lost to poor satisfaction |

The accumulators start at one half, so that expected losses and gains
round to the nearest whole customer instead of always down.

### 8.2 Satisfaction (minute layer)

From the minute's integrals (section 7.4):
offered requests `E`, request-weighted Apdex sum `XE`, activity sum
`Asum`.

```
if E < 1e-9:  nothing changes                     no traffic, no effect
X  = XE / E                                       the minute's Apdex as customers felt it
f  = Asum / 60                                    share of the minute customers were active
τ  = fall_time  if X < S  else  rise_time        bad is faster than good
k  = 1 − exp(−60·f / τ)                           exp is detmath.Exp
S  = S + k · (X − S)
```

- **No traffic, no effect.** A minute in which nobody uses the service
  leaves `S` untouched: a crash at 3 a.m. that ends before anyone is
  active costs nothing. There is no idle drift in v0.1.
- **Active time.** `fall_time` and `rise_time` count active time:
  a minute at half activity moves the stock as much as half a minute at
  full activity. With the defaults (1 h, 72 h) and a healthy service,
  `S` climbs from its start of 0.95 to about 0.98 in two weeks; one hour
  of total failure in business hours then takes it to about 0.36, and
  climbing back to 0.7 takes about 55 active hours of good service: six
  business days of nine active hours. A crash noticed within three
  minutes (four minutes down, the restart included) moves `S` only to
  about 0.92.
- **Where satisfaction settles under a repeated pattern.** When every
  active day brings `h_b` hours at Apdex `X_b` and `h_g` hours at `X_g`,
  the stock settles near the level where its falls and its climbs
  balance:

  ```
  S* ≈ (h_b · X_b / fall_time + h_g · X_g / rise_time) / (h_b / fall_time + h_g / rise_time)
  ```

  With the defaults, one slow lunchtime hour a day at Apdex 0.4 and eight
  good hours give `S* ≈ 0.46`, below the churn threshold: a daily slow
  hour loses customers steadily (six of ten over the first scenario's six
  weeks), far more than its average Apdex suggests. The direction is the
  lesson (repeated incidents and peaks matter more than averages); the
  scale is calibration. The validator reports the settle level of
  the healthy run, so a scenario writer sees it coming
  (section 12.3).

### 8.3 Churn (minute layer)

```
g       = clamp((θ − S) / θ, 0, 1)                         dissatisfaction below the threshold
F_base += N · base_per_month / (30 · 1440)                 calendar time
F_dis  += N · dissatisfied_per_active_day · g · f / 1440   active time only; f = Asum / 60
lost_base = floor(F_base);  F_base −= lost_base
lost_dis  = floor(F_dis);   F_dis  −= lost_dis
N      −= lost_base + lost_dis
```

- `θ` (`threshold`) is the satisfaction under which customers start
  leaving. **Base churn** stands for churn that has nothing to do with
  the service (budgets, closures, failed cards); it runs on the calendar.
- **Dissatisfaction churn builds up in active time only,** like
  satisfaction: customers cancel while they use the service and find it
  wanting, not at 02:00 on a Saturday, and the same outage costs the
  same on a Friday afternoon as on a Monday morning.
  `dissatisfied_per_active_day` is the share of customers leaving per
  day of full activity (1,440 active minutes) at zero satisfaction.
- **Two accumulators, one per cause,** so the game can say why customers
  left: the `customers_lost` notice and the result give "unhappy with the
  service" and "other reasons" (section 11.7). A
  business owner learns cancellation reasons; the split does not reveal
  the satisfaction stock.
- The accumulators make churn deterministic: only whole customers leave,
  at the minute their expected losses add up to one.
- **Both causes on the last customers.** Should the two causes together
  take more customers in one minute than the segment has (only a segment
  down to its last few can), base churn counts first and dissatisfaction
  churn takes only what is left, so `N` never goes below 0 (section 8.1).
  Both accumulators still give up their whole part.
- **Form chosen for v0.1:** linear in the shortfall, capped at
  `dissatisfied_per_active_day` when `S = 0`. The research's exponential
  form (`h0 · exp(β · (θ − R))`) with its suggested β barely reacts to an
  outage (even a service never fixed would lose only two customers of
  ten), and a large β makes it hard to tune. The linear form is monotone,
  bounded and easy for the GM to reason about. v0.3 replaces it with the
  full model.
- Churn uses the held `S` at night and at weekends, but dissatisfaction
  churn only advances when customers come back: a segment that went to
  bed unhappy resumes leaving the next morning, until it is served well
  again.

**Orders of magnitude with the defaults.** The first scenario's values
(section 18.3):
ten customers at the start, four sign-ups a month, a server crash on
Wednesday 20 January at 11:00 local time, fixed after the given outage
(the restart included). Customers at the end of the six weeks:

| Outage | Customers at the end | Lost, unhappy | Lost, other reasons | Won | Not won |
|---|---|---|---|---|---|
| none | 14 | 0 | 1 | 5 | 0.2 |
| 4 minutes (noticed in 3) | 14 | 0 | 1 | 5 | 0.5 |
| 30 minutes | 13 | 0 | 1 | 4 | 1.8 |
| 1 hour | 11 | 2 | 0 | 3 | 2.3 |
| 2 hours | 10 | 3 | 0 | 3 | 2.6 |
| 4 hours | 9 | 4 | 0 | 3 | 2.7 |
| until 09:00 the next morning | 8 | 5 | 0 | 3 | 2.8 |
| never fixed | 1 | 11 | 0 | 2 | 3.4 |

These come from the spec-writer's minute-level script of this model, not
from the engine; they move by a customer with the crash time, so no test
pins an exact final count without pinning the crash time. What they
show: **a short outage costs more growth than churn** (30 minutes: no
customer lost, but almost two not won), and customers are a lagging
indicator (the first cancellation comes days after a one-hour outage).

### 8.4 Acquisition (minute layer)

```
w      = clamp((S − θ_acq) / (1 − θ_acq), 0, 1)   word of mouth proxy
v      = independent_share + (1 − independent_share) · w
m      = 1 − N / market_size   (1 when no market_size is set; clamped at 0)
F_acq += per_month / (30 · 1440) · v · m
won    = floor(F_acq);  F_acq −= won;  N += won
NW    += per_month / (30 · 1440) · (1 − v) · m
```

A steady rate, scaled down as satisfaction falls (unhappy customers do
not recommend the service) and, optionally, as the market fills.
**A small share of sign-ups does not depend on satisfaction**
(`independent_share`): people who find the service on their own, so a
service that was fixed slowly regrows. It is small on purpose: reviving
a service is what marketing pushes are for (v0.3). Bass diffusion,
marketing and reputation are v0.3.

`NW`, the customers not won, is the shortfall against the sign-ups the
segment would have had with full word of mouth; the result reports it
(section 11.6).

Order inside the minute: satisfaction, then churn, then acquisition. New
customers count from the next tick; they first pay at the next billing
(section 9).

### 8.5 Parameters and defaults

All under the segment's trait blocks (section 10).
Defaults are engine constants used when the scenario omits the
parameter.

| Parameter | Block | Default | Range |
|---|---|---|---|
| `initial` (`S` at start) | `satisfaction` | 0.95 | 0–1 |
| `adequacy` (`a`, the Apdex under which a minute counts as bad, used by the validator) | `satisfaction` | 0.85 | 0–1 |
| `fall_time` | `satisfaction` | 1h | 1m–30d |
| `rise_time` | `satisfaction` | 72h | 1m–90d, ≥ `fall_time` |
| `threshold` (`θ`) | `churn` | 0.70 | 0.05–0.95 |
| `base_per_month` | `churn` | 0.03 | 0–0.5 |
| `dissatisfied_per_active_day` | `churn` | 0.30 | 0–1 |
| `per_month` | `acquisition` | 0 | 0–10,000 |
| `threshold` (`θ_acq`) | `acquisition` | 0.70 | 0–0.95 |
| `independent_share` | `acquisition` | 0.05 | 0–1 |
| `market_size` | `acquisition` | none | ≥ initial customers (checked at stage 3, section 12.1) |

The defaults are first guesses, to be calibrated by the first playtests. `initial` is 0.95, close to the level a healthy service settles
at, so the first weeks are not a warm-up the player did not cause.
`dissatisfied_per_active_day` is 0.30 so that, now that this churn runs
in active time only, an outage costs about what it did when it ran
around the clock at 0.10 a calendar day. The base churn of 3% a
month sits between the research's figures for low-price (6–7%) and
higher-price (1–2%) self-serve SaaS.

### 8.6 What the player sees

The customer count, the subscription revenue it brings (MRR), and a
notice each minute in which customers leave, with the reason, or join
(section 13). The
customer count can be watched by an alert rule (section 14.3).
Satisfaction itself is hidden: a business owner does not see it, and the
signals that hint at it (tickets, social media) are v0.3. The customers
not won are told only at the end, in the result.

## 9. Economy: money, ledger, billing, bankruptcy (v0.1)

Cash decides the game: it is lost when the money runs out. v0.1 keeps the
booking rules minimal (everything settles on the 1st of the month) but
gives the ledger the shape the realistic rules of v0.3 and v0.9 need:
usage meters, rate lines, dated cash entries of registered kinds.

### 9.1 Money

- **A scenario declares one currency** (`currency`, an ISO 4217 code;
  default `USD`, the research's price basis). It is a label: no exchange.
  v0.1 accepts only currencies with two decimals (ISO 4217 minor unit 2;
  the engine embeds the list); any other code is rejected.
- **Amounts are integers in micro-units** (one millionth of the currency
  unit) in an `int64`: about ±9.2 trillion units of range, exact per-second
  pricing later, and no rounding in any sum.
- **In files, amounts are decimal strings** with at most six decimals
  (`"49.00"`, `"0.0125"`), parsed exactly from their text, never through a
  float (section 10.3).
- **Display** rounds half away from zero to the currency's two decimals;
  the API also returns the exact micro-unit integer.
- **Ranges keep every product inside an `int64`**: a size's
  `price_per_month` is at most 1,000,000.00 (its micro-units times the
  seconds of a 31-day month must fit); a segment's `price_per_month` at
  most 100,000.00; `starting_cash`, `overdraft`, an expense's `amount`
  and an objective's `amount` at most 1,000,000,000.00 in absolute value.

### 9.2 Ledger

The ledger is an append-only journal of cash entries:
`(tick, kind, subject, description, amount, balance_after)`, `amount`
signed. Entry kinds form a registry (section 11.8);
v0.1 has three:

| Kind | Sign | Booked |
|---|---|---|
| `subscription_revenue` | + | on the 1st at 00:00 UTC, one entry per segment: customers present × monthly price |
| `hosting_charge` | − | on the 1st at 00:00 UTC, one entry per box: the previous month's usage |
| `recurring_expense` | − | on the 1st at 00:00 UTC, one entry per scenario expense line, for the month starting |

#### Usage meters

Every tick, in the flow phase, each box adds one second to the meter of
the size it is billed at in that tick (its current size; during a
resize, the new size), so a resize applied at tick `n` bills the new size
from tick `n`. A box is billed in every state, crashed included: the
provider still runs the machine.

At billing, a box's charge for the month just ended is, per size it used:

```
charge = price_per_month · seconds_used / seconds_in_that_calendar_month
```

computed in integers (micro-units × seconds, divided once, rounded down to
the micro-unit), so a full month costs exactly the size's monthly price
whatever the month's length, and a resize is pro-rated to the second.

#### Billing order on the 1st

In the Queue phase of the tick starting the month (section 6.3),
in this order: subscription revenue, hosting charges, recurring
expenses. Then the cash checks (section 9.3) run once, on the resulting balance.
An entry whose amount is zero (no customers, say) is still booked: it is
a line of the bill.

#### Boundary rules

- **Customers present at start** have paid for the current month before
  the game began; the starting balance already reflects it. The first
  billing is the first 1st strictly after `start`: a game that starts at
  00:00 on a 1st has no billing at tick 0.
- **Hosting before `start` is outside the game:** the meters start at
  tick 0, so the first hosting charge covers only the seconds since
  `start`.
- **A customer who joins mid-month pays nothing until the next 1st**:
  the partial month works as a trial. A customer who leaves mid-month is
  not refunded.
- **Recurring expenses** are paid in advance for the month starting; the
  current month's were paid before `start`.
- **At the end of the game**, the current month's unbilled hosting is
  reported in the result as `unbilled`, not booked.
- `unbilled` is also visible during play: the hosting accrued so far this
  month, at the same formula.

### 9.3 Cash checks

After every batch of cash entries in a tick:

- **Bankruptcy:** if `balance < −overdraft`, the game ends, lost,
  reason `bankrupt`. `overdraft` is a scenario amount, default `"0.00"`,
  so a balance of exactly zero survives.
- **Cash objectives** (`keep_cash_above`) are checked on the same balance
  (section 11.6). When several failures fall on one
  tick, bankruptcy comes first, then the objectives in file order; all
  are listed in the result.

Cash only moves on the 1st in v0.1, so bankruptcy can only happen then.
The player can see the cliff coming: the balance, the overdraft, the
monthly revenue, the recurring expense lines and the unbilled hosting
are all in the player view (section 13.2).

### 9.4 What v0.1 leaves out, and where it goes

| Realistic rule (the owner's settled time model; time-model §4.4) | v0.1 | Comes with |
|---|---|---|
| Self-serve billed at signup and each monthly anniversary, annual plans upfront | calendar-month billing on the 1st | v0.3 (billing models are a segment trait) |
| Enterprise invoices at net 30/60 | — | v0.3 |
| Cloud usage charged on day 3 of the next month | charged on the 1st | v0.3 or v0.9 (rate cards per provider) |
| Payroll on the last working day | recurring expenses on the 1st | v0.3 |
| Hardware paid at order, depreciated in a P&L view | — | v0.4 / v0.9 |
| Refunds, SLA credits | — | v0.3, v0.11 |
| Egress, storage, per-request pricing | — | with the components that need them |

## 10. Scenario format and registries

The scenario file is the only contract between the game master and the
engine. It is self-contained: seed, company, customers, architecture,
catalogue, economy, availability, objectives, events. A game is that file
plus the player's action log.

### 10.1 Authoring format and schema

- **Authored in YAML**, one file, `scenarios/<id>/scenario.yaml`. YAML
  because an LLM writes it and a human reviews it: multi-line text for the
  briefing and notes, comments, less punctuation.
- **A strict subset of YAML.** The loader reads the YAML node tree and
  rejects anchors, aliases, merge keys, explicit tags, duplicate keys and
  multi-document files before decoding; decoding rejects unknown fields.
  Every rejection names the line and the path (`events[1].timing.window.to`).
- **Bounded before it is parsed.** A scenario is untrusted input (an
  LLM writes it, and the online stage will take uploads): a file
  over 1 MiB is refused before parsing, and nesting deeper than 32 is
  refused (`go.yaml.in/yaml/v4`'s `loaderlimits` plugin stops the
  parser there; should it prove unsuitable, the loader checks the
  depth itself while it walks the node tree, the size cap bounding
  what the parser builds; a v0.1 scenario nests about six deep). A scenario given as JSON is
  decoded with unknown fields refused and anything after the document
  rejected.
- **Canonical form is JSON.** After loading, the engine works on a typed
  Go value. Its canonical JSON encoding (keys in schema order, defaults
  filled in, integers as JSON integers and every other number as a
  decimal string) is what saves embed and what the
  scenario hash (SHA-256) is taken over. A scenario can also be given as
  that JSON.
- **The schema is defined in Go** (types plus each registry entry's
  parameter specification) and is the authority. `archgm schema` emits a
  JSON Schema (draft 2020-12) from it, committed at
  `schema/scenario-v1.schema.json` for editors and for the GM's reference;
  CI fails if the committed file differs from the generated one.

### 10.2 Format version

- Every file starts with `format: archgm/scenario` and `version: 1`.
- **The version changes only on an incompatible change:** a field
  renamed, removed, or given another meaning. Additions do not change it:
  a new registry entry (an event kind, a component), a new optional field
  or block. An older engine meets an addition as an unknown kind or field
  and rejects the file loudly, which is the behaviour wanted.
- An engine accepts the versions it knows and rejects any other loudly:
  "scenario format version 2 is newer than this engine (archgm 0.1.0)
  supports (1)". It never guesses.
- An unknown `kind`, model, field or reference is rejected with the list
  of what this engine knows, so a scenario written for a newer engine fails
  loudly on an older one.

### 10.3 Values

| Value | Syntax | Notes |
|---|---|---|
| Identifier | `[a-z][a-z0-9-]{0,39}` | unique within its block; boxes and segments share one namespace; `customers`, `mrr`, `cash`, `unbilled`, `time`, `journey` are reserved (observable names) |
| Decimal | a YAML number or string, read from its **text** into an exact decimal, then converted once to the engine's type | `0.5`, `"0.03"`; no exponents, no `.inf`/`.nan` |
| Money | a string, at most six decimals | `"49.00"`; converted to micro-units, within the field's range (section 9.1) |
| Integer | a YAML integer | within the parameter's range |
| Duration | a string of integer-and-unit parts, units `ms`, `s`, `m`, `h`, `d` | `"90s"`, `"1h30m"`, `"3d"`; `ms` only where the parameter is a latency; otherwise whole seconds |
| Instant | RFC 3339, UTC (`Z`), whole seconds | `"2027-01-20T10:30:00Z"`; must lie in `[start, end)` unless stated; `start` and `end` themselves on whole minutes |
| UTC offset | a string `±HH:MM`, the sign always written | `"+01:00"`, `"-05:30"`; whole minutes, minutes 00–59, from `-12:00` to `+14:00`; `-00:00` refused (write `+00:00`) |
| Text | a string (block scalars allowed) | `briefing`, labels, notes |

### 10.4 Structure

```yaml
format: archgm/scenario
version: 1
id: first-server                 # same as the folder name
title: "Ten customers, one server"
seed: 4242
start: "2027-01-04T00:00:00Z"
end:   "2027-02-15T00:00:00Z"
currency: USD

briefing: |                      # shown to the player at start
  You run Ledgerly, invoicing for small bakeries...
gm_notes: |                      # never shown to the player
  The night crash teaches that only perceived failures count...

catalogue:                       # what can be bought, with prices
  sizes:
    - {id: vm-1, for: server,   vcpu: 1, ram_mb: 2048, disk_gb: 40, price_per_month: "15.00"}
    - {id: vm-2, for: server,   vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: "30.00"}
    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}

architecture:
  boxes:
    - {id: app, kind: server,   label: "App server", size: vm-1}
    - {id: db,  kind: database, label: "Database",   size: db-1}
  lines:
    - {from: bakeries, to: app}
    - {from: app, to: db}

customers:
  segments:
    - id: bakeries
      kind: self_serve
      label: "Bakeries"
      initial_customers: 10
      price_per_month: "49.00"
      utc_offset: "+01:00"
      activity:      {model: weekly_table, weekdays: [0,0,0,0,0,0,0,0,0.3,1,1,1,0.8,1,1,1,1,1,0.3,0,0,0,0,0],
                      weekend: [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}
      journey:       {model: request_response, requests_per_customer_per_second: 0.5,
                      apdex_t: "500ms", timeout: "30s",
                      steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]}
      satisfaction:  {model: asymmetric_stock}          # all defaults
      churn:         {model: linear_hazard}
      acquisition:   {model: steady_rate, per_month: 4}

economy:
  starting_cash: "800.00"
  overdraft: "0.00"
  recurring_expenses:
    - {id: tools, label: "Domain, e-mail, accounting", amount: "40.00"}

availability:
  actions: [restart, resize]
  sizes: {app: [vm-1, vm-2], db: [db-1]}

objectives:
  - {kind: survive}
  - {kind: customer_count, params: {at_least: 8}}

events:
  - id: night-crash
    kind: crash
    target: app
    timing: {at: "2027-01-12T02:00:00Z"}
    params: {recovery: auto, recover_after: "25m"}
    expect: unnoticed
  - id: day-crash
    kind: crash
    target: app
    timing: {window: {from: "2027-01-20T09:00:00Z", to: "2027-01-20T14:00:00Z"}}
    params: {recovery: manual}
    expect: felt
```

Component parameters (`boot_time`, `base_mem_mb`, `mem_per_inflight_mb`,
`max_queue`) are optional per box under `params:`, with the component's
defaults (section 11.1).

#### Typed entries

Everything that varies by type has the same shape: an `id` where it can be
referenced, a `kind` (or, for a segment trait, a `model`) naming a
registry entry, and that entry's parameters, either inline (a segment's
kind parameters, segment traits) or under `params:` (boxes, events,
objectives). A `params:` block may be left out: an absent block is an
empty one, so every parameter takes its default and a required one is
reported missing. The schema of the parameters is the registry entry's.

#### Activity tables

`weekly_table` takes two 24-value lists, `weekdays` (Monday to Friday)
and `weekend`, one value per local hour `00`–`23`, each in `[0, 1]`. The
value applies for the whole hour (no interpolation in v0.1).

### 10.5 Registries

Every type the format can name is an entry in a registry. v0.1's
registries and their entries are in section 11:

| Registry | v0.1 entries | Named in the file by |
|---|---|---|
| components | `server`, `database` | box `kind` |
| segment kinds | `self_serve` | segment `kind` |
| segment trait models | `activity: weekly_table`, `journey: request_response`, `satisfaction: asymmetric_stock`, `churn: linear_hazard`, `acquisition: steady_rate`, `billing: monthly_calendar` | trait `model` |
| actions | `restart`, `resize` | `availability.actions` |
| event kinds | `crash` | event `kind` |
| event timings | `at` (fixed), `window` (windowed) | the key under `timing` |
| objectives | `survive`, `customer_count`, `keep_cash_above` | objective `kind` |
| sensors | `host_metrics_basic` | implicit on every box in v0.1 |
| notice kinds | see section 11.7 | (engine output) |
| ledger entry kinds | `subscription_revenue`, `hosting_charge`, `recurring_expense` | (engine output) |

**Each registry entry carries** (the extensible-registry rule):

1. a name, unique in its registry, never reused with another meaning;
2. a typed parameter specification: name, type, unit, range, default,
   whether required;
3. its engine implementation, behind the registry's Go interface;
4. its documentation: a one-line summary, what it teaches, guidance for
   the GM (when to use it, typical values), and what a player sees of it.
   A unit test fails on any entry missing one of these.

From (2) the schema is generated; from (4) the GM's catalogue and the
player's reference are generated (section 16.4).

**Changing an entry incompatibly means a new entry** with a new name
(`churn: peak_end_hazard` beside `linear_hazard`), never a silent change of
meaning. Old scenarios keep working, or fail loudly when an entry is
retired.

**Segment traits are models.** A segment is a kind plus one model per
trait (activity, journey, satisfaction, churn, acquisition, billing). The
segment kind lists which traits it requires and which models it accepts.
This is how v0.3 brings contract segments, peak-end satisfaction or Bass
acquisition: new models beside v0.1's, chosen per segment.

### 10.6 v0.1 topology rule

The format describes boxes and lines in general (a **line** connects a
segment to a box, or two boxes; requests flow along it). The v0.1
engine accepts exactly: one segment, one `server` box, one `database`
box, lines `segment → server → database`, and a journey whose steps are
the server then the database. Any other topology is rejected by the validator with
"topology not supported by this engine version". Later versions widen the
rule without changing the format.

### 10.7 Scenario folder

```
scenarios/<id>/
  scenario.yaml            the scenario (authoritative)
  brief.md                 the brief the GM was given, and its design notes
  validation.json          the last validator report (written by archgm validate --write)
  playtest/
    report.md              the playtester's report
    summary.json           the launcher's author-side summary of every game played
    games/<n>.save.json    every game of the playtest, in order
    solution.save.json     the reference solution: a copy of the chosen won game
```

The id is the folder name (stage 3 of the validator checks it whenever
the file is read as a folder's `scenario.yaml`, section 12.1).
Everything here is versioned in git; there is
no sealed part in v0.1: the event schedule lives in `scenario.yaml`
and `gm_notes`, and keeping it from the player is the interface's job
(section 13).

## 11. v0.1 catalogue: the registry entries

The simplest catalogue: one customer segment, one server, one database;
two actions; one event kind with two timings; three objective types; one
sensor. Each entry below is a registry entry in the sense of
section 10.5. The alert actions (set or
delete a rule, acknowledge an alert) are not registry entries: they
belong to the engine and are always available (section 14.3).

### 11.1 Components

| Parameter | `server` default | `database` default | Range | Meaning |
|---|---|---|---|---|
| `boot_time` | 60s | 120s | 5s–30m | time from restart, resize or OOM to `up` |
| `base_mem_mb` | 512 | 512 | 0–RAM: at most the `ram_mb` of the box's size and of every size it may be resized to (checked at stage 3, section 12.1) | memory used at idle |
| `mem_per_inflight_mb` | 2 | 8 | 0–4096 | memory per request (server) or per active query (database) in flight |
| `max_queue` | 500 | 100 | 1–100,000 | backlog beyond which requests are rejected (worker queue; database connections) |

Both are boxes in the flow model (section 7); they
differ by defaults and by the role the v0.1 topology gives them. A box
has a `size` from the scenario's catalogue whose `for` matches its kind.

**Sizes** (`catalogue.sizes`): `id`, `for` (`server` or `database`),
`vcpu` (1–64), `ram_mb` (256–1,048,576), `disk_gb` (1–65,536; no mechanic
in v0.1, shown and priced only), `price_per_month` (money). Suggested
game prices, rounded from the research's hyperscaler and budget-cloud
figures (costs-and-hosting §3): 1 vCPU / 2 GB server about $15, 2 / 4 GB
about $30, 4 / 8 GB about $60; a small managed database about $25, the
next size about $50. They are labelled game prices.

### 11.2 Segment kind `self_serve` and its trait models

`self_serve` requires `initial_customers` (0–100,000), `price_per_month`
(money), `utc_offset` (a UTC offset, section 10.3), and the traits `activity` and
`journey`. `satisfaction`, `churn`, `acquisition` and `billing` default to
the v0.1 models with their defaults when omitted.

| Trait | Model | Parameters | Spec |
|---|---|---|---|
| activity | `weekly_table` | `weekdays[24]`, `weekend[24]`, each 0–1; both required | section 10.4 |
| journey | `request_response` | `requests_per_customer_per_second` (0–1,000), `apdex_t` (10ms–60s), `timeout` (≥ 4 × `apdex_t`, ≤ 300s), `steps[]` (at least one): `{box, cpu_ms (0.01–60,000), calls (default 1; 0–1,000)}`; every parameter required but `calls` | section 7 |
| satisfaction | `asymmetric_stock` | `initial`, `adequacy`, `fall_time`, `rise_time` | sections 8.2 and 8.5 |
| churn | `linear_hazard` | `threshold`, `base_per_month`, `dissatisfied_per_active_day` | section 8.3 |
| acquisition | `steady_rate` | `per_month`, `threshold`, `independent_share`, `market_size` | section 8.4 |
| billing | `monthly_calendar` | none | section 9.2 |

### 11.3 Actions

| Action | Target | Parameters | Available when (game state) | Effect |
|---|---|---|---|---|
| `restart` | a box | none | no restart or resize of the player's is in progress on the box | the box goes `restarting` for its `boot_time`, then `up` with an empty backlog |
| `resize` | a box | `size`: a size allowed for this box by the scenario, other than its current one | no restart or resize of the player's is in progress on the box | the box goes `resizing` for its `boot_time`, billed at the new size from now, then `up` at the new size |

Resizing costs downtime, as a stop-and-start resize of a cloud machine
does: resizing in business hours is felt. Neither action costs money
directly; the new size's price does.

The state condition depends only on what the player can know: a
box that is up, down or restarting after running out of memory looks the
same to the player, so all three allow both actions, and only the
player's own restart or resize in progress blocks a new one
(section 13.3).
A restart or resize issued during an out-of-memory restart replaces it.

### 11.4 Event kind `crash`

The box stops: from the event's tick it is `down` and serves nothing.

| Parameter | Values | Default |
|---|---|---|
| `target` (top-level field) | a box id | required |
| `recovery` | `auto` (the provider or a watchdog brings it back) or `manual` (it stays down until the player restarts or resizes it) | required |
| `recover_after` | duration, 1m–7d; with `auto` only | required with `auto`, refused with `manual` (stage 3, section 12.1) |

**Fires with effect** only if the target is `up` at the event's tick; a
crash on a box that is not up is recorded as fired without effect, and
the validator rejects a scenario in which that happens in the idle run
(section 12).

**Every event declares `expect`:** `felt` or `unnoticed`. It is the GM's
stated intent, and the validator checks it. This resolves a tension in
the roadmap: the validator is to check that "every event fires and is
felt", while the simplest scenario's first crash is meant to go unnoticed.
Checking the declared intent covers both, and catches a "felt" crash that
lands at night as surely as an "unnoticed" one that lands at 10 a.m.

#### Timings

| Timing | Syntax | Tick |
|---|---|---|
| fixed | `timing: {at: <instant>}` | the instant |
| windowed | `timing: {window: {from: <instant>, to: <instant>}}` | drawn at load, uniformly over the window's whole seconds, both ends included, from the stream `event:<id>` |

Background rates and conditional triggers are v0.3 timings, added beside
these.

### 11.5 Sensor `host_metrics_basic`

On every box in v0.1, free, not removable: the basic host metrics a
hosting provider shows. Each minute it publishes, for the box:

- `cpu`: the mean of `busy_b` over the minute's ticks the box was up, as
  an integer percent (rounded half up);
- `mem`: the mean of `mem_b / RAM_b` over the same ticks, as an integer
  percent, capped at 100.

If the box was up for none of the minute's ticks, the minute has **no
data** for both: the agent runs on the box and dies with it. History is
kept for 14 days. See
section 13.2.

### 11.6 Objectives

| Objective | Parameters | Met | Failed |
|---|---|---|---|
| `survive` | none | at the end, if the game was not lost | at bankruptcy |
| `customer_count` | `at_least` (integer), `on` (instant, default `end`; may equal `end`) | customers ≥ `at_least` at the instant `on` | customers < `at_least` at `on` |
| `keep_cash_above` | `amount` (money) | at the end, if never failed | after any cash batch, balance < `amount` |

- "At the instant `on`" means the state after the last tick before `on`.
  An `on` equal to `start` has no tick before it: the objective is
  judged after tick 0, whose state still has the starting customers
  (customers change only at a minute's end).
- **An objective's status** is `pending` during play, then `met`,
  `failed`, or `unresolved`: the game ended before the objective could be
  judged (a `customer_count` dated after a loss, a `keep_cash_above` in a
  game lost to another objective).
- **The game ends at the first failure** (lost, reason
  `objective_failed:<index>`), or at bankruptcy (lost, `bankrupt`), or at
  `end`. At `end`, every objective resolves to met or failed; the game is
  won if all are met. When several failures fall on one tick, bankruptcy
  comes first, then the objectives in file order: the reason names the
  first, and the result lists them all.
- A scenario has at least one objective; `survive` is the usual first.
- **The result** at the end of the game: outcome (`won` or `lost`), reason
  and every failure of the final tick, end instant, cash and the lowest
  balance reached, unbilled hosting, each objective's status; per
  segment, customers at the start and the end, customers won, customers
  lost by cause (unhappy with the service, other reasons), **customers
  not won** (rounded to one decimal, section 8.4),
  and **MRR** at the start and the end. MRR shows what late churn costs
  even when the game ends before the next bill. The omniscient result
  adds final satisfaction and the customer-minutes of bad service
  (minutes whose Apdex was below `adequacy`, times the customers active).

### 11.7 Notices

Player-visible, tick-stamped messages, each with a kind and a severity
(`info`, `warning`, `critical`). v0.1's kinds:

| Kind | Severity | When |
|---|---|---|
| `game_started` | info | tick 0, with the briefing |
| `customers_lost` | warning | a minute in which customers left, with the reason: "2 customers cancelled their subscription: 1 unhappy with the service, 1 for other reasons." |
| `customers_won` | info | a minute in which customers joined |
| `billing` | info | each billing batch: revenue, charges, expenses, balance |
| `action_started` | info | a player action applied |
| `action_completed` | info | a restart or resize finished |
| `objective_met` | info | an objective met before the end |
| `objective_failed` | critical | an objective failed |
| `game_ended` | critical if lost, info if won | the end of the game, with the result |

Nothing that happens to a box unprompted (a crash, an OOM, a recovery)
produces a notice: the player learns of it only through what they can
see, and through the alert rules they set on it.

**Notices are not alerts.** A notice is the game's own message; the
player does not define it, and it never changes the speed. An alert
comes from a rule the player set, can fire, resolve and be acknowledged,
and drops the speed to x1 (section 14.3).

### 11.8 Ledger entry kinds

`subscription_revenue`, `hosting_charge`, `recurring_expense`
(section 9.2).

## 12. Validator

`archgm validate <scenario>` is the deterministic gate every scenario
passes before anyone plays it: the GM's, and later an online GM's. It
checks that the file is well-formed, that it runs, that every event fires,
and that each event is felt or goes unnoticed as the GM declared.
Whether the scenario can be won is the playtest's job, not the
validator's (section 16.3).

### 12.1 Stages

Each stage runs only if the previous one passed. All findings of a stage
are reported together, each with its path and, for the file stages, its
line.

| # | Stage | Checks |
|---|---|---|
| 1 | Parse | the YAML subset (section 10.1); `format` and `version` known |
| 2 | Schema | every field known and typed; required fields present; values in range; every `kind` and `model` in the engine's registries |
| 3 | References and semantics | ids unique and well-formed; every reference resolves (box sizes and their `for`, line ends, journey steps, event targets, availability entries); `start < end`, span ≤ 366 days; instants in `[start, end)` (`on` may equal `end`); `window.from ≤ window.to`; `timeout ≥ 4 × apdex_t`; `rise_time ≥ fall_time`; each box's `base_mem_mb` at most the `ram_mb` of its size and of every size in its availability list; a crash's `recover_after` given when its `recovery` is `auto`, and only then; each segment's `market_size`, when given, at least its `initial_customers`; the currency has two decimals; each box's size is in its availability list when `resize` is available; at least one objective; the v0.1 topology rule (section 10.6); the `id` equals its folder's name when the file is a folder's `scenario.yaml` (section 10.7) |
| 4 | Idle and healthy runs | two full deterministic runs with no player action, each to the end or to a loss, without an engine error (NaN, infinity, invariant breach): the **idle run**, with every event, and the **healthy run**, with no event at all |
| 5 | Events fire | in the idle run, every event's tick is before the game ended, and the event fired with effect (a crash found its target up) |
| 6 | Felt or unnoticed | for each event, an ablation run: the idle run without that event; the two runs are compared (section 12.2) against the event's `expect` |
| 7 | Determinism | the idle run, repeated, ends on the same state hash |

### 12.2 Felt and unnoticed

For an event `e`, compare the idle run (all events) with the ablation run
(all events but `e`), minute by minute:

- **unnoticed** holds when the two runs have bit-identical satisfaction at
  every minute, the same customer count at every minute, and the same
  ledger. Exact equality is meaningful because the engine is
  deterministic: an event no customer was exposed to leaves the customer
  state untouched.
- **felt** holds when satisfaction differs by at least 0.01 at some
  minute, or the customer count differs at some minute.
- A difference smaller than that, with identical customer counts, is
  **neither**: the validator rejects it ("the crash at 08:58 is barely
  felt: move it, or declare it unnoticed and move it out of active
  hours"). An ambiguous event teaches nothing.

The comparison is made up to the earlier of the two runs' ends.

### 12.3 Report

- Human-readable text by default; `--json` gives the same content as a
  JSON document (schema committed under `schema/`).
- **The JSON keeps full precision; the text rounds.** The JSON's
  numbers are the measures as computed. The text form, and every
  warning's and finding's message (prose in both forms), prints a
  measure rounded half away from zero to fixed decimals: four for a
  fraction of one (Apdex, satisfaction, the settle level, a
  satisfaction difference, an adequacy or a churn threshold), three for
  seconds (a response time), one for months (the runway, the game's
  length) and for customer-minutes. A measure that is not zero but
  rounds to zero prints as `<` and the smallest step (`< 0.0001`), or,
  below zero, as `>` and the step's negative (`> -0.0001`).
  Warnings and verdicts compare the full values, never the printed
  ones.
- On success: the idle run's summary (outcome, reason, end cash, the
  lowest balance and when it was reached, customers, bad
  customer-minutes); the **runway at zero customers** (the starting cash
  divided by the monthly costs at the start: hosting at the starting
  sizes plus the recurring expenses, in months); the healthy run's
  summary (outcome, customers at the end, the lowest minute Apdex in
  active time, the mean response time, and the **settle level** of
  satisfaction: its mean over the run's last seven days,
  section 8.2); each event's drawn tick
  (for windowed events), its fired status and its felt measurement
  (maximum satisfaction difference, customers lost to it).
- **Warnings** do not fail validation; the GM decides:
  - the idle run is already won (the scenario may need no player
    action); an objective is already met at start;
  - the server's utilisation in the idle run never exceeds 50% while
    `resize` is available (resize is pointless);
  - the healthy run has an active minute whose Apdex is below
    `adequacy`, or settles below the churn threshold: customers suffer
    with no incident at all;
  - the Apdex threshold `apdex_t` is less than five times the healthy
    run's mean response time: a healthy service already loses score;
  - the runway at zero customers is longer than the game: bankruptcy
    cannot happen;
  - a felt event fires after the game's last 1st: the customers it costs
    cost no cash within the game (only MRR shows them).
- `--write` stores the JSON report as `scenarios/<id>/validation.json`.
- Exit status: 0 valid, 1 invalid, 2 usage or I/O error.

### 12.4 Cost

One idle run, one repeat, one healthy run and one ablation run per
event: for the simplest scenario (six weeks, two events) five runs of
about 3.6 million ticks.
Budget in section 17.4.

## 13. Visibility and availability

Two filters stand between the engine's state and any client. **Visibility**
decides what a client can see; **availability** decides what it can do.
Both are applied by the engine, once, for every client (CLI, HTTP, stream,
playtester), so what the API offers is exactly what a player has: no
more, no less.

### 13.1 Views

A **view** is a projection of the full state. v0.1 has two:

| View | Who uses it | Sees |
|---|---|---|
| `player` | a human player, the playtester, (later) observers | section 13.2 |
| `omniscient` | the validator, the GM while tuning, tests, debugging | everything, including the event schedule and every flow and customer quantity |

The player view is the default everywhere. The omniscient view must be
asked for explicitly (`--view omniscient`). **The server enforces it:**
it refuses the omniscient view unless it was started with `--author`,
and never in playtest mode (section 14.6). The CLI refuses it
too when the environment variable `ARCHGM_PLAYER_ONLY=1` is set (the
playtest launcher sets it).

### 13.2 The player view in v0.1

**Visible:**

- the calendar time and tick, the game status, the speed (target and
  achieved) and what holds it at x1;
- the scenario's title and briefing (which describes the company), its
  objectives and their status;
- the architecture: boxes (id, kind, label, size and its specs), lines,
  segments (id, label, price, UTC offset);
- the catalogue entries the scenario makes available, with prices;
- each box's metrics from its sensors: `cpu` and `mem` per minute, or
  "no data", with 14 days of history;
- what the player started: an action's progress ("app restarting, up at
  10:42:30"), the action log;
- customers (count, per segment and in total), monthly recurring revenue
  (count × price), cash balance and the unbilled hosting of the current
  month, each with 14 days of history like the box metrics; the ledger;
- what the scenario fixes of its economy: the recurring expense lines
  (id, label, monthly amount) and the overdraft, in the state document's
  `costs` object (`recurring_expenses`, then `overdraft`). They are
  scenario constants, not observables: no alert rule watches them;
- notices (section 11.7);
- the player's alert rules, their alerts' states and the alert log
  (section 14.3);
- the available actions (section 13.3); at the end, the player result.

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
(section 16.4).

#### Observables and sensors

Every quantity a view can show is an **observable** with a stable name:
`<box>.cpu`, `<box>.mem`, `<segment>.customers`, `customers` (all
segments), `mrr`, `cash`, `unbilled`; the omniscient view adds names such
as `<box>.backlog`, `<segment>.satisfaction`, `journey.apdex`. The player
view contains an observable only if something grants it:

- **business observables** (cash, ledger, customers, MRR, notices, time)
  are granted to the player by the game itself;
- **technical observables** are granted by **sensors**, which are
  registry entries attached to boxes. v0.1 has one, `host_metrics_basic`,
  on every box, granting `cpu` and `mem` at one-minute resolution.

A sensor has its own health: it produces data only while what it runs on
is up. **This is the plug-in point for v0.6**: monitoring options are new
sensors the player buys (golden signals, per-endpoint metrics, logs,
external probes that survive the box's death), each granting more
observables, at a finer resolution, with its cost. The view code does not
change; the set of granted observables grows.

Alert rules (section 14.3) can only watch observables in the
player's view, so an alert never reveals hidden state. In v0.1 they can
watch every player observable with a value: the box metrics, the
customer counts, MRR, cash and the unbilled hosting.

### 13.3 Availability

The actions offered are the intersection of three layers:

1. **Engine:** the action registry of this build.
2. **Scenario:** `availability.actions` lists the action kinds this
   business can use, and `availability.sizes` the sizes each box may be
   resized to. Nothing is available unless listed. This is where the GM
   says "no SLO mechanics for a ten-customer shop".
3. **Game state:** each action's precondition on the current state
   (section 11.3).

**Rule: a precondition may only depend on what the player can see.**
Otherwise the list of actions would leak hidden state (a "restart"
appearing only when a box is down would announce the crash, and one
disappearing while a box restarts after running out of memory would
announce that). v0.1's preconditions depend only on the player's own
action in progress.

**Availability is game state,** initialised from the scenario. v0.1 never
changes it during play; v0.3's events and accepted opportunities will
**unlock** entries by changing it, which needs no change to the listing.

#### The listing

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

- Unavailable actions are **absent**, whatever the layer that removed
  them.
- `more_locked` is true when the engine knows action kinds the scenario
  does not enable: the single inert "more options locked" entry the UI
  shows.
- **Once the game has ended the listing is empty** (`actions` `[]`,
  `more_locked` false), whatever the three layers say: an ended game
  takes no action. An action or an alert action submitted to an ended
  game is refused with `game_ended` (the access model), before the
  listing is checked.
- Submitting an action not in the current listing is rejected with
  `action_unavailable` and changes nothing; it is not logged.
- The alert actions are not in the listing: they are always available
  and belong to the engine, not to the scenario (section 14.3).

## 14. Engine API, CLI, HTTP and the state stream

The game runs live in a server, at a speed the player sets, and the
player's command-line client is a thin client of that server. One
API, one set of JSON documents, three layers:

- **`internal/session`**, the deterministic game: every operation on a
  game, and the only code that moves its clock, through `step`
  (section 14.1);
- **`internal/live`**, the live driver inside `archgm serve`: it paces
  `step` against the wall clock, and handles joining and leaving, the
  speed, alerts' drop to x1 and the blocking wait (sections 14.2 to 14.4);
- **the author path**, `archgm author`: commands that step a save file
  at full speed, for the game master, the validator and the tests, never
  for a player (section 14.8).

Every client goes through the session and the view: the CLI, the HTTP
server, the stream and the playtester. The CLI's `--json` output and the
HTTP bodies are the same documents. Every document carries `"api": 1`;
its JSON Schemas are generated from the Go types into `schema/` like the
scenario's.

### 14.1 Session operations

| Operation | Does | Notes |
|---|---|---|
| `new(scenario)` | a game at tick 0 | loads and checks the scenario (validator stages 1–3) |
| `load(save)` | replays a save to its tick | verifies checkpoints (section 15); starts from a valid snapshot when one is given (section 15.4) |
| `state(view)` | the current view | section 13 |
| `history(view, observable, from, to)` | a series | a series for every player observable (section 13.2), business figures included, one sample per minute (a business figure's value at the minute's end), 14 days, in either view; any other observable is refused with `unknown_observable`; `from` and `to` are instants and select the samples in [`from`, `to`); a sample is dated at its minute's start and holds the value at the minute's end, so a `to` at the current instant includes the latest complete minute |
| `actions(view)` | the available actions | section 13.3 |
| `act(kind, target, params)` | accepts an action for the current tick | stamped `n`, applied in tick `n`'s queue phase (section 6.3); returns "accepted, stamped tick `n`", or `action_unavailable` / `invalid_params` / `already_pending` |
| `alert_set(rule, condition)`, `alert_delete(rule)`, `alert_ack(rule)` | the alert actions | section 14.3; stamped and logged like `act` |
| `alerts(view)` | the alert rules and their alerts | section 14.3 |
| `check_condition(view, condition)`, `holds(condition)` | checks a condition on an observable in a view; judges a checked one on the current values | section 14.8: the author path's stop conditions; `invalid_condition` / `unknown_observable` as `alert_set` refuses; the player view accepts exactly what an alert rule may watch, the omniscient view any observable; no game time moves |
| `notices(since)`, `ledger(since)`, `alert_log(since)` | the journals | `since` is a tick: the entries at or after it |
| `step(ticks, stop_on_alert)` | runs up to that many ticks | `ticks` at least 1 (0 is refused, `invalid_params`); stops early, after the tick, when the game ends, or when an alert fires if `stop_on_alert` is set; returns why it stopped |
| `result(view)` | the end-of-game result | once ended; before, there is none: a client gets `null`, not an error |
| `save()` | the save document | section 15 |
| `stream(view, cadence)` | the message stream | section 14.7 |

`step` is the only way game time moves: the live driver calls it in
batches paced by the wall clock, the author path calls it at full speed.
The session itself never reads the wall clock.

Errors are JSON documents with a stable `code`, a `message` for people,
and a `path` where it applies. Nothing is coerced: a bad parameter is an
error, not a default. A `game_ended` error also carries `result`: the
game's result in the player view, as `result(player)` gives it. The
operations that change a game take no view, in the CLI or over HTTP;
an author reads the omniscient result with `result`.

### 14.2 Live games in the server

`archgm serve` holds games in memory, each driven by one goroutine that
owns its session; every request on a game is serialised through it.

#### Creating a game

- `POST /v1/games {scenario: "<id>"}` creates a game from
  `scenarios/<id>/scenario.yaml` under the server's scenarios root
  (`--scenarios`, default `scenarios/`). A player names a scenario by its
  id, never by a file path. An author may also send a scenario
  document or a save document (section 14.6).
- **A playtest server** (section 14.6) also takes a body naming no
  source, `{}`, and creates a game of its one scenario: that is what
  `game new` without an id sends, the playtester knowing the briefing,
  not the scenario's id. Any other server refuses `{}` `invalid_request`,
  as every server refuses a body naming several sources.
- **A refused creation:** an id the server does not hold is
  `invalid_params`, path `scenario` (on a playtest server, any id but its
  own); an invalid scenario document or save is `invalid_params`, path
  `scenario_document` or `save`; a scenario document over 1 MiB is
  `too_large`, path `scenario_document`, and a save over 16 MiB
  `too_large`, path `save`. A body over its cap (section 14.6) is
  `too_large` with no path; since a save travels inside a body capped at
  16 MiB, that is how an oversized save is refused in practice, the
  save's own check standing as a guard. A scenario under the scenarios
  root that fails to load is the server's own fault, not the client's:
  `internal_error`, logged.
- The new game gets an id `<scenario-id>-<n>` (`n` counts from 1 in the
  server's data directory) and status `stopped`: **it waits for its
  player to join.**

#### Joining and leaving

- **One player per game.** `join` starts the clock: status `running`, at
  x1. A game always resumes at x1, whatever speed it had when it was
  left. Joining a game that has a player is refused
  (`already_joined`).
- **`leave` is the only way to stop the clock**.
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
  save there (a verified replay, section 15.2), each `stopped` until its player joins. A server restart is
  therefore a leave. A save that cannot be read or verified is reported
  in the server's log and left as it is; the server starts without that
  game.

#### Deleting a game

`DELETE /v1/games/{id}` removes a game from the server, in any status:
a running game stops at the end of its current batch, its stream
subscribers are closed without an `end` message, and its save, snapshot
and live log are removed from the data directory, nothing written
first. A player may delete any game, an author too; a playtest server
refuses it (`playtest_limit`). The server does not reuse a deleted
game's id while it runs; after a restart, `n` counts again from the
saves present.

#### Speed and "run until"

`PUT speed` sets the speed of a running game:

| Speed | Meaning |
|---|---|
| `1`, `10`, `100`, `1000`, `10000` | that many game seconds per real second; x1 is real time and the minimum |
| `max` with `until` | **run until:** as fast as the machine allows until an alert fires, the `until` bound (an instant, or `month-end`, the default), or the end of the game. At the bound the speed returns to x1. |

- **There is no speed 0** and no pause: a request
  for any value off this ladder is refused (`invalid_speed`).
- While an alert is firing and unacknowledged, any speed other than x1
  is refused with `speed_held`, its message listing the alerts that hold
  it (section 14.3).
- A speed change on a game that is not running is refused
  (`not_joined`, `game_ended`).
- `max` with an `until` instant at or before the game's time is
  refused (`invalid_params`, path `until`): a run until always runs at
  least one tick. `month-end` is always after it.
- **Speed is not game state.** It is not in the save or the state hash,
  and it never changes what a given action log produces
  (section 6.7).

#### The live loop and how actions are stamped

The game's goroutine runs ticks in **batches**: each batch runs the ticks
the target speed owes since the last one, then serves the requests that
arrived meanwhile, then sleeps to hold the speed. **Every batch stops
after 10 ms of real time,** at any speed: at `max` it runs as many ticks
as fit, and at a ladder speed the machine cannot hold, the ticks it owed
and could not run are dropped from what it owes, never caught up later
in a burst. The game then runs slower than its target, and the achieved
speed (ticks per real second over the last second) shows it.

- **A player request is applied between two batches,** at the tick the
  game is then at: an action, or an alert action, is checked and
  accepted for that tick, stamped with it, and applied in its queue phase
  at the start of the next batch (section 6.3). Which tick an action
  lands on depends on real time; the save records it, so the game
  replays exactly.
- **A batch stops early** after the tick at which an alert fires (the
  speed drops to x1 before any further tick), the game ends, or a
  run-until bound is reached.
- Reads (state, history, journals) are served between batches too, so a
  client always sees the state between two ticks.

#### Saves written by the server

The server writes a game's save, atomically (write then rename), to
`<data>/games/<game-id>.save.json`:

- when the game is created, so a game nobody has joined yet survives a
  restart and its id is not given again;
- after every accepted player action, alert actions included;
- on `leave`;
- at every daily checkpoint (section 6.6), with the day's snapshot
  beside it (section 15.4);
- when the game ends;
- on a normal shutdown (an interrupt or terminate signal): the server
  leaves every running game, writes its save, and records the leave in
  its live log with the reason `shutdown`.

If the server process dies without a normal shutdown, the game resumes
from its last save, at most one game day earlier than where it was.

Beside each save the server appends a **live log**
(`<data>/games/<game-id>.live.ndjson`): every join, leave and speed
change (the player's, the drop to x1, a run-until bound), and the
game's end, each with its tick and the real time. The end line (event
`end`, status `ended`, reason `ended`) carries no result, which the save
records: it closes the last running span, so the real time played
counts up to the end. It is not game state and not part of the save; the playtest
launcher reads it (section 16.3).

### 14.3 Alert rules

The player's own alerts, on what the player can see. In v0.1 they watch the free basic host metrics and the business
figures; bought monitoring (v0.6) widens what they can watch and adds
alert policies and silences.

#### Rules

An **alert rule** has an id chosen by the player (an identifier,
section 10.3) and a condition:

| Condition | Form | Example |
|---|---|---|
| threshold on a metric | `<box>.cpu` or `<box>.mem`, then `<`, `<=`, `>` or `>=`, then an integer percent | `app.cpu>80`, `db.mem>=90` |
| no data | `<box>.cpu=nodata` or `<box>.mem=nodata` | `app.cpu=nodata` |
| customers | `customers` or `<segment>.customers`, an operator, an integer | `customers<9` |
| money | `cash`, `mrr` or `unbilled`, an operator, an amount | `cash<100.00` |

- A condition may name only an observable in the player's view
  (section 13.2),
  so an alert never reveals hidden state.
- A threshold compared with "no data" is false: a box that crashed
  resolves its `cpu>80` alert and fires its `cpu=nodata` one.
- A game holds at most 32 rules.

#### Evaluation

Rules are evaluated in the last step of a tick, after the game checks,
while the game is still running (section 6.3): at every
tick that ends a minute (sensor samples, customer counts, unbilled
hosting), at every tick with a cash batch, and at the tick a rule is
created (against the current values). Evaluation reads only the player
view's values, and its result is game state, in the state hash.

**No data waits for the first minute.** A sensor reports at a minute's
end, so until the game's first minute has ended a box's metrics have no
data although nothing has stopped arriving. A `=nodata` condition is
false until then: a rule on no data set at the start stays resolved,
and is first judged on the first sample, at the first minute's end,
where it fires only if the box was down throughout that minute. The
view still shows those metrics as no data (section 13.2); only the
rule waits. Thresholds need no such wait: against no data they are
false anyway.

#### States

The **alert rule** is the condition the player sets; the **alert** is
its state:

| State | Entered when | Effect |
|---|---|---|
| `resolved` | the rule is created; its condition is false at an evaluation | none; it can fire again |
| `firing` | its condition becomes true at an evaluation | notify the player; drop the speed to x1 |
| `firing`, acknowledged | the player acknowledges a firing alert | no more notifications; no longer holds the speed; it cannot fire again until it has resolved |

Deleting the rule removes it and resolves its alert; setting it again is
the player's decision. Basic alerts have no timed silence: silences are a
feature of bought monitoring tools (v0.6).

**When an alert fires** it enters the alert log (`alert_log`) and the
stream (an `alert` message, section 14.7). In a live game the speed drops to x1 at
the firing tick, and a blocked `wait` returns (section 14.4). On the author path,
`run` stops on it when asked (section 14.8).

**The speed stays at x1 while any alert is firing and unacknowledged.**
Acknowledging it or deleting its rule releases the speed as soon as the
alert action is accepted, before the tick it is stamped with runs, so a
speed change right after it is not held; it does not restore the
previous speed, which the player sets again.

#### The alert actions

`alert_set {rule, condition}`, `alert_delete {rule}` and
`alert_ack {rule}` are **player actions**: stamped with the tick they
apply at, recorded in the save's action log, replayed exactly. They are
**always available**: they belong to the engine, not to the action
registry, so a scenario neither lists nor removes them, and without them
nobody could play at speed. The actions listing
(section 13.3)
lists the scenario's actions on the map; the player reference documents
the alert actions.

Rejected, not logged: `invalid_condition`, `unknown_observable` (not in
the player's view), `rule_exists` (delete it first), `too_many_rules`,
`no_such_rule`, `not_firing` (acknowledging an alert that is not firing
or is already acknowledged), `already_pending` (another alert action on
the same rule was accepted for this tick, section 6.3).

#### Notices are not alerts

A **notice** is a message the game itself sends (customers lost, a bill,
an action finished): the player does not define notices, and a notice
never changes the speed. An **alert** comes only from a rule the player
set. A player who wants to be woken when customers leave sets a rule on
`customers`.

### 14.4 The blocking wait

`wait(timeout, since)` blocks until the first of:

| Reason | When |
|---|---|
| `alert` | an alert is firing and unacknowledged, or an alert fired since `since`, even one that has resolved since; at once if either already holds |
| `ended` | the game has ended; at once if it already has |
| `until_reached` | a run-until bound was reached since `since` |
| `stopped` | the game is not running (nobody joined, or the player left); at once |
| `timeout` | the real-time timeout elapsed: default 60 s, at most 300 s |

**`since`** is a game tick: by default, the tick the game was at when
the previous `wait` on this game returned (the server keeps it per game;
before any wait, the tick of the last join). So an alert that fired and
resolved while the player was busy between two waits is never missed:
the speed has dropped to x1 for it, and the next wait returns at once
and says so.

It returns the reason, the tick, the game time, the speed, the alerts
firing, and every alert change (fired, resolved, acknowledged, rule
deleted) and notice since `since`. The timeout exists because an agent's
shell gives up after a few minutes; a wait that times out changes
nothing, and the game keeps running. **Waiting never holds the clock:**
the game runs at its speed whether anyone waits or not.

### 14.5 CLI

#### Player commands: a thin client of the server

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
  when the CLI has to find the game itself (below); the CLI holds no
  game state and writes no file.
- `game new` without a scenario id sends a body naming no source, `{}`,
  which only a playtest server accepts, creating a game of its one
  scenario (section 14.2); any other server refuses it
  `invalid_request`.
- **The server** is `--server <url>`, else `ARCHGM_SERVER`, else
  `http://127.0.0.1:8765`. **The game** is `--game <id>`, else
  `ARCHGM_GAME`, else the server's only unfinished game (`stopped` or
  `running`), read from the games listing; with none, or more than one,
  the command is a usage error (exit status 2) naming the unfinished
  games, and sends nothing else.
- `game speed max --until` an instant at or before the game's time is
  refused `invalid_params`, path `until`, as `PUT speed` refuses it
  (section 14.2); `author run`'s `time=` refuses the same instant
  `invalid_condition`, as it refuses any stop condition (section 14.8).
- Under `ARCHGM_PLAYER_ONLY=1` the CLI refuses `--server` (the address
  comes from `ARCHGM_SERVER`, set by the playtest launcher, and without
  it the command is refused rather than sent to the default address),
  the omniscient view, and every author and headless command but
  `version`; these refusals are `forbidden_for_player`, exit status 1,
  with the error document on standard output under a player command's
  `--json`. It is the command line's own code: the CLI refuses before
  sending anything, and no server response carries it.

#### Author commands: stepping a save file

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
`author new` writes a new save and removes any snapshot left beside it
by an earlier game (section 15.4).

A `--param k=v` value (`author act`, `game act`) is read as JSON when it
parses as JSON, else as a string: `--param size=large` is the string
`"large"`, `--param replicas=2` the number 2; a string that looks like a
number is quoted (`--param 'label="2"'`). Nothing is coerced afterwards:
a value of the wrong type is refused `invalid_params`.

#### Headless tools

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
(section 10.3), in whole seconds: `90s`, `1h30m`, `3d`.

Default output is short readable text for an agent or a person;
`--json` gives the API documents: the author commands print, for each
operation, the document its HTTP route returns (section 14.6), and the
same over both. A journal entry (a notice, a ledger entry) is the
stream message's content (section 14.7) with its `tick` and `time`;
`act` and the alert actions give `{api, tick}`, the stamped tick;
`advance` and `run`, which have no route, give the step's report
`{api, reason, ticks, tick, time, status, notices}`. In text, times
print in UTC and in the segments' local time, once per distinct UTC
offset among the segments (the state document's `utc_offset`), in every
author command, which reads the whole save, and in `game state`. The
other player commands (`wait`, `history`, `notices`, `ledger`,
`result`, `list` and the rest) print UTC only: each is one request, and
only the state document carries `utc_offset`. A JSON document's times
are UTC instants only. Exit status: 0 success, 1 rejected (unavailable action, bad
parameter, held speed, game already ended), 2 usage, I/O or connection
error.

### 14.6 HTTP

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
or its scenario.

**The lists** are documents like the others, never bare arrays: `{api,
tick, <name>: [...]}`, `tick` being where the game stands when read,
as the action listing has it (section 13.3). The journals are
`notices`, `ledger` and `alert_log` (`since` selects the entries at or
after a tick, so the next read's `since` is this `tick`: nothing is
missed or read twice), each entry with its `tick` and `time`; the
alert rules are `alerts`, one entry per rule with its alert's state.
`history` is `{api, observable, unit, samples}`. `DELETE /v1/games/{id}`
returns `{api, id}` (section 14.2).

**Refusals** are the session's error documents (section 14.1), with an
HTTP status set by their code. The server adds three codes of its own:
`no_such_game` (404), a game id it does not hold, or a deleted one;
`shutting_down` (503), a request reaching a game after the server's
shutdown began; and `internal_error` (500), a failure that is no
refusal, which the server also logs. A refused creation's codes are in
section 14.2. `forbidden_for_player` is not among the server's codes:
it is the command line's own (section 14.5).

**A field the API schema marks required** (an action's `kind` and
`target`, an alert rule's `rule` and `condition`, the speed's `speed`)
is what a well-formed request carries; the server does not check its
presence apart. An absent one reads as empty and is refused by the
check that value fails, as an empty one would be: an action with no
`target` is `action_unavailable`, an alert rule with no `rule`
`invalid_params`, path `rule`. Nothing is applied either way.

#### Local only, and guarded

The server has no accounts in v0.1 (one local player), and every game is
played through it, so it guards what it can:

- **Loopback by default.** It binds to `127.0.0.1`; another address needs
  an explicit `--addr` and prints a warning. **Inside a container** (the
  game image, section 5.7) the server binds the container's own
  interface (`--addr 0.0.0.0:8765`), since the host reaches it only
  through a published port, and the container is published on the
  host's loopback only (`-p 127.0.0.1:8765:8765`): the loopback rule then
  holds at the host. Publishing it on another interface exposes it, as
  a non-loopback `--addr` does outside a container.
- **The public address** is the one clients use to reach the server:
  `--public-addr`, else `ARCHGM_PUBLIC_ADDR`, else the bound address.
  It differs from the bound address only behind a published port; the
  game image sets it to `127.0.0.1:8765`.
- **Host and Origin are checked** on every request: the `Host` header
  must name the public address or `localhost` with its port, and an
  `Origin` header, when present, must be the public address's origin.
  Anything else is refused (`forbidden_origin`). This stops another web
  page from sending requests to the server (cross-site request forgery)
  or reading its answers through a rebound domain name (DNS rebinding).
  Request bodies must be `application/json`.
- **Scenarios by id only** for players: the server never opens a file
  path a client sends.
- **`--author`** turns on what only an author may do: the omniscient
  view, downloading a save (a save embeds the scenario, events included),
  and creating a game from a scenario document or a save. Without it,
  those are refused (`author_only`).
- **`--playtest <scenario-id> --max-games <n>`** is the playtest
  launcher's server (section 16.3): player access only
  (`--author` cannot be combined with it), one scenario, at most `n`
  games created, and no game deleted (`playtest_limit`).

**Server-sent events, not WebSocket**, for the stream: the stream
only flows from server to client, actions are ordinary POSTs, SSE needs
no dependency, reconnects natively, and passes proxies. A reconnected
stream starts afresh, at `hello` with `seq` 1: the server keeps no past
messages to resume from, so it ignores `Last-Event-ID`, and the client
catches up from the state and the journals (`since`). The message format is
transport-neutral, so a WebSocket transport can be added beside it if
the UI needs one.

#### Limits

Every input is bounded before it is read, so a malformed or hostile
request cannot exhaust the server:

- **Request bodies** are capped with `http.MaxBytesReader`: 64 KiB, and
  16 MiB for an author's game created from a scenario or save document.
  A larger body is refused (`too_large`).
- **Files** are size-checked before parsing: a scenario at most 1 MiB, a
  save at most 16 MiB (section 10.1, section 15.1).
- **JSON bodies and documents** are decoded with unknown fields refused
  and anything after the document rejected (`invalid_request`).
- **The HTTP server** sets a read-header timeout (5 s), a read timeout
  (30 s), a write timeout (30 s), an idle timeout (120 s) and a header
  size limit (64 KiB). Two responses lift the read and the write
  deadlines for themselves: `wait` extends both to its own timeout plus
  30 s, and the stream clears both, since a stream stays open for as
  long as its subscriber reads. The read deadline must move too: once it
  passes, the server cancels the request's context, which would end a
  `wait` or a stream at 30 s.

### 14.7 The state stream

The stream is a sequence of JSON messages, the same over SSE
(`event: <type>`, `id: <seq>`, `data: <json>`) and in an NDJSON file (one
message per line). It is rendered through a view, like everything else.

| Type | When | Content |
|---|---|---|
| `hello` | first | api version, game id, scenario id and title, start, end, view, the list of observables in the view |
| `frame` | each cadence interval | the span (`from_tick`, `to_tick`), time, status; per box and observable `{min, max, mean, last, samples}`: `samples` counts the minute samples in the span, the four values aggregate them, each `null` for no data; a span that closes no minute (`samples` 0, as most live frames at low speed) repeats the latest sample, so `null` there means that sample was "no data", never that no minute ended; business figures (customers, MRR, cash, unbilled); live games add `speed: {target, achieved}` |
| `notice` | each notice | the notice |
| `action` | each applied action, alert actions included | the log entry |
| `alert` | each alert change: firing, resolved, acknowledged, rule deleted | the rule, the new state, the observed value, the tick |
| `ledger` | each cash entry | the entry |
| `speed` | live games: each change of status or speed (join, leave, the player's change, the drop to x1, a run-until bound) | status, target speed, reason |
| `end` | once | the result |

Every message has `seq` (from 1, per stream) and `tick`. Within one
tick, messages come in a fixed order by type: `action`, `ledger`,
`notice`, `alert`, then the `frame` that tick closes, then `end`. The
order groups by type, it does not retrace the tick's steps (billing's
ledger entries run before the actions in the queue phase).

- **A frame's content:** a box's observables are aggregated over the
  minute samples in the span; the business figures are
  their values at the span's end; the omniscient view's flow
  quantities are aggregated over the span's ticks, with the boxes'
  states at its end. A frame whose span ends before the game's first
  minute has ended has every aggregate `null` and `samples` 0: there is
  no sample yet to repeat.

- **Frames carry the span's aggregates, not the last state** (min, max,
  mean, last), so a short outage between two frames is not lost at high
  speed (time-model §4.6).
- **Cadence:** headless streams (`archgm replay --stream`) send a frame
  every `--cadence` of game time (default 1m; at least 1s; `--cadence`
  without `--stream` is a usage error). A headless stream is a
  pure function of the save, the view and the cadence (it has no `speed`
  messages), so it is golden-tested. A live stream sends a frame about
  every 100 ms of real time while the game runs (at the end of the
  first batch at least 100 ms after the previous frame), unless its subscriber
  asks for a `cadence` (at least 1 s and at most a day of game time,
  else `invalid_params`, path `cadence`): then its frames are cut at the same game-time
  boundaries as a headless stream's, by the same code, and the two
  streams carry the same messages apart from the live-only `speed`
  messages and the frames' `speed` field. That is how the live stream is
  tested against the headless one (section 17.1).
- **The omniscient view's frames** add the flow quantities per tick
  aggregated over the span, per box state, satisfaction and accumulators.
- **Observers (online stage)** are more subscribers to the same live
  stream, in the player view; **replay viewers** read
  `replay --stream` output or its HTTP equivalent, with their own speed
  and seeking. A slow subscriber never slows the game: each subscriber has
  a bounded buffer, and one that falls behind is dropped and must
  reconnect.
- **The live stream is built in `stream`,** from what the live driver
  offers its observers on the game's goroutine: the game after every
  tick it runs, each change of status or speed with its reason, and the
  real time of each batch from the driver's clock. `live` never imports
  `stream` (section 5.1), only `live` reads the wall clock, and a game
  with no subscriber has no observer to call.

### 14.8 The author path: stepping and its stop conditions

Under a live clock an action lands on a tick that depends on real time,
so neither a test nor the game master can reproduce a game by playing it
live. The author path steps instead: `archgm author advance` runs a given
duration, and `archgm author run` runs until a stop condition holds,
both at full speed over a save file. Tests also replay hand-written
action logs (saves written by hand, section 15.3). Stepping is never offered to a player: the server has no stepping
endpoint, and the player-only CLI refuses `author` commands.

**Stepping runs past a firing alert.** An alert fires on the author path
as it would live (it enters the alert log, and its state is game state),
but nothing drops a speed there: `advance` runs its whole duration
whatever fires, and `run` stops on an alert only when `alert` is one of
its conditions.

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
| money: cash, MRR, unbilled hosting | `cash<100.00`, `unbilled>=500.00` | at each minute's end and after each tick with a cash batch |
| any observable (omniscient view) | `journey.apdex<0.85` | at each minute's end |

`run` judges its conditions in the view `--view` names, the player view
by default (section 13.1). In the player view a condition reads only
player observables; in the omniscient view it may read any numeric observable
(`journey.apdex<0.85`, `bakeries.satisfaction<0.7`). `run` returns the
stop reason, the tick, and the notices emitted since it started. A
condition outside these forms, or naming an observable outside the view,
is refused as an alert condition is (`invalid_condition`,
`unknown_observable`) before any tick is stepped, and the save is left
unchanged.

**Conditions on an observable** (thresholds, gaps, customers, cash, and
any observable of the omniscient view) are written as alert conditions
are (section 14.3), with the same limits; an observable in the number
unit, which only the omniscient view holds, takes a decimal limit (an
optional minus sign, digits, optionally a point and digits, no leading
zero: `0.85`), compared exactly with the value against the binary64
nearest that decimal. `=nodata` applies to any observable that can lack
data, never to the game's business figures. The session checks such a
condition in the view and judges it (section 14.1), with the alert
rules' own check and judgment, so a player observable reads alike in an
alert rule and in a stop condition.

They are judged where alert rules are evaluated (section 6.3): at each
minute's end, on the values then (a per-tick omniscient quantity as it
stands at that tick), and, for a condition on money (`cash`, `mrr`,
`unbilled`), also after each tick with a cash batch. A customer count
changes only at a minute's end. A cash batch does not fall at one: in
v0.1 billing runs in the queue phase of the tick that starts at 00:00
UTC on the 1st (section 9.3), the first tick of a minute, and moves
`cash` and `unbilled` there; judged at minute ends only, a run would
stop 59 ticks after the bill. A condition holds or not on the values at each point it is
judged, whatever it was before: one already true when `run` starts stops
it at the first point it is judged at which it still holds, without waiting
for a change. A run steps at least one tick: `time=` at or before the
game's time, and `for=` under one second, are refused
`invalid_condition`.

## 15. Saves, replay and golden replays

A game is its scenario plus the player's actions. The save records both,
and replaying it reproduces the game exactly. A live game's actions
land on ticks that depend on real time; the save records those ticks, so
a game played live replays exactly like one stepped by an author.

### 15.1 The save document

```json
{
  "format": "archgm/save",
  "version": 1,
  "engine": "0.1.0",
  "scenario": {"id": "first-server", "sha256": "…", "document": { … canonical scenario JSON … }},
  "tick": 1814400,
  "status": "in_progress",
  "actions": [
    {"tick": 0, "kind": "alert_set", "params": {"rule": "app-down", "condition": "app.cpu=nodata"}},
    {"tick": 1336020, "kind": "restart", "target": "app", "params": {}},
    {"tick": 1336025, "kind": "alert_ack", "params": {"rule": "app-down"}}
  ],
  "checkpoints": [
    {"tick": 86400, "state": "sha256:…"},
    {"tick": 172800, "state": "sha256:…"}
  ]
}
```

- **Self-contained:** the scenario is embedded in its canonical form, so
  a save plays anywhere, even if the scenario file changes later; the hash
  identifies the version played. Because it embeds the events, **a save
  is an author's document**: the server hands one out only to an author
  (section 14.6).
- **`actions`** holds the accepted player actions only, in order, each
  stamped with the tick it applied at, alert actions included. Rejected
  actions changed nothing and are not recorded. The speed is not recorded:
  it is not game state.
- **`engine`** is the version of the engine that wrote the save. Loading
  verifies every checkpoint under the running engine, so a save resumed
  and written again by another version carries that version, and its
  snapshot can be used (section 15.4).
- **`tick`** is how far the game has been played; `status` is
  `in_progress` or `ended`.
- **`checkpoints`**: the state hash at the end of every game day
  (section 6.6), up to `tick`.
- JSON, pretty-printed with a stable key order, so a save diffs cleanly
  in git. A save is read like a scenario given as JSON: at most 16 MiB,
  unknown fields refused, nothing after the document (section 14.6).

#### Who writes the save, and when

- **In a live game, the server** writes it, atomically, after every
  accepted player action, on leave, at every daily checkpoint and when
  the game ends (section 14.2). No client writes a live game's
  save, and the CLI's player commands write no file at all.
- **On the author path, each `archgm author` command** writes the save
  file it was given, atomically (write then rename), after it acted.
- Resuming a game is loading its save: the server does it at start for
  every unfinished save in its data directory.

### 15.2 Replay

`archgm replay <save>` loads the embedded scenario, runs it, applies each
action at its stamped tick, and stops at `tick`.

- **`--verify`** compares every checkpoint and fails at the first
  difference, naming the day: "state differs from the recording at the end
  of 2027-01-21 (tick 1555200)".
- Loading a save (the server, the author commands) always verifies: by
  replaying it in full, or from a valid snapshot beside it, whose state
  is checked against the save's checkpoint for that day before the rest
  is replayed (section 15.4). `archgm replay` itself always replays in
  full.
- **Its output** is the game's result in the view asked (none while the
  game runs); `--events` prints the events in its place. With `--json`,
  the output is that one document: the result (`null` while the game
  runs) or the list of events. `--stream` writes its file and leaves
  this output as it is.
- **`--events`** (authors only) lists each scenario event with its tick
  and whether it fired with or without effect: the playtest launcher uses
  it to flag an event a player dodged (section 16.3).
- **`--rerecord`** (authors only) replays the actions under the current
  engine, rewrites the checkpoints and the engine version, and prints the
  new result. It is how a reference solution follows a model change
  (section 15.3). Given with `--verify`, it is a usage error (exit
  status 2).
- **Across engine versions** determinism is promised for one engine
  version on the supported platform (section 6.5), not across versions: a balance
  change legitimately changes a game. A save recorded by another engine
  version replays, and if a checkpoint differs the error says so
  ("recorded with archgm 0.1.0, replayed with 0.2.0"). Golden replays are
  regenerated deliberately when the model changes, and the diff is
  reviewed.

### 15.3 Golden replays and reference solutions

`testdata/golden/<name>/` holds:

- `game.save.json`: a save with its checkpoints, or a scenario plus a
  hand-written action log, from which the test builds the save;
- `result.json`: the expected end-of-game result, omniscient view;
- `stream.ndjson`: the expected headless stream at a 1-hour cadence,
  omniscient view.

The golden test replays each save on the machine running the tests and
requires identical checkpoints, result and stream.
`make golden` rewrites the files of both sets below (`go test -tags
wholegame ./internal/save/ -run '^(TestGolden|TestWholeGame)$'
-update-golden`: the flag is
the golden test's own, so `go test ./...` with it would fail in every
other package); a change to them in a commit is a model change and says
so in the commit message. `make whole-game` only checks them and
re-records nothing.

**Two sets**, following the test tiers of section 17.1:

- **the short set**, run on every push: synthetic
  saves of a few game days that drive the flow model into saturation,
  into OOM, and into a bankruptcy; a resize; an alert that fires,
  resolves, is acknowledged and is deleted; a live game whose actions
  landed on arbitrary ticks;
- **the whole-game set**, run by the whole-game checks, in
  `testdata/wholegame/` behind the `wholegame` build tag (so `go test
  ./...` skips it): the simplest scenario played idle and played well
  (its reference solution). Each case has the short set's files; the
  idle case's directory is the scenario's id, which the loader requires
  of a scenario's folder (`first-server/`, holding `scenario.yaml` and
  an empty action log), and its reference solution's is that id with
  `-solution` (`first-server-solution/`).

**Reference solutions follow model changes.** A reference solution's
actions were chosen against one engine; after a model change the same
actions at the same ticks may no longer win. When the model changes, the
reference solutions are re-recorded (`archgm replay --rerecord`), and
each must still win; one that no longer wins sends its scenario back to
a playtest. A win ends only at the scenario's `end`, so a re-record
whose game now ends earlier fails, and the golden harness reports it
as a reference solution that no longer wins, with the tick and reason of
the new end. `archgm replay --rerecord` on its own does not know a save
is a reference solution: it reports the early end as the session's
error, with the new end's result. The idle entry of the whole-game set is a scenario with an
empty action log, rebuilt from it when the golden files are rewritten,
wherever its game now ends.

### 15.4 Snapshots: a cache for loading

A verified replay costs the whole game's ticks: at the tick budget
(section 17.4), about 10 s for a 60-day game and about a minute for a
year-long one. A server start and every author command load a save, so
v0.1 keeps a **snapshot** beside each save and loads from it.

- **What it holds:** the session's whole state at one of the save's
  daily checkpoints, normally its last: the simulation state, in the
  canonical encoding whose hash
  is that checkpoint (section 6.6), the ledger's journal included; the
  simulation's outputs the views read and the encoding leaves out (the
  last tick's flow output, the last minute's Apdex and error rate), so a
  restored game's omniscient view equals a replayed one's before its
  next tick; and what the session keeps beside it for the views (the
  notices journal, the alert log and the 14-day minute histories). It also
  records the engine version, the scenario's hash, the checkpoint's
  tick, and the number and hash of the actions stamped before that tick.
- **Integrity:** a checksum over the whole file; the decoded simulation
  state must also hash to the save's checkpoint. A snapshot over 64 MiB
  is not read (a year-long game's is about 3.3 MB).
- **Where:** beside its save, same name plus `.snap`
  (`<data>/games/<game-id>.save.json.snap`, `game.json.snap`). A binary
  file, git-ignored, never handed to a player, and never the authority:
  deleting it only costs time.
- **Written** whenever its save is written at a daily checkpoint: by the
  server (section 14.2), and by an author command that passed one, of
  the last checkpoint it passed, captured while the session is at that
  checkpoint's tick (nothing steps back to it). `author new` removes any
  snapshot beside the save it writes.
- **Used** only when every recorded field matches the save and the
  running engine, and the decoded simulation state hashes to the save's
  checkpoint at that tick. Then the session replays only the ticks after
  it (less than one game day when the snapshot is the last checkpoint's),
  verifying every later checkpoint. Otherwise the
  snapshot is ignored and the save is replayed in full. A save from
  another engine version is always replayed in full.
- **Checked by tests:** a session loaded from a snapshot equals the same
  session loaded by a full replay (state, views, journals, histories,
  and the game that follows), and a snapshot that does not match its
  save, or is corrupted, is ignored, never used.

## 16. The game master and the playtester

Two Claude Code agents live in the repository, following db_audit_gm's
pattern (an agent definition holding the stance, skills holding each
workflow): the **game master**, who writes scenarios, and the
**playtester**, who plays them as a player would. Neither is involved at
play time: the GM acts only at creation, and the engine runs the scenario
it was given and nothing else.

### 16.1 What differs from db_audit_gm

| db_audit_gm | arch_gm |
|---|---|
| The GM sets up a live system (Docker Swarm), stays present during play, evaluates the final answer | The GM only writes a file; the engine does everything after |
| Faults on real nodes; a sealed answer key, never shipped to a node | Events in the scenario file; the player view hides them (section 13) |
| `gmctl` drives the setup | `archgm` validates, serves, plays and replays |
| Players are people | The playtester plays every scenario before publication |
| Two dialects (Claude Code and OpenCode), synced by hand | Claude Code only in v0.1 |
| `dev` and `main` (game) branches, published by a script | one branch in v0.1 |

What carries over: the agent-plus-skills layout; the scenario as a frozen,
self-contained manifest; a deterministic gate before anything is handed
over; the GM keeping its working notes beside the scenario.

### 16.2 The game master

`.claude/agents/game-master.md`: writes a scenario from a brief, and
hands it over only once `archgm validate` passes.

Skills:

| Skill | Holds |
|---|---|
| `scenario-writing` | the procedure: read the brief; choose the lesson and the events that teach it; write `brief.md` (the brief and the design intent); write `scenario.yaml` from the template; validate; read the report; iterate until it passes and the warnings are understood; tune on the author path, stepping a game with `archgm author` commands in the omniscient view and reading `archgm replay --stream`; stop. Includes the template scenario and the worked tuning notes below. |
| `scenario-catalog` | the registries for the GM: every entry with its parameters, units, ranges, defaults and GM guidance. Its reference file, `catalog.md`, is generated by `archgm catalog --audience gm --format md`; never edited by hand. |

**Tuning notes** the `scenario-writing` skill carries, for any scenario:

- **Capacity:** how many customers saturate a size, from the journey's
  CPU demand and the activity table.
- **What outages cost** with the default customer model: the table of
  section 8.3, and where satisfaction
  settles under a repeated pattern (section 8.2).
- **Set the Apdex threshold at least five times the healthy response
  time,** or a healthy service already loses score (the validator warns).
- **Work out a reference P&L** before writing the economy: monthly
  revenue at the starting customers, hosting and recurring expenses, and
  the runway at zero customers (the validator reports it). A scenario
  meant to teach cost adds a recurring expense such as a founder's
  salary, so that losing customers can actually bankrupt the company.
- **End a scenario after a 1st (past 00:00 on it), or place its events
  early:** customers pay in advance, so customers lost after the last
  billing day cost no cash within the game (the validator warns; MRR in
  the result still shows them). A game ending at 00:00 on a 1st does
  not bill that 1st: its `end` is exclusive (section 6.1), and billing
  runs in the tick starting 00:00 (section 9.2).

The GM may read anything and use the omniscient view: it is the author.
It never edits engine code; a scenario that needs a mechanic the catalogue
lacks is reported to the owner as a request, not worked around.

### 16.3 The playtester

`.claude/agents/playtester.md`: plays one scenario live, through the
player's commands, in the player view; tries to win it; and writes a
report. Its job is **viability only**: can a player resolve this
scenario? Not difficulty, not teaching value, not the UI.

**It plays like a human**. Nothing waits for it: the
game runs at the speed it set while it thinks. Running fast means
trusting the system or having alerts in place, and an event it misses is
a player's failure, not a scenario defect.

Skills:

| Skill | Holds |
|---|---|
| `playtest` | the procedure below |
| `player-cli` | the player's commands, alert rules, observables, notices and the actions a player may meet, with the player's advice (section 16.4); its reference file is generated by `archgm catalog --audience player --format md` plus the CLI's player help |

#### The procedure

1. Read `briefing.md`. Form a plan.
2. Create a game (`archgm game new`) and join it (`archgm game join`):
   the clock starts at x1.
3. **Set the alert rules first,** at x1: what would wake a person
   running this service (no data on each box's metrics, CPU or memory
   high, customers below their count, cash low).
4. **Then set the speed:** a ladder speed or run until, its choice.
5. **Then wait** (`archgm game wait --timeout 240s`, under a shell
   timeout above it), in a loop; each wait reports what happened since
   the previous one returned, so nothing that fired in between is
   missed:
   - on `alert`: look (state, history, notices), act, acknowledge the
     alert or delete its rule, set the speed again;
   - on `until_reached`: set the speed again;
   - on `timeout`: wait again, or look first;
   - on `ended`: read the result, naming the game (`--game <id>`): an
     ended game is no longer the unfinished one a command finds by
     itself (section 14.5).
6. Note each decision, what it saw, the game time and the speed.
7. **Never leave mid-game.** If the session has to end before the game
   does, it says so in the report; the launcher records it too.
8. After a game, write its part of the report. If games remain and the
   game was lost, or a better line of play is visible, start another
   game. The server enforces the number of games.

The report (`report.md`): the verdict it proposes (**viable** or **not
viable**), the first game told separately (it was played blind), then
each later game, the actions taken and why, what the player could and
could not see, and anything that looked broken.

#### The launcher, and what decides the verdict

**`bin/playtest <scenario-id> [--games <n>] [--time-limit <duration>]`**
(3 to 5 games, default 5; a time limit of 3 hours of real time by
default). The launcher is a Go command in `tools/playtest/`, built by
`make build` beside `archgm` and not linked into it; it is the only
Claude-Code-specific piece. A scenario id whose `scenario.yaml` is
missing or does not load is a usage error (exit status 2), before
anything is created. It:

1. creates `.playtest/<id>-<k>/` in the repository (git-ignored),
   holding a `server/` data directory, a `session/` folder (what the
   session is handed, step 3, and its output log) and `sandbox.path`;
   and the **sandbox**, a fresh directory made under the system's
   temporary directory (`archgm-playtest-<id>-<k>-…`), outside the
   repository, holding only `briefing.md`. The sandbox's path is printed
   when the playtest starts and written to `sandbox.path`. It lies
   outside the repository because Claude Code finds a `CLAUDE.md`, a
   `.claude/` folder's skills and agents, and a project memory from its
   working directory: from there, none of the repository's reaches the
   session. The launcher writes `briefing.md` from the scenario's
   `scenario.yaml` (its title as a heading, then its `briefing` text as
   written), the text a player is shown at the start (`game_started`);
   the scenario folder holds no briefing file of its own, so the two
   cannot drift. `.playtest/` is a working folder: what a playtest keeps
   is what step 5 writes into the scenario folder;
2. starts its own server on a free loopback port, with player access
   only (section 14.6):
   `archgm serve --playtest <id> --max-games <n> --data .playtest/<id>-<k>/server`;
3. starts a separate Claude Code session working in the sandbox, with
   `ARCHGM_PLAYER_ONLY=1` and `ARCHGM_SERVER` set to its server, handed
   everything through its command line and `session/`: the playtester
   definition as a session agent (`session/agents.json`); its two skills
   as a plugin (`session/plugin/`), a copy whose `player-cli/SKILL.md`
   ends with that skill's generated reference, since the session may
   read no file outside the sandbox and so reaches the reference only
   as the skill loads; and its own settings file
   (`.claude/playtester.settings.json`). It loads no other setting
   source and no MCP server, the account's claude.ai connectors
   included. Claude Code's bundled skills stay listed: they carry
   nothing of the scenario and grant no permission, the session's tools
   and settings being the same with or without them;
4. ends the session if it is still running when the time limit is
   reached;
5. when the session ends, stops the server (a normal shutdown, which
   leaves any running game and writes its save, section 14.2), takes
   `report.md` from the sandbox and, as an author, reads every game's
   save and live log, then writes into `scenarios/<id>/playtest/`:
   `report.md`, `games/<n>.save.json`, `summary.json` and
   `solution.save.json`. The sandbox is left where it is, with any notes
   the playtester kept there, for the system's temporary-directory
   cleaning; so is Claude Code's own record of the session, kept under
   the user's Claude Code data by working directory.

`summary.json` is computed from the saves, not taken from the agent's
word: per game, the outcome and result, the events that fired with or
without effect (the same replay as `archgm replay --verify --events`),
whether the player left mid-game, whether the time limit cut it, and
the real time and speeds played. The summary is a tested function of
the saves and live logs (section 17.1). From it:

- **Viable** when a game is won, in any of the allowed games: a scenario must be solvable, not solved perfectly on the
  first try. The first game, played blind, is reported separately.
  **Not viable** when every allowed game was played to its end and
  lost. **Inconclusive** otherwise: no game was won and the games did
  not run out, because the time limit cut the playtest or the session
  ended before they did. A game cut short is neither won nor lost. The
  summary says which: a playtest cut by the limit is run again with more
  time; one whose session ended early is read in its report first.
- **A dodged event is flagged:** one that fired without effect in a game
  after the first (the player, knowing it was coming, restarted or
  resized the box just before it).
- **The reference solution** is the first won game in which no event was
  dodged; if every win dodged one, the first won game, flagged. Its save
  is anyone's to replay, and its result is the baseline later scoring
  bands would come from, so a dodge never sets it unflagged.

#### Playing blind

The playtester sees what a player sees and nothing more:

- **The game is held by a server process outside its sandbox.** The
  sandbox holds no save and no scenario; the player commands write no
  file, and the playtest server never hands out a save, the omniscient
  view or an author operation.
- The settings file denies reading anything outside the sandbox
  (`scenarios/`, `testdata/`, `specs/`, `docs/`, `.archgm/`, and the
  playtest's own `server/` directory by name; anything else outside by
  allowing nothing there, in a mode that refuses instead of asking) and
  allows only the `archgm game` commands and file writes in the sandbox
  (`Edit(./**)`, the sandbox being the working directory: Claude Code
  matches every file-writing tool against `Edit` rules, and no file
  check against a `Write` rule).
- **Nothing of the repository or the account reaches the session**
  beyond what step 3 hands it: its working directory is outside the
  repository, and it loads no other setting source and no MCP server.
- `ARCHGM_PLAYER_ONLY=1` makes `archgm` refuse the omniscient view, the
  author and headless commands, and any server but the launcher's.
- **The limit, accepted for v0.1:** the server's data directory is on the
  same machine, and an agent that ignored its permissions could read the
  saves there. The model is an honest agent kept on the player's
  interface by its instructions, its permissions and the server; the
  report records that it played blind. This isolation holds by
  construction and by trust, and is not a security boundary: the owner
  trusts the playtester not to try to escape it.

Who runs it: the owner, or the GM through the launcher after
validation. Playtests are per scenario, at publication, never in CI: they cost time and money.

### 16.4 Keeping the skills in step with the registries

Every registry entry carries its documentation
(section 10.5). From it:

| Generated file | Command | Audience |
|---|---|---|
| `.claude/skills/scenario-catalog/catalog.md` | `archgm catalog --audience gm --format md` | GM: every entry, parameters, GM guidance |
| `.claude/skills/player-cli/reference.md` | `archgm catalog --audience player --format md` | playtester: commands, actions, observables, alert rules and their states, the wait, notices; no event kinds or engine internals |
| `schema/*.schema.json` | `archgm schema …` | both, and editors |

`make generate` rewrites them; CI regenerates and fails on any
difference. So a new registry entry cannot ship without its line in both
agents' references, and a skill can never describe an entry the engine no
longer has. The hand-written parts of the skills (procedures, stance) are
reviewed with each version, as the roadmap's cross-cutting track asks.

The player reference documents the registry entries a player acts on or
reads (actions, sensors, notice kinds), each by the part of its
documentation that says what a player sees; it leaves out the
components, objectives and ledger entry kinds, which the state document
and the briefing already describe, and every entry a player never meets
(event kinds, timings, segment trait models). The business observables
(`customers`, `<segment>.customers`, `mrr`, `cash`, `unbilled`) are not
registry entries: the generator writes their lines, with their units,
itself. Without flags, `archgm catalog` gives the game master's
catalogue in Markdown.

**The player's advice** is part of the generated player reference, as
fixed text of the generator beside each sensor's own player-sees text
(no registry entry carries advice), and names no scenario: a box whose
metrics show no data may be down, so set an alert rule on no data for
every box; customers are a lagging indicator, so watch the leading ones
(metrics) as well as the customer count.

### 16.5 Tools

- **Claude Code only in v0.1.** The agent definitions and skills are
  written as plain procedures with no Claude-Code-only idiom in the prose,
  so an OpenCode port later is a copy plus frontmatter, as db_audit_gm
  does. The launcher is the only Claude-Code-specific piece.
- **The agents run on the host,** like the developer sessions: neither
  the development container nor the game image holds Claude Code
  (sections 5.6, 5.7). The playtest launcher, also on the host, starts
  its own server there.
- The repository's `CLAUDE.md` (developer sessions) says that developer
  sessions are not games, points at `specs/README.md`, and lists the
  generated files that must not be edited by hand.

## 17. Quality: tests, CI, performance

**Tests stay to the point**: every push runs the
tests that target what changed, on small inputs; full scenarios are not
played at every push, nor at every milestone, but by dedicated
whole-game checks every few milestones; the LLM playtest is never
automated. Everything runs on the one supported platform (section 6.5).

### 17.1 Test layers

| Layer | What | Where | When |
|---|---|---|---|
| Unit | each package; the flow equations against **exact values** of the closed forms (M/M/1 `R = D/(1 − ρ)`, Erlang C from its definition), computed by a test helper in high precision, to a relative 1e−9; the research's rounded tables (R/S = 2, 5, 10, 20, 100 at ρ = 0.5…0.99) only as a sanity check; `detmath.Exp` within one unit in the last place of `e^x` computed in high precision and within two of `math.Exp` (itself up to about 1.5 off on x86-64), and its exact bits on a fixed sample of inputs; PRNG fixed vectors (xoshiro256\*\*, SplitMix64, Lemire bounds); money parsing and pro-rating to the micro-unit, at the range limits; calendar billing across month lengths and leap years, a game starting on a 1st; the customer model's accumulators and causes | `internal/...` | every push |
| Invariants | randomised checks over seeded inputs: backlog never negative or above `max_queue`; `p_admit`, `X`, `S` in `[0, 1]`; customers never negative; money conserved (balance = start + Σ entries); two states differing only in hidden fields give the same player view, the same actions listing and the same alert evaluations | `internal/...` | every push |
| Loader fuzzing | Go fuzzing of the YAML loader and the canonical JSON round trip (`load(canonical(s)) = s`): the seed corpus on every push, fuzzing proper in the whole-game checks; the input limits (a file over its size cap, nesting past the depth limit, unknown JSON fields, data after the document) refused | `internal/scenario` | every push, whole-game |
| Validator | a fixture per rule: `testdata/scenarios/invalid/<rule>.yaml` with its expected finding (path, line, message code); valid fixtures with their expected reports and warnings, on scenarios of a few game days | `internal/validate` | every push |
| Determinism | the short golden set (section 15.3); the same run twice in one process gives the same hash; the determinism rules' source test (section 6.5); a build for another target or at another `GOAMD64` level fails; a session loaded from a snapshot equals the same session replayed in full, and a mismatched or corrupted snapshot is ignored (section 15.4) | `testdata/golden`, `internal/save`, `internal/detmath`, CI | every push |
| Alerts and live play | the alert lifecycle (fire, resolve, fire again; acknowledge, no second firing until resolved; delete resolves); the speed held at x1 and `speed_held`; the batch stopping at the firing tick, and lasting at most 10 ms at a speed the machine cannot hold, with no catch-up; a second action on the same box or rule in one tick refused (`already_pending`); every reason `wait` returns for, including an alert that fired and resolved between two waits; author stepping running past a firing alert unless asked to stop on one; join, leave and resume, a server restart included; the save written after an action, on leave, at a checkpoint, at the end and on a normal shutdown; a live game whose actions landed on arbitrary ticks replays identically, and equals the same action log stepped on the author path. The live driver's clock is injected, so these tests never depend on real time. | `internal/live`, `internal/session` | every push |
| Server guards | a foreign `Host` or `Origin` refused, and the public address (`--public-addr`) accepted in place of the bound one; a file path as scenario refused; author operations refused without `--author`; the playtest mode's limits; a body over its cap refused (`too_large`); unknown JSON fields and trailing data refused; the server's timeouts set, with `wait` and the stream lifting the write timeout | `internal/httpapi` | every push |
| CLI and HTTP | end-to-end on a two-day synthetic scenario: played through the `archgm game` commands against a test server, and through the author path with the same action log, giving identical saves; the live SSE stream, opened with a game-time `cadence`, and the NDJSON stream of the same save at that cadence carry the same messages, apart from the live-only `speed` messages and the frames' `speed` field (section 14.7) | `internal/cli`, `internal/httpapi` | every push |
| Generated files | `make generate` leaves the tree unchanged | CI | every push |
| Whole-game checks | `archgm validate` on every `scenarios/*/scenario.yaml`; `archgm replay --verify` on every reference solution and playtest game; the whole-game golden set; fuzzing for a fixed time; `archgm bench`; the game image (section 5.7) builds, starts with one command, and serves a game joined, played for a few actions and left through the client against it, its save then on the volume and reloaded by a new container | `make whole-game` | by hand (section 17.2) |
| Playtest summary | the launcher's summary on hand-written saves and live logs: the verdict (viable, not viable, inconclusive), the first game apart, a dodged event flagged, the reference solution chosen (the first won game without a dodge, else the first won game, flagged), a game left mid-game, a game cut by the time limit | `tools/playtest` | every push |
| Agents | the LLM playtest of each scenario, at publication, by the owner or the GM; one-off acceptance runs | `bin/playtest` | never in CI |

Bugs are fixed test-first: the failing test reproduces the defect before
the fix.

### 17.2 Continuous integration

GitHub Actions, **on every push and pull request** (`ci.yml`):

1. `lint`: gofmt, `go vet`, and a build at `GOAMD64=v3` that must fail
   (the platform constraint, section 5.5);
2. `test`: every test marked "every push" above, race detector on
   the packages outside the simulation set and the validator (neither
   starts a goroutine), with Go installed from
   `go.mod`'s toolchain line;
3. `generated`: `make generate` then `git diff --exit-code`;
4. `devcontainer`, when `.devcontainer/`, `go.mod` or the `Makefile`
   changed: builds the development container and runs `make check-env`
   inside it (section 5.6).

Every job runs through `make`, so `make check-env` holds it to the
pinned toolchain and target.

**The whole-game checks** (`whole-game.yml`, `make whole-game` locally)
run by hand: every few milestones, as the owner decides; once for v0.1's
acceptance; and after a model change, once `make golden` has
re-recorded the reference solutions (section 15.3): the checks verify,
they re-record nothing.
Nothing in CI is gated on wall-clock speed. The whole-game checks run
on the reference machine (`make whole-game`, which needs Docker for the
game image) or by hand in `whole-game.yml`.

### 17.3 What "done" means for a change

Tests pass; `make check-env` and the lint are clean; generated files
are current; a model change regenerates the golden files in the same
commit, says so, and is followed by a whole-game check; the spec is
updated in the same change when a behaviour changes.

### 17.4 Performance budget

The measurement the roadmap asks for ("cost per tick, measured") is
`archgm bench`: it runs a scenario headless and reports nanoseconds per
tick, overall and per layer, and ticks per second. A Go benchmark runs the
same loop.

**Budgets are measured on the reference machine,** the owner's
development machine, whose processor and Go version are recorded with
the figures. CI runners are shared and noisy: CI may print timings, but
never fails on them.

| Budget | Target | Why |
|---|---|---|
| Mean tick, v0.1 topology | ≤ 2 µs (ceiling 10 µs) | x10,000 allows 100 µs per tick; the rest is headroom for later topologies |
| Idle run of a six-week scenario (3.6 M ticks) | ≤ 10 s | the validator runs several |
| Full validation of the simplest scenario | ≤ 60 s | the GM iterates on it |
| Load and resume from a snapshot, at any point of a game up to 366 days | ≤ 1 s | a server start, a join after a restart, each author command (section 15.4) |
| A full verified replay of a 60-day game (no snapshot) | ≤ 15 s | `archgm replay --verify`, the first load after an engine change; at the tick target it takes about 10 s |
| Live game at x10,000 | achieved ≥ 95% of target | the speed ladder must be honest |
| A player's request in a live game, at any speed | applied or answered within 50 ms | batches last at most 10 ms of real time |
| Memory, one-year game held by the server | ≤ 200 MB | 14 days of minute history per observable is small |

**Decisions tied to the measurement:**

- **Quiescent macro-step** (time-model §4.5): not built in v0.1. Built
  when a measured mean tick for a supported topology exceeds 10 µs, or a
  year-long validation exceeds 10 minutes.
- **State snapshots** are built in v0.1 (section 15.4), not left to the
  measurement: at the tick target a full replay of a 60-day save takes
  about 10 s and of a year-long one about a minute, and every author
  command and every server start would pay it. The canonical encoding
  exists anyway for the state hash, so the decoder is contained.

The measured figures are recorded in the v0.1 release notes.

## 18. v0.1: the simplest scenario ever

The scenario that proves the foundation end to end: written by the GM
from the brief below, validated, playtested live by the playtester,
replayed identically with verification. Its folder is
`scenarios/first-server/`. It is the most basic scenario on purpose: it
only has to prove the whole stack as it exists (owner, 2026-12-08).

### 18.1 The brief given to the GM

> Write the first arch_gm scenario. A small software business: ten
> paying customers, all small businesses in one time zone, using the
> service in office hours on weekdays. One server, one database, on a
> cloud provider. The player has a modest cash cushion and a healthy
> margin. Over about six weeks, two crashes of the server happen: one at
> night, which no customer notices, and one during business hours, which
> customers notice unless the player reacts. The player can restart a box
> and resize it, and set alert rules on the free basic metrics. The
> player wins by surviving to the end with at least eight customers. The
> lesson: crashes happen; only those customers perceive count; a crash
> nobody fixes costs customers, and customers are the cash; an alert on
> missing metrics is what lets you play fast and still react in time.

### 18.2 What the result must show

| Property | Checked by |
|---|---|
| validator passes: the night crash `expect: unnoticed`, the day crash `expect: felt` | `archgm validate` |
| the idle run (no player action) is **lost**: the day crash, never fixed, costs enough customers to fail the customer objective | validator report |
| **a player with an alert on no data wins:** an alert rule on the server's metrics going blank wakes the player at any speed, and a restart within minutes keeps the customer count | the playtest's reference solution |
| the scenario is **viable**: won in one of the playtest's allowed games; the first, blind game is reported separately | the playtest summary |
| the night crash leaves satisfaction, customers and cash bit-identical to a run without it | validator stage 6 |
| the day crash is windowed (a seeded draw inside business hours), so the seed matters | the scenario file |

### 18.3 Indicative parameters

The GM chooses the values; these are the ones the spec's example uses
(section 10.4) and that the numbers
in the customer model were checked against:

- start Monday 2027-01-04 00:00 UTC, end Monday 2027-02-15 (six weeks,
  3,628,800 ticks), so one billing day (1 February) falls inside;
- segment: 10 customers at $49/month, UTC+01:00, active 09:00–18:00 local
  on weekdays, idle at night and at weekends; 0.5 requests per second
  per active customer; acquisition 4 a month;
- server 1 vCPU / 2 GB at $15, 40 ms of CPU per request: about 20%
  utilisation with ten customers, saturating near fifty; database
  1 vCPU / 2 GB at $25, three queries of 4 ms per request;
- starting cash $800, $40 of monthly expenses;
- night crash Tuesday 12 January 03:00 local, auto-recovery after 25
  minutes; day crash Wednesday 20 January, windowed 10:00–15:00 local,
  manual recovery.

With these values the healthy response time is about 63 ms against an
Apdex threshold of 500 ms (eight times over, so a healthy service keeps
its score); satisfaction climbs from 0.95 to about 0.98 before the day
crash; a restart within three minutes of it moves satisfaction to about
0.92 and costs no customer; the idle run ends with one or two customers.
The full table, outage by outage, is in the customer model
(section 8.3).

**What this scenario does not teach, knowingly** (owner, 2026-12-08):

- **Cash cannot run out.** Costs are $80 a month (the two boxes and the
  expenses) against $490 of revenue and $800 of cash, and one billing
  day falls in the game: even with no customers left the balance stays
  positive. This scenario teaches customers, not cash; scenarios meant
  to teach cost use the GM's reference P&L and a founder's salary
  (section 16.2).
- **Growth never outgrows the server.** Sign-ups slow down as quality
  drops, so the count would level off around 45 customers on the small
  server, with mediocre service, rather than break it; in six weeks it
  goes from 10 to about 14. The capacity lesson comes with v0.3's
  marketing pushes.
- **The win is wide.** "At least eight at the end" is still won by a
  player who reacts hours late (9 to 11 customers); one who reacts only
  the next morning sits at the edge (about 8, depending on the crash
  time); only a crash never fixed loses. The bar stays: this scenario
  proves the stack, and tighter objectives belong to later scenarios.

The validator will warn that the server never passes 50% utilisation
while `resize` is available, and that the runway at zero customers
(about ten months) is longer than the game; for this scenario both
warnings are expected (resize is there so the player meets the action,
not because the scenario needs it).

## 19. Extension points: where each later version plugs in

v0.1 builds the smallest game, but its shapes are chosen so that every
later version of the roadmap adds entries and widens rules rather than
changing structure. This table is the check: for each version, where it
plugs in, and what v0.1 must therefore not do. A v0.1 design change that
breaks a row here is a scope event to raise with the owner.

| Version | Theme | Plugs into (v0.1) | v0.1 must not |
|---|---|---|---|
| v0.2 | UI | the HTTP API and the SSE stream (sections 14.6 and 14.7), the actions listing with `more_locked` (section 13.3), live games with join and leave, the speed ladder and run until, alert rules and the `alert` and `speed` messages, frames with min/max/mean; how the UI notifies a firing alert and whether closing it leaves the game are to be settled for v0.2; the Origin check (section 14.6) refuses a UI served from any other origin (a development server, say), so v0.2 either serves its UI from `archgm serve` or adds a configured list of allowed origins; E2E parity tests compare the UI's offered actions with the listing | put any rule in a client; let a transport bypass the session or the view; emit frames that carry only the last state; give any client a way to stop the clock other than leaving |
| v0.3 | Customers in depth | new segment kinds (`contract`) and trait models (peak-end satisfaction, Bass acquisition, anniversary and invoice billing) chosen per segment (section 10.5); several journeys per segment (the journey is already a step list), each weighted, so a chatty journey does not drown out a critical one; signals as new notice kinds fed by delay lines in the minute layer; opportunities as an event kind plus a player decision action, unlocking entries by changing the availability state; marketing pushes as event kinds that modulate the segment's arrivals, with newcomers keeping their own satisfaction for a while (a group per arrival wave) and churned customers going to a pool rather than straight back to the market; per-customer billing dates, with customers held as groups by billing day; background and conditional timings beside `at` and `window`, each on its own PRNG stream; more objectives, and a shared `during {from, to}` parameter giving every objective both judging modes (at an instant, over a period); realistic cash timing as new ledger kinds and dated queue entries; the felt/unnoticed check generalised from one satisfaction number to each segment's whole customer state | hard-code one segment, one journey or one billing day outside the trait models; assume one customer count per segment in the ledger code; tie notices to monitoring; draw randomness from a shared stream |
| v0.4 | Sites and hardware | sites as a property of boxes (a new optional block and field: an addition, so no format version change); hardware components as registry entries with failure draws on their own streams, drawn at install, repair or environment change (a queue entry, so a tick costs one comparison); failures reuse box states (`down`) and the crash mechanics; repair actions with durations reuse the restart/resize completion mechanism; hardware paid at order as a ledger kind | assume every box is a cloud VM in the engine core (the "billed while crashed" rule belongs to the cloud rate card); make box states a closed set in the API |
| v0.5 | Data durability | database data size as new state on the `database` component; backup policies as registry entries attached to boxes, with their resource and money costs as ordinary flow load and ledger lines; restore as an action with a duration; data loss as a customer-model shock (a satisfaction-model input) | let satisfaction depend only on Apdex (keep the minute inputs a struct that can grow) |
| v0.6 | Observability and alerting | new sensors granting more observables at finer resolution, bought as catalogue entries with costs (section 13.2), which the v0.1 alert rules (section 14.3) can then watch; alert policies (what firing does, keeping the speed for instance), timed silences and forecasts as features of the bought tools; error and latency SLIs from the minute integrals (the error-weighted sum is already there); sensor health tied to where the sensor runs; whether basic alerts stay free | expose any observable without a granting sensor; evaluate an alert rule on hidden state; hard-wire the drop to x1 outside the alert step |
| v0.7 | Scaling out | more boxes and lines (the topology rule widens, the format does not change); load balancer as a component routing rates over lines; per-instance queues; cache hit ratio and warmth as box state; connection pools as `max_queue`-like limits; USL contention on shared components; retries and wasted work as next-tick load in the flow layer | assume a two-step path in the flow code (it is written for k steps); key state by "the server" or "the database" instead of box id |
| v0.8 | Change management | deploys and config pushes as event kinds (fixed, windowed, background) with outcome draws on their streams; rollout policies as registry entries; maintenance windows as an action scheduling a queue entry; announced maintenance as a notice | assume actions take effect instantly and completely (actions already have durations and completions) |
| v0.9 | Hosting models | providers as rate cards (billing shapes: per second, monthly, upfront plus depreciation), lead times as delayed completions, commitments as ledger obligations; the usage meters already record seconds per size, priced at billing | bake one price formula into the ledger (charges are computed per meter line by the rate card) |
| v0.10 | Going global | segments with regions and UTC offsets (offset already per segment); latency per line as a new step term in `R_tot`; regions and zones as groups of boxes; partitions as line states | treat UTC offsets as global; assume lines have no properties |
| v0.11 | SLI/SLO/SLA | SLIs computed from the minute integrals (already per minute, per segment); contract windows and credits as ledger kinds; error-budget burn as alert rules; mechanics enabled per scenario (availability) | measure availability from box uptime instead of what customers got |
| v0.12 | Third parties | external dependencies as boxes the player cannot resize, with their own availability events; timeouts, retries, circuit breakers as policies on steps | assume every box on a path is the player's |
| v0.13 | Security | attacks as event kinds adding hostile arrivals to the flow; counters as components and policies with costs | — |
| v1.0 | Campaign | a campaign file listing scenarios (a new document type, versioned like scenarios); the engine-computed debrief from the result plus the omniscient minute series; comparison with the playtest's reference save | keep the debrief's inputs anywhere but the engine |
| v1.x | Product evolution, open-ended play | features as events that add journeys or change step demands (journeys are data); open-ended scenarios as an optional `end`, with the span limit lifted once the macro-step exists; content pools as scenario blocks drawn from their own streams | make `end` structurally required beyond the format's validation rule |
| v1.x | Online | the game image of section 5.7, which the online stage's image extends with the UI and the database, for x86-64 Linux only; accounts above the HTTP API, replacing the local server's loopback and origin guards; one player per game becomes a joined account; observers as more stream subscribers in the player view; replay viewers from `replay --stream`; saves and scenarios stored as the same JSON documents in PostgreSQL; the online GM through the same validator and playtest | let the stream carry the omniscient view by default; put game logic in the HTTP layer |

### Format versions

No row above needs an incompatible change: each is new registry entries,
new trait models, new timings, new optional blocks or a widened topology
rule. The scenario format should therefore stay at version 1 through
v1.0; a version 2 would signal that one of these plug points was wrong.

## 20. Architectural decisions and their reasoning

The decisions above that shape everything else, with why. They were
taken in the owner's stead on 2026-12-07 and revised on the owner's
rulings of 2026-12-08.

- **Determinism on one platform, not across processor types.** The
  owner's ruling: the game will be hosted on a server that does not
  change processor type, replays are read from it, and local builds are
  for development. On x86-64 the compiler fuses a multiply and an add
  only above `GOAMD64=v1`, and among `math`'s functions only `Exp` gives
  a result that depends on the processor; pinning the level and taking
  `Exp` from a copy of the standard library's portable code leaves
  floats deterministic
  with no rule on how code is written. Replays identical across
  processor types (arm64 too) were designed first and dropped: explicit
  rounding of every product, an in-house exponential, checked
  conversions and a code checker, all for a platform no one would run.
  Fixed point everywhere was rejected earlier for its fixed-point
  queueing, Apdex and customer code. Money and counts are integers
  regardless.
- **One development environment; the release is a Dockerfile.** The
  development container describes the toolchain once, and `make
  check-env` holds the host, CI and the image build to it, so agents can
  work on the host without drifting from it. The game ships as a
  Dockerfile that anyone builds into an image serving the whole game,
  the first step towards the online stage's image; nothing is published
  before there is somewhere to publish it.
- **The game runs live in a server; the player's command line is a thin
  client.** The owner's ruling: the game runs at the speed the player
  sets, and nothing waits for the player, human or agent; running fast
  means trusting the system or having alerts to wake you, and missing an
  event is the player's failure. Replaying the whole game on every
  command (the first design) would have cost CPU growing with game length
  and map size. Actions are stamped with the tick they land on, so the
  save still replays exactly; full replays move to loading a save and to
  the tests.
- **No pause; x1 is the minimum; leaving the game is the only stop.** The
  drop to x1 on an alert is pressure enough, and a pause would let a
  player, or an agent's thinking time, step outside the game's time.
- **Alert rules in v0.1, on what the player can see.** Without them
  nobody could play at speed, so they arrive with live play rather than
  with bought monitoring. A firing alert drops the speed to x1 and holds
  it until acknowledged; alert actions are player actions in the save,
  so they replay exactly; alert state is game state. Bought monitoring
  widens what rules can watch and adds policies and silences later.
- **Authors keep a deterministic path.** Under a live clock an action's
  tick depends on real time, so the game master and the tests step games
  on save files at full speed instead; no player interface offers it.
- **One engine, one binary, every client through the same session and
  view.** The game master's validator, the playtester's server and the
  future UI cannot disagree on the rules, and no client can see or do
  more than a player (the parity the UI's end-to-end tests will check
  against the actions listing).
- **The scenario file is the only contract,** with every type drawn from
  a registry that also generates the schema and the agents' references.
  Adding a mechanic is adding an entry; an older engine rejects a newer
  scenario loudly; the agents' skills cannot drift from the engine.
- **Segment traits as pluggable models.** The full customer model of
  v0.3 arrives as new models chosen per segment, not as a rewrite.
- **The flow model is written for a journey of any length,** so v0.7's
  extra boxes widen a validation rule instead of the equations.
- **Server-sent events for the stream,** since it flows one way; the
  messages are transport-neutral, so a WebSocket transport can be added.
- **Frames carry span aggregates** (minimum, maximum, mean, last), so
  nothing that happens between two frames is lost at high speed.
- **Visibility through observables and sensors:** paid monitoring later
  adds sensors; the view code never changes. Actions and alert rules can
  only depend on what the player can see, so neither leaks hidden state.
- **Each event declares whether customers should feel it,** and the
  validator checks the declaration by comparing runs with and without it;
  exact comparison is meaningful because the engine is deterministic.
- **A scenario must be solvable, not solved on the first try.** Learning
  from one game to the next is part of the game, for players and for the
  playtester: a scenario is viable when one of the playtest's allowed
  games is won, and a game won only by dodging a known event never sets
  the baseline.
- **Tests stay to the point.** Every push runs targeted tests on short
  inputs; whole games are checked by dedicated runs every few milestones,
  and the LLM playtest is a one-off acceptance run per scenario.
- **Measure before optimising,** except where the arithmetic is already
  known: no quiescent macro-step in v0.1 unless the measured costs miss
  the budget; state snapshots are built now, because a full replay on
  every author command and every server start is a cost certain to grow
  with game length.

## 21. Definition of done

v0.1 is done when all of the following hold. Items 1 to 18 are automated
tests run at every push; items 19 and 20 are one-off acceptance runs
with the LLM agents; item 21 is a whole-game check; items 22 and 23 are
measured on the reference machine, never gated in CI; item 24 is
checked by CI and by the whole-game check.

**Engine and model**

1. A tick runs the layers in the order of section 6.3, the alert step
   included; an action submitted at tick n is applied at tick n and
   logged with that stamp.
2. The flow equations of section 7.2 reproduce, in unit tests, the exact
   closed-form values of the M/M/1 response time (utilisation 0.5, 0.8,
   0.9, 0.95, 0.99) and of the Erlang C wait for c = 1, 4, 16 at 0.8 and
   0.9, to a relative 1e−9; when no request gets through, the Apdex is 0
   and the error rate 1.
3. Saturation, rejection, OOM and every box-state transition of section
   7.5 are covered by tests, including a restart issued during an
   auto-recovery wait and one issued during an out-of-memory restart.
4. The customer model of section 8 and the economy of section 9 are
   covered by tests, including: no satisfaction change in a minute without
   traffic; dissatisfaction churn advancing only in active time; whole
   customers only, counted by cause; accumulators starting at one half;
   billing across 28-, 29-, 30- and 31-day months to the micro-unit, and
   no billing at tick 0 of a game starting on a 1st; bankruptcy exactly
   below minus the overdraft; several failures on one tick reported in
   order.
5. The engine builds only for linux/amd64 at `GOAMD64=v1`: `make`
   refuses another toolchain, target or level, and a build at another
   level fails. The determinism rules' source test passes: no
   simulation or presentation package imports `math/rand` or `unsafe`
   or calls `math.Exp`; no simulation package starts a goroutine or
   reads the wall clock.

**Determinism**

6. The short golden set of section 15.3 passes at every push, with
   identical daily checkpoints, results and streams; the whole-game set
   passes in the whole-game checks.
7. The same run twice in one process ends on the same state hash; a
   save replayed with verification names the first diverging day when
   tampered with; a save loaded from its snapshot gives the same session
   as the same save replayed in full, and a snapshot that does not match
   its save is ignored.
8. A live game whose actions landed on ticks set by real time replays
   identically, and equals the save produced by stepping the same action
   log on the author path.

**Scenario contract and validator**

9. The JSON Schemas under `schema/` are generated from the Go types and
   CI fails when they are stale.
10. Every validator rule has an invalid fixture with its expected finding
    (path, line where applicable, code); an unknown kind, model, field or
    format version is rejected with the list of what the engine knows.
11. The validator classifies events as felt, unnoticed or ambiguous by
    ablation, as section 12.2 states, and reports the healthy run, the
    runway at zero customers and the warnings of section 12.3.

**API and live play**

12. Every operation of section 14.1 is reachable: the live operations
    through HTTP and the player commands, the stepping operations through
    the author commands. A two-day synthetic scenario played through the
    player commands against a server, and stepped on the author path with
    the same action log, produces identical saves; the live SSE stream
    opened with a game-time cadence carries the same messages as the
    NDJSON stream at that cadence, apart from the live-only speed
    messages and the frames' speed field.
13. The player view shows exactly the observables of section 13.2;
    tests show that two states differing only in hidden fields give the
    same player view, the same actions listing and the same alert
    evaluations.
14. The server refuses the omniscient view, save downloads and games
    from documents without `--author`, and always in playtest mode;
    `ARCHGM_PLAYER_ONLY=1` makes the CLI refuse the omniscient view, the
    author and headless commands and any other server; requests with a
    foreign `Host` or `Origin`, and file paths as scenarios, are refused;
    request bodies and files over their caps, YAML past the depth limit,
    and JSON with unknown fields or trailing data are refused.
15. **The alert lifecycle:** a rule fires when its condition becomes
    true, resolves when it becomes false and can fire again; an
    acknowledged alert sends no more notifications and cannot fire again
    until it has resolved; deleting a rule resolves its alert; a firing
    alert drops the speed to x1 at the firing tick; while an alert is
    firing and unacknowledged, a faster speed is refused with
    `speed_held`; acknowledging or deleting releases it. A second action
    on the same box or rule in one tick is refused with
    `already_pending`, so an accepted action always applies.
16. **Joining, leaving, waiting:** a new game waits for its player;
    joining starts it at x1; no speed of 0 is accepted; leaving stops the
    clock, and the game resumes exactly where it was left, after a leave
    and after a server restart; the blocking wait returns for each of its
    reasons, the real-time timeout included, and returns at once for an
    alert that fired and resolved since the previous wait.
17. **Saves written to disk:** the server writes a game's save after
    every accepted action, on leave, at every daily checkpoint (with its
    snapshot), at the end and on a normal shutdown, atomically.
18. The game master's catalogue and the player reference are generated
    from the registries, and CI fails when they are stale; every registry
    entry has its documentation; the player reference teaches alerting
    on no data without naming any scenario. The playtest launcher's
    summary is tested on hand-written saves and live logs: its verdict,
    dodged events, and choice of reference solution.

**Agents and the first scenario** (one-off acceptance runs)

19. The game master agent, from the brief of section 18.1, writes
    `scenarios/first-server/scenario.yaml` and `brief.md`; the validator
    passes, with the night crash unnoticed, the day crash felt, and the
    idle run lost.
20. The playtester, launched by `bin/playtest first-server`, plays
    live and blind through the player commands and wins one of its
    allowed games; the scenario folder holds its report, every game's
    save, the summary (the first game reported apart, dodged events
    flagged) and the reference solution, which replays with verification
    in the whole-game checks.

**Performance and whole-game checks**

21. The whole-game checks run green once for v0.1's acceptance.
22. `archgm bench` reports the cost per tick, per layer; on the reference
    machine the measured figures meet section 17.4's budget (the
    load-and-resume budget included) or the corresponding remedy is
    built; the figures are recorded in the release notes.
23. A live game holds x1, x10, x100, x1000 and x10,000, achieving at
    least 95% of the target at x10,000 on the reference machine, and
    applies a player's request within 50 ms at any speed.

**Environment and delivery**

24. The development container builds and `make check-env` passes inside
    it (CI); `docker build` builds the game image from the repository's
    Dockerfile, and the image, started with one command, serves the first
    scenario: a game created, joined, played and left through the client
    against it, its save on the volume and the game reloaded by a new
    container on that volume (the whole-game check). The image is built
    locally and never pushed.

## 22. Deferred items and open questions

**Deferred by design** (each has its version in section 19): realistic
cash timing (signup and anniversary billing, the cloud bill a few days
into the month, payroll at month end) to v0.3; the full customer model,
signals, opportunities and marketing pushes to v0.3; bought monitoring
(more sensors, alert policies such as keeping the speed when an alert
fires, timed silences, forecasts) to v0.6; a quiescent macro-step until
measured necessary; an OpenCode version of the
agents; a separate game-only distribution of scenarios; publishing the
game image to a registry, until the online stage has somewhere to
publish it; the playtest's cost recorded by the launcher (Claude Code's
`--output-format json`, the cost in `summary.json`) to v0.2, v0.1's
first playtest cost being estimated from Claude Code's session record.
**Not planned:** any platform but x86-64 Linux.

**Open questions, none blocking the v0.1 build:**

- **How the UI tells the player an alert is firing.** The lifecycle is
  settled; for the playtester, the blocking wait returns. What the v0.2
  UI shows or plays is open. Needed for v0.2.
- **Whether closing the UI leaves the game.** v0.1 has no inactivity
  timeout, so a person who closes the UI without leaving leaves the game
  running. The UI could leave when it closes, or the server could leave
  a UI-joined game once its last viewer has gone. Needed for v0.2.
- **Whether the customer defaults are right.** Fall time 1 hour, rise
  time 72 hours of active use, threshold 0.7, 3% base monthly churn, 30%
  a day of full activity at zero satisfaction, 5% of sign-ups independent
  of satisfaction and a starting satisfaction of 0.95 are first guesses,
  to be calibrated after the first playtests, for single outages and for
  repeated mild slowness.
- **Whether basic alert rules stay free** once v0.6 sells monitoring, or
  become limited or part of what is bought.
- **How scenarios are kept from students who have the files**, once they
  are handed out: a game-only distribution, sealed event blocks, or the
  website only. At the latest for v1.0.
- **Known limits accepted:** the playtester's blindness rests on its own
  server, its settings and its instructions; the server's saves, which
  embed the scenario, and their snapshots are on the same machine,
  outside its sandbox. With
  no accounts, "one player per game" holds between cooperating clients
  only. Determinism holds on x86-64 Linux only: a save is not promised
  to replay identically on another processor type. The game image seals
  nothing: whoever runs it can read its scenarios.
