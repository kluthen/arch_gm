# Tuning notes: capacity

How much load the boxes carry and how fast they answer. One of the
tuning notes: `tuning.md` is their index, and says where the figures
and formulas come from.

## Capacity

How many customers a size serves before it saturates, from the journey's
CPU demand and the activity table.

A box serves `vcpu / (cpu_ms / 1000)` calls per second. A request makes
`calls` calls to each step's box (1 by default). At the busiest hour, the
segment sends `customers × requests_per_customer_per_second × peak
activity` requests per second, where the peak activity is the largest
value of the `weekly_table`. So a box saturates at about:

```
customers at saturation = vcpu × 1000 / (cpu_ms × calls × requests_per_customer_per_second × peak activity)
utilisation at the peak = customers × requests_per_customer_per_second × peak activity × cpu_ms × calls / (vcpu × 1000)
```

The template: 0.5 requests per second per customer, peak activity 1.

| Box, size | CPU per request | Saturates near | Utilisation with 10 customers |
|---|---|---|---|
| app, `vm-1` (1 vCPU) | 40 ms × 1 call | 50 customers | 20% |
| app, `vm-2` (2 vCPUs) | 40 ms × 1 call | 100 customers | 10% |
| db, `db-1` (1 vCPU) | 4 ms × 3 calls | 166 customers | 6% |

What happens on the way there:

- **The knee.** On one vCPU the response time is about
  `cpu_ms / (1 − utilisation)`: twice the CPU time at 50%, five times at
  80%, ten times at 90%. More vCPUs flatten the curve at the same
  utilisation. Saturation shows in response times (and so in Apdex)
  well before it shows as rejected requests.
- **Past saturation** the backlog grows by the excess each second, up to
  `max_queue`, then requests are rejected.
- **Memory.** A box uses `base_mem_mb + in flight × mem_per_inflight_mb`
  MB; requests in flight grow with the backlog, and on the server also
  with a slow database. Above its size's RAM the box runs out of memory
  (OOM) and restarts for its `boot_time`. With the components' defaults
  a full backlog stays under 2 GB; a scenario about OOM raises
  `mem_per_inflight_mb` or `max_queue` (master spec section 7.3).
- **Growth.** Acquisition slows as satisfaction drops, so a segment that
  outgrows its server levels off with mediocre service rather than
  breaking it. Six weeks at 4 sign-ups a month takes 10 customers to
  about 14: growth alone does not saturate the template's server.
- **The validator warns** when `resize` is available and the server
  never passes 50% utilisation in the idle run (`resize_pointless`).
  Either the scenario teaches capacity and the load must rise, or resize
  is there only so the player meets the action, and the warning is
  expected: say which in `gm_notes`.

Check on the author path: `app.utilisation`, `app.response`,
`app.backlog`, `app.mem_mb` in the omniscient view, `app.cpu` and
`app.mem` in the player view.

## The Apdex threshold

Set `apdex_t` at least five times the healthy response time, or a
healthy service already loses score.

The healthy response time is about the CPU time of a request at low
load, each step's `cpu_ms × calls` added up, plus a little queueing:
40 + 3 × 4 = 52 ms in the template, which the validator measures at
about 66 ms. Five times that is about 330 ms; the template's 500 ms
leaves margin. A request is satisfied within `apdex_t`, tolerated
within four times it, frustrated after; `timeout` must be at least four
times `apdex_t`.

The validation report gives the healthy run's mean response time, its
lowest active Apdex and its settle level. It warns when `apdex_t` is
under five times the mean response time
(`apdex_t_below_five_response_times`), when an active minute of the
healthy run falls under `adequacy` (`healthy_apdex_below_adequacy`), and
when the healthy run settles under the churn threshold
(`healthy_settles_below_churn_threshold`): customers would suffer with no
incident at all. Treat each of these as a mistake unless the brief asks
for a service that is slow from the start.

## Segments and time zones

v0.3 accepts 1 to 8 segments on one server and one database: a line
from every segment to the server, one from the server to the database.
Each segment has its own `utc_offset` and activity table, so the server
is busy at different UTC hours for each. The example's bakeries (UTC+1)
work 07:00 to 17:00 UTC, its firms (UTC−8) 16:00 to 02:00 UTC: a crash
at 22:00 UTC is the firms' afternoon and the bakeries' night. One event
is then felt by one segment and unnoticed by the other; the validator
judges felt or unnoticed on every segment together.

- Capacity adds the segments active in the same hour: work out the
  busiest UTC hour, not each segment's own peak.
- A segment may start `active: false`: it exists in the file, generates
  nothing and is out of the player's view until an offer's
  `activate_segment` brings it in. The validator warns when no accept
  run activates it (`segment_never_active`).

## A heavy journey

A segment whose model is `journey_mix` uses the service through several
journeys, each with its own rate, CPU, Apdex threshold, timeout and
weight. Every journey meets the others in the same boxes: work out the
load per journey (`requests_per_customer_per_second × cpu_ms × calls`)
and add them. In the example, per active bakery, browsing costs
0.4 × 20 = 8 ms of server CPU a second and the export 0.005 × 400 =
2 ms: the export is a fifth of the server's load from one request in
eighty, and a backlog of exports makes the cheap requests wait behind
them. The weight says how much each journey matters to the customer
(the example's export: 3), whatever its share of requests: a slow
export with a fast browse is still a bad minute. The validation report
gives each journey's figures per segment.

**Memory and I/O of a heavy journey (v0.5).** A step gives its own
costs: `mem_mb` (held while in flight; absent, the box's
`mem_per_inflight_mb`) and, at a database or NAS, `io_ops` with
`io_kb` (each operation's size, 16 KB by default). `example-v05.yaml`'s
export is worked here.

- **Memory** at a box = `base_mem_mb + Σ in flight × mem_mb`, the calls
  in flight by Little's law, `λ × response time`. The export: 10
  bakeries × 0.004 request/s = 0.04 request/s, each held about 1 s at
  200 MB: 8 MB of the server's 2,048; a burst of exports at 3 request/s
  holds 600 MB, and a heavy journey alone can run a box out of memory
  (the box restarts). Size `mem_mb` so that a rare burst is the incident.
- **I/O** per call = `io_ops × max(1 / iops, io_kb / (1024 × mb_s))`
  seconds, whichever limit binds; the box serves the inverse of that,
  calls a second. On `db-1` (6,000 iops, 250 MB/s): a browse's 4
  operations of 16 KB take 4 × 0.17 ms = 0.67 ms, 1,500 calls a second;
  the export's 200 operations of 1,024 KB take 200 × 4 ms = 0.8 s, 1.25
  calls a second. Two exports at once keep the disk busy while the
  processor looks idle: the lesson of "I/O saturated".
- **A heavy journey is a heavy hitter:** the validator names a journey
  under 1% of a box's calls and above half of one of its resources. It
  is meant when it teaches that; say so in `brief.md` or lower it.
- **Call trees:** give a step an `id` when its box appears twice, and
  `from` to say who calls it; a step with neither is called by the one
  before. A box the whole service needs (a gateway, an auth database) is
  best put in every tree; a journey a customer must pass first is
  `requires`, a gate: the gate's failure blocks the journeys behind it
  without touching their boxes. A `workload` (a nightly batch, a third
  party's webhooks, health checks) loads boxes with no customer.
