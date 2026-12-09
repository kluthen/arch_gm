# Flow model (v0.1)

Status: draft v3 (2026-12-09, v0.3: several call classes at a box, §6,
spec D202); v2 (2026-12-08). Feeds the v0.1 master spec §7 and the v0.3
master spec §6; the master specs are authoritative.

Requests are modelled as rates through boxes, per tick, never as
individual requests (D10). The model is the research recommendation
(simulation-models §8): a fixed-step fluid model, analytical queueing
below saturation, backlog accumulation above it. v0.1 runs it on one
path, customer segment → server → database, but the equations are
written for a journey of any length so later versions add boxes without
changing them.

Notation: one tick is 1 s, so a rate in requests per second is also
"requests this tick". All quantities are `float64` under the arithmetic
rules of [engine.md](engine.md) §5.

## 1. Inputs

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

## 2. Per tick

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
`X = 0` and `err = 1`, and the exponentials are not evaluated (D49).

**Erlang C wait** (M/M/c, mean wait in queue), for `c` servers, offered
load `a < c` erlangs and service time `D`, computed with the Erlang B
recursion so no factorial is formed:

```
B = 1
for j = 1 … c:  B = a·B / (j + a·B)
C = c·B / (c − a·(1 − B))                           probability of waiting
W = C · D / (c − a)
```

### What the equations teach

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

### Documented approximations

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

## 3. Memory exhaustion (OOM)

If `mem_b > RAM_b` at the end of a tick's flow, the box is killed by the
out-of-memory killer: from the next tick it is `restarting` for its
`boot_time`, its backlog is dropped, and it comes back up empty (D11).
This is invisible to the player except through what it causes (a gap in
the box's metrics, customers' reaction). It gives memory, and so the
RAM of a size, a consequence in v0.1, and it is the first cascade the game
shows: a slow database raises the server's in-flight requests until the
server runs out of memory.

## 4. Outputs

Per tick, for the minute integrals ([engine.md](engine.md) §2):

| Integral over the minute | Used by |
|---|---|
| `E = Σ λ_1` (offered requests) | customer model (exposure) |
| `XE = Σ λ_1 · X` | customer model (minute Apdex `XE / E`) |
| `ErrE = Σ λ_1 · err` | the omniscient view's minute error rate `ErrE / E`; later SLIs (v0.6, v0.11) |
| `Asum = Σ A(t)` | customer model (active time) |
| per box, over the ticks it was up: count, `Σ busy_b`, `Σ mem_b / RAM_b` | sensor `host_metrics_basic` |

Omniscient observables, per tick: `λ_1`, `p_admit`, `R_tot`, `X`, `err`,
and per box its state, `Q_b`, `ρ`, `busy_b`, `L_b`, `mem_b`
([visibility-and-availability.md](visibility-and-availability.md)).

## 5. Box states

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

## 6. v0.3: the traffic mix — several call classes at one box (D202)

In v0.3 several segments, each with several journeys, send calls to the
same server and database. A **call class** `c` is one step of one
journey of one segment: at its box it brings `λ_c` calls per second,
each needing `D_c` seconds of CPU. The box is **one FIFO queue** shared
by its classes; the v0.1 equations run once per box, on the classes'
totals, with the mean service time:

```
Λ_b = Σ_c λ_c                                calls arriving at b
D̄_b = Σ_c λ_c · D_c / Λ_b                     mean CPU per call      (Λ_b > 0)
D̄_b = (Σ_c D_c) / n_b                         unweighted mean        (Λ_b = 0, n_b classes)
μ   = c_b / D̄_b
Q', rej, e_b, ρ, a, busy_b as §2 with λ = Λ_b and D = D̄_b
W_b = Q' / μ + ErlangCWait(c_b, a, D̄_b)       queueing wait, the same for every class
R_c = W_b + D_c                               a class's time at b
λadm_c = λ_c · (1 − e_b)                      rejections share the box's rate
```

Boxes are computed in path order (the server, then the database: the
v0.3 topology guarantees it), so a database class's arrivals are its
journey's admitted server calls times its `calls`. Per journey, `p_admit`,
`R_tot`, `X` and `err` follow §2 with its own classes' `R_c` and `e_b`;
memory is `L_b = Σ_c λadm_c · hold_c`.

- **Bit for bit with v0.1.** When a box carries a single class (every
  v0.1 scenario), `D̄_b` is that class's `D_c` itself, not computed by
  division, and every expression reduces to §2's: v0.1's golden replays
  keep their checkpoints (D201).
- **What it teaches.** A heavy export shares the queue with cheap page
  views: when month-end exports pile up, the page views wait behind
  them. A journey that is a small share of the requests can be most of
  the load (the traffic mix).
- **Documented approximations.** One FIFO queue (no priorities); the
  backlog is counted in calls and served at the current mix's mean;
  response times stay exponential for Apdex (§2).
- **Prospects** of a marketing push add their trial visits' calls to
  the segment's classes ([opportunities-and-events.md](opportunities-and-events.md)
  §3).
