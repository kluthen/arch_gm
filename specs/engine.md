# Engine: clock, layers, determinism

Status: draft v3 (2026-12-08, second review settled: D55, D61, D62). Feeds the
master spec §6; the master spec is authoritative.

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
7. **Alerts**, if the game is still running: the player's alert rules
   are evaluated ([api.md](api.md) §3) at a tick that ends a minute, a
   tick with a cash batch, and the tick a rule was created. A rule that
   fires stops `step` after this tick when its caller asked for that: the
   live driver always does, the author path only when told to
   ([api.md](api.md) §1, §8; D62).

**Action stamping.** A player action submitted while the game is at tick
`n` applies in the Queue phase of tick `n`: it is stamped `n`. The action
log stores that stamp. Replaying the log at the same stamps reproduces
the game (D9). In a live game the clock does not wait for the player:
an action is applied between two batches of ticks, at the tick the game
has reached when it arrives, and stamped with it ([api.md](api.md) §2).
Alert actions (setting or deleting a rule, acknowledging an alert) are
player actions and are stamped the same way (D41, D43).

**An accepted action always applies** (D55). An action is checked when
it is submitted, against the state at tick `n` and the actions already
accepted for tick `n`: at most one action per box, and one alert action
per rule, may be stamped with a given tick, and the 32-rule limit
([api.md](api.md) §3) counts the rules already set for that tick. A
second action on the same box or rule is rejected (`already_pending`)
and not logged. So an action accepted at submission cannot fail when its
queue phase applies it; `act` answers "accepted, stamped tick `n`", and
the action's notice follows when it applies.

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
fused multiply-add, which rounds once instead of twice. The arm64
backend does this automatically (`FADDD (FMULD x y)` becomes `FMADDD`;
observed with Go 1.24, to be checked again on the pinned toolchain,
[architecture.md](architecture.md) §5); amd64 does not. `math.Exp` and
`math.Log` also have per-architecture assembly on amd64 and arm64. And
converting a float that is out of an integer type's range (or NaN) to
that type gives different results on amd64 and arm64. Each would make a
replay recorded on one machine diverge on the other (D7).

The rules apply to every package under `internal/` that computes game
state (the **simulation packages**) and to every package that computes
what a client is shown from it, the view, the availability listing, the
session and the stream (the **presentation packages**): a CPU percentage
is exactly the kind of product the arm64 compiler fuses (D51). Both sets
are listed in [architecture.md](architecture.md) §1.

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
5. **No hidden nondeterminism:** no iteration over maps (sorted slices
   instead), no `math/rand`, no `unsafe`; in the simulation packages,
   also no goroutines inside a tick and no wall-clock reads. The live
   driver, which paces the clock, is outside both sets.
6. **NaN and infinity are bugs.** Each layer checks its outputs; a NaN or
   an infinity aborts the run with the tick, the layer and the quantity
   (fail loud).
7. **Floats become integers only through `detmath`:** a conversion
   (`detmath.RoundHalfUp`, `detmath.Trunc64`) that checks the value is
   finite and in range first, and aborts like rule 6 if it is not. A
   plain `int64(x)` on a float is forbidden.

A static analyzer, `tools/detfloat` (a `go/analysis` pass run through
`go vet -vettool`), enforces rules 1, 2, 5 and 7 on the simulation and
presentation packages, and CI fails on any finding. The golden replays
on amd64 and arm64 ([quality.md](quality.md)) are the end-to-end check.

Fixed-point arithmetic for all state was considered and rejected for
v0.1: Erlang C, the Apdex exponentials and the customer model would each
need fixed-point implementations, and the rules above give the same
guarantee at a fraction of the code (D7).

## 6. State hash and checkpoints

- The whole simulation state has a **canonical binary encoding**: fields
  in a fixed order, integers little-endian, floats by their IEEE bits.
  Its SHA-256 is the **state hash**. The state includes the player's
  alert rules and their alerts (D43); it does not include the speed,
  which is not game state.
- At every Day layer the engine records a **checkpoint**
  `(tick, state hash)`. Saves carry them; replay compares them and names
  the first diverging day ([saves-and-replay.md](saves-and-replay.md)).
- The encoding also decodes: a **snapshot** of the state at a daily
  checkpoint, checked against that checkpoint's hash, lets a save load
  without replaying the whole game ([saves-and-replay.md](saves-and-replay.md)
  §4; D61).

## 7. Speed and pacing

- **Speed is ticks per real second and nothing else** (D42). The ladder
  is x1, x10, x100, x1000, x10,000, and **run until** (`max` with a
  bound: as fast as the machine allows until an alert fires, a chosen
  instant, or the end of the month). Speed never changes the step, and
  the engine never reads the wall clock inside a tick.
- **x1 is the minimum. There is no pause** (concept notes C31): the only
  way to stop the clock is to leave the game, which stops it until the
  player joins again. The engine keeps an internal stopped state for
  that, and for headless runs between two calls; no client may set a
  speed of 0.
- **An alert drops the speed to x1** (concept notes C32): the batch of
  ticks stops at the tick it fired. While any alert is firing and
  unacknowledged, the speed stays at x1 (D43).
- Pacing lives outside the engine, in the live driver
  ([api.md](api.md) §2): it runs ticks in batches of at most 10 ms of
  real time and sleeps to hold the target speed, and reports the target
  and the achieved speed. A machine too slow for the target never catches
  up later: the game runs slower, and the achieved speed shows it (D62).
  Speed is not game state: a given action log produces the same game at
  any speed.
- Headless runs (the author path, the validator, replay, bench) run at
  full speed, without pacing.
