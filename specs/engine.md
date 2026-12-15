# Engine: clock, layers, determinism

Status: draft v6 (2026-12-09, `Exp` checked on go1.27.5: D170); v5 (2026-12-08, `Exp`'s wording: D77; one platform: D74;
earlier, second review settled: D55, D61, D62). Feeds the
master spec §6; the master spec is authoritative.

The engine is a deterministic Go library. Given a scenario and an action
log, it produces exactly one game, bit for bit, on the one supported
platform (x86-64 Linux, §5). This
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
| Day | ticks ending on 00:00 UTC | the state checkpoint, taken once the whole tick has run (§3; D98) |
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
4. **Day** layer, if `t` ends a UTC day: it marks the tick whose end
   records the day's checkpoint, `(t + 1, the state hash)`, taken once
   every step of the tick has run, the alerts included (§6; D98).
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

## 5. Arithmetic rules (determinism on one platform) — D74

**The engine is built and supported for one platform: Linux on x86-64
(`linux/amd64`), at Go's baseline instruction level, `GOAMD64=v1`**
(D74, concept notes C41). The game will be hosted on a server that does
not change processor type, replays are read from that server, and local
builds are for development, on x86-64 machines. Determinism is promised
for one engine version on that platform, on any x86-64 processor; a
save is not promised to replay identically on another processor type
(arm64, for instance), and no test runs there.

The rules apply to every package under `internal/` that computes game
state (the **simulation packages**) and to every package that computes
what a client is shown from it, the view, the availability listing, the
session and the stream (the **presentation packages**), whose output
must come out the same, in the same order, on every run. Both sets are
listed in [repository-and-build.md](repository-and-build.md) §1.

1. **The build targets `GOAMD64=v1`.** Go's specification lets the
   compiler fuse `x*y + z` into one fused multiply-add, which rounds once
   instead of twice; on x86-64 the compiler emits one only from
   `GOAMD64=v3`. At `v1` it never does, so every float expression is
   computed as written, with no rule on how code is written. A build at
   another level, or for another target, is refused twice
   ([repository-and-build.md](repository-and-build.md) §5).
2. **`Exp` comes from `internal/detmath`, never `math.Exp`.** On x86-64,
   `math.Exp` picks its code when the program starts: with the AVX and
   FMA extensions it uses fused multiply-adds, without them it does not
   (Go's source, checked on go1.27.4 and the pinned go1.27.5, D170), so two x86-64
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
constraint. Rules 2 and 4 by a test in `internal/detmath` that reads the
sources of both package sets with the standard library's parser and
fails when one of them imports `math/rand`, `math/rand/v2` or `unsafe`
or calls `math.Exp`, or when a simulation package starts a goroutine or
calls `time.Now`, `time.Since` or `time.Until`. Map iteration is left to
review and to the tests: Go randomises the order of a map's iteration,
so a result that depends on it fails the test that runs the same game
twice in one process and compares the state hash. The golden replays
([quality.md](quality.md)), at every push, are the end-to-end check.

Fixed-point arithmetic for all state was considered and rejected for
v0.1: Erlang C, the Apdex exponentials and the customer model would each
need fixed-point implementations, and on one platform with the rules
above floats are deterministic already.

## 6. State hash and checkpoints

- The whole simulation state has a **canonical binary encoding**: fields
  in a fixed order, integers little-endian, floats by their IEEE bits.
  Its SHA-256 is the **state hash**. The state includes the player's
  alert rules and their alerts (D43); it does not include the speed,
  which is not game state.
- At the end of every tick that ends a UTC day, once the whole tick has
  run, the engine records a **checkpoint** `(tick, state hash)`, the
  tick being the one the game is then at (D98). Saves carry them; replay compares them and names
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
