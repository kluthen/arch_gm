# arch_gm v0.1 — master spec: the headless foundation

Consolidated 2026-12-07 from the spec tree's drafts, under the owner's
delegation to write and consolidate v0.1 without stopping for questions.
Every judgment made in the owner's stead is listed for review beside this
document; until the owner has reviewed them, they stand as written.
Companion: the [access model](access-model.md).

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
deterministic engine plays it out, and every game replays exactly from
its scenario and the player's actions.

**v0.1 builds the foundation, headless, before any theme:** the engine,
its API, a hardened scenario contract, the game master and its skills, a
test agent that plays through the API with its own skills, the simplest
catalogue, and the simplest customer model. Its objective is to prove the
whole chain on the simplest possible game: **a scenario written by the
game master is validated, played by the test agent through the API, and
replayed identically on amd64 and arm64.**

What the player learns in v0.1: that a server has limits, that crashes
happen, that only the failures customers perceive count, and that
customers who suffer leave and take the cash with them.

## 2. Scope

**In v0.1:**

- the Go engine: integer tick clock (1 tick = 1 game second), fixed step,
  layered cadences, seeded random streams per source, the arithmetic rules
  that make replays identical across architectures, the flow model for a
  customer segment → server → database path, speed as ticks per real
  second, "run until", the cost per tick measured, an action log stamped
  by tick, golden replays on amd64 and arm64 (sections 6, 7, 15, 17);
- the API in three forms (a Go session package, a stateless CLI, a local
  HTTP/JSON server with a server-sent-events stream): start or load a
  game, advance or run until, read state, act, list available actions,
  visibility rules, a tick-stamped state stream (sections 13, 14);
- the scenario contract: a versioned format, extensible registries,
  availability declarations, a validator that runs the scenario and
  checks every event, loud rejection of anything unknown (sections 10,
  12);
- the simplest catalogue: one self-serve customer segment, one server,
  one database; restart and resize; a crash event, fixed or windowed;
  three objective types (section 11);
- the simplest customer model and economy: satisfaction, churn and
  acquisition for one segment; monthly subscription revenue, monthly
  costs, a starting balance, bankruptcy; money as integers (sections 8,
  9);
- the game master and the test agent as Claude Code agents with skills,
  their references generated from the registries (section 16);
- the simplest scenario ever, written by the game master, validated and
  playtested (section 18).

**Out of v0.1:** any UI (v0.2); accounts, hosting, observers attached to
a live game, an online game master (after v1.0); everything beyond the
simplest catalogue and customer model: several segments or journeys,
contracts, signals such as tickets, opportunities, marketing pushes,
background or conditional events (v0.3); sites and hardware (v0.4);
backups and data (v0.5); paid monitoring and alert rules (v0.6); more
boxes, load balancers, caches, retries (v0.7); deploys and maintenance
(v0.8); hosting models and rate cards (v0.9); regions (v0.10);
SLI/SLO/SLA (v0.11); third parties (v0.12); security (v0.13). Where each
of these plugs into the v0.1 design is section 19.

## 3. Personas and goals served

The personas are proposed, not yet confirmed by the owner. They are
assumption-based, from the owner's statement of the audience (the owner,
students, possibly the public). Persona IDs use `U`.

- **U1, the Learner (primary, proposed):** a computing student or junior
  developer who can build a small web application but has never run one
  in production; on a laptop, alone or in a class session, 30 to 90
  minutes at a time.
- **U2, the Teacher-Author (secondary, proposed):** the owner and
  teachers like them; know SRE well, want to teach it, comfortable with a
  terminal and Claude Code, unwilling to write engine code per lesson.
- **U3, the Curious Player (secondary, proposed):** a member of the
  public who likes management games; no teacher.

**Goals v0.1 serves:**

| Goal | Served | How |
|---|---|---|
| U2.G1 Get a scenario for a stated lesson by describing it, not by programming it | fully | the game master writes it from a brief (section 16) |
| U2.G2 Trust a scenario before students see it: well-formed, its events land as intended, and it can be won | fully | the validator (section 12) and the test agent's playtest with a replayable reference solution (section 16) |
| U1.G1 See why a service fails: the cause, and what customers felt | partially | the mechanics exist and are visible through the CLI only; the UI is v0.2 |
| U1.G2 Practise trade-offs under real constraints | partially | cash, crashes and resize, through the CLI only |
| U1.G3 Learn from a finished game | partially | exact replay; the computed debrief is v1.0 |

**Deferred knowingly:** U2.G3 (show a game to a group: the stream exists,
the UI is v0.2) and U3.G1 (a game that explains itself: v0.2 onward).

**Tensions settled for this scope:** v0.1 is terminal-first and serves
the Teacher-Author; nothing in it is offered to the Learner before the
v0.2 UI. Information is hidden from the player by default (seeing costs
money); every hidden cause is to be explained after the game (v1.0's
debrief), not during it.

The test agent and the game master are actors, not personas (see the
access model).

## 4. Glossary

| Term | Meaning |
|---|---|
| tick | one game second; the engine's only step |
| box | a component instance on the map: in v0.1 a `server` or a `database` |
| size | a catalogue entry giving a box its vCPUs, RAM, disk and monthly price |
| segment | a group of customers sharing price, activity and journey |
| journey | what a customer does: a path of steps through boxes, with CPU demand per step |
| Apdex | the share of satisfied requests, half-counting tolerating ones: the per-tick measure of how customers are served |
| satisfaction | a segment's stock of remembered experience, 0 to 1 |
| registry | a list of named, typed entries (components, actions, event kinds, …) that scenarios refer to |
| view | a projection of the game state: `player` or `omniscient` |
| observable | a named quantity a view can show (`app.cpu`, `cash`) |
| sensor | what grants technical observables to the player view |
| notice | a player-visible, tick-stamped message with a severity |
| run condition | a stop condition for `run`: a time, a notice, or a threshold on a visible observable |
| idle run | the scenario played with no player action |
| ablation run | the idle run without one given event |
| save | a scenario plus the accepted player actions, stamped by tick, with checkpoint hashes |

## 5. Architecture: repository, Go module, binary

### 5.1 Repository layout

```
go.mod                       module github.com/kluthen/arch_gm (go 1.24)
Makefile                     build, test, test-arm64, golden, generate, lint, bench
cmd/archgm/                  the single binary: CLI and server
internal/
  sim/                       clock, tick loop, layer order, queue, state, state hash   (simulation)
  detmath/                   Exp (and Log if needed), deterministic                     (simulation)
  rng/                       xoshiro256**, SplitMix64, streams                          (simulation)
  money/                     micro-unit amounts, exact decimal parsing and display      (simulation)
  flow/                      the flow model                                             (simulation)
  customers/                 segments and their trait models                            (simulation)
  ledger/                    journal, usage meters, billing                             (simulation)
  registry/                  the registry framework: entries, parameter specs, docs
  content/                   v0.1's registry entries, one file per entry               (simulation)
  scenario/                  format types, strict YAML loader, canonical JSON, schema generation
  validate/                  validator stages
  view/                      visibility: views, observables, sensors
  avail/                     availability: the three layers, the listing
  session/                   the game session API: new, load, act, advance, run, speed, stream, save
  save/                      save format, replay, checkpoint verification
  stream/                    stream messages, NDJSON and SSE encoders
  httpapi/                   the HTTP server
  cli/                       the commands
tools/
  detfloat/                  the determinism analyzer (go/analysis)
  playtest                   the playtest launcher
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
.github/workflows/ci.yml
CLAUDE.md                    developer-session instructions
docs/  specs/  ui_ux/        input record, spec tree, UI/UX tree
```

- **Packages marked (simulation)** compute game state and are under the
  arithmetic rules of section 6.5, checked by
  `tools/detfloat`.
- **Everything is `internal/`** in v0.1: the binary is the only public
  surface. A package moves out of `internal/` only when an outside
  consumer needs it (for instance a Go-side tool of the online stage).
- **Dependency direction:** `sim` knows the model packages; the model
  packages know `rng`, `detmath`, `money` and `registry` only; `view`,
  `avail` and `session` sit above `sim`; transports (`cli`, `httpapi`,
  `stream`) sit above `session` and never touch `sim` directly. No cycle,
  checked by the Go compiler and kept by review.

### 5.2 One binary

`archgm` is the CLI, the validator, the replayer, the benchmark and the
server (section 14.2). One binary means one engine: the GM's
validator, the test agent and the UI's server cannot disagree about the
rules.

### 5.3 Dependencies

Standard library first. v0.1 needs two outside modules:

| Module | For | Why not the standard library |
|---|---|---|
| a maintained YAML v3 parser (`go.yaml.in/yaml/v3`, the YAML organisation's continuation of `gopkg.in/yaml.v3`) | the scenario loader, through its node API | no YAML in the standard library |
| `golang.org/x/tools/go/analysis` | `tools/detfloat` only (not linked into `archgm`) | the analysis framework |

Command-line parsing uses `flag`; HTTP routing uses `net/http`'s
method-and-path patterns; SSE needs nothing. Each dependency goes through
the dependency check before it is added, and the project gets its `.tech`
file at the first build.

### 5.4 Branches

One branch, `main`, in v0.1. db_audit_gm splits `dev` from a `main` game
branch because players play from a clone and must not find the faults; in
v0.1 the only players are the owner and the test agent, and the test
agent's blindness is enforced by its sandbox
(section 16.3). The question comes back when scenarios are
handed to students as files (v1.0 at the latest, or the publishing path of
the online stage); it is listed in section 22.

### 5.5 Build and run

- `make build` → `bin/archgm`; `make test`; `make test-arm64` (QEMU, see
  section 17); `make golden`; `make generate`; `make lint`
  (gofmt, `go vet`, `tools/detfloat`); `make bench`.
- The Go version is pinned by `go.mod`'s `go` and `toolchain` lines; CI
  uses exactly that toolchain, since a compiler change may legitimately
  change code generation.
- Builds pin `GOAMD64=v1` and `GOARM64=v8.0`, the baseline instruction
  sets, as a second line of defence beside the explicit rounding rule.

## 6. Engine: clock, layers, determinism

The engine is a deterministic Go library. Given a scenario and an action
log, it produces exactly one game, bit for bit, on amd64 and arm64. This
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
| Day | ticks ending on 00:00 UTC | state checkpoint hash |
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
4. **Day** layer, if `t` ends a UTC day.
5. **Game checks:** objectives dated at the instant `start + t + 1` are
   judged on the state now reached; a failed objective, or bankruptcy
   found in step 1, ends the game at this tick (the game is then at
   `t + 1` with status `ended`).
6. If `t + 1` equals the end tick: end-of-game evaluation
   (section 11.6, objectives) and status `ended`.
7. **Run conditions** (section 14.4) are evaluated; the engine
   stops a run after this tick if one holds.

**Action stamping.** A player action submitted while the game is at tick
`n` applies in the Queue phase of tick `n`: it is stamped `n`. The action
log stores that stamp. Replaying the log at the same stamps reproduces
the game.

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

### 6.5 Arithmetic rules (determinism across architectures)

Go's specification lets the compiler fuse `x*y + z` into one
fused multiply-add, which rounds once instead of twice. The Go 1.24 arm64
backend does this automatically (`FADDD (FMULD x y)` becomes `FMADDD`);
amd64 does not. `math.Exp` and `math.Log` also have per-architecture
assembly on amd64 and arm64. Either would make a replay recorded on one
machine diverge on the other (D7).

The rules, for every package under `internal/` that computes game state
(the **simulation packages**, listed in section 5):

1. **Every floating-point product is rounded explicitly:** written
   `float64(a * b)`, so it is never fused, even across statements. This
   applies to every `*` whose operands are floats, including
   multiplications by constants.
2. **Allowed `math` functions are the exact ones only:** `Sqrt`, `Abs`,
   `Floor`, `Ceil`, `Trunc`, `Min`, `Max`, `Ldexp`, `Frexp`, `Float64bits`,
   `Float64frombits`, `Copysign`, `IsNaN`, `IsInf`, `Inf`. Their result is
   exact or correctly rounded on every architecture. `math.FMA` and every
   other `math` function are forbidden.
3. **Elementary functions come from `internal/detmath`:** `Exp` (and
   `Log`, if a model needs it) written in plain Go with rule 1, range
   reduction by powers of two, and a fixed polynomial. Their accuracy is
   documented (relative error below 1e−14); what matters is that they
   return the same bits everywhere.
4. **Integers for what is counted or paid:** money (micro-units, `int64`),
   customers (`int64`), ticks, durations, usage seconds. Floats hold
   rates, latencies, backlogs, utilisation and satisfaction.
5. **No hidden nondeterminism:** no iteration over maps in the simulation
   packages (sorted slices instead), no goroutines inside a tick, no
   wall-clock reads, no `math/rand`, no `unsafe`.
6. **NaN and infinity are bugs.** Each layer checks its outputs; a NaN or
   an infinity aborts the run with the tick, the layer and the quantity
   (fail loud).

A static analyzer, `tools/detfloat` (a `go/analysis` pass run through
`go vet -vettool`), enforces rules 1, 2 and 5 on the simulation packages,
and CI fails on any finding. The golden replays on amd64 and arm64
(section 17) are the end-to-end check.

Fixed-point arithmetic for all state was considered and rejected for
v0.1: Erlang C, the Apdex exponentials and the customer model would each
need fixed-point implementations, and the rules above give the same
guarantee at a fraction of the code.

### 6.6 State hash and checkpoints

- The whole simulation state has a **canonical binary encoding**: fields
  in a fixed order, integers little-endian, floats by their IEEE bits.
  Its SHA-256 is the **state hash**.
- At every Day layer the engine records a **checkpoint**
  `(tick, state hash)`. Saves carry them; replay compares them and names
  the first diverging day (section 15).
- Decoding a state back from its encoding (restoring a snapshot) is not
  required in v0.1 unless the measurement in section 17.4
  says replay is too slow.

### 6.7 Speed and pacing

- **Speed is ticks per real second and nothing else**. The ladder
  is x1, x10, x100, x1000, x10,000, and `max` (as fast as the machine
  allows). Speed never changes the step, and the engine never reads the
  wall clock inside a tick.
- Pacing lives outside the engine, in the live session
  (section 14.5): it runs ticks in batches and sleeps to hold the
  target speed, and reports target and achieved speed.
- A headless run (CLI, validator, replay) runs at `max`.
- **A live session can be paused** (speed 0): it starts paused, and
  pauses itself when the game ends. Whether the v0.2 UI offers pause to a
  player is an open question; the engine supports it either way, since a
  headless client is paused between commands anyway.
- **No speed drop on alerts in v0.1.** Player-defined alerts and the
  drop to x1 come with the UI (v0.2) and monitoring (v0.6); the alert
  lifecycle after the drop is an open question. v0.1 provides the stop
  conditions those rules will use (section 14.4).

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
`err` are undefined and not used.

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
| `restarting` | no | yes | restart action, OOM | `boot_time` elapsed → `up` |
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

| Variable | Type | Meaning |
|---|---|---|
| `N` | integer ≥ 0 | customers |
| `S` | float in `[0, 1]` | satisfaction stock |
| `F_churn` | float in `[0, 1)` | churn accumulator (fraction of a customer) |
| `F_acq` | float in `[0, 1)` | acquisition accumulator |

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
  full activity. With the defaults (1 h, 72 h), one hour of total failure
  in business hours takes `S` from 0.95 to about 0.35, and climbing back
  to 0.7 takes about 56 active hours of good service: six business days
  of nine active hours. A three-minute failure moves `S` from 0.95 to
  about 0.90 only.

### 8.3 Churn (minute layer)

```
g        = clamp((θ − S) / θ, 0, 1)               dissatisfaction below the threshold
h        = base_per_month / 30  +  dissatisfied_per_day · g      hazard per customer per day
F_churn += N · h / 1440
lost     = floor(F_churn);  F_churn −= lost;  N −= lost
```

- `θ` (`threshold`) is the satisfaction under which customers start
  leaving. The base rate stands for churn that has nothing to do with the
  service (budgets, closures, failed cards).
- The accumulator makes churn deterministic: only whole customers leave,
  at the minute their expected losses add up to one.
- **Form chosen for v0.1:** linear in the shortfall, capped at
  `dissatisfied_per_day` when `S = 0`. The research's exponential form
  (`h0 · exp(β · (θ − R))`) with its suggested β barely reacts to an outage
  (an hour-long outage would cost about a tenth of a customer out of ten),
  and a large β makes it hard to tune. The linear form is monotone, bounded
  and easy for the GM to reason about. v0.3 replaces it with the full model.
- **Orders of magnitude with the defaults,** ten customers, outage at
  full activity: three minutes cost nothing; thirty minutes cost about
  0.4 expected customers over the following days; one hour about two to
  three; a server left down for the rest of a business day, most of them.
- Churn uses the held `S` at night and at weekends: a segment that went
  to bed unhappy keeps leaving at the higher rate until it is served well
  again.

### 8.4 Acquisition (minute layer)

```
w      = clamp((S − θ_acq) / (1 − θ_acq), 0, 1)   word of mouth proxy
m      = 1 − N / market_size   (1 when no market_size is set; clamped at 0)
F_acq += per_month / (30 · 1440) · w · m
won    = floor(F_acq);  F_acq −= won;  N += won
```

A steady rate, scaled down as satisfaction falls (unhappy customers do
not recommend the service) and, optionally, as the market fills. Bass
diffusion, marketing and reputation are v0.3.

Order inside the minute: satisfaction, then churn, then acquisition. New
customers count from the next tick; they first pay at the next billing
(section 9).

### 8.5 Parameters and defaults

All under the segment's trait blocks (section 10).
Defaults are engine constants used when the scenario omits the
parameter.

| Parameter | Block | Default | Range |
|---|---|---|---|
| `initial` (`S` at start) | `satisfaction` | 0.90 | 0–1 |
| `adequacy` (`a`, the Apdex under which a minute counts as bad, used by the validator) | `satisfaction` | 0.85 | 0–1 |
| `fall_time` | `satisfaction` | 1h | 1m–30d |
| `rise_time` | `satisfaction` | 72h | 1m–90d, ≥ `fall_time` |
| `threshold` (`θ`) | `churn` | 0.70 | 0.05–0.95 |
| `base_per_month` | `churn` | 0.03 | 0–0.5 |
| `dissatisfied_per_day` | `churn` | 0.10 | 0–1 |
| `per_month` | `acquisition` | 0 | 0–10,000 |
| `threshold` (`θ_acq`) | `acquisition` | 0.70 | 0–0.95 |
| `market_size` | `acquisition` | none | ≥ initial customers |

The defaults are first guesses, to be calibrated by the first
playtests. The base churn of 3% a month sits between the research's figures
for low-price (6–7%) and higher-price (1–2%) self-serve SaaS.

### 8.6 What the player sees

The customer count, the subscription revenue it brings, and a notice
each minute in which customers leave or join
(section 13).
Satisfaction itself is hidden: a business owner does not see it, and the
signals that hint at it (tickets, social media) are v0.3.

## 9. Economy: money, ledger, billing, bankruptcy (v0.1)

Cash decides the game: it is lost when the money runs out. v0.1 keeps the
booking rules minimal (everything settles on the 1st of the month) but
gives the ledger the shape the realistic rules of v0.3 and v0.9 need:
usage meters, rate lines, dated cash entries of registered kinds.

### 9.1 Money

- **A scenario declares one currency** (`currency`, an ISO 4217 code;
  default `USD`, the research's price basis). It is a label: no exchange.
- **Amounts are integers in micro-units** (one millionth of the currency
  unit) in an `int64`: about ±9.2 trillion units of range, exact per-second
  pricing later, and the same result on every architecture.
- **In files, amounts are decimal strings** with at most six decimals
  (`"49.00"`, `"0.0125"`), parsed exactly from their text, never through a
  float (section 10.3).
- **Display** rounds half away from zero to the currency's two decimals;
  the API also returns the exact micro-unit integer.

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

Every tick, each box adds one second to the meter of the size it is
billed at (its current size; during a resize, the new size). A box is
billed in every state, crashed included: the provider still runs the
machine.

At billing, a box's charge for the month just ended is, per size it used:

```
charge = price_per_month · seconds_used / seconds_in_that_calendar_month
```

computed in integers (micro-units × seconds, divided once, rounded down to
the micro-unit), so a full month costs exactly the size's monthly price
whatever the month's length, and a resize is pro-rated to the second.

#### Billing order on the 1st

In the Queue phase of the tick starting the month (section 6.3), in
this order: subscription revenue, hosting charges, recurring expenses.
Then the cash checks (section 9.3) run once, on the resulting balance.

#### Boundary rules

- **Customers present at start** have paid for the current month before
  the game began; the starting balance already reflects it. The first
  billing is the first 1st after `start`.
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
  (section 11.6).

Cash only moves on the 1st in v0.1, so bankruptcy can only happen then.
The player can see the cliff coming: the balance, the monthly revenue, the
recurring expenses and the unbilled hosting are all visible.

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
- **Canonical form is JSON.** After loading, the engine works on a typed
  Go value. Its canonical JSON encoding (keys in schema order, defaults
  filled in, numbers as decimal strings) is what saves embed and what the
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
| Identifier | `[a-z][a-z0-9-]{0,39}` | unique within its block; boxes and segments share one namespace; `customers`, `mrr`, `cash`, `unbilled`, `time` are reserved (observable names) |
| Decimal | a YAML number or string, read from its **text** into an exact decimal, then converted once to the engine's type | `0.5`, `"0.03"`; no exponents, no `.inf`/`.nan` |
| Money | a string, at most six decimals | `"49.00"`; converted to micro-units (section 9.1) |
| Integer | a YAML integer | within the parameter's range |
| Duration | a string of integer-and-unit parts, units `ms`, `s`, `m`, `h`, `d` | `"90s"`, `"1h30m"`, `"3d"`; `ms` only where the parameter is a latency; otherwise whole seconds |
| Instant | RFC 3339, UTC (`Z`), whole seconds | `"2027-01-20T10:30:00Z"`; must lie in `[start, end)` unless stated; `start` and `end` themselves on whole minutes |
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
  links:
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
registry entry, and that entry's parameters, either inline (sizes, boxes,
segment traits) or under `params:` (events, objectives). The schema of the
parameters is the registry entry's.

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

The format describes boxes and links in general. The v0.1 engine accepts
exactly: one segment, one `server` box, one `database` box, links
`segment → server → database`, and a journey whose steps are the server
then the database. Any other topology is rejected by the validator with
"topology not supported by this engine version". Later versions widen the
rule without changing the format.

### 10.7 Scenario folder

```
scenarios/<id>/
  scenario.yaml            the scenario (authoritative)
  brief.md                 the brief the GM was given, and its design notes
  validation.json          the last validator report (written by archgm validate --write)
  playtest/
    report.md              the test agent's playtest report
    solution.save.json     its game, replayable: the reference solution
```

The id is the folder name. Everything here is versioned in git; there is
no sealed part in v0.1: the event schedule lives in `scenario.yaml`
and `gm_notes`, and keeping it from the player is the interface's job
(section 13).

## 11. v0.1 catalogue: the registry entries

The simplest catalogue: one client segment, one server, one database;
two actions; one event kind with two timings; three objective types; one
sensor. Each entry below is a registry entry in the sense of
section 10.5.

### 11.1 Components

| Parameter | `server` default | `database` default | Range | Meaning |
|---|---|---|---|---|
| `boot_time` | 60s | 120s | 5s–30m | time from restart, resize or OOM to `up` |
| `base_mem_mb` | 512 | 512 | 0–RAM | memory used at idle |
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
(money), `utc_offset` (`±HH:MM`), and the traits `activity` and
`journey`. `satisfaction`, `churn`, `acquisition` and `billing` default to
the v0.1 models with their defaults when omitted.

| Trait | Model | Parameters | Spec |
|---|---|---|---|
| activity | `weekly_table` | `weekdays[24]`, `weekend[24]`, each 0–1 | section 10.4 |
| journey | `request_response` | `requests_per_customer_per_second` (0–1,000), `apdex_t` (10ms–60s), `timeout` (≥ 4 × `apdex_t`, ≤ 300s), `steps[]`: `{box, cpu_ms (0.01–60,000), calls (default 1; 0–1,000)}` | section 7 |
| satisfaction | `asymmetric_stock` | `initial`, `adequacy`, `fall_time`, `rise_time` | sections 8.2 and 8.5 |
| churn | `linear_hazard` | `threshold`, `base_per_month`, `dissatisfied_per_day` | section 8.3 |
| acquisition | `steady_rate` | `per_month`, `threshold`, `market_size` | section 8.4 |
| billing | `monthly_calendar` | none | section 9.2 |

### 11.3 Actions

| Action | Target | Parameters | Available when (game state) | Effect |
|---|---|---|---|---|
| `restart` | a box | none | the box is `up` or `down` | the box goes `restarting` for its `boot_time`, then `up` with an empty backlog |
| `resize` | a box | `size`: a size allowed for this box by the scenario, other than its current one | the box is `up` or `down` | the box goes `resizing` for its `boot_time`, billed at the new size from now, then `up` at the new size |

Resizing costs downtime, as a stop-and-start resize of a cloud machine
does: resizing in business hours is felt. Neither action costs money
directly; the new size's price does.

The state condition depends only on what the player can know: `up` and
`down` look alike to the player, so both allow both actions, and only the
player's own restart or resize in progress blocks a new one
(section 13.3).

### 11.4 Event kind `crash`

The box stops: from the event's tick it is `down` and serves nothing.

| Parameter | Values | Default |
|---|---|---|
| `target` (top-level field) | a box id | required |
| `recovery` | `auto` (the provider or a watchdog brings it back) or `manual` (it stays down until the player restarts or resizes it) | required |
| `recover_after` | duration, 1m–7d; with `auto` only | required with `auto` |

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
| `survive` | none | at the end, if the game was not lost | never by itself (bankruptcy ends the game) |
| `customer_count` | `at_least` (integer), `on` (instant, default `end`; may equal `end`) | customers ≥ `at_least` at the instant `on` | customers < `at_least` at `on` |
| `keep_cash_above` | `amount` (money) | at the end, if never failed | after any cash batch, balance < `amount` |

- "At the instant `on`" means the state after the last tick before `on`.
- **The game ends at the first failure** (lost, reason
  `objective_failed:<index>`), or at bankruptcy (lost, `bankrupt`), or at
  `end`. At `end`, every objective resolves to met or failed; the game is
  won if all are met.
- A scenario has at least one objective; `survive` is the usual first.
- **The result** (end of game): outcome (`won` or `lost`), reason, end
  instant, cash, unbilled hosting, customers, each objective's status.
  The omniscient result adds final satisfaction and the customer-minutes
  of bad service (minutes whose Apdex was below `adequacy`, times the
  customers active).

### 11.7 Notices

Player-visible, tick-stamped messages, each with a kind and a severity
(`info`, `warning`, `critical`). v0.1's kinds:

| Kind | Severity | When |
|---|---|---|
| `game_started` | info | tick 0, with the briefing |
| `customers_lost` | warning | a minute in which customers left: "2 customers cancelled their subscription." |
| `customers_won` | info | a minute in which customers joined |
| `billing` | info | each billing batch: revenue, charges, expenses, balance |
| `action_started` | info | a player action applied |
| `action_completed` | info | a restart or resize finished |
| `objective_met` | info | an objective met before the end |
| `objective_failed` | critical | an objective failed |
| `game_ended` | critical if lost, info if won | the end of the game, with the result |

Nothing that happens to a box unprompted (a crash, an OOM, a recovery)
produces a notice: the player learns of it only through what they can
see.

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
| 3 | References and semantics | ids unique and well-formed; every reference resolves (box sizes and their `for`, link ends, journey steps, event targets, availability entries); `start < end`, span ≤ 366 days; instants in `[start, end)` (`on` may equal `end`); `window.from ≤ window.to`; `timeout ≥ 4 × apdex_t`; `rise_time ≥ fall_time`; each box's size is in its availability list when `resize` is available; at least one objective; the v0.1 topology rule (section 10.6) |
| 4 | Idle run | a full deterministic run with no player action, to the end or to a loss, without an engine error (NaN, infinity, invariant breach) |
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
- On success: the idle run's summary (outcome, reason, end cash,
  customers, bad customer-minutes), each event's drawn tick (for windowed
  events), its fired status and its felt measurement (maximum satisfaction
  difference, customers lost to it).
- **Warnings** do not fail validation: the idle run is already won (the
  scenario may need no player action); an objective is already met at
  start; the server's utilisation in the idle run never exceeds 50% while
  `resize` is available (resize is pointless). The GM decides.
- `--write` stores the JSON report as `scenarios/<id>/validation.json`.
- Exit status: 0 valid, 1 invalid, 2 usage or I/O error.

### 12.4 Cost

One idle run, one repeat and one ablation run per event: for the simplest
scenario (six weeks, two events) four runs of about 3.6 million ticks.
Budget in section 17.4.

## 13. Visibility and availability

Two filters stand between the engine's state and any client. **Visibility**
decides what a client can see; **availability** decides what it can do.
Both are applied by the engine, once, for every client (CLI, HTTP, stream,
test agent), so what the API offers is exactly what a player has: no more,
no less.

### 13.1 Views

A **view** is a projection of the full state. v0.1 has two:

| View | Who uses it | Sees |
|---|---|---|
| `player` | a human player, the test agent, (later) observers | section 13.2 |
| `omniscient` | the validator, the GM while tuning, tests, debugging | everything, including the event schedule and every flow and customer quantity |

The player view is the default everywhere. The omniscient view must be
asked for explicitly (`--view omniscient`), and is refused when the
environment variable `ARCHGM_PLAYER_ONLY=1` is set (the playtest sandbox
sets it) or, over HTTP, unless the server was started with
`--allow-omniscient` (section 14).

### 13.2 The player view in v0.1

**Visible:**

- the calendar time and tick, the game status, the speed (live sessions);
- the scenario's title, company, briefing, objectives and their status;
- the architecture: boxes (id, kind, label, size and its specs), links,
  segments (id, label, price);
- the catalogue entries the scenario makes available, with prices;
- each box's metrics from its sensors: `cpu` and `mem` per minute, or
  "no data", with 14 days of history;
- what the player started: an action's progress ("app restarting, up at
  10:42:30"), the action log;
- customers (count), monthly recurring revenue (count × price), cash
  balance, the ledger, the unbilled hosting of the current month;
- notices (section 11.7);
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

Run conditions (section 14.4) can only watch observables in the
caller's view, so a stop condition never reveals hidden state.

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
appearing only when a box is down would announce the crash). v0.1's
preconditions depend only on the player's own action in progress.

**Availability is game state,** initialised from the scenario. v0.1 never
changes it during play; v0.3's events and accepted opportunities will
**unlock** entries by changing it, which needs no change to the listing.

#### The listing

`actions` returns, for the player:

```json
{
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
- Submitting an action not in the current listing is rejected with
  `action_unavailable` and changes nothing; it is not logged.

## 14. Engine API, CLI, HTTP and the state stream

One API, one set of JSON documents, three ways in:

- a Go package, `internal/session`, that every client goes through;
- the **CLI**, `archgm`, stateless and file-backed: the test agent, the
  GM, the validator, scripts;
- a **local HTTP/JSON server** with a server-sent-events stream,
  `archgm serve`: the v0.2 UI, and later observers.

The CLI's `--json` output and the HTTP bodies are the same documents.
Every document carries `"api": 1`; its JSON Schemas are generated from the
Go types into `schema/` like the scenario's.

### 14.1 Session operations

| Operation | Does | Notes |
|---|---|---|
| `new(scenario)` | starts a game at tick 0, paused | loads and checks the scenario (validator stages 1–3) |
| `load(save)` | replays a save to its tick | verifies checkpoints (section 15) |
| `state(view)` | the current view | section 13 |
| `history(view, observable, from, to)` | a series | player view: minute samples, 14 days |
| `actions(view)` | the available actions | section 13.3 |
| `act(kind, target, params)` | applies at the current tick | stamped `n`; returns the action's notice, or `action_unavailable` / `invalid_params` |
| `advance(duration)` | runs that many ticks | stops early if the game ends |
| `run(conditions)` | runs until a condition holds | section 14.4 |
| `notices(since)`, `ledger(since)` | the journals | `since` is a tick |
| `result(view)` | the end-of-game result | only once ended |
| `save()` | the save document | section 15 |
| `stream(view, cadence)` | the message stream | section 14.6 |
| `set_speed(s)` | live sessions only | section 14.5 |

Errors are JSON documents with a stable `code`, a `message` for people,
and a `path` where it applies. Nothing is coerced: a bad parameter is an
error, not a default.

### 14.2 CLI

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
replay per command, bounded in section 17.4; if the
measurement says it is too slow, a state snapshot cache comes in.

**One command at a time per save:** a command takes an exclusive lock
file beside the save (`<save>.lock`) and refuses to run if another holds
it, so two commands cannot silently overwrite each other's actions.

Default output is short readable text for an agent or a person;
`--json` gives the API documents. Times print in UTC and in the segment's
local time. Exit status: 0 success, 1 rejected (unavailable action, bad
parameter, game already ended), 2 usage or I/O error.

### 14.3 HTTP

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

### 14.4 Run conditions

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

**Conditions only read observables in the caller's view**. A
player watching `app.cpu=nodata` is doing what a player staring at the
gauge would do; they cannot watch latency they have not bought. This is
what lets the test agent play a six-week scenario in a few dozen
commands instead of polling. v0.6's alert rules are the persistent,
live-play form of the same conditions, and buying monitoring widens what
they can watch. Whether one-off watches on the free basic metrics stay
free once v0.6 makes alerting something the player buys is an open
question.

`run` returns the stop reason, the tick, and the notices emitted since it
started.

### 14.5 Live sessions

A live session (HTTP) runs on its own: the session loop runs ticks in
batches and sleeps to hold the target speed, and measures the achieved
speed (ticks per real second over the last second). It starts paused,
pauses when the game ends or an `until` condition holds, and accepts
actions while running (stamped at the tick in progress when they arrive,
which is the next tick boundary). Speeds: 0 (paused), 1, 10, 100, 1000,
10,000, `max`. No speed drop on alerts in v0.1 (section 6.7).

### 14.6 The state stream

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

## 15. Saves, replay and golden replays

A game is its scenario plus the player's actions. The save records both,
and replaying it reproduces the game exactly.

### 15.1 The save document

```json
{
  "format": "archgm/save",
  "version": 1,
  "engine": "0.1.0",
  "scenario": {"id": "first-server", "sha256": "…", "document": { … canonical scenario JSON … }},
  "tick": 1814400,
  "status": "running",
  "actions": [
    {"tick": 1336020, "kind": "restart", "target": "app", "params": {}}
  ],
  "checkpoints": [
    {"tick": 86400, "state": "sha256:…"},
    {"tick": 172800, "state": "sha256:…"}
  ]
}
```

- **Self-contained:** the scenario is embedded in its canonical form, so
  a save plays anywhere, even if the scenario file changes later; the hash
  identifies the version played.
- **`actions`** holds the accepted player actions only, in order, each
  stamped with the tick it applied at. Rejected actions changed nothing
  and are not recorded.
- **`tick`** is how far the game has been played; `status` is `running`
  or `ended`.
- **`checkpoints`**: the state hash at the end of every game day
  (section 6.6), up to `tick`.
- JSON, pretty-printed with a stable key order, so a save diffs cleanly
  in git.

### 15.2 Replay

`archgm replay <save>` loads the embedded scenario, runs it, applies each
action at its stamped tick, and stops at `tick`.

- **`--verify`** compares every checkpoint and fails at the first
  difference, naming the day: "state differs from the recording at the end
  of 2027-01-21 (tick 1555200)".
- Loading a save (CLI `game` commands, `serve`) always verifies.
- **Across engine versions** determinism is promised for one engine
  version on every supported architecture, not across versions: a balance
  change legitimately changes a game. A save recorded by another engine
  version replays, and if a checkpoint differs the error says so
  ("recorded with archgm 0.1.0, replayed with 0.2.0"). Golden replays are
  regenerated deliberately when the model changes, and the diff is
  reviewed.

### 15.3 Golden replays

`testdata/golden/<name>/` holds:

- `game.save.json`: a save with its checkpoints;
- `result.json`: the expected end-of-game result, omniscient view;
- `stream.ndjson`: the expected headless stream at a 1-hour cadence,
  omniscient view.

The golden test replays each save on the machine running the tests and
requires identical checkpoints, result and stream. CI runs it on amd64
and arm64 (section 17). `go test ./... -update-golden`
rewrites the files; a change to them in a commit is a model change and
says so in the commit message.

v0.1's golden set: the simplest scenario played idle, played well (the
playtest's reference solution), and a resize scenario; plus synthetic
saves that drive the flow model into saturation, into OOM, and into a
bankruptcy.

## 16. The game master and the test agent

Two Claude Code agents live in the repository, following db_audit_gm's
pattern (an agent definition holding the stance, skills holding each
workflow): the **game master**, who writes scenarios, and the **test
agent** (playtester), who plays them as a player would. Neither is
involved at play time: the GM acts only at creation, and the engine runs
the scenario it was given and nothing else.

### 16.1 What differs from db_audit_gm

| db_audit_gm | arch_gm |
|---|---|
| The GM sets up a live system (Docker Swarm), stays present during play, evaluates the final answer | The GM only writes a file; the engine does everything after |
| Faults on real nodes; a sealed answer key, never shipped to a node | Events in the scenario file; the player view hides them (section 13) |
| `gmctl` drives the setup | `archgm` validates, plays and replays |
| Players are people | The test agent plays every scenario before publication |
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
| `scenario-writing` | the procedure: read the brief; choose the lesson and the events that teach it; write `brief.md` (the brief and the design intent); write `scenario.yaml` from the template; validate; read the report; iterate until it passes and the warnings are understood; tune with omniscient replays (`archgm game ... --view omniscient`, `archgm replay --stream`); stop. Includes the template scenario and worked tuning notes (how many customers saturate a size, how long an outage costs how many customers with the defaults). |
| `scenario-catalog` | the registries for the GM: every entry with its parameters, units, ranges, defaults and GM guidance. Its reference file, `catalog.md`, is generated by `archgm catalog --audience gm --format md`; never edited by hand. |

The GM may read anything and use the omniscient view: it is the author.
It never edits engine code; a scenario that needs a mechanic the catalogue
lacks is reported to the owner as a request, not worked around.

### 16.3 The test agent

`.claude/agents/playtester.md`: plays one scenario through the CLI in the
player view, tries to win it, and writes a report. Its job is
**viability only**: can a player resolve this scenario? Not difficulty,
not teaching value, not the UI.

Skills:

| Skill | Holds |
|---|---|
| `playtest` | the procedure: read the briefing; form a plan; play with `archgm game` commands, using `run --until` conditions on what it can see rather than polling; note each decision and what it saw; when the game ends, write the report; if the game is lost, say whether a better line of play was visible and try again (at most three games) |
| `player-cli` | the player's commands, conditions and observables, and the actions a player may meet; its reference file is generated by `archgm catalog --audience player --format md` plus the CLI's player help |

**Outputs**, copied into `scenarios/<id>/playtest/`:

- `report.md`: verdict (**viable** or **not viable**), the outcome, the
  final cash and customers, each objective's status, the actions taken and
  why, what the player could and could not see, the games tried, and
  anything that looked broken;
- `solution.save.json`: the save of the best game, which is the
  reference solution: anyone can replay it, and its result is the
  baseline later scoring bands would come from.

#### Playing blind

The test agent sees what a player sees and nothing more. The scenario
file, which holds the events, must stay out of its reach:

- **`tools/playtest <scenario-id>`** starts it: creates a sandbox
  directory outside the scenarios tree (`.playtest/<id>-<n>/`,
  git-ignored), puts in it `briefing.md` and a new game save, then starts
  a separate Claude Code session with the playtester definition, its own
  settings file (`.claude/playtester.settings.json`), working in the
  sandbox, with `ARCHGM_PLAYER_ONLY=1` in its environment. When the
  session ends, the launcher copies the report and the save into
  `scenarios/<id>/playtest/`.
- The settings file denies reading `scenarios/`, `testdata/`, `specs/`
  and `docs/`, and allows only the `archgm game` commands and file writes
  in the sandbox.
- `ARCHGM_PLAYER_ONLY=1` makes `archgm` refuse the omniscient view, the
  `replay --stream` of a save's hidden quantities, and `validate`.
- **The limit, accepted for v0.1:** the save in the sandbox embeds the
  scenario, events included, and a determined agent with a shell could
  decode it. The model is an honest agent kept on the player's interface
  by its instructions, its permissions and the CLI; the report records
  that it played blind. Sealing the save (or serving the game from a
  process the agent cannot read) is the upgrade if this proves
  insufficient.

Who runs it: the owner, or the GM through `tools/playtest` after
validation. Playtests are per scenario, at publication, never in CI (they
cost time and money).

### 16.4 Keeping the skills in step with the registries

Every registry entry carries its documentation
(section 10.5). From it:

| Generated file | Command | Audience |
|---|---|---|
| `.claude/skills/scenario-catalog/catalog.md` | `archgm catalog --audience gm --format md` | GM: every entry, parameters, GM guidance |
| `.claude/skills/player-cli/reference.md` | `archgm catalog --audience player --format md` | test agent: actions, observables, conditions, notices; no event kinds or engine internals |
| `schema/*.schema.json` | `archgm schema …` | both, and editors |

`make generate` rewrites them; CI regenerates and fails on any
difference. So a new registry entry cannot ship without its line in both
agents' references, and a skill can never describe an entry the engine no
longer has. The hand-written parts of the skills (procedures, stance) are
reviewed with each version, as the roadmap's cross-cutting track asks.

### 16.5 Tools

- **Claude Code only in v0.1.** The agent definitions and skills are
  written as plain procedures with no Claude-Code-only idiom in the prose,
  so an OpenCode port later is a copy plus frontmatter, as db_audit_gm
  does. The launcher is the only Claude-Code-specific piece.
- The repository's `CLAUDE.md` (developer sessions) says that developer
  sessions are not games, points at `specs/README.md`, and lists the
  generated files that must not be edited by hand.

## 17. Quality: tests, CI, performance

### 17.1 Test layers

| Layer | What | Where |
|---|---|---|
| Unit | each package; table tests of the flow equations against the research's computed tables (M/M/1 knee: R/S = 2, 5, 10, 20, 100 at ρ = 0.5…0.99; Erlang C table for c = 1, 4, 16); `detmath.Exp` against reference values and its accuracy bound; PRNG fixed vectors (xoshiro256\*\*, SplitMix64, Lemire bounds); money parsing and pro-rating to the micro-unit; calendar billing across month lengths and leap years | `internal/...` |
| Invariants | randomised checks over seeded inputs: backlog never negative or above `max_queue`; `p_admit`, `X`, `S` in `[0, 1]`; customers never negative; money conserved (balance = start + Σ entries); availability listing never depends on hidden state (two states differing only in hidden fields give the same listing) | `internal/...` |
| Loader fuzzing | Go fuzzing of the YAML loader and the canonical JSON round trip (`load(canonical(s)) = s`) | `internal/scenario` |
| Validator | a fixture per rule: `testdata/scenarios/invalid/<rule>.yaml` with its expected finding (path, line, message code); valid fixtures with their expected reports | `internal/validate` |
| Determinism | golden replays (section 15.3) on amd64 and arm64; the same idle run twice in one process gives the same hash; `tools/detfloat` clean | `testdata/golden`, CI |
| CLI and HTTP | end-to-end: play the simplest scenario through `archgm game` commands from a script, and through the HTTP server with `httptest`, and compare the two saves (identical) and the SSE stream with the NDJSON one (identical messages for the same cadence) | `internal/cli`, `internal/httpapi` |
| Scenarios | `archgm validate` on every `scenarios/*/scenario.yaml`; `archgm replay --verify` on every `scenarios/*/playtest/solution.save.json` | CI |
| Generated files | `make generate` leaves the tree unchanged | CI |
| Agents | the LLM playtest of each scenario, at publication, by hand or by the GM; never in CI | `tools/playtest` |

Bugs are fixed test-first: the failing test reproduces the defect before
the fix.

### 17.2 Continuous integration

GitHub Actions, on every push and pull request:

1. `lint`: gofmt, `go vet`, `tools/detfloat`;
2. `test-amd64`: all tests, race detector on the non-simulation packages;
3. `test-arm64`: all tests including the golden replays, on an arm64
   machine;
4. `generated`: `make generate` then `git diff --exit-code`;
5. `scenarios`: validate every scenario, verify every reference solution.

**How arm64 runs.** On a native arm64 runner when the repository's plan
provides one (GitHub's hosted `ubuntu-24.04-arm`, or a self-hosted
machine). Otherwise, on the amd64 runner under QEMU user-mode emulation:
`GOARCH=arm64 go test -exec qemu-aarch64 ./...`. QEMU is sufficient for
this purpose because it executes the arm64 instructions the compiler
emitted, fused multiply-adds included, with their exact arm64 results:
an unrounded product fused on arm64 diverges under QEMU exactly as on
hardware. Native is faster; which one is used depends on the
repository's plan, decided at the first build.
`make test-arm64` does the same locally.

### 17.3 What "done" means for a change

Tests pass on both architectures; the analyzer is clean; generated files
are current; a model change regenerates the golden files in the same
commit and says so; the spec tree is updated in the same change when a
behaviour changes.

### 17.4 Performance budget

The measurement the roadmap asks for ("cost per tick, measured") is
`archgm bench`: it runs a scenario headless and reports nanoseconds per
tick, overall and per layer, and ticks per second. A Go benchmark runs the
same loop.

| Budget | Target | Why |
|---|---|---|
| Mean tick, v0.1 topology, amd64 CI runner | ≤ 2 µs (ceiling 10 µs) | x10,000 allows 100 µs per tick; the rest is headroom for later topologies |
| Idle run of a six-week scenario (3.6 M ticks) | ≤ 10 s | the validator runs several |
| Full validation of the simplest scenario | ≤ 60 s | the GM iterates on it |
| One `archgm game` command at the end of a 60-day game | ≤ 5 s | the test agent issues dozens; each replays |
| Live session at x10,000 | achieved ≥ 95% of target | the speed ladder must be honest |
| Memory, one-year game | ≤ 200 MB | 14 days of minute history per observable is small |

**Decisions tied to the measurement:**

- **Quiescent macro-step** (time-model §4.5): not built in v0.1. Built
  when a measured mean tick for a supported topology exceeds 10 µs, or a
  year-long validation exceeds 10 minutes.
- **State snapshots** (decoding a saved state instead of replaying): not
  built in v0.1 unless the per-command budget above is missed on the
  simplest scenario. The canonical encoding exists anyway for the state
  hash, so adding the decoder is contained.

The measured figures are recorded in the v0.1 release notes.

## 18. v0.1: the simplest scenario ever

The scenario that proves the foundation end to end: written by the GM
from the brief below, validated, playtested by the test agent, replayed
identically on both architectures. Its folder is
`scenarios/first-server/`.

### 18.1 The brief given to the GM

> Write the first arch_gm scenario. A small software business: ten
> paying customers, all small businesses in one time zone, using the
> service in office hours on weekdays. One server, one database, on a
> cloud provider. The player has a modest cash cushion and a healthy
> margin. Over about six weeks, two crashes of the server happen: one at
> night, which no customer notices, and one during business hours, which
> customers notice unless the player reacts. The player can restart a box
> and resize it. The player wins by surviving to the end with at least
> eight customers. The lesson: crashes happen; only those customers
> perceive count; a crash nobody fixes costs customers, and customers are
> the cash.

### 18.2 What the result must show

| Property | Checked by |
|---|---|
| validator passes: the night crash `expect: unnoticed`, the day crash `expect: felt` | `archgm validate` |
| the idle run (no player action) is **lost**: the day crash, never fixed, costs enough customers to fail the customer objective | validator report |
| a vigilant player **wins**: watching the server's metrics for a gap and restarting within minutes keeps the customer count | the playtest's reference solution |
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
Apdex threshold of 500 ms; a restart within three minutes moves
satisfaction from about 0.95 to 0.90 and costs no customer; the idle run
loses most customers by mid-February.

The validator will warn that the server never passes 50% utilisation
while `resize` is available; for this scenario the warning is expected
(resize is there so the player meets the action, not because the
scenario needs it).

## 19. Extension points: where each later version plugs in

v0.1 builds the smallest game, but its shapes are chosen so that every
later version of the roadmap adds entries and widens rules rather than
changing structure. This table is the check: for each version, where it
plugs in, and what v0.1 must therefore not do. A v0.1 design change that
breaks a row here is a scope event to raise with the owner.

| Version | Theme | Plugs into (v0.1) | v0.1 must not |
|---|---|---|---|
| v0.2 | UI | the HTTP API and the SSE stream (sections 14.3 and 14.6), the actions listing with `more_locked` (section 13.3), live sessions with speed and pause, frames with min/max/mean; E2E parity tests compare the UI's offered actions with the listing | put any rule in a client; let a transport bypass the session or the view; emit frames that carry only the last state |
| v0.3 | Customers in depth | new segment kinds (`contract`) and trait models (peak-end satisfaction, Bass acquisition, anniversary and invoice billing) chosen per segment (section 10.5); several journeys per segment (the journey is already a step list); signals as new notice kinds fed by delay lines in the minute layer; opportunities as an event kind plus a player decision action, unlocking entries by changing the availability state; marketing pushes as event kinds that modulate the segment's arrivals; background and conditional timings beside `at` and `window`, each on its own PRNG stream; more objectives; realistic cash timing as new ledger kinds and dated queue entries | hard-code one segment, one journey or one billing day outside the trait models; tie notices to monitoring; draw randomness from a shared stream |
| v0.4 | Sites and hardware | sites as a property of boxes (a new optional block and field: an addition, so no format version change); hardware components as registry entries with failure draws on their own streams, drawn at install, repair or environment change (a queue entry, so a tick costs one comparison); failures reuse box states (`down`) and the crash mechanics; repair actions with durations reuse the restart/resize completion mechanism; hardware paid at order as a ledger kind | assume every box is a cloud VM in the engine core (the "billed while crashed" rule belongs to the cloud rate card); make box states a closed set in the API |
| v0.5 | Data durability | database data size as new state on the `database` component; backup policies as registry entries attached to boxes, with their resource and money costs as ordinary flow load and ledger lines; restore as an action with a duration; data loss as a customer-model shock (a satisfaction-model input) | let satisfaction depend only on Apdex (keep the minute inputs a struct that can grow) |
| v0.6 | Observability and alerting | new sensors granting more observables at finer resolution, bought as catalogue entries with costs (section 13.2); alert rules as persistent run conditions (section 14.4) that drop live speed to x1; sensor health tied to where the sensor runs | expose any observable without a granting sensor; evaluate a run condition on hidden state |
| v0.7 | Scaling out | more boxes and links (the topology rule widens, the format does not change); load balancer as a component routing rates over links; per-instance queues; cache hit ratio and warmth as box state; connection pools as `max_queue`-like limits; USL contention on shared components; retries and wasted work as next-tick load in the flow layer | assume a two-step path in the flow code (it is written for k steps); key state by "the server" or "the database" instead of box id |
| v0.8 | Change management | deploys and config pushes as event kinds (fixed, windowed, background) with outcome draws on their streams; rollout policies as registry entries; maintenance windows as an action scheduling a queue entry; announced maintenance as a notice | assume actions take effect instantly and completely (actions already have durations and completions) |
| v0.9 | Hosting models | providers as rate cards (billing shapes: per second, monthly, upfront plus depreciation), lead times as delayed completions, commitments as ledger obligations; the usage meters already record seconds per size, priced at billing | bake one price formula into the ledger (charges are computed per meter line by the rate card) |
| v0.10 | Going global | segments with regions and UTC offsets (offset already per segment); latency per link as a new step term in `R_tot`; regions and zones as groups of boxes; partitions as link states | treat UTC offsets as global; assume links have no properties |
| v0.11 | SLI/SLO/SLA | SLIs computed from the minute integrals (already per minute, per segment); contract windows and credits as ledger kinds; error-budget burn as run conditions; mechanics enabled per scenario (availability) | measure availability from box uptime instead of what customers got |
| v0.12 | Third parties | external dependencies as boxes the player cannot resize, with their own availability events; timeouts, retries, circuit breakers as policies on steps | assume every box on a path is the player's |
| v0.13 | Security | attacks as event kinds adding hostile arrivals to the flow; counters as components and policies with costs | — |
| v1.0 | Campaign | a campaign file listing scenarios (a new document type, versioned like scenarios); the engine-computed debrief from the result plus the omniscient minute series; comparison with the playtest's reference save | keep the debrief's inputs anywhere but the engine |
| v1.x | Product evolution, open-ended play | features as events that add journeys or change step demands (journeys are data); open-ended scenarios as an optional `end`, with the span limit lifted once the macro-step exists; content pools as scenario blocks drawn from their own streams | make `end` structurally required beyond the format's validation rule |
| v1.x | Online | accounts above the HTTP API; observers as more stream subscribers in the player view; replay viewers from `replay --stream`; saves and scenarios stored as the same JSON documents in PostgreSQL; the online GM through the same validator and playtest | let the stream carry the omniscient view by default; put game logic in the HTTP layer |

### Format versions

No row above needs an incompatible change: each is new registry entries,
new trait models, new timings, new optional blocks or a widened topology
rule. The scenario format should therefore stay at version 1 through
v1.0; a version 2 would signal that one of these plug points was wrong.

## 20. Architectural decisions and their reasoning

The decisions above that shape everything else, with why. All were taken
in the owner's stead and stand until the owner's review.

- **Determinism by explicit rounding, not fixed point.** Go lets the
  compiler fuse a multiply and an add into one instruction, and the Go
  1.24 arm64 backend does so automatically while amd64 does not; `exp`
  and `log` in Go's `math` package also have per-architecture assembly.
  Either would make a game recorded on one machine replay differently on
  another. Wrapping every float product in an explicit conversion
  prevents fusion by the language's own rule, using only exact `math`
  functions and an in-repository `exp` removes the other source, and an
  analyzer makes both rules checkable. Fixed point everywhere would give
  the same guarantee at the cost of fixed-point queueing, Apdex and
  customer code. Money and counts are integers regardless.
- **One engine, one binary, every client through the same session and
  view.** The game master's validator, the test agent, the server and the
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
- **A stateless CLI over save files** for agents: no server lifecycle,
  the save file is the game, every command is a replay. Its cost is
  measured and bounded; a snapshot cache is the planned remedy.
- **Server-sent events for the stream,** since it flows one way; the
  messages are transport-neutral, so a WebSocket transport can be added.
- **Frames carry span aggregates** (minimum, maximum, mean, last), so
  nothing that happens between two frames is lost at high speed.
- **Visibility through observables and sensors:** paid monitoring later
  adds sensors; the view code never changes. Actions and run conditions
  can only depend on what the caller can see, so neither leaks hidden
  state.
- **Each event declares whether customers should feel it,** and the
  validator checks the declaration by comparing runs with and without it;
  exact comparison is meaningful because the engine is deterministic.
- **Measure before optimising:** no quiescent macro-step and no state
  snapshots in v0.1 unless the measured costs miss the budget.

## 21. Definition of done

v0.1 is done when all of the following hold.

**Engine and model**

1. A tick runs the layers in the order of section 6.3; an action
   submitted at tick n is applied at tick n and logged with that stamp.
2. The flow equations of section 7.2 reproduce, in unit tests, the
   research's M/M/1 knee (R/S = 2, 5, 10, 20, 100 at utilisation 0.5,
   0.8, 0.9, 0.95, 0.99) and the Erlang C table for c = 1, 4, 16 at 0.8
   and 0.9, within 0.1%.
3. Saturation, rejection, OOM and every box-state transition of section
   7.5 are covered by tests, including a restart issued during an
   auto-recovery wait.
4. The customer model of section 8 and the economy of section 9 are
   covered by tests, including: no satisfaction change in a minute without
   traffic; whole customers only; billing across 28-, 29-, 30- and 31-day
   months to the micro-unit; bankruptcy exactly below minus the overdraft.
5. The determinism analyzer runs in CI and reports nothing; no
   simulation package imports `math/rand`, reads the wall clock or
   iterates a map.

**Determinism**

6. The golden replays of section 15.3 pass on amd64 and on arm64 (native
   or under QEMU user-mode emulation), with identical daily checkpoints,
   results and streams.
7. The same idle run twice in one process ends on the same state hash;
   a save replayed with verification names the first diverging day when
   tampered with.

**Scenario contract and validator**

8. The JSON Schemas under `schema/` are generated from the Go types and
   CI fails when they are stale.
9. Every validator rule has an invalid fixture with its expected finding
   (path, line where applicable, code); an unknown kind, model, field or
   format version is rejected with the list of what the engine knows.
10. The validator classifies events as felt, unnoticed or ambiguous by
    ablation, as section 12.2 states.

**API**

11. Every operation of section 14.1 is available through the CLI and
    through HTTP; playing the simplest scenario by a script through the
    CLI and through HTTP produces identical saves, and the SSE stream
    carries the same messages as the NDJSON stream at the same cadence.
12. The player view shows exactly the observables of section 13.2;
    tests show that two states differing only in hidden fields give the
    same player view, the same actions listing, and the same outcome for
    every run condition.
13. `ARCHGM_PLAYER_ONLY=1` makes the CLI refuse the omniscient view, the
    validator and the game master's catalogue; the server refuses the
    omniscient view without `--allow-omniscient`.
14. A live session holds x1, x10, x100, x1000 and x10,000 (achieved at
    least 95% of target at x10,000 on the reference machine), pauses,
    and accepts actions while running.

**Agents and the first scenario**

15. The game master agent, from the brief of section 18.1, writes
    `scenarios/first-server/scenario.yaml` and `brief.md`; the validator
    passes, with the night crash unnoticed, the day crash felt, and the
    idle run lost.
16. The test agent, launched by `tools/playtest first-server` in its
    sandbox, plays blind through the CLI, wins, and leaves
    `playtest/report.md` (verdict viable) and
    `playtest/solution.save.json`, which replays with verification on
    both architectures in CI.
17. The game master's catalogue and the player reference are generated
    from the registries, and CI fails when they are stale; every registry
    entry has its documentation.

**Performance**

18. `archgm bench` reports the cost per tick, per layer; the measured
    figures meet section 17.4's budget or the corresponding remedy is
    built; the figures are recorded in the release notes.

## 22. Deferred items and open questions

**Deferred by design** (each has its version in section 19): realistic
cash timing (signup and anniversary billing, the cloud bill a few days
into the month, payroll at month end) to v0.3; the full customer model,
signals and opportunities to v0.3; player alert rules and the drop to x1
on an alert to the UI and monitoring versions; a quiescent macro-step and
state snapshots until measured necessary; an OpenCode version of the
agents; a separate game-only distribution of scenarios.

**Open questions, none blocking the v0.1 build:**

- **Who comes first among the personas, and in what context.** The
  proposal makes the Learner primary, on a laptop, alone or in class; the
  owner has not confirmed it. Needed before the v0.2 UI is designed.
- **How arm64 runs in CI.** A native hosted arm64 runner if the
  repository's plan provides one, otherwise QEMU user-mode emulation,
  which is correct for this purpose and slower. Decided at the first
  build.
- **Whether a player may pause** in the UI (the engine supports it).
  Needed for v0.2.
- **What an active alert does after the game dropped to x1** (block
  speeding up, drop again when it re-fires, or stay quiet until cleared).
  Needed for v0.2 and v0.6.
- **Whether the customer defaults are right.** Fall time 1 hour, rise
  time 72 hours of active use, threshold 0.7, 3% base monthly churn and
  10% a day at zero satisfaction are first guesses, to be calibrated
  after the first playtests.
- **Whether one-off watches on free metrics stay free** once v0.6 makes
  alerting something the player buys.
- **How scenarios are kept from students who have the files**, once they
  are handed out: a game-only distribution, sealed event blocks, or the
  website only. At the latest for v1.0.
- **Known limit accepted:** the test agent's blindness rests on its
  sandbox, its settings and the CLI; the save in its sandbox embeds the
  scenario, so a determined agent could read the events.
