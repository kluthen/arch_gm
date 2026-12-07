# Engine: clock, layers, determinism

Status: draft v1

The engine is a deterministic Go library. Given a scenario and an action
log, it produces exactly one game, bit for bit, on amd64 and arm64. This
document fixes the clock, the order of work inside a tick, the
randomness, and the arithmetic rules that make that true. The models that
run inside the layers are in [flow-model.md](flow-model.md),
[customer-model.md](customer-model.md) and [economy.md](economy.md).

## 1. Clock

- **One tick is one game second.** The clock is an `int64` tick count `n`
  since the scenario's `start` instant (D9).
- **"The game is at tick n"** means ticks `0 … n−1` have been processed;
  the current game time is `start + n` seconds. Tick `t` covers the game
  interval `[start + t, start + t + 1)`.
- **The calendar is real:** Gregorian, UTC, no leap seconds, derived from
  the tick count with integer arithmetic (Go's `time` in UTC). Customer
  segments carry a fixed UTC offset in whole minutes; there is no
  daylight saving.
- **The scenario's `end` instant** is exclusive: the last tick processed
  is `end − start − 1`, then the end-of-game evaluation runs
  ([§3](#3-tick-processing-order)). v0.1 limits a scenario to 366 days
  (31,622,400 ticks) (D33).

## 2. Layers and cadences

Every layer runs inside the tick; none depends on speed (D9).

| Layer | Runs | Content |
|---|---|---|
| Queue | every tick, first | scheduled entries due at this tick: billing, internal completions (a restart finishing), scenario events, player actions |
| Flow | every tick | [flow-model.md](flow-model.md): rates, backlog, latency, errors, Apdex, memory; adds to the minute integrals |
| Minute | ticks where `(t + 1) mod 60 = 0` | customer model on the minute's integrals; sensor samples published; minute notices |
| Day | ticks ending on 00:00 UTC | state checkpoint hash |
| Month | the Queue entry at the first tick of each calendar month (00:00 UTC on the 1st) | billing ([economy.md](economy.md)) |

**Slow layers read integrals, not samples.** The flow layer accumulates,
over each minute, the offered requests, the request-weighted Apdex, the
activity sum, and per box the sums used for sensor samples. A 20-second
outage between two minute boundaries is therefore seen in full by the
customer layer and by the sensors.

Rates written per month or per day in a scenario are converted once, at
load, into per-minute or per-tick constants. A month is 30 days for rate
conversion only; billing uses calendar months.

## 3. Tick processing order

For tick `t` (D9):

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
   ([catalogue.md](catalogue.md) §6, objectives) and status `ended`.
7. **Run conditions** ([api.md](api.md) §4) are evaluated; the engine
   stops a run after this tick if one holds.

**Action stamping.** A player action submitted while the game is at tick
`n` applies in the Queue phase of tick `n`: it is stamped `n`. The action
log stores that stamp. Replaying the log at the same stamps reproduces
the game (D9).

## 4. Randomness

- **Generator:** xoshiro256\*\* implemented in the repository, never
  `math/rand` (D8). Bounded integers use Lemire's multiply-and-reject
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

## 5. Arithmetic rules (determinism across architectures)

Go's specification lets the compiler fuse `x*y + z` into one
fused multiply-add, which rounds once instead of twice. The Go 1.24 arm64
backend does this automatically (`FADDD (FMULD x y)` becomes `FMADDD`);
amd64 does not. `math.Exp` and `math.Log` also have per-architecture
assembly on amd64 and arm64. Either would make a replay recorded on one
machine diverge on the other (D7).

The rules, for every package under `internal/` that computes game state
(the **simulation packages**, listed in [architecture.md](architecture.md)):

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
([quality.md](quality.md)) are the end-to-end check.

Fixed-point arithmetic for all state was considered and rejected for
v0.1: Erlang C, the Apdex exponentials and the customer model would each
need fixed-point implementations, and the rules above give the same
guarantee at a fraction of the code (D7).

## 6. State hash and checkpoints

- The whole simulation state has a **canonical binary encoding**: fields
  in a fixed order, integers little-endian, floats by their IEEE bits.
  Its SHA-256 is the **state hash**.
- At every Day layer the engine records a **checkpoint**
  `(tick, state hash)`. Saves carry them; replay compares them and names
  the first diverging day ([saves-and-replay.md](saves-and-replay.md)).
- Decoding a state back from its encoding (restoring a snapshot) is not
  required in v0.1 unless the measurement in [quality.md](quality.md) §4
  says replay is too slow (D33).

## 7. Speed and pacing

- **Speed is ticks per real second and nothing else** (D35). The ladder
  is x1, x10, x100, x1000, x10,000, and `max` (as fast as the machine
  allows). Speed never changes the step, and the engine never reads the
  wall clock inside a tick.
- Pacing lives outside the engine, in the live session
  ([api.md](api.md) §5): it runs ticks in batches and sleeps to hold the
  target speed, and reports target and achieved speed.
- A headless run (CLI, validator, replay) runs at `max`.
- **A live session can be paused** (speed 0): it starts paused, and
  pauses itself when the game ends. Whether the v0.2 UI offers pause to a
  player is open (O3); the engine supports it either way, since a
  headless client is paused between commands anyway.
- **No speed drop on alerts in v0.1.** Player-defined alerts and the
  drop to x1 come with the UI (v0.2) and monitoring (v0.6); the alert
  lifecycle after the drop is open (O4). v0.1 provides the stop
  conditions those rules will use ([api.md](api.md) §4).
