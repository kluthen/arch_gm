# v0.5: more boxes — any map of boxes and lines, journeys as call trees

Status: **settled v9** (2026-12-15: the caps as measured, §3, §12,
D546; v8 2026-12-14; v7 brought §4.4, §9.1, §9.5, §15
and §17.2 in line with the durability part's D452, D453, D456 and
D459; v8 aligns the lanes' colours with ux-writer's design, D473;
consolidated into the [v0.5 master spec](versions/v0.5/master-spec.md),
approved). Every rule below is the owner's
ruling or a call logged for the owner's review: D415–D417 (the part
itself), D418 (terms), D419–D422 (the owner's rulings and direction),
D423–D429 (the owner's rulings on O56, O58–O63), D430–D432 (calls
from the independent review of draft v4, for the owner's review;
D432's backup duration superseded by D453).
Object storage and the off-site rulings: D433–D437 (O65 closed).
O64 closed (D676: v0.6 gives a lane no figure). Feeds the v0.5
master spec once the durability part is drafted. How the document got
here is in the decisions, not in this text.

Read against the code: `internal/flow/flow.go` (`Run`, `eachClass`,
`checkInput`), `internal/sim/segments.go` (`layoutFlow`,
`buildJourneys`, `buildMeterOrder`, `minuteInputs`), `internal/sim/push.go`
(`layoutPushes`, `addPushMinute`), `internal/sim/reach.go`
(`buildReach`, `updateReach`), `internal/sim/state.go`,
`internal/scenario/semantics.go` (`topology()`),
`internal/content/request_response.go` (`journeyParams`),
`internal/registry/params.go`.

## 1. What it is

"More boxes" is v0.5's first part, built before the durability part,
whose backups to "another box" need it (D415). It lifts the topology
limit every version since v0.1 has kept (one server and one database:
`topology()`, atoms `rule_supported_topology`,
`rule_topology_several_segments`). At v0.5 one box **is** one part of
the service; an **API gateway** is a `server` box that passes requests
on. Load balancers and instances stay v0.9's; modules, placement and
splitting stay v0.8's.

## 2. The owner's worked example

```
customers ──▶ api-gateway-1 ──▶ service-a-1 ──┐
                   │      ├───▶ service-b-1 ──┼──▶ db-main-1
                   │      └───▶ service-c-1 ──┘
                   └──────────▶ db-auth-1 ◀── service-a-1 (the auth service)
```

With the gateway down, every journey fails and A, B, C and both
databases stay up, idle and healthy-looking: a **single point of
failure** at the entry. The first scenario candidate for this part.

## 3. The map

- **Nodes outside the service:** customer segments (as today) and
  **third parties** (`architecture.third_parties`, `{id, label}`), each
  with lines to the boxes their traffic enters by (D428).
- **Boxes** keep `id`, `label`, `kind`; naming such as `api-gateway-1`
  is the game master's guidance, never a rule (D416).
- **A line is a connection,** usable by calls in either direction; a
  call from A to B and one from B back to A need one line between them
  (D423).
- **A segment may have lines to several boxes;** each journey's first
  step is a box its segment has a line to (D423).
- **Where a call tree starts** (D423, D432, D436): a customer journey
  starts at a `server` or at an `object_storage` box (static files);
  a third party's traffic at a `server`; an internal workload at any
  box. **A database and object storage make no calls**; a box never
  calls itself directly.
- **Boxes and lines nothing uses are allowed,** with a validator
  warning unless a workload or the durability part gives them a role
  (D423).
- **Caps are performance limits, not design limits** (D421): set from
  `make bench` against §12's budget: 64 boxes, 16 segments, 6 journeys
  per segment, 12 steps per call tree, 32 workloads, 16 third parties
  (D546; D423's targets were 12 journeys and 16 steps, which the cap
  scenario's measurement brought down, §12).

## 4. Journeys as call trees

### 4.1 How a call tree is written (D423)

`steps` stays a flat list; each step may carry:

- `id`: its name in its tree, **defaulting to its box id**; ids are
  unique in a tree, so a box that appears twice needs an explicit `id`
  on one of its steps;
- `from`: the `id` of an **earlier** step that makes this call;
  **absent, the step is called by the step just before it**, today's
  meaning, so every existing file reads as before (an addition under
  format 1).

Children of one step are called in the order listed. A tree is finite
by construction (every step listed once, calls only from earlier
steps); the steps cap is its depth cap.

```yaml
steps:
  - {box: api-gateway-1, cpu_ms: 2}
  - {box: db-auth-1, cpu_ms: 1, io_ops: 2}            # called by the gateway
  - {box: service-b-1, cpu_ms: 20, from: api-gateway-1}
  - {box: db-main-1, cpu_ms: 3, calls: 2, io_ops: 4}  # called by service B
```

The same form serves workloads (§8). A step's per-call costs are §9.2.

### 4.2 The rules (D423)

- **Children are called one after the other.** Parallel fan-out is not
  in v0.5.
- **A box may appear more than once in a tree,** each appearance its
  own call class at that box, sharing its queues.
- **Each call follows a line** between its caller's box and its own.
- **A later sibling is not called once an earlier sibling's subtree
  reaches a box that does not serve, or a call that cannot reach its
  box** (§4.5); decided from the boxes' states and reach at the
  tick's start. Rejections by a full queue do not stop later siblings
  (a documented approximation, as "earlier steps' work is not
  refunded").

### 4.3 The flow

For a tree's steps `n = 1 … k` in file order, `p(n)` the step that
calls `n`, and `a_n` the **admitted share of call class n** at its box
(D432: rejection is per class):

```
a_n      = 0  if n's box does not serve, n's call cannot reach it (§4.5),
              or n writes to a full disk (§9.4);
           else (1 − e^cpu_b(n)) · (1 − e^io_b(n))   (the I/O factor only for an I/O class, §9.3)
down(n)  = a_n is 0 by the first three causes, or down(c) for some child c
reach(n) = 1, unless an earlier child of p(n) has down → 0
λ_1      = the tree's arrivals (§7.2 for a gated journey, §8 for a workload)
λ_n      = λadm_p(n) · calls_n   if reach(n), else 0      (back edges: §5.1)
λadm_n   = λ_n · a_n
R_n      = W^cpu_b(n) + D_n  (+ W^io_b(n) + D^io_n for an I/O class)
hold_n   = R_n;  then for each reached child c, in list order:
           hold_n = hold_n + calls_c · hold_c
R_tot    = hold_1
p_admit  = Π_n a_n
```

Apdex and the error rate are as today. **Bit for bit:** a chain has
no siblings, so `reach` is 1; a box with one class keeps v0.1's
single-class reduction; `a_n` without I/O is `1 − e_b` as today, and
a box with every class admitted alike gives today's product; `hold`
keeps today's expression and order. Every v0.1–v0.4 scenario computes
as before.

### 4.4 The boxes' order and the class index (D430, D432)

- **Order** (`meterOrder`, which `layoutFlow` uses to index the flow's
  boxes): callers before callees, the calls graph's topological order;
  ties, and the choice inside a cycle (§5.1), by first reach — the
  segments' journeys (segment, journey, step order), then the
  workloads in file order (internal and third-party alike) — then any
  other box in scenario order, as today. On every v0.1–v0.4 map: the
  server, then the database.
- **Per-box class index.** Today `eachClass` scans every class of
  every journey for each box, four times a tick; at the caps that is
  about a million visits a tick. `layoutFlow` builds, once per layout,
  each box's list of its classes **in today's journey-then-step
  order**, so every sum over a box's classes runs in the same order as
  today (bit for bit), and the tick visits each class a fixed number
  of times. `layoutPushes`' class copies for running marketing pushes
  join the index when laid out.
- **Workloads created in play** (the durability part's backup runs,
  restores and tests, from the player's policies and buttons) are
  single-step trees at the box they read or write, a database, object
  storage, or a server for its image's CPU only (D438, D456): no call
  edge, so the order and the back edges stay decided from the file;
  laying one out adds its class to its box's index, and the index
  gains none until then.

### 4.5 Reachability per call (D432)

v0.4's `buildReach` takes each box's callers from the step before and
fails a site box for **all** its callers when one is cut off. From
v0.5 reach is **per call**: a call from box P (or from a segment or a
third party, outside) to box B on site S reaches B when P is on S and
S is internally up, or P is elsewhere and S is online — v0.4's test,
applied to the call's own line. An unreached call class fails (`a_n =
0`); the box's other classes are served. On v0.4's maps every box has
one kind of caller, so per call and per box agree: bit for bit.

## 5. Circular dependencies (D426)

A call tree stays a tree; the **box graph** may have a cycle (A → B →
A → C).

### 5.1 The flow with a cycle

When every remaining box waits on another, the first-reached remaining
box is placed next (§4.4). A **back edge** is a call whose callee's box
comes before its caller's. A back-edge class's arrivals are its
caller's admitted calls **of the previous tick** times its `calls` (0
at the first tick); everything else is this tick's; response times and
holds are computed after the forward pass, over each tree. One pass a
tick; acyclic maps have no back edge (bit for bit). When the caller
has gone down since, the back edge still feeds its callee one tick of
the previous tick's load: harmless, as the journeys through it already
have `p_admit` 0 (D432).

### 5.2 A box used twice is its load twice (D419)

Both of A's appearances count on A: its CPU (`Λ_A` from both, `busy_A`
from both), its queues (one backlog, one wait for both), its memory
(`L_A = λadm_A1 · hold_A1 + λadm_A2 · hold_A2`, `hold_A1` containing
`hold_A2`: the capacity held twice). A's host metrics show the sum;
nothing splits it. Under load A's memory climbs twice as fast and the
out-of-memory kill comes early. The validator warns of each circular
dependency (its boxes and journeys).

Thread and connection exhaustion, and deadlock under load, wait for
v0.9's connection pools. Start-up order (a box that cannot boot
because its dependency needs it) is v0.10's (D426).

## 6. Failure follows the tree

A box down fails the journeys whose tree reaches it, and only those;
the gateway down fails all. A journey can also fail because a journey
it requires did (§7).

## 7. Journeys of different criticality (D424)

A journey's **criticality** is not written down: it follows from its
own `weight` and from what cannot be done without it. Three tools:

| What | In the game |
|---|---|
| how much a journey's failure hurts on its own | `weight` (v0.3) |
| a box every request of a journey needs (each call checks a token) | the call tree: the auth database in every tree that needs it |
| a journey a customer must get through first (logging in) | `requires` on the gated journey |

No criticality class. Login, a tiny share of requests, becomes the
most critical journey once the others require it: a quiet box can be
the one everything depends on (INC-28).

### 7.1 Prerequisite journeys and blocked requests

- `requires` names one other journey of the same segment (under
  `journey_mix`); chains allowed, no cycle.
- Per tick, for journey `j` with demand `d_j = N · r_j · A(t)` (`U`
  users for a `contract` segment):

  ```
  s_g(t)   = 1 − err_g(t)  if g had arrivals at t, else 1
  m_j(t)   = Π s_g(t − 1) over every journey j requires, through the chain
  λ_1,j(t) = d_j · m_j(t)                   reaches the service
  β_j(t)   = d_j − λ_1,j(t)                 blocked
  ```

  `m_j = 1` at the first tick. A journey without `requires` computes
  `λ_1 = d_j` as today, with no `β`.
- **Blocked requests never reach the boxes and count as failed:**
  `e_j += λ_1 + β_j`, `errE_j += λ_1 · err_j + β_j`, `xe_j += λ_1 ·
  X_j`.
- The gate's success is the previous tick's: one flow pass a tick.
- No sessions: every active customer needs the gate continuously. A
  scenario wanting "already logged in, still working" puts the auth
  check in the call trees instead.
- A marketing push's visitors pass the same gates, judged on the
  push's own copy of the gate journey.

### 7.2 What the customer model sees

Its equations are unchanged: the segment's minute (`E_s`, `XE_s`,
`X_s`) carries the blocked demand at the blocked journey's weight with
Apdex 0, and satisfaction, incidents, grievances, churn, renewal and
acquisition follow. No gate, bit for bit.

### 7.3 A non-critical journey

A journey nothing requires, with a low weight: its failure counts only
its own `w_j · λ_j`. A **soft dependency** inside a tree (a call whose
failure the caller absorbs) is v0.8's partial failure; at v0.5 every
call is a hard dependency.

## 8. Traffic sources beyond customers

Three kinds of **traffic source** load the boxes: customer segments,
internal traffic, third parties' inbound traffic. The last two are
**workloads**, in an optional `architecture.workloads` block (D427,
D428): `id`, `label`, `steps` (§4.1), a **driver** (a registry), and
for inbound traffic `source: <third party id>`.

| Driver | Arrivals at the first step |
|---|---|
| `scheduled` | `rate` while running: every `every` (1h–30d), from `at` (UTC), for `runs_for` |
| `per_active_customer` | `Σ_s N_s · A_s(t) · rate` over the named segments (`U` users for `contract`) |
| `steady` | `rate`, constant, or following a named segment's activity (`follows`) |

- **A workload has no Apdex, timeout, weight or exposure.** Its classes
  share the boxes' queues; its failure reaches customers only through
  the boxes it loads. Its success share (`p_admit`) is kept for its
  owner (the durability part reads its backup runs').
- **Internal traffic** (D427): the game master's batches and syncs;
  the durability part's backup runs. The player has no action on the
  game master's workloads.
- **Inbound traffic from a third party** (D428): a webhook. Events
  rejected are **lost**, counted per third party
  (`third_party.<id>.lost`, a minute integral of `λ_1 · (1 −
  p_admit)`); the sender does not retry; no business consequence (no
  ledger, no customer effect). The lesson: someone else's traffic
  shares your capacity. Retries and the burst on recovery are v0.9's;
  the sender's behaviour, events tied to invoices and a partner's SLA
  v0.14's ([roadmap](../docs/roadmap.md) v0.14).
- Fed by another module, attached to modules, notifications: v0.8's.
- No workload, bit for bit.

## 9. How traffic loads a box's resources (D422, D429)

### 9.1 The kind gives the resources

Each component kind (a registry) declares its **resource profile**;
v0.8's and v0.9's kinds bring their own.

| Kind | CPU | Memory | Disk I/O | Disk space |
|---|---|---|---|---|
| `server` | size's vCPUs | size's RAM | — (its image is read and written at its system disk's `mb_s`, unqueued, D456) | — |
| `database` | size's vCPUs | size's RAM | size's `iops` and `mb_s`, or the array's | size's `disk_gb`, or the array's capacity |
| `object_storage` | — | — | the offer's `iops` and `mb_s`, or the array's (a NAS) | unbounded in the cloud, billed per GB-month; the array's capacity on a site |

### 9.2 The step gives the costs

| Step field | Cost per call | Absent |
|---|---|---|
| `cpu_ms` | CPU time | required at a kind with CPU, as today; refused at `object_storage` |
| `mem_mb` | memory held while in flight | the box's `mem_per_inflight` |
| `io_ops` | disk I/O operations | 0 |
| `io_kb` | size of each I/O operation | 16 |
| `writes_kb` | data added per admitted call | 0 |

A cost on a resource the kind lacks is refused by the validator: at
`object_storage`, a step takes `io_ops`, `io_kb` and `writes_kb` only.

### 9.3 Each resource

- **CPU:** as today.
- **Memory:** `mem_b = base_mem_b + Σ_c λadm_c · hold_c · m_c`, `m_c`
  the step's `mem_mb` or the box's `mem_per_inflight`; a box with no
  `mem_mb` computes `base_mem_b + L_b · mem_per_inflight` as today.
- **Disk I/O:** at a box whose kind has I/O, a class with `io_ops`
  meets, after the CPU queue, an **I/O queue**: one device (M/M/1),
  its own backlog and maximum (the box's `max_queue`), its own
  rejections. Its service time per call is
  `D^io_c = io_ops_c · max(1 / IOPS_b, io_kb_c / (1024 · MBps_b))`:
  each operation costs whichever limit binds, operations per second or
  megabytes per second (D431). A box with no I/O class has no I/O
  queue.
- **I/O capacity:** a cloud size gains `iops` (default 3,000) and
  `mb_s` (default 125), a general-purpose cloud volume's baseline
  (research costs-and-hosting §2.2). A site box's array: its disk
  model's new `iops` and `mb_s` times the disks that serve reads (one
  for a lone disk, all of a mirror's or a RAID 5's); the parity write
  penalty is ignored. The game master adds both fields to the disk
  models with sources (`hardware-catalogue`).
- **A rebuilding array** lends half its IOPS and throughput to the
  rebuild: the database's queries see half while it runs. The
  rebuild's duration stays v0.4's (capacity ÷ the model's rebuild
  rate), unchanged; a v0.4 scenario has no I/O class, so nothing of
  it changes (D432).
- **Disk space:** a database's **data**, declared on the box as
  `data: {id, label, gb}` (the size at the start; `label` optional,
  the id when absent: D513), named `data` plus its id
  wherever a policy, an observable or a restore refers to it, never by
  the box (D407, D432). It grows by `Σ λadm · writes_kb` over the
  box's classes, summed per minute and applied at the minute's end.
  Capacity: the size's `disk_gb`, or the array's usable capacity.
- **Network:** a line gains a rate (Mbit/s) used only by **bulk
  transfers** (backups, restores): a transfer of `S` GB takes
  `S · 8000 / rate` seconds; transfers on one line share its rate.
  A line leaving a site takes its ISP line model's new `mbps`; a line
  between two boxes on one site, its switch model's new `mbps`
  (default 1,000); a cloud line 1,000 (D429, D432). Requests use no
  bandwidth at v0.5.

A backup's read is a one-step workload at the database costing CPU and
I/O in 1 MB operations: at a cloud volume's 125 MB/s, reading 50 GB
holds the disk for about seven minutes, and every query's I/O waits
behind it. "The backup at 11:00 made every query slow" shows on the
disk, with the CPU calm.

### 9.4 At each limit

- **Disk full:** at the minute's end the data is capped at the
  capacity; from the next tick every write class at that database is
  rejected (`a_n = 0`), reads go on, the database stays up.
  `<box>.disk` never exceeds 1 (D432). Room comes back by resizing
  (cloud), more disks or a larger array (site), or the durability
  part's means. A resize to a size whose disk is smaller than the data
  is refused (D432).
- **I/O saturated:** the I/O wait climbs (disks queue early, beyond
  about 70% busy), then I/O classes are rejected; the CPU may look
  idle.
- **Memory:** the out-of-memory kill, reachable by one heavy journey's
  `mem_mb` alone.
- **A line saturated:** transfers slow down; requests are unaffected.

### 9.5 Object storage (D433, D436)

A box kind of its own, the owner's "data storage": **object storage**
when hosted (S3-like), a **NAS** on a site. It does two jobs: it holds
the durability part's backups, and it serves journeys (a static-file
step in a call tree).

- **Resources:** disk I/O and throughput, and disk space; **no CPU
  queue and no memory model**. A call meets only the I/O queue (§9.3),
  plus a fixed **first-byte latency** per call (`latency_ms`, a
  property of the box, using no capacity): `R_n = W^io_b + D^io_n +
  latency_ms`.
- **In the cloud** (no site): `iops` 5,500 and `mb_s` 1,000 by default,
  `latency_ms` 20 *(tuning assumptions, the game master's to correct)*;
  capacity unbounded; **billed per GB-month** on the stored size,
  averaged over the month from the daily batch and charged with the
  hosting on the 1st, at a price per GB-month (default 0.023, the
  research's S3 Standard; costs-and-hosting §3.4). Request fees are
  not charged in v0.5; egress is, from the durability part (D452,
  superseding D436's clause, D459).
- **On a site** (a NAS): owned hardware, as v0.4's site boxes, with
  its disks as parts in an array; capacity, `iops` and `mb_s` from the
  array (§9.3); `latency_ms` 1 by default; full, its writes fail
  (§9.4).
- **In a call tree:** a leaf, like a database. A customer journey may
  start at it (static files served straight to customers), an
  exception to "a journey starts at a server" (§3).
- **Naming (D407):** the box has its own id (`backups-1`); what it
  holds is named by each data's id — `data.<id>` for static files
  declared on it as `data: {id, label, gb}`, and the backups of a database's
  data by that data's id — never by the box, and the box never by
  what it holds.
- **Object lock:** a box may hold copies under an object lock
  (`object_lock` retention, in days): nothing deletes them before it
  expires, an operator's error or ransomware included. Its use by the
  backup policies is the durability part's.

### 9.6 Heavy hitters

A **heavy hitter** is a journey or workload that is a small share of a
box's calls and a large share of its load (a month-end export, an
admin bulk job, an expensive query): a **noisy neighbour within one
box**. The validator reports each source's share of each resource
beside its share of calls, and warns when a source is under a tenth of
a box's calls but over half of one resource's use at its peak, or
when its own peak alone exceeds the box's capacity or RAM. A warning,
not a refusal. The game master's tuning notes (`tuning-capacity.md`,
"A heavy journey") gain the memory and I/O arithmetic.

## 10. What the player sees, and the lane data

### 10.1 The player view (D420, D425)

- **A lane exists, and nothing else, without monitoring:** each
  lane's source and name (segment and journey labels, workload label,
  third party label) and its route (the boxes and lines it crosses, in
  call order). Hidden: `requires`, `weight`, every number (rates,
  latency, errors, blocked, CPU, memory or I/O per call, Apdex
  thresholds, timeouts), a workload's driver and schedule, a third
  party's lost events. Lane dots are decorative
  (`rule_dots_decorative_until_monitored`).
- **Host metrics** (`host_metrics_basic`): `cpu`, `mem`, and the new
  `<box>.disk` (the share of a data box's capacity in use; "no data"
  when down or unreachable). The disk's busy share, `<box>.io`, waits
  for v0.6's disk sensor: a slow service with a calm CPU is a reason
  to buy monitoring (D429).
- What monitoring reveals: v0.6's; a lane itself gets no figure (D676).

### 10.2 The omniscient view and the stream (D425)

- Per call (one lane on one line): calls offered and admitted per
  second, as minute means (two sums per class per tick, outputs reset
  each minute).
- Per journey: `.rate`, `.apdex`, `.error_rate` (existing) and
  `.blocked`; per workload `workload.<id>.rate`, `.success`; per third
  party `third_party.<id>.lost`; per data its size. A disk's I/O busy
  share and backlog are not shown: as built, only the validator reads
  them, for its report.
- A `lanes` block in the omniscient stream, one entry per call each
  minute, keyed by source kind (`segment`, `internal`,
  `third_party`), source, journey, step id and the line's two ends. A
  display feed, not observables.

### 10.3 Input for ux-writer's v0.5 design

Each source its own lane along its call tree: customers coloured per
segment (or journey), three hues and the rest "Other customers";
internal and third-party traffic told apart by pattern in a neutral
ink; labelled (D473, ux D223). **The lane view scales by aggregation,
with no lane ceiling** (D421). Third parties are nodes on the map's
edge, like segments. `rule_map_laid_out_from_architecture` needs a
reading for trees, several entry boxes and cycles. Specimens for the
owner's review before integration.

## 11. New state (D432)

Each is an optional section of the encoded state, present only when
the scenario uses what it holds, so every earlier save and state hash
is unchanged:

| Section | Holds | Present when |
|---|---|---|
| `gates` | each gate journey's `s_g` of the previous tick, per segment and per running push copy | a journey `requires` another |
| `back_edges` | each back-edge class's caller's admitted calls of the previous tick | the calls graph has a cycle |
| `io_backlog` | each I/O box's I/O queue backlog | a step has `io_ops` |
| `data` | each data's size, and its writes summed in the current minute; on cloud object storage, the month's stored GB-days for its bill | a box declares `data`, or object storage exists |

A scheduled workload needs no state: whether it runs follows from the
clock and its `every`, `at` and `runs_for`. Transfers in progress are
the durability part's.

## 12. Performance budget (D425, D430)

- Every v0.1–v0.4 scenario keeps its budget (≤ 2 µs a tick for the
  first scenario, ≤ 5 µs for v0.3's reference).
- **The v0.5 reference scenario** (the six-box example, a gated login,
  a nightly workload, a payment provider's inbound events, three
  segments): ≤ 10 µs a tick on average (ceiling 30 µs).
- **The cap scenario** (every cap full): ≤ 100 µs a tick on average
  (ceiling 250 µs). **Honest estimate,** with the per-box class index
  (§4.4): about 3,800 classes (16 × 12 × 16 + 48 workloads × 16) plus
  running pushes' copies, each visited a fixed few times at some 30 ns,
  plus two or three exponentials per journey and one Erlang C per box:
  **100 to 150 µs**, over the target. **Measured** (D546): 228 µs at
  the target caps; cost about linear in steps × journeys; at 12 steps
  and 6 journeys, 75.8 µs (14 days, `archgm bench`), so those are the
  caps.
- **`quality.md` §4 amended** (D430, a call for the owner's review):
  the "live game at x10,000, achieved ≥ 95%" row applies to a scenario
  whose mean tick is within 95 µs; beyond, the speed shown is the
  achieved one, honestly. The quiescent macro-step's trigger ("a
  supported topology's mean tick over 10 µs") is read on the reference
  scenarios (the first, v0.3's, v0.5's), not on the cap scenario,
  whose purpose is to set the caps; the macro-step stays unbuilt in
  v0.5.

## 13. What else changes in the engine

Scoped by the v0.5 master spec: the simulation's layout, order and
class index (§4.4); `buildJourneys`, which today refuses a box twice
on a path; reachability per call (§4.5); the validator's topology
check (`topology()`) and its new warnings (§3, §5.2, §9.6); hardware
placement and the new model fields (`iops`, `mb_s`, `mbps`); the
generated catalogues and `scenario-writing`'s guidance (D416); the
player view and the stream (§10).

## 14. Forward compatibility

| v0.5 | v0.8 | v0.9 |
|---|---|---|
| Flat `steps` with `id` and `from` | a step names a `module` where it names a `box`; placement resolves the machine | unchanged |
| Sequential children | `parallel` fan-out addable | hedged requests addable |
| A box more than once, its load counted twice | the same for a module | per-instance queues split each class |
| Each call along a line | modules on one machine call without a line or network delay (D412) | a call routed through a load balancer |
| Cycles, back edges lagged one tick | message queues break a cycle in time | pools bring exhaustion and deadlock |
| `requires` | module failure feeds the gate | retries at a failed login |
| Workloads and their drivers | on modules; `fed_by` another module | scaled with their module; a sender's retries |
| Resource profiles by kind, costs by step | a module's costs per step, its machine's capacities | caches, pools, load balancers declare their profiles |
| `data` named apart from its box | placed with its module (D407) | replicas copy its writes |
| Lanes keyed by source, step and line | keyed by module too (D409) | an instance's line, one more entry |
| Caps measured by `make bench` | revisited with modules | revisited with instances |

## 15. Left to the durability part and later

- **The durability part** (v0.5's second part) builds on §8 and §9:
  backup runs as workloads, their reads' I/O, their transfers on line
  rates. Its progress is tick by tick, the lowest of the read, the
  line share and the write (durability §4.1, D453, superseding D432's
  "longer of the read and the transfer"). An off-site target is a box on another site
  or a cloud box, usually object storage (§9.5); its transfer crosses
  the source's and the target's lines, the slowest governing.
  - **What makes an off-site copy pay off** (D434): mainly data lost
    to an operator's error or to ransomware-style deletion (GitLab
    2017, Atlassian 2022), which an off-site or immutable copy
    survives; more rarely, a cloud provider's region lost. Site loss
    (fire, theft) stays v0.11's (D260).
  - **The data-loss events** (D437), event kinds the game master
    scripts or draws:
    - `data_deleted` (an operator's error): one named data is lost on
      its box; every copy elsewhere is untouched.
    - `ransomware`: every data and every copy on every box is lost,
      except copies under an object lock (§9.5) and media carried off
      (not a box). An off-site copy without a lock is lost with the
      rest: off-site alone saves you from a site, a lock from an
      attacker.
    - `region_outage`: every cloud box (no site) stops serving for a
      duration; with `data_lost`, their data and copies are lost too.
      Site boxes and their copies are untouched.
    A lost data leaves its database serving with nothing in it: its
    journeys fail until a restore. The restore itself, its duration
    (RTO) and the data lost since the last good copy (RPO) are the
    durability part's.
  - **A restore from physical media** (D435): the site's travel time
    (D263) plus the time to read the data at the disk model's `mb_s`;
    nothing more in v0.5.
- **v0.6:** request figures per box and per journey, and the disk's busy
  share, sold; none per lane (D676).
- **v0.8:** modules, placement, `fed_by`, notifications, soft
  dependencies; bytes per call on a line, attributed to the module
  sending it (D409).
- **v0.9:** retries and retry storms, connection pools, load
  balancers, read replicas.
- **v0.10:** start-up order.
- **v0.14:** third parties' behaviour both ways.
- **Later storage:** burst credits, a provisioned IOPS slider, the
  parity write penalty.

## 16. Cost and sequencing

Comparable in size to the durability part. Built first in v0.5: the
map, the call trees and the class index, then gates, cycles,
workloads and third parties, then the resources; the durability part
after, on top of them.

## 17. For ux-writer: what the player sees and does that is new

A self-contained input for the v0.5 design of this part. It states
behaviour, not screens; the screens are ux-writer's. Every item is
settled (the decisions named). Owner's review through component
specimens before integration.

### 17.1 New on the map

- **Any map of boxes and lines** (§3): up to the caps (targets 64
  boxes; the real figures from `make bench`), several servers,
  several databases, object storage, lines in any direction, cycles.
  The layout rule (`rule_map_laid_out_from_architecture`: left to
  right along the journeys, frames per site) needs a reading for
  trees, several entry boxes per segment and cycles.
- **Box kinds the player meets:** `server` (CPU, memory); `database`
  (CPU, memory, disk I/O, disk space holding data); `object_storage`
  (disk I/O and space only: backups and static files; hosted in the
  cloud, or a NAS on a site) (§9.1, §9.5). Several databases on one map
  is new; object storage is a new kind.
- **Nodes outside the service:** customer segments, as today, and
  **third parties** (a payment provider sending webhooks), each with
  lines to the boxes their traffic enters by (§3, §8).
- **Lanes** (§10): each traffic source's traffic along its call tree,
  one lane per source — a segment's journeys (coloured per segment, or
  per journey), internal traffic (workloads), a third party's inbound
  events — labelled; three lane hues for customers, the rest "Other
  customers", internal and third-party traffic by pattern in a
  neutral ink (D473, ux D223). The lane view scales by aggregation;
  the spec sets no lane ceiling (D421).

### 17.2 What the player sees without monitoring (D420)

- **A lane exists, and nothing else:** its source, its name (segment,
  journey, workload, third party labels) and its route (the boxes and
  lines it crosses, in call order). Dots are decorative, marked not
  monitored (`rule_dots_decorative_until_monitored`).
- **Hidden:** which journey requires which (`requires`), weights,
  every rate, volume, latency, error or blocked count, per-call costs,
  a workload's driver and schedule, a third party's lost events, the
  disk's busy share. Journeys failing or blocked show only through the
  business signals (customers, tickets, social), as today.
- **Host metrics** (`host_metrics_basic`, as today, per box): `cpu`
  and `mem` on servers and databases, each the box's whole load (a box
  used twice in a tree shows both, D419); **new: `disk`**, the share
  of a data-holding box's capacity in use (a database, a NAS; "no
  data" when down or unreachable). Cloud object storage has no
  capacity to fill; its stored size shows on the bill.
- **Money:** cloud object storage adds a hosting line billed per
  GB-month on the 1st (§9.5); egress, data leaving the cloud for a
  site, is the durability part's (D452).
- What monitoring reveals is v0.6's; a lane itself gets no figure (D676).

### 17.3 What the player does

No new action in this part: the player meets the map, its lanes and
its readings; resizing, restarts and v0.4's hardware actions work on
any box as today; a resize to a disk smaller than the data is refused
(§9.4). The player has no action on the game master's workloads
(D427). Backup policies and restores, the player's new actions in
v0.5, are the durability part's.

### 17.4 What the omniscient view adds (author, validator, playtest debrief)

Each lane's offered and admitted calls per second; per journey rate,
Apdex, error rate and blocked; per workload rate and success; per
third party lost events; per data its size (a disk's I/O busy share and
backlog are read by the validator only, §10.2); the `lanes` block in the omniscient stream, keyed by
source kind, source, journey, step and line (§10.2).

### 17.5 Warnings and lessons the design may want to make visible

- **Heavy hitter** (§9.6): the validator warns of a journey or
  workload that is a small share of a box's calls and most of one of
  its resources; for the author and the game master, not the player.
- **Circular dependency** (§5.2) and unused boxes or lines (§3):
  validator warnings, the author's.
- The lessons the map carries for the player: a single point of
  failure at the entry (§2); a quiet box everything requires (§7); a
  backup at peak making every query slow while the CPU looks calm
  (§9.3); someone else's traffic sharing your capacity (§8).
