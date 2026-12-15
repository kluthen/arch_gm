# arch_gm v0.5 — master spec: more boxes, and data durability

**Approved by the owner on 2026-12-14** (consolidated that day on
branch `v0.5-prep`, once the independent review of the durability part
passed). Written from the owner's rulings and, where the owner left a
point to the spec writer, from calls taken in the owner's stead; the
owner reviewed and confirmed every such call, recorded in section 30
and in the [review register](review.md), and ruled the UI questions
ux-writer's more-boxes design raised (sections 21 and 25). Everything
below is settled.

Companions: the standing [personas document](../../personas.md)
(section 3); v0.2's [access model](../v0.2/access-model.md), which v0.5
keeps (section 27); the [lexicon](../../../docs/lexicon.md) (section 4);
the UI/UX design set in [`ui_ux/`](../../../ui_ux/README.md), which
ux-writer extends for v0.5 from section 25 (more boxes: done and
accepted; backups: in progress). The [build plan](build-plan.md)
builds from this document, its UI chunks from ux-writer's handoffs.

**This document adds to the [v0.1](../v0.1/master-spec.md),
[v0.2](../v0.2/master-spec.md), [v0.3](../v0.3/master-spec.md) and
[v0.4](../v0.4/master-spec.md) master specs, which stay authoritative
for everything this document does not change.** "v0.4 §n" means that
section of v0.4's document, and so on. Every earlier model, kind and
rule keeps its meaning: v0.5 adds entries beside them. It carries no
reference into the spec tree's registers.

---

## 1. Purpose and objective

arch_gm is a teaching game about service architecture and site
reliability engineering. Up to v0.4 every map is one server and one
database, and a lost disk array is an outage only: the data on it
comes back with the box. **v0.5 opens the map to any number of boxes
and lines, and makes data something that can be lost: the player
protects it with backup policies, and gets it back with restores.**

It comes in two parts, built in this order:

- **More boxes:** any map of servers, databases and object storage;
  journeys as call trees through them; journeys that require another
  (logging in); internal batch traffic and a third party's inbound
  traffic; each box loaded on its CPU, memory, disk input/output and
  disk space; lines with a rate for bulk transfers.
- **Data durability:** data that grows and can be lost (an operator's
  mistake, ransomware, a cloud region's outage, a lost array, a backup
  that silently stopped working); backup **policies** at the centre,
  each showing its cost before it is saved; two buttons, **backup** and
  **restore**; restore tests; carried media; service tiers with
  recovery targets.

The objective: **a player runs a service of several boxes, sees a
failure follow the call tree it hits, and protects the company's data
with policies whose price is visible, then gets the data back when it
is lost, learning what the protection was worth by what the restore
gave back and how fast.** A teacher-author gets maps, call trees,
gates, workloads, data sizes, data-loss events and tiers as levers.

What the player learns:

- **A failure follows the call tree.** A box down fails the journeys
  that reach it, and only those; a gateway at the entry is a single
  point of failure, and everything behind it looks idle and healthy.
- **A quiet box can be the one everything depends on:** login is a
  tiny share of the requests, and every other journey requires it.
- **Someone else's traffic shares your capacity:** a batch job, a
  partner's webhooks, a backup at peak.
- **A slow service with a calm CPU** is often a disk: a backup at peak
  makes every query slow.
- **What people want is restores;** a backup is worth what its
  restore gives back, and how fast. **An untested backup is a hope.**
- **A copy next to the original dies with it;** a copy an attacker
  can reach dies too; a mirror copies the mistake.
- **RPO and RTO are outcomes before they are targets,** and
  **protection is a policy with a price:** over-protecting a tier that
  does not need it is waste.

## 2. Scope

**In v0.5:**

- **More boxes** (section 6 onwards): any map of boxes and lines up to
  performance caps; journeys as call trees; circular dependencies;
  journeys that require another; workloads (internal traffic, a third
  party's inbound events); resources per box kind and costs per call;
  disk input/output and throughput; data named apart from its box,
  growing by writes; line rates for bulk transfers; the new box kind
  **object storage** (hosted, or a NAS on a site); lanes, each traffic
  source's traffic along its call tree.
- **Data durability** (section 12 onwards): backups of a database's
  data, of object storage's files and held copies, and of a server's or
  database's image; backup policies (what, kind, method, schedule,
  targets, retention, object lock, throttle, testing, carrying) with a
  live estimate; the backup and restore buttons; continuous backup and
  point-in-time recovery; removable disks carried off site; restore
  tests; the data-loss events and the broken backup; service tiers and
  their objectives; what customers feel of a data loss; the money of
  storage, egress and couriers.
- **The game master's guidance** on maps, data growth and loss rates,
  and a v0.5 reference scenario (the owner's API-gateway example).

**Not in v0.5:**

- Load balancers, instances, database replicas, the standby and the
  delayed replica (v0.9); modules, placement, soft dependencies and
  parallel fan-out (v0.8); restoring data into another box than its
  own (v0.8, with placement).
- Retries, retry storms, connection pools (v0.9); start-up order
  (v0.10); restore drills as scheduled maintenance (v0.10).
- Alerting on backups and every sensor that would reveal a lane's
  numbers or a disk's busy share (v0.6).
- Site loss by fire or theft (v0.11); cross-region copies (v0.12).
- A provider's own backup product and its fine print: retrieval fees,
  minimum retention, request fees (v0.14); a third party's behaviour
  both ways (v0.14).
- Burst credits, a provisioned IOPS slider, the RAID parity write
  penalty (later storage).

## 3. Personas and goals served

The personas are unchanged: U1 Learner (primary), U2 Teacher-Author,
U3 Curious Player.

| Goal | What v0.5 brings | Served |
|---|---|---|
| U1.G1 See why a service fails: the cause, and what customers felt | failure follows the call tree; a gate makes a quiet box critical; a disk saturated by a backup slows queries with the CPU calm; a data loss is felt as lost work, sized by the achieved RPO | full for v0.5's mechanics; the numbers behind a lane stay hidden until v0.6's monitoring |
| U1.G2 Practise trade-offs under real constraints: money, time, information | every policy shows its price before it is saved: space, money, disk and line load, restore time, worst-case RPO; tiers say what the business asks; over-protection costs | full |
| U1.G3 Learn from a finished game | each restore reports its achieved RPO and RTO; the result judges the tier's objectives | partial: the post-mortem stays v1.0's |
| U2.G1 Get a scenario for a stated lesson by describing it | the game master writes maps, call trees, gates, workloads, data and data-loss events from the catalogue, with guidance on data growth and loss rates | full |
| U2.G2 Trust a scenario before students see it | the validator warns of circular dependencies, heavy hitters, unused boxes, data with no policy, tiers no policy could meet | full |
| U3.G1 A game with stakes that explains itself | every new term on screen, from the lexicon | full |

**Persona tension, settled for this scope.** Hidden information
against a feeling of unfairness (U1.G2 against U1's boundary): whether
a backup works is hidden until a test or a restore, and a broken
backup is the game master's scripted event, never a random draw; the
policy's estimate shows every cost the player can know before saving.

## 4. Glossary (additions)

The [lexicon](../../../docs/lexicon.md) is authoritative. The main
terms v0.5 adds:

- **call tree** (a journey's steps, each a call to a box), **call
  class** (one step of one journey at its box), **traffic source**
  (customers, internal traffic, a third party), **workload** (traffic
  that is not a customer journey), **lane** (one traffic source's
  traffic along its call tree), **third party**, **webhook**.
- **hard dependency**, **heavy hitter**, **single point of failure**.
- **disk input/output (I/O)**, **IOPS**, **throughput**; **bandwidth
  (line rate)**, **bulk transfer**, **egress**.
- **object storage**, **NAS**, **object lock (immutable backup)**,
  **ransomware**.
- **backup policy**, **policy estimate**, **full / incremental
  backup**, **logical backup (dump) / physical backup**, **server
  image**, **retention (of backups)**, **3-2-1 rule**.
- **restore**, **restore test**, **point-in-time recovery (PITR)**,
  **log segment**, **restorable window**, **removable disk**,
  **courier**.
- **RPO**, **RTO** (targets, and achieved), **service tier**.

"Segment" alone always means a customer segment; the change log's
pieces are **log segments**.

## 5. What v0.5 builds on, and what stays identical

- **Saves owe nothing to the past until v1.0** (owner's ruling,
  v0.4 §5). v0.5 still makes **additions only**: scenario format 1,
  `api` 1, save format 1. Every new field is optional; every new part
  of the state is an optional section present only when the scenario
  uses what it holds (section 22). The scenario contract is unchanged
  in v0.5: a format-1 scenario keeps loading in every later engine
  under the same MINOR. Upgrading a committed scenario (below) concerns
  how it plays, not whether it loads; the change of format that will
  need an upgrade path comes with the software layer (the roadmap's
  v0.8) (owner's ruling).
- **Golden replays evolve with the engine** (owner's ruling): a
  golden replay guards against unintended drift while a version is
  built; it is not frozen across versions. A version that changes the
  engine re-records the replays its change touches, saying why, each
  re-recording logged. A changed replay is not deleted for having
  changed: one that still exercises something is re-recorded, and one
  is dropped only when what it covers is gone or covered by another
  case, said and logged.
- **Committed scenarios evolve with the engine too** (owner's ruling):
  the scenarios under `scenarios/`, the fixtures under
  `testdata/scenarios/` and the scenarios of the golden and whole-game
  cases are not frozen across versions. When a version's new feature
  makes an old scenario play differently or no longer fit, the
  scenario is upgraded rather than the engine bent to keep it
  unchanged: its file is changed, it is re-validated, and its replays
  are re-recorded as the item above says, the reason said and each
  upgrade logged. The earlier playtest record (`scenarios/*/playtest/`)
  or replay may be kept beside the new one, marked with the version it
  belongs to, for comparison and checks while useful; such kept copies
  are temporary, and are pruned at the latest when the version that
  upgraded or re-recorded them is archived. A scenario under
  `scenarios/` is changed through the game master, as any scenario
  change is. The default stands where
  nothing calls for a change: a map that uses none of a version's
  mechanics creates none of its state, and is left as it is. "As
  before" in the next item, and section 29's item 1, therefore read:
  unchanged, or upgraded or re-recorded with its reason logged.
- **Bit for bit where nothing calls for a change.** Every v0.1–v0.4
  scenario computes, saves and hashes as before: a chain has no
  siblings, a box with one class keeps the single-class reduction, a
  map without workloads, gates, cycles, input/output or data creates
  none of their state, and no satisfaction model moves without a data
  loss. Its golden replays staying byte-identical is the proof that
  v0.5 changes nothing for a game that does not use it, so a chunk
  re-records one only for a reason it states. v0.5's known case: the
  hardware models' rates (next item) change the bytes, not the play,
  of every scenario naming a disk, internet line or switch model.
- **Canonical JSON** keeps v0.4's rule: a field the format gained
  later is written only when the scenario departs from its default.
  Left out at their defaults: a step's `id` (its box id) and `from`
  (the step before), `io_kb` 16, `io_ops` and `writes_kb` 0, a box's
  `image_gb` 20, a cloud box's `reinstall_time` 4 h, `settle_after`
  72 h, object storage's defaults.
- **A hardware model is resolved in full, its rates included,** as
  v0.4 resolves it: a scenario naming a disk model carries its `iops`
  and `mb_s`, one naming an internet line or switch model its `mbps`
  (section 11.3), whether or not it uses them. A v0.4 scenario naming
  one therefore changes its canonical JSON and hash, and the golden
  replays and saves that carry them are re-recorded once; nothing in
  its play moves, since the rates serve only I/O classes and bulk
  transfers.
- **Box states.** The engine's box state is a closed, positional
  enumeration; v0.5 appends one state, `restoring`, after `resizing`,
  so the save's codes keep 0–3 for the earlier states and give it 4.
  In the API, the stream and the UI's types the box state is an open
  string (v0.4 §5); `restoring` joins its listed values.
- **A kind in the state is encoded by its name** (v0.4 §5): the new
  actions and event kinds move no earlier game's hash.
- **v0.4's hardware stays as built:** its rebuild, its reinstall and
  their work record, its arrays and reach. v0.5's own recoveries
  (section 15.4) keep their record in v0.5's own state section.
- **The engine reports version 0.5.0** from the release gate.

---

# Part one: more boxes

## 6. The map

- **Nodes outside the service:** customer segments (as today) and
  **third parties** (`architecture.third_parties`, each `{id, label}`),
  each with lines to the boxes their traffic enters by.
- **Boxes** keep `id`, `label`, `kind`. One box is one part of the
  service; an **API gateway** is a `server` box that passes requests
  on. Naming such as `api-gateway-1` (the `-1` anticipating v0.9's
  instances) is the game master's guidance, never a rule.
- **Box kinds:** `server`, `database`, and the new `object_storage`
  (section 11.5).
- **A line is a connection,** usable by calls in either direction: a
  call from A to B and one from B back to A need one line.
- **A segment may have lines to several boxes;** each journey's first
  step is a box its segment has a line to.
- **Where a call tree starts:** a customer journey at a `server` or at
  an `object_storage` box (static files); a third party's traffic at a
  `server`; an internal workload at any box. **A database and object
  storage make no calls;** a box never calls itself directly.
- **Boxes and lines nothing uses are allowed,** with a validator
  warning unless a workload or a backup policy gives them a role.
- **Caps are performance limits, not design limits:** set from
  `make bench` against the budget (section 26): 64 boxes, 16
  segments, 6 journeys per segment, 12 steps per call tree, 32
  workloads, 16 third parties, 16 backup policies. The targets were
  12 journeys and 16 steps; the cap scenario measured at them missed
  its budget, so those two came down.

**The owner's worked example,** the reference scenario's map:

```
customers ──▶ api-gateway-1 ──▶ service-a-1 ──┐
                   │      ├───▶ service-b-1 ──┼──▶ db-main-1
                   │      └───▶ service-c-1 ──┘
                   └──────────▶ db-auth-1 ◀── service-a-1 (the auth service)
```

With the gateway down, every journey fails and A, B, C and both
databases stay up, idle and healthy-looking: a single point of failure
at the entry.

## 7. Journeys as call trees

### 7.1 How a call tree is written

`steps` stays a flat list; each step may carry:

- `id`: its name in its tree, defaulting to its box id; ids are unique
  in a tree, so a box that appears twice needs an explicit `id` on one
  of its steps;
- `from`: the `id` of an **earlier** step that makes this call;
  absent, the step is called by the step just before it, today's
  meaning, so every existing file reads as before.

Children of one step are called in the order listed. A tree is finite
by construction; the steps cap is its depth cap.

```yaml
steps:
  - {box: api-gateway-1, cpu_ms: 2}
  - {box: db-auth-1, cpu_ms: 1, io_ops: 2}            # called by the gateway
  - {box: service-b-1, cpu_ms: 20, from: api-gateway-1}
  - {box: db-main-1, cpu_ms: 3, calls: 2, io_ops: 4}  # called by service B
```

The same form serves workloads (section 10).

### 7.2 The rules

- **Children are called one after the other.** No parallel fan-out.
- **A box may appear more than once in a tree,** each appearance its
  own call class at that box, sharing its queues.
- **Each call follows a line** between its caller's box and its own.
- **A later sibling is not called once an earlier sibling's subtree
  reaches a box that does not serve, or a call that cannot reach its
  box** (section 7.5), decided from the boxes' states and reach at the
  tick's start. Rejections by a full queue do not stop later siblings:
  a documented approximation, like "earlier steps' work is not
  refunded".
- **Every call is a hard dependency.** A call whose failure the caller
  absorbs is v0.8's.

### 7.3 The flow

For a tree's steps `n = 1 … k` in file order, `p(n)` the step that
calls `n`, and `a_n` the admitted share of call class `n` at its box
(rejection is per class):

```
a_n      = 0  if n's box does not serve, n's call cannot reach it (7.5),
              or n writes to a full disk (11.4);
           else (1 − e^cpu_b(n)) · (1 − e^io_b(n))   (the I/O factor only for an I/O class)
down(n)  = a_n is 0 by the first three causes, or down(c) for some child c
reach(n) = 1, unless an earlier child of p(n) has down → 0
λ_1      = the tree's arrivals (9.1 for a gated journey, 10 for a workload)
λ_n      = λadm_p(n) · calls_n   if reach(n), else 0      (back edges: 8.1)
λadm_n   = λ_n · a_n
R_n      = W^cpu_b(n) + D_n  (+ W^io_b(n) + D^io_n for an I/O class)
hold_n   = R_n;  then for each reached child c, in list order:
           hold_n = hold_n + calls_c · hold_c
R_tot    = hold_1
p_admit  = Π_n a_n
```

Apdex and the error rate are computed as today. A chain has no
siblings, so `reach` is 1; a box with one class keeps v0.1's
single-class reduction; `a_n` without input/output is `1 − e_b` as
today; `hold` keeps today's expression and order.

### 7.4 The boxes' order and the class index

- **Order** (the order the flow indexes its boxes in): callers before
  callees, the calls graph's topological order; ties, and the choice
  inside a cycle (section 8.1), by first reach — the segments' journeys
  (segment, journey, step order), then the workloads in file order —
  then any other box in scenario order. On every v0.1–v0.4 map: the
  server, then the database.
- **A per-box class index.** Today the flow scans every class of every
  journey for each box, four times a tick; at the caps that is about a
  million visits a tick. The layout builds, once, each box's list of
  its classes **in today's journey-then-step order**, so every sum
  over a box's classes runs in the same order as today, and the tick
  visits each class a fixed number of times. Running marketing pushes'
  class copies join the index when laid out.
- **Workloads created in play** (backup runs, restores and tests) are
  single-step trees at the box they read or write — a database, object
  storage, or a server for its image's CPU only: no call edge, so the
  order and the back edges stay decided from the file. Laying one out
  adds its class to its box's index; the index gains none until then.

### 7.5 Reachability per call

v0.4 fails a site box for all its callers when one is cut off. From
v0.5 reach is **per call**: a call from box P (or from a segment or a
third party, outside) to box B on site S reaches B when P is on S and
S is internally up, or P is elsewhere and S is online — v0.4's test,
applied to the call's own line. An unreached call class fails; the
box's other classes are served. On v0.4's maps every box has one kind
of caller, so per call and per box agree.

## 8. Circular dependencies

A call tree stays a tree; the **box graph** may have a cycle
(A → B → A → C). The validator warns once per group of boxes that
call each other round (a strongly connected group), naming its boxes
and the journeys and workloads making those calls.

### 8.1 The flow with a cycle

When every remaining box waits on another, the first-reached remaining
box is placed next (section 7.4). A **back edge** is a call whose
callee's box comes before its caller's. A back-edge class's arrivals
are its caller's admitted calls **of the previous tick** times its
`calls` (0 at the first tick); everything else is this tick's;
response times and holds are computed after the forward pass, over
each tree. One pass a tick; acyclic maps have no back edge. When the
caller has gone down since, the back edge still feeds its callee one
tick of the previous tick's load: harmless, as the journeys through it
already fail.

### 8.2 A box used twice is its load twice (owner's ruling)

Both of A's appearances count on A: its CPU, its queues (one backlog,
one wait for both), its memory (`L_A = λadm_A1 · hold_A1 + λadm_A2 ·
hold_A2`, `hold_A1` containing `hold_A2`: the capacity held twice).
A's host metrics show the sum. Under load A's memory climbs twice as
fast and the out-of-memory kill comes early. Thread and connection
exhaustion, and deadlock, wait for v0.9's pools.

## 9. Journeys of different criticality

A journey's criticality is not written down: it follows from its own
`weight` (v0.3) and from what cannot be done without it. A box every
request of a journey needs (each call checks a token) is in its call
tree; a journey a customer must get through first is named by
`requires`. No criticality class. Login, a tiny share of requests,
becomes the most critical journey once the others require it.

### 9.1 Prerequisite journeys and blocked requests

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
  X_j`. The gate's success is the previous tick's: one flow pass a
  tick.
- No sessions: every active customer needs the gate continuously; a
  scenario wanting "already logged in" puts the auth check in the call
  trees instead.
- A marketing push's visitors pass the same gates, judged on the
  push's own copy of the gate journey.
- **The customer model's equations are unchanged:** the segment's
  minute carries the blocked demand at the blocked journey's weight
  with Apdex 0.

## 10. Traffic sources beyond customers

Two new traffic sources are **workloads**, in an optional
`architecture.workloads` block: `id`, `label`, `steps` (section 7.1),
a **driver**, and for inbound traffic `source: <third party id>`.

| Driver | Arrivals at the first step |
|---|---|
| `scheduled` | `rate` while running: every `every` (1h–30d), from `at` (UTC), for `runs_for` |
| `per_active_customer` | `Σ_s N_s · A_s(t) · rate` over the named segments (`U` users for `contract`) |
| `steady` | `rate`, constant, or following a named segment's activity (`follows`) |

- **A workload has no Apdex, timeout, weight or exposure.** Its classes
  share the boxes' queues; its failure reaches customers only through
  the boxes it loads. Its success share is kept for its owner.
- **Internal traffic:** the game master's batches and syncs. The
  player has no action on them. (Backup runs are workloads too, made
  by the player's policies: part two.)
- **Inbound traffic from a third party** (a webhook): events rejected
  are **lost**, counted per third party (`third_party.<id>.lost`, a
  minute integral of `λ_1 · (1 − p_admit)`); the sender does not
  retry; no ledger or customer effect. The lesson: someone else's
  traffic shares your capacity. Retries are v0.9's; the sender's
  behaviour, events tied to invoices and a partner's SLA are v0.14's.
- A scheduled workload needs no state: whether it runs follows from
  the clock.
- **Where a workload's tree starts.** An internal workload's first step
  makes no call: it has no caller and is always reached. An inbound
  workload's first step is called from outside, by its third party,
  and is reached as a segment's call is (section 7.5).
- **A driver on a segment not active** reads 0: `per_active_customer`
  counts nothing from it, and `steady` with `follows` naming it sends
  nothing.
- **A workload's success** is `λ_1 · p_admit`, its lost share
  `λ_1 · (1 − p_admit)` (a third party's `.lost`), section 7.3.
- **Its figures are the last minute's**, in the omniscient view only
  (section 21.5): `workload.<id>.rate` the minute's mean arrivals per
  second, `.success` its successful share of them (no data when its
  arrivals were below 1e-9, as a journey's `.apdex`),
  `third_party.<id>.lost` the minute's lost events. Before the first
  minute ends, all three show no data.
- **A box's own figures count a workload's calls** as any other:
  `<box>.calls`, `.admitted_calls` and `.response` cover every class
  the box serves, a box only a workload calls included.
- **`workload` is a reserved identifier**, beside `customers`, `mrr`,
  `cash`, `unbilled`, `time`, `journey` and `social`: a segment named
  `workload` would give its journeys observables named as a
  workload's.

## 11. How traffic loads a box's resources

### 11.1 The kind gives the resources

| Kind | CPU | Memory | Disk I/O | Disk space |
|---|---|---|---|---|
| `server` | size's vCPUs | size's RAM | none queued; its image moves at its system disk's rate (section 12) | — |
| `database` | size's vCPUs | size's RAM | size's `iops` and `mb_s`, or the array's | size's `disk_gb`, or the array's capacity |
| `object_storage` | — | — | the offer's `iops` and `mb_s`, or the array's (a NAS) | unbounded in the cloud, billed per GB-month; the array's capacity on a site |

Each component kind declares its resource profile in its registry;
v0.8's and v0.9's kinds bring their own.

### 11.2 The step gives the costs

| Step field | Cost per call | Absent |
|---|---|---|
| `cpu_ms` | CPU time | required at a kind with CPU, as today; refused at `object_storage` |
| `mem_mb` | memory held while in flight | the box's `mem_per_inflight` |
| `io_ops` | disk I/O operations | 0; required at `object_storage`, whose call meets only the I/O queue |
| `io_kb` | size of each I/O operation | 16 |
| `writes_kb` | data added per admitted call | 0; refused at a box that declares no `data` (object storage holds only copies in v0.5) |

A cost on a resource the kind lacks is refused by the validator.

### 11.3 Each resource

- **CPU:** as today.
- **Memory:** `mem_b = base_mem_b + Σ_c λadm_c · hold_c · m_c`, `m_c`
  the step's `mem_mb` or the box's `mem_per_inflight`; without
  `mem_mb`, today's expression.
- **Disk I/O:** a class with `io_ops`, at a box whose kind has I/O,
  meets after the CPU queue an **I/O queue**: one device (M/M/1), its
  own backlog and maximum (the box's `max_queue`), its own rejections.
  Service time per call: `D^io_c = io_ops_c · max(1 / IOPS_b, io_kb_c
  / (1024 · MBps_b))`, each operation costing whichever limit binds.
  A box with no I/O class has no I/O queue.
- **I/O capacity:** a cloud size gains `iops` (default 3,000) and
  `mb_s` (default 125), a general-purpose cloud volume's baseline. A
  site box's array: its disk model's new `iops` and `mb_s` times the
  disks that serve reads (those neither failed nor out of sync; all of
  them when none is); the parity write penalty is ignored. The game
  master adds both fields to the disk models with sources.
- **A rebuilding array** lends half its IOPS and throughput to the
  rebuild. The rebuild's duration stays v0.4's.
- **Disk space:** a database's **data**, declared on the box as
  `data: {id, label, gb}` (the size at the start; `label` optional,
  the id when absent), is named `data.<id>`
  wherever a policy, an observable or a restore refers to it, never by
  the box. It grows by `Σ λadm · writes_kb` over the box's classes,
  summed per minute and applied at the minute's end (1 GB = 1024² KB).
  Copies kept on a database box use the same capacity (section 14.1).
  A site array's capacity is (its disks − the disks its level
  tolerates losing) × its smallest disk.
- **Network:** a line gains a rate in Mbit/s, used only by **bulk
  transfers** (backups, restores, tests): a line leaving a site takes
  its internet line model's new `mbps`; a line between two boxes on
  one site, its switch model's new `mbps` (default 1,000); a cloud
  line 1,000. Requests use no bandwidth at v0.5. How transfers share a
  line is section 14.1.

A backup's read is a workload at the database costing CPU and I/O in
1 MB operations: at 125 MB/s, reading 50 GB holds the disk for about
seven minutes, and every query's I/O waits behind it.

### 11.4 At each limit

- **Disk full:** at the minute's end the data is capped at the
  capacity less the copies kept there; the cap stops growth and never
  shrinks the data below its size at the minute's start. From the next
  tick every write class at that box is
  rejected, reads go on, the box stays up. `<box>.disk` never exceeds
  1. Room comes back by resizing (cloud), more or larger disks (site),
  or by deleting copies kept there. A resize to a disk smaller than the
  data is refused.
- **I/O saturated:** the I/O wait climbs, then I/O classes are
  rejected; the CPU may look idle.
- **Memory:** the out-of-memory kill, reachable by one heavy journey's
  `mem_mb` alone.
- **A line saturated:** transfers slow down; requests are unaffected.

### 11.5 Object storage

A box kind of its own: **object storage** when hosted, a **NAS** on a
site. It holds backups, and it serves journeys (a static-file step).

- **Resources:** disk I/O and throughput, and disk space; no CPU queue
  and no memory model. A call meets only the I/O queue, plus a fixed
  first-byte latency per call (`latency_ms`, using no capacity):
  `R_n = W^io_b + D^io_n + latency_ms`.
- **In the cloud:** `iops` 5,500, `mb_s` 1,000, `latency_ms` 20 by
  default (tuning assumptions); capacity unbounded; billed per
  GB-month on the month's mean stored size (section 20).
- **On a site (a NAS):** owned hardware, as v0.4's site boxes, its
  disks as parts in an array; capacity, `iops` and `mb_s` from the
  array; `latency_ms` 1 by default; full, its writes fail. It names a
  `for: object_storage` size as every site box names one, and nothing
  comes from it: its rates and its `price_gb_month` are not used, the
  latter never charged (a warning when it is not 0, as v0.4's priced
  site size). It has no image: lost with its array, it is reinstalled
  as v0.4's site boxes are.
- **What it stores** in v0.5 is copies only (section 14): a journey's
  call reads or writes through its I/O queue, and no step adds data to
  it.
- **In a call tree:** a leaf; a customer journey may start at it.
- **Naming:** the box has its own id (`backups-1`); what it holds is
  named by each data's id, never by the box.
- **Object lock:** a box may hold copies under an object lock
  (`object_lock`, in days): nothing deletes them before it expires, an
  operator's mistake or ransomware included.

### 11.6 Heavy hitters

A **heavy hitter** is a journey or workload that is a small share of a
box's calls and a large share of its load. The validator reports each
source's share of each resource beside its share of calls, and warns
when a source is under a tenth of a box's calls but over half of one
resource's use at its peak, or when its own peak alone exceeds the
box's capacity or memory. A warning, not a refusal. It is judged on
the healthy run: a source's share of calls over the whole run, its
share of each resource at the box's own peak of that resource (CPU
and I/O from calls offered, memory from calls in flight), against a
capacity of the box's vCPUs, an I/O busy share of 1, and its RAM;
only at a box two or more sources call, at most one warning per
source and box.

---

# Part two: data durability

## 12. What a backup holds

Backups apply to every box kind (owner's ruling).

| Kind | A copy holds | Restoring it |
|---|---|---|
| `database` | its data (`data.<id>`): full, incremental, or its change log; and its **image** (`image.<box>`): its installed state without the data | the data back as at the copy's point (writes since are lost); the image brings a lost or encrypted box back up, empty of its data |
| `object_storage` | its data (static files), and/or the copies it holds (a second copy of other backups) | the files back; or the held copies available again from elsewhere |
| `server` | its **image** (`image.<box>`): its installed state | a lost or encrypted server back up |

- **The image's size** is `image_gb` on a server or database box
  (default 20 GB, tuning default).
- **A server's image moves at its system disk's rate:** on a site, its
  array's `mb_s`; in the cloud, its size's `mb_s` (default 125 MB/s).
  A server has no I/O queue, so the image's reads and writes are a rate
  cap, not queued, and slow no request. A database's image goes
  through its I/O queue as its data does.
- **Data and its box are separate:** a database whose array is lost
  needs its box back (its image restored, or a reinstall), then its
  data restored.
- **Why the image pays:** v0.4's reinstall takes the box's
  `reinstall_time` (default 4 h). A 20 GB image over a 1 Gbit/s line
  moves in about 160 s; its restore takes the fixed start (30 min, 45
  untested) plus that, then the boot: well under 4 h.

## 13. The policy and its estimate

The policy is the centre of this part (owner's ruling): what, when, how
often, where, for how long, and what it costs, shown before the player
saves it.

```yaml
policies:
  - id: nightly-main
    what: data.main-data       # a data, a box's image (image.<box>), or copies.<policy>
    kind: incremental          # full | incremental | continuous
    full_every: 7d             # incremental: a full copy every 7 days
    method: image              # dump | image; a database's data only; default image
    every: 1d                  # full, incremental: 1h–7d
    at: "02:00"                # UTC
    where: [backups-1, removable.db-1]   # 1 to 3 targets; the first written, the others copied from it
    retention: 14d             # copies older are deleted, whole chains, locks permitting
    object_lock: 30d           # optional; object storage targets only
    throttle_mb_s: 50          # optional; how fast it reads at the source
    test_every: 7d             # optional; a restore test of the latest copy (section 16)
    test_into: db-test-1       # the box the test restores into
    carry_to: home             # optional; a site id; removable targets only (section 14.3)
```

A scenario may declare policies and existing copies in its starting
state; the player creates, changes and deletes them in play.
`policies` is a top-level block, after `architecture`. A policy's
starting copies are `copies: [{at, target, gb}]`: `at` before the
game's start and within the retention, `target` one of the policy's
targets, `gb` optional (the protected thing's size at the start);
each is a full copy, a chain of its own, at most 400 per policy.

**Retention is kept on each copy** as its expiry: set when the copy
is made, recomputed for a policy's copies when the policy is changed,
kept as it was when the policy is deleted. A chain is named by the
transfer sequence number of the run that made its full copy; a
starting copy's chain by a negative number. A later incremental run
may extend a starting copy's chain, as a run's full.

### 13.1 The settings

- **What.** A data, a box's image (a server or a database), or the
  copies another policy made (`copies.<policy>`: a second copy
  elsewhere, the 3-2-1 rule's other medium or off-site copy).
- **Kind.** `full` reads and stores everything; `incremental` stores
  what was written since the previous copy, and a restore needs its
  full copy and every link after it; `continuous` is point-in-time
  recovery (section 14.2). An image is always `full`.
- **Method, for a database's data:** `dump` (logical: read at
  100 GB/h; restored at 15 GB/h, a single stream) or `image`
  (physical: at the disk's and line's rates, both ways). Default
  `image`. A dump is cheap to take and slow to restore.
- **When.** `every` and `at`. A run starts at each tick where the
  seconds since the Unix epoch, less `at`, are a multiple of `every`
  (tick 0 included; a 7-day policy so runs on Thursdays). A run that
  would start while the previous one of the policy still runs is
  skipped and reported.
- **Where.** One to three targets, written in order (the first from
  the source, the others copied from the first): an object storage
  box (cloud or NAS), another database box, **the source's own box**
  (a local copy: fast, lost with it), or a site box's removable disks,
  written `removable.<box>`.
- **Retention.** How long copies are kept; a chain goes when its last
  link expires; a lock outlives retention.
- **Object lock.** Copies on an object storage target cannot be
  deleted before the lock expires.
- **Throttle.** The rate the run asks of the source, default the
  source disk's `mb_s`: fast holds the disk at peak, slow lasts longer.
  A dump asks the lower of the throttle and 100 GB/h.
- **Testing** (`test_every`, `test_into`): section 16.
- **Carrying** (`carry_to`, a site id): section 14.3.
- **Which settings go together** (refused otherwise, in the file and
  in `set_policy`): an image or `copies.<policy>` is `full`;
  `continuous` needs a `full` or `incremental` policy on the same
  data, and has one target; `full_every` only with `incremental`; no `every` with
  `continuous`; `dump` only of a data; `object_lock` needs an object
  storage target; `carry_to` needs a removable target; `test_into` a
  box of the source's kind, not the source.

### 13.2 The estimate

Saving a policy shows its **estimate**, projected from what the player
can see (the data's size behind `<box>.disk`, the copies' past sizes,
the sizes and line rates of the boxes involved):

| Line | How it is estimated |
|---|---|
| Space at each target | copies kept under retention × their size (a full: the data's size now; an incremental: the mean of its past runs, or 5% of the data a day until it has some, tuning default), against the target's free space |
| Storage money | that space × the target's price per GB-month (cloud object storage); none on owned disks |
| Egress | what leaves the cloud for a site, per run, at the egress price |
| Disk load at the source | the throttle against the source disk's `mb_s`, and the run's duration |
| Line load | the transfer's rate against the slowest line on the way, and its duration |
| Restore time | the restore's duration from the latest copy (section 15.2), at today's rates, no other transfer running |
| Worst-case RPO | the interval between copies, or the log segment for `continuous` |

The estimate is a projection, labelled so; the reports say what
actually happened. It reveals nothing hidden: no write rate, no copy's
usability, no other transfer's share of a line.

Its assumptions: the way is the one a run takes (between two boxes of
a site, its switch, 1,000 Mbit/s by default; leaving a site, its
internet line; between cloud boxes, a cloud line of 1,000); copies
kept = ⌈retention / every⌉, of which, for an incremental,
retention / `full_every` fulls; a continuous policy keeps no copies,
its space 5% of the data a day over the retention, its RPO 60 s; the
restore is from the first target, untested, over the whole chain, a
continuous one replaying a day's 5% more at 100 MB/s; egress per run
at $0.09 per GB, without the month's free 100 GB (the month's other
runs use it); a target's free space its capacity less what the box
uses now; a removable disk keeps one copy.

## 14. Runs and transfers

### 14.1 A backup run

A run moves a copy from its source to its first target, then from the
first target to each further one (each a **transfer** of its own,
started when the one before it completes). A transfer that finishes
ends in the next tick's run phase: the copy is made and the next one
starts then, so a save taken in any tick resumes.

- **At the source:** a workload class of 1 MB reads in the source's
  I/O queue, plus 2,000 ms of CPU per GB read on a database or server
  (compression, checksums; tuning default). A server's image is read
  at its system disk's rate, unqueued.
- **On the way:** a bulk transfer over the lines between source and
  target (none for a copy on the source's own box).
- **At the target:** a workload class of 1 MB writes in the target's
  I/O queue; a removable disk writes at its `mb_s`, unqueued.
- **Space:** a run reserves its expected size at the target when it
  starts (the data's size for a full, the writes since the last copy
  for an incremental: the data's size now less its chain's copies at
  the first target, never below 0; `image_gb` for an image); with less free space
  it fails "target full". **On a database box** the reservation and
  the copies kept there use the box's capacity, count in `<box>.disk`,
  and can make the database's own writes fail.

**Progress is tick by tick,** not fixed at the start. Each tick, a
transfer asks the source and the target for its **asked rate**, the
lowest of the throttle, its **line share** and the target's `mb_s`; it
moves the lower of what the two queues admitted of it that tick. A
backup at peak, competing with the customers' I/O, takes longer; one at
night does not. Its state is the KB still to move.

- **Line share:** a line's rate is split **equally** among the
  transfers crossing it that tick; a transfer's line share is the
  **lowest** of its shares on every line it crosses, multi-hop alike.
  A share one transfer cannot use is not handed to the others.
- **Order:** transfers are visited by start tick, then policy id, then
  target order, then a **transfer sequence number** (a counter of the
  transfers created in the game, saved), which no two share.
- **Bound:** at most 16 policies (the cap, measured), each with at most
  three targets, plus one restore or test per box at a time.
- **Its chain:** an incremental extends the latest chain at the first
  target while that chain's full copy is younger than `full_every`;
  otherwise the run is a full.
- **At a database target** the write class costs 2,000 ms of CPU per
  GB, as the read. A server's own box as a target, a server's image
  read, and a removable disk both ways are rate caps, with no class.
- **The lines a transfer crosses:** a site's switch between two boxes
  of the site, a site's internet line leaving or entering it, and one
  cloud line per pair of cloud boxes.
- **Unthrottled** (the default), a run asks the source disk's whole
  rate and so takes I/O from the customers, a little at night and
  much at peak: the throttle and the hour are the player's answer.
- **Changing or deleting a policy** stops its run in progress and
  frees its reservation; a change reports the run `stopped`, with no
  notice.

A run **fails and says so** when its source or a target does not serve
or cannot be reached, a target is full, or a line on the way is down:
no copy is made at that target, the reservation is freed. Each tick
the reasons are checked in the order `source_down`, `line_down` (the
way's sites cannot reach each other), `unreachable`; `target_full`
when a transfer starts. The first transfer failing ends the run; a
later one failing goes on to the next target, from the first. A run
**fails silently** under a broken backup (section 17): it reports
success with the size a good copy would have had, keeps that space,
and its copy is unusable.

**Run reports.** Each policy keeps its last 32 runs' reports: start
(a skipped run's scheduled time), end, size, and what the tool
reported: `succeeded`, `failed` with its reason and the target it
names, `skipped`, or `stopped`. A run that fails at a later target
reports `failed`, naming the first failure. A deleted policy's
reports go with it; its copies stay. A changed policy keeps its
reports. A skipped run's end is its start; a button run refused when
it is applied leaves no report.

### 14.2 Continuous backup: point-in-time recovery (owner's ruling)

`kind: continuous` ships the data's writes to the target as they
happen, closing a **log segment** every minute (default; an RPO of
about 1–2 minutes). It is one standing transfer whose KB to move grow
by the data's writes each tick and shrink as section 14.1 moves them.
It needs a full copy before it (a `full` or `incremental` policy on the
same data). Storage: every write within the retention.

- **The restorable window** runs from the oldest full copy within
  retention to the end of the last log segment shipped whole. A broken
  log segment (a broken backup's, section 17) ends the window that can
  really be restored at it, but is hidden as an unusable copy is: the
  window the tool reports runs over it, and a point-in-time restore or
  test whose replay crosses it fails `copy_unusable` and reveals the
  broken backup. Its start is computed from the
  copies (the oldest full copy of the same data since the log
  started), not saved. A starting-state continuous policy's log
  reaches back before the game's start.
- **The shipped log** is kept at the target per UTC day, dropped once
  the day's end plus the retention has passed (so up to a day longer
  than the retention).
- **When the target is unreachable,** or anything on the way fails,
  the source being down included, log segments pile up at the
  source, on its disk, counted in `<box>.disk`, until they can be
  shipped; a notice when shipping stops and one when it has caught up.
  A long outage can fill the database's disk.
- **A change** keeps the log, waiting and shipped, under the new
  retention, unless it changes `what` or the target: then the log is
  dropped and starts again. A re-save unchanged, the fix of a broken
  backup, so keeps the window.

### 14.3 Removable media (owner's ruling)

A site box may hold **removable disks** (a part kind, with `mb_s` and
capacity, bought for the box as v0.4's parts are; at most 8 in a box;
no wear-out life and no failure curve in v0.5); a policy names them
as a target, `removable.<box>`. One copy per disk; the policy rotates
as many disks as were bought. With `carry_to: <site>`, each written
disk is carried to that site by a **courier**, at the site's `travel`
time and cost (v0.4 §6.2; no contractor needed), and is then
**offline**: it survives ransomware and the first site's loss. A disk
with no `carry_to` stays in its box and is **online**: ransomware takes
its copy as any other's.

To restore from a carried disk, the courier first brings it back to
its box's site, at that site's `travel`; it is then read at its `mb_s`
in the box and the copy goes on over the lines as any other.

- **In the scenario:** `hardware.removable_disks: [{id, model}]` on a
  site box, at most 8.
- **Rotation:** a run writes a disk in its box large enough for the
  copy, a blank one first, else the one holding the oldest copy (that
  copy overwritten). No disk in the box fails it `unreachable`; none
  large enough, `target_full`.
- **The courier leaves when the run ends**, not when its disk is
  written, so a later target still reads the copy from the disk in its
  box.
- **Bringing one back:** when a carried disk lands and its box has no
  disk left, in it or on the way back, the courier brings back the
  disk holding the oldest copy among the others resting at that site,
  at the box's site's `travel` time and cost. With a single disk and
  `carry_to`, later runs fail `unreachable` until the player buys
  another: rotation needs two disks at least.

### 14.4 The backup button

**Backup** runs a policy now, outside its schedule, with all its
settings: before a risky change, or to try a new policy. Its target
is the policy's id; an id with no policy, a continuous policy, or one
whose run is in progress is refused `invalid_params` (path `target`).

## 15. The restore button

### 15.1 What it restores, and where

**Restore** takes a copy (or, for `continuous`, a point in time within
the restorable window) and restores it **into the box it came from**:
v0.5 has no placement, and call trees name boxes, so data cannot move
to another box. A restore into **another box** of the same kind, with
room for it, is a **restore test** (section 16), never a recovery. A
policy and a restore name the data, not the box, so v0.8's placement
can lift this without changing the format.

| Mode | What it does | While it runs |
|---|---|---|
| `full` | replaces the whole data (or image) with the copy; what was written since is lost | the box is `restoring`: it serves nothing |
| `partial` | restores only the share an event lost (an operator's deletion with a `share`) | the box serves; the lost share stays lost until the end |
| `point_in_time` | a full restore to a chosen time: a full copy plus the log after it | `restoring` |

The box must be up to restore data into it; a box down for a lost
array or encryption comes back first by its image or a reinstall
(section 15.4). A restore the box cannot take (down, no room, another
restore or test running there) is refused with its reason; the room
is checked when the restore starts only (the data's growth meanwhile
fills the disk as any growth does).

### 15.2 Its phases and its time

1. **Start:** a fixed 30 min (the research's range 15–60 min), as an
   end tick.
2. **Fetch** (carried removable media only): the courier's trip back,
   sent when the start ends, at the travel time and cost of the
   disk's box's own site, as an end tick.
3. **Copy,** tick by tick as section 14.1, from the copy's target into
   the box; for a `dump`, the asked rate is also capped at 15 GB/h.
   From an incremental, the whole chain (its size the chain's); for a
   point-in-time restore, the full copy from its target and then the
   log segments from theirs, one after the other.
4. **Replay** (point-in-time only): the log between the copy and the
   chosen time, at 100 MB/s asked of the box's I/O, tick by tick. Its
   size: the shipped log is kept per UTC day (section 14.2), so each
   day's KB are spread evenly over the part of that day the log
   covers (from the later of the day's start and the log's start to
   the earlier of the day's end and the end of the last log segment
   shipped whole), and the replay takes the share between the copy's
   point and the chosen time. A model approximation: a day's writes
   are taken as even, and counted on the day they were shipped. No
   log within that span, no replay phase.

- **At its end,** a `full` restore leaves the data the copy's size
  (the chain's, for an incremental) and a `point_in_time` one the
  copy's plus the log replayed: what was written after is lost. A
  `partial` restore leaves the size as it is.
- **An untested copy takes 50% longer:** the start is 45 min and every
  asked rate, a dump's 15 GB/h cap included, is divided by 1.5
  (surprises, missing credentials, version mismatch). A copy proved by a test restores at the nominal pace.
- **A partial restore** moves only its share of the copy's size; the
  start is not scaled.
- **An unusable copy fails the restore at its end,** its whole time
  spent, the data still lost; the player picks another copy.

### 15.3 Outcomes

- **Achieved RPO:** for a `full` or `point_in_time` restore, the time
  from the copy's point (or the chosen time) to the restore's start,
  over the whole data; for a `partial` one, from the copy's point to
  the loss, over its share. Shown in hours and GB: the share (1 for
  the whole data) × the data's size at the restore's start.
- **Achieved RTO:** from the loss to the restore's end.
- Both in a notice, the result and the validator's report; they settle
  the loss for customers (section 19) and the tier's objectives
  (section 18). The game keeps the last 64 restores' and tests'
  outcomes (its tick, the data, the mode, the copy's policy, test or
  not, succeeded or not, achieved RPO in seconds and GB, achieved
  RTO); the result and the validator's report list them, oldest first.
  An image restore makes an outcome as any restore; a reinstall,
  which restores no copy, makes none.

### 15.4 Bringing a box back

`restoring` is a new box state (section 5): the box serves nothing, as
a box down, billed as up; its phase, progress and expected end show.
The expected end is worked out again on every read of the state and
every frame, from where the restore stands, at its nominal rates from
now on (a paused one's as if the way came back now); the start
notice's is the first such figure. A carried disk still on its way
adds the rest of its trip, one resting at a site that site's full
travel time. A restore with a phase still to run that has no rate at
all (its way crosses a site with no internet line, or its box or its
copy's target has no disk) has no expected end: the state and the
frame leave it out, the command line says so, and the start notice
says its end is not known (its expected end field `none`). A line or
a box that is down keeps its rate for this figure.

- **An image restore** (restore on an `image.<box>` copy) brings back a
  server or database box whose array is lost or which ransomware
  encrypted: `restoring` while it runs, then the boot as after v0.4's
  reinstall, then up (a database empty of its data).
- **With no usable image,** the same button offers a **reinstall** as
  the source: the box's `reinstall_time` (cloud boxes gain the field,
  default 4 h), then the boot. The player's surface stays the two
  buttons.
- An image restore or a reinstall is offered only on a server or
  database box down for a lost array or encryption. Asked of another
  box, it is refused `invalid_params` on `what`; accepted, and its box
  no longer so when it applies, it fails `array_ok`.
- **On a site box whose array is lost,** an image restore or a
  reinstall needs no failed member left, as v0.4's reinstall does:
  failed disks are swapped first. Asked with a failed member left, it
  is accepted and fails `no_replacement` when it applies (what a lost
  array needs is hidden, as for `rebuild_array`). v0.4's
  `rebuild_array` on such a box stays as built; the image restore is
  the faster way.
- **From afar,** an image restore or a reinstall of a site box needs
  its console, as v0.4's `rebuild_array` does: the box reachable from
  the player and powered (its console, not its system). Otherwise it
  is accepted and fails `unreachable`; the listing never depends on
  it. A cloud box needs none. Once started, the reinstall does not
  depend on the way, and an image restore's copy pauses on it as any
  restore's (section 15.5).
- **An encrypted box** is `down` until an image restore or a reinstall
  ends; its array is not lost, so `rebuild_array` does not apply. Its
  record (encrypted, the work in progress) lives in v0.5's state
  section, for site and cloud boxes alike.

### 15.5 How it fits the engine's box states

- **Encrypted means it cannot run.** The engine's "can this box run"
  test is false for an encrypted box, site or cloud, checked before
  "a box with no site always can"; an encrypted box does not answer.
  So a restart is not offered, a power return does not boot it, and
  only the end of an image restore or a reinstall clears it.
- **Restart and resize are not offered** on an encrypted or
  `restoring` box. One already queued when the box became so fails
  with the reason `encrypted` or `restoring` (new action-failed
  reasons).
- **`rebuild_array` and the restore button exclude each other** on a
  box: each is refused while the other's work runs there.
- **A `restoring` box is judged by its power only:** the engine leaves
  it as it is unless it loses power (its site off, or every power
  supply failed); its array being lost does not stop an image restore,
  which remakes it.
- **What events do to a restore in progress:**
  - power lost at the box: the restore **fails** (a notice, the copy
    untouched), the box back in the state it had before (up for a data
    restore; down for an image restore or a reinstall, which start
    only on a box down); the player starts it again once the power is
    back;
  - ransomware encrypting the box, or deleting the copy it reads: the
    restore or the test **fails**, reason `ransomware`; a box it
    encrypts is left down and encrypted, not in its earlier state.
    This holds for an image restore and a reinstall too: the attacker
    is still in, and the player starts again;
  - a cloud region's outage reaching the box: treated as power lost,
    the restore fails. The outage changes a cloud box's **reach**, not
    its state, so it never overwrites `restoring`;
  - the box's array lost during a data restore: it fails; during an
    image restore, it carries on;
  - a line down, or the copy's target down or unreachable: the restore
    **pauses**, moving nothing, and carries on when the way is back;
    the start, the courier's trip and the replay are not paused by
    lines;
  - a disk failing without losing the array: it carries on.
- **An image restore's end** applies v0.4's reinstall effects to a site
  box's array: every member in sync, its loss recomputed. If a member
  failed beyond the array's tolerance meanwhile, the array is lost
  again and the restore fails. Otherwise the encryption is cleared and
  the box boots when it can run.
- **While `restoring`,** the box's queues serve the restore's own
  classes at the box's full capacity and reject everything else: every
  call and every other workload fails there as at a box down.

## 16. Restore tests

A restore test is the restore button aimed at another box of the
source's kind, or a policy's `test_every` and `test_into`. It runs as
a restore (section 15.2) into that box, which keeps serving its own
data; the test's copy uses its space while it runs and is discarded at
the end; the source is not touched. An image test needs a spare box:
it is `restoring` during the test and comes back as it was. A test
tells the player:

- whether the copy is **usable** (hidden until then), marking it
  proved, or failed;
- its **measured duration**: the RTO the player can expect.

A test or a restore that finds an unusable copy **reveals** the broken
backup that made it (section 17).

## 17. Data-loss events and the broken backup

| Event | Effect |
|---|---|
| `data_deleted` | an operator's mistake: one data lost (`target: data.<id>`), whole or a `share`; told unless `noticed: false` (default told); copies elsewhere untouched; every disk of an array alike (a mirror copies the deletion) |
| `ransomware` | every data and copy lost, shipped logs included, except copies under an object lock and carried removable disks; every server and database box encrypted, down until its image is restored or it is reinstalled |
| `region_outage` | every cloud box stops serving and cannot be reached for a duration, its state unchanged; with `data_lost` (default false), their data, copies and logs are gone |
| `backup_broken` | names a `target`, `data.<id>` or `image.<box>`: every policy on it, including any created while the event is active, makes unusable copies that report success |
| disk failure | v0.4's part failures; a lost array now loses the data on it where data is declared |

- **A lost data** leaves its box serving with nothing in that share:
  that share of the calls at the box fails until a restore. **A lost
  share does not shrink the data's size,** so a silent loss does not
  show on `<box>.disk`.
- **The broken backup's states:** **active** from its time;
  **revealed** when a test or a restore meets a copy it made (a
  notice); **ended** when the player re-saves any policy on its target
  after it was revealed: the fix is the policy's, as GitLab's was its
  tool's configuration. Re-saving before the reveal changes nothing.
  Whether a backup is broken is always the game master's event, never
  a random draw. **Revealing:** a test or a restore that meets an
  unusable copy of the target (the copy it reads, a link of its
  chain, or a broken log segment its replay crosses) reveals every
  broken backup active on that target.
- **A continuous policy under a broken backup** ships broken log
  segments, kept as tick ranges, from the event's time until it ends;
  they are hidden as an unusable copy is (section 14.2).
- **The shipped log under ransomware:** a continuous policy's log at
  its target is lost, except the segments closed within the policy's
  `object_lock` before the attack (none without a lock); the log then
  starts at `attack − object_lock`, and each UTC day's KB keeps the
  part of the day kept, in proportion (the log's KB are spread evenly
  over the day, as a restore's replay reads them). The log waiting at
  the source is lost with its data. **Under a region outage with
  `data_lost`,** a log shipped to a cloud target and one waiting at a
  cloud source are lost whole, as the region's copies are, locked or
  not; a log lost at its target starts again at the outage's start.
- **The broken log's ranges:** each log segment shipped while a broken
  backup is active or revealed on its data is kept as its minute,
  `[close − 59 s, close]`, joined to the range before it when they
  touch; segments written before the event and shipped after it are
  broken too (the tool ships them).
- **A lost waiting log leaves a hole:** shipping resumes from the next
  segment written, and the window reported and restorable spans the
  segments lost (the log keeps day totals, not segments). Known limit,
  section 31.
- **A slow corruption** (`data_deleted` with `noticed: false`) raises
  no notice; customers' tickets are its only sign. **Copies taken after
  it hold the corruption:** restoring them gives back none of the lost
  share; only a copy from before the loss does, so retention long
  enough to reach back is what saves it.
- **Not events:** an unreachable or full target follows from sites,
  lines and capacity.
- **Rates for the game master's tuning notes:** an operator's deletion
  about once in 3 years; ransomware reaching the backups about 2% a
  year for a small SaaS; a multi-hour outage of a cloud region about
  0.3 a year (assumptions and derivations from the research).
- **How the player learns of a loss:** a notice for an operator's
  deletion (the team knows what it ran), ransomware (a ransom note)
  and a region's outage (the provider).

## 18. RPO, RTO and service tiers (owner's ruling)

A data may carry its tier, `targets: {rpo: 1h, rto: 4h}`, the
business's requirement, shown to the player. The objective kinds
`rpo_met` and `rto_met` (on one data, or by default every data with
targets) judge each loss **when it is settled** (section 19):
`rpo_met` fails if the achieved RPO exceeds the target, `rto_met` if
the achieved RTO does; a loss settled without a restore fails both.
Each passes at the game's end if no settled loss failed it and no loss
is still unsettled. Both judge the whole game (they take neither `on`
nor `during`) and take an optional `data`: a settled loss that failed
fails the objective at the next judging point, a loss still unsettled
at the game's last tick. Anchors: a nightly copy gives an RPO of 24 h; log
archiving 1–2 min; a managed database's point-in-time 5 min.

No database replicas in v0.5 (v0.9's). A RAID mirror is the replica
v0.5 has, and it copies the deletion.

## 19. What customers feel

- **While restoring,** the box serves nothing (downtime, as any box
  down). **A lost share** fails that share of the calls at the data's
  box (its classes' admitted share × `1 − share`); a database brought
  back empty by its image has lost its whole data until restored.
- **The data lost is a shock,** given once per loss, at the minute the
  loss is **settled**: the end of the restore that covers it, or, with
  no restore, `settle_after` after the loss (a top-level scenario
  field; 72 h, tuning default). A
  restore covers every loss of the data since its copy's point; their
  shares add up, capped at 1, as the share it puts back.
- **At the deadline:** a covering restore already running holds the
  settling until its end; if it succeeds, the loss settles with its
  RPO, if it fails, without a restore. A restore started after the
  loss settled settles nothing more: it puts the data back for the
  calls and reports its achieved RPO and RTO.
- **Its size:** a restore gives **one** shock for the losses it
  settles, `b = min(1, hours_lost / 24 × share)`, `hours_lost` its
  achieved RPO's hours and `share` its achieved RPO's share: 1 for a
  `full` or `point_in_time` restore (the whole data goes back to the
  copy, everyone's work since with it), for a `partial` one the shares
  of the losses it settles, added, capped at 1. Losses it covers that
  were settled already add nothing, and a restore that settles no new
  loss gives no shock. Each loss settled
  without a restore gives its own shock, `b` = its share. An achieved
  RPO of 0 gives `b = 0`: settled, judged by the tier's objectives,
  and felt by no one.
- **Who:** every active segment with a journey whose call tree has a
  step at the data's box; a segment not yet active feels nothing.
- **Its input to the customer model:** a new field of the minute's
  inputs, the minute's loss `b`, read whether or not the minute has
  traffic, and applied **after** the minute's fades and stock move.
  When `b > 0`: `asymmetric_stock` sets `S ← S · (1 − b/2)`; `peak_end`
  does the same to its stock, raises its worst episode to `max(P, b)`
  (not scaled by who was there: everyone's data) and adds one
  grievance. Tickets: each of the segment's `n` customers raises
  `b × tickets_per_hour` (an hour's tickets at full dissatisfaction,
  scaled by `b`; tuning default), arriving one ticket delay after the
  minute; no mentions. **`b = 0`
  changes nothing in any model**, so with no loss every earlier replay
  stays. Several shocks in one minute apply one after the other, in
  loss order (a restore's at its earliest loss).
  Salesforce's NA14 (five hours of data lost) is the shape.

## 20. Money (owner's ruling)

- **Cloud object storage:** per GB-month on the month's mean stored
  size, averaged from the daily batch and charged with the hosting on
  the 1st: at each 00:00 UTC tick, before the queue phase, the size
  stored then is added to the month's GB-days; the mean is those
  GB-days over the month's days (a month begun mid-way so pays its
  share), the charge rounded down to the micro-unit. $0.023 by default
  (a big cloud's hot tier); a game master
  may offer a specialist at $0.008 or an infrequent-access tier at
  $0.0125. No request fees in v0.5.
- **Egress:** data leaving the cloud for a site, $0.09 per GB after
  100 GB free each calendar month, charged as it moves: booked at
  each transfer's end, done or failed, and at each 1st 00:00 UTC for
  what moved before it, with the source box as subject; nothing for
  what stays within the free GB; into and
  within the cloud, free.
- **On a site:** a NAS $300 (2-bay) to $600 (4-bay) without disks, a
  hard disk about $45 per TB, as hardware catalogue models; removable
  disks as parts; a courier's trip at the destination site's `travel`
  cost.
- **Tests** cost their load and transfer; policies are free.
- New ledger kinds: `storage`, `egress`, `courier`.
- No minimum-retention penalties or retrieval fees.

---

# Common to both parts

## 21. The player view, observables, actions and the API

### 21.1 Seen without monitoring

- **A lane exists, and nothing else:** its source, its name (segment,
  journey, workload, third party labels) and its route (the boxes and
  lines it crosses, in call order). Lane dots are decorative, marked
  not monitored.
- **Host metrics** (`host_metrics_basic`, per box): `cpu` and `mem` on
  servers and databases, each the box's whole load. Object storage,
  cloud or NAS, has no CPU queue and no memory model (section 11.5), so
  it has no `<box>.cpu` or `<box>.mem` observable: an alert rule, a
  history request or a scenario's condition naming one is refused
  `unknown_observable`, as any name the game lacks. **New: `<box>.disk`**,
  the share of a data-holding box's capacity in use (a database that
  declares `data`, a NAS, and, when a backup can run, every database;
  copies kept there included; a whole percent rounded half up, never
  above 100; "no data" when down or unreachable). Cloud object storage
  has no capacity to fill; its stored size shows on the bill. **A box
  restoring data counts as up** for all three: it runs, and its
  readings show the restore's own load and its disk filling. During
  an image restore or a reinstall, its system being remade, it shows
  "no data", as a box down.
- **The backup tool's own reports,** granted by the game as the
  player's actions' progress is: each policy, its estimate and its next
  run; each run's report (start, end, size, succeeded or failed with
  its reason; an incremental run's size, the tool's own report, hints
  at the write rate, accepted as such); each copy (what, point in time,
  size, where, locked until, proved, failed test or untested); each
  continuous policy's restorable window and its shipping state
  (shipping, or stopped from the `shipping_stopped` notice until the
  `shipping_caught_up` one); a policy's broken-backup mark while a
  broken backup on what it protects is revealed and not yet ended
  (section 17: the player was told by the critical notice, so the mark
  reveals nothing hidden; never while it is only active); each
  removable disk's copy and site; each restore's and test's phase, progress, expected end
  and outcome, a test told apart from a restore; a
  data's tier targets.
- **The bill:** the storage, egress and courier lines. **Before the
  1st,** the costs block shows cloud object storage's charge so far as
  a month-to-date estimate (the month's stored GB-days so far × its
  price), marked as an estimate, beside its price per GB-month.
- **A box's data by name:** the player view lists each data a box
  holds (`data.<id>`, its label); a data's size stays the omniscient
  view's, the DISK gauge giving the share in use.
- **An encrypted box is marked** (`encrypted: true` on the box in the
  player view) from the tick the ransom note is given, until an image
  restore or a reinstall clears it: the player learns it from the note,
  so the mark reveals nothing hidden. v0.4's `cause` stays omniscient.
- **A run's progress share** while it runs (the KB moved over its
  expected size), as a restore's is, both the backup tool's own report;
  a continuous policy shows its restorable window instead. A
  transfer's line share and rate stay hidden.

### 21.2 Hidden without monitoring

Which journey requires which; weights; every rate, volume, latency,
error or blocked count; per-call costs; a workload's driver and
schedule; a third party's lost events; the disk's busy share
(`<box>.io`, v0.6's disk sensor); the data's write rate as such; a
transfer's share of a line; whether an untested copy is usable; how far
a slow corruption has spread. Journeys failing or blocked show only
through the business signals (customers, tickets, social), as today.
Which sensor reveals what of a lane is v0.6's.

### 21.3 Actions

- **New:** `set_policy` (create, change, delete a policy; re-saving it
  is also the fix of a revealed broken backup), `backup` (a policy
  now), `restore` (a copy or a point in time, with its mode, into its
  box; into another box, a test; on an image, or a reinstall, to bring
  a box back). Each is a player action under v0.2's rules, listed in
  `availability.actions` and unlockable as any other. In a game
  without the durability section (section 22) they do not count
  toward `more_locked`, having nothing to act on, as the hardware
  actions without a hardware block. `set_policy` is listed once,
  target `""`, target kind `policy`, matching any id; its parameters
  are all optional, enums carrying their values.
- **The policy offer** (spec D542), `set_policy`'s listed entry, as the
  restore offer is `restore`'s: its bounded parameters carry their
  bounds (`min`, `max`, `unit`; `where` its most targets), and
  `every`, `full_every` and `test_every` the values the editor offers
  (the server still takes any value within the bounds); then, as its
  parameters' choices, exactly what `set_policy` would accept in the
  game's state now: each `what` (each data, each server's and
  database's image, each policy's copies) with the kinds, the methods,
  the targets and the test boxes it may take and its source disk's
  rate (the throttle's default, the figure the estimate already
  shows); the sites a removable target may be carried to; the policy
  cap and whether the game holds that many. A test box of
  `copies.<policy>` is one of the kind of the box holding what that
  policy protects, not that box, and `set_policy` checks it so.
- **Changed:** `restart` and `resize` are not offered on an encrypted
  or `restoring` box; `rebuild_array` is refused while the restore
  button's recovery runs on the box, and the restore button while
  v0.4's own work does.
- **The resize offer shows current disk usage** (owner's ruling).
  Beside each size the player may resize to, the offer shows the box's
  disk in use (copies kept on the box included) against that size's
  disk, from the `<box>.disk` reading the player already sees (its
  last minute: its whole percent × the box's disk / 100), never from a
  hidden figure, and **marks the sizes
  whose disk cannot hold it**. CPU and memory are not annotated. A
  marked size is refused; the server's refusal stays the backstop:
  code `disk_too_small`, path `size`, the message naming the box, the
  size and its disk. When `<box>.disk` shows "no data" (the box down
  or unreachable) nothing is marked, and the server still refuses a
  disk too small.
- v0.4's hardware actions buy disks, removable disks and a NAS. The
  player has no action on the game master's workloads.
- **`set_policy`'s shape.** Its target is the policy's id. A creation
  sends `create: true` beside the settings; on an id that has a policy
  it is refused `policy_exists`, so a new policy never overwrites one.
  Without `create`, an existing policy is changed, its settings
  replaced whole by those sent (as a creation takes them). A delete is
  `params: {delete: true}` and nothing else. A change or a delete on
  an id with no policy is `invalid_params` (path `target`); `delete`
  beside a setting or beside `create` is `invalid_params` (path
  `params.delete`).
- **Deleting a policy** stops its runs; its copies are kept until
  their retention (and any lock) ends, then deleted as before, a disk
  on a courier's way landing as planned; a continuous policy's log
  goes with it (its waiting segments and its shipped log); the delete
  confirmation says so.
- **The estimate of an unsaved policy** is a read-only request,
  `POST /v1/games/{id}/policies/estimate`, taking `set_policy`'s
  parameters and answering the estimate's lines (section 13.2). No game
  time moves and nothing is saved; it is refused as `set_policy` would
  be for invalid parameters (`invalid_params`). The UI sends it after a
  short pause in editing; its delay is the design's. It takes no
  `delete`; a `create` changes nothing in it. Its body is `{target?,
  params}`: no `target` is a new policy, a given one the policy it
  would replace (an id with no policy reads as a new one); `delete`
  is refused `invalid_params` on `params.delete`, and the request is
  refused `action_unavailable` while `set_policy` is not listed. The
  CLI's `game estimate` sends it.
- **The restore offer,** the listing's `restore` entry for each box
  holding data (and, from section 15.4, each box down for a lost array
  or encryption), carries as its parameters' choices: the copies of each `what` on the
  box (point in time, size, target, locked until, proved, failed test
  or untested, on a carried disk and its site), each continuous
  policy's restorable window, the modes that apply (`partial` only for
  a data with a lost share the player was told of; a silent corruption
  offers none), the boxes that can take a test (same kind, up, with
  room, not the source), and on a box down for a lost array or
  encryption, an image restore (when a usable-looking image copy
  exists) and the reinstall, with its duration (`reinstall_seconds`,
  the box's `reinstall_time`; spec D545).
- **The restore's parameters.** `what` (`data.<id>` or
  `image.<box>`); `mode` (`full`, `partial`, `point_in_time`), for a
  data only, optional, `full` when absent, `partial` never with `into`;
  the copy, named by `policy` (its policy), `at` (its point in time,
  an instant as the API writes every other) and `from` (its target); for
  `point_in_time`, `policy` is the continuous policy, `at` the chosen
  time within its window, and `from` the target of the full copy read
  first, the latest full copy of the data there at or before `at`;
  `into`, a test's box. A reinstall names no copy (`what:
  image.<box>` alone). A copy the box does not hold, a time outside
  the window or a mode the offer does not list is `invalid_params` on
  that parameter; a copy gone when the action applies fails it, reason
  `copy_gone`.
- **Refusals** (each with its code and the path it names: the action's
  target, `target`, or a parameter, written `params.<name>` in the
  refusal's path,
  as `invalid_params` writes it, so `disk_too_small`'s path is
  `params.size`; an action's parameter refusal comes after
  `invalid_params` and before `already_pending`):

| Code | Path | When |
|---|---|---|
| `policy_exists` | `target` | a creation (`create: true`) on an id that has a policy |
| `too_many_policies` | `target` | creating one past the policy cap |
| `box_down` | `target`, or `into` for a test | restoring data into a box that is not up |
| `no_room` | `target`, or `into` for a test | the restore's or the test's box lacks the space |
| `restore_running` | `target`, or `into` for a test | a restore or a test already runs on the box; also `rebuild_array` while one does |
| `hardware_work` | `target`, or `into` for a test | v0.4's own rebuild or reinstall runs on the box |
| `disk_too_small` | `size` | a resize to a disk smaller than the data |

Other malformed parameters are `invalid_params`, as today. The API's
error codes list every code of this table (spec D545).

### 21.4 Notices

| Kind | When | Fields |
|---|---|---|
| `backup_failed` | a run fails and says so | policy, target, reason (`target_full`, `unreachable`, `source_down`, `line_down`) |
| `shipping_stopped` | a continuous policy's target becomes unreachable | policy, target |
| `shipping_caught_up` | its waiting log segments are shipped | policy |
| `test_finished` | a test ends | policy or copy, box, usable, duration |
| `restore_started` | a restore or a test starts | box, what, mode, copy or point, test or not, expected end (`none` when not known, section 15.4) |
| `restore_paused` | a line or the copy's target goes down | box, reason (`line_down`, `unreachable`: the copy's target down or unreachable) |
| `restore_resumed` | the way is back | box |
| `restore_finished` | a restore ends well | box, what, achieved RPO (hours, GB), achieved RTO |
| `restore_failed` | a restore fails | box, what, reason (`copy_unusable`, `power_lost`, `region_outage`, `array_lost`, `ransomware`); the copy it read (policy, from, at), absent for a reinstall (spec D545) |
| `box_encrypted` | ransomware encrypts a box (the ransom note) | box |
| `data_lost` | a data is lost and the team is told | data, cause (`data_deleted`, `ransomware`, `region_outage`, `array_lost`), share |
| `region_outage` | a cloud region's outage starts | until |

A test or restore that meets an unusable copy is how a broken backup
is revealed. A slow corruption raises none. A `test_finished` whose
copy is unusable and every `restore_failed` are critical, so the
player is told at once; a usable test's is info.

v0.4's `action_failed` also says why an accepted restore changed
nothing when it applied: a refusal's code met then (`box_down`,
`no_room`, `restore_running`, `hardware_work`), `copy_gone`,
`array_ok`, `no_replacement` or `unreachable` (section 15.4), as
restart and resize say `encrypted` and `restoring` (section 15.5). Its
text names the action and the reason in words; "could not reach" is
said for `unreachable` only.

### 21.5 The omniscient view and the stream

- Per call (one lane on one line): calls offered and admitted per
  second, as minute means.
- Per journey `.rate`, `.apdex`, `.error_rate` and the new `.blocked`;
  per workload `workload.<id>.rate`, `.success`; per third party
  `third_party.<id>.lost` (section 10); per I/O box its I/O busy share and backlog;
  per data its size, its lost share and its copies' usability; per
  transfer its rate and line shares. These last are a `durability`
  block of the omniscient document and frame, not observables: no
  alert rule, history request or scenario condition names them.
- A `lanes` block in the omniscient stream, one entry per call each
  minute, keyed by source kind (`segment`, `internal`, `third_party`),
  source, journey, step id and the line's two ends: a display feed,
  not observables. `internal` is a workload with no `source`,
  `third_party` a workload whose `source` is that third party; a
  workload's entry names the workload in the journey's place. Each
  frame carries the latest whole minute's means; before the first
  minute ends they are null. The block is present only on a map with
  something of this version (a third party, a workload, a data,
  object storage, a `requires`, or a call tree no v0.4 map could
  write), so earlier maps' streams keep their bytes. The player
  view's lanes are on every map, an earlier one's included.
- The box `cause` (v0.4 §5) gains `encrypted`.

The API schema, the stream schema and the UI's generated types carry
every field above; the box state's listed values gain `restoring`.

**The names, as built.** Player view: `lanes[]`, each `{source: {kind,
id, label}, journey, workload, label, route: [{step, box, from,
depth}], monitored}` (`journey`, `workload`, `label` and `from` left
out where they do not apply; a segment's single journey has no id, so
its lane has neither `journey` nor `label`);
`third_parties[]` `{id, label}`; on a box, `capacity_gb` and `data[]`
`{id, name, label}` (`name` is `data.<id>`); the gauge `metrics.disk`;
in the costs block, per box `price_gb_month`, `month_to_date`,
`estimate`. The listing's policy offer: `ListedAction.policy`, and
on `set_policy`'s params `min`, `max`, `unit`, `max_items` and
`presets` (spec D542). The listing's resize offer: `disk_in_use {percent,
used_gb, disk_gb}`, and `too_small` on each size it marks. The
omniscient stream: `omniscient.lanes[]` keyed `source_kind`,
`source`, `journey`, `step`, `from`, `to`, with `offered` and
`admitted`.

**Part two's names, as built.** Player view: a `durability` block,
present in a game with the durability section (section 22), holding
`policies[]` (settings, `saved`, `estimate`, `next_run`, `running`
with its `progress`, `window`, `reports[]`; `shipping` on a
continuous policy and `broken` once revealed, spec D543), `copies[]` (`test`:
proved, failed or untested, never usability), `restores[]` (phase,
progress, `paused`, and the copy it reads as its parameters named it,
`policy`, `from`, `at`, absent for a reinstall; spec D545),
`restore_outcomes[]` (with the same `policy`, `from`, `at`),
`disks[]` (removable disks
and where each is) and `egress` (`used_gb`, `free_gb`, `per_gb`,
`charged`: the month's counter beside the bill, the bill itself
unchanged); on a box, `encrypted`. The listing's restore offer:
`ListedAction.restore`. Omniscient: `omniscient.durability` with
`data[]` (`gb`, `lost_share`), `copies[]` (`usable`) and
`transfers[]` (`asked_rate_mb_s`, `moved_rate_mb_s`, `lines[]` with
each line's `share`). Each frame of such a game carries a
`durability` block (runs' progress, restores' phases, a test told
apart, expected ends, windows); a
game without the section has none, so earlier streams keep their
bytes.

## 22. State and saves

Every new part of the state is an optional section, present only when
the scenario uses what it holds, decided from the scenario alone; an
absent section writes nothing.

| Section | Holds | Present when |
|---|---|---|
| gates | each gate journey's success of the previous tick: per segment, its gate journeys; then the running pushes' copies (below); then each journey that `requires` another, its blocked requests summed in the current minute (`Σ β_j`, behind `.blocked`) | a journey `requires` another |
| back edges | each back-edge class's caller's admitted calls of the previous tick: per segment, its journeys, their steps in order; then the running pushes' copies (below); then the workloads', per workload in scenario order, its steps in order | the calls graph, workloads' calls included, has a cycle |
| workloads | each workload of the scenario: its arrivals and its successful arrivals summed in the current minute (behind `.rate` and `.success`); each third party: its lost events summed in the current minute (`third_party.<id>.lost`) | a workload or a third party exists |
| I/O backlog | each I/O box's I/O queue backlog (0 while the box does not serve, dropped with its processor's when it changes state): a box whose kind has I/O that a step with `io_ops` reaches; when a backup can run, every box whose kind has I/O | a step has `io_ops`, or a backup can run: the scenario declares policies, or makes `set_policy`, `backup` or `restore` available or unlockable |
| data | each data's size and its writes summed in the current minute; on cloud object storage, the month's stored GB-days | a box declares `data`, or object storage exists |
| durability | everything of part two below | see below |

The sections follow v0.4's last (its hardware section) in the table's
order; segments, journeys, workloads and third parties in scenario
order, so every count is fixed by the scenario, except the running
pushes' copies. A backup run's own state is the durability section's.

**The running pushes' copies** in the gates and back edges sections:
the number of running pushes, then each running push in the order of
the running list (the marketing pushes section's), whatever started
it (an event, one occurrence of a background event, or an offer), its
own copy of each gate journey (gates) or each back edge (back edges) of
its target segment's journeys, in the segment part's order. A push's
gate copies are set to 1 and its back-edge copies to 0 when it starts.
The decoder matches the copies to the running list by position and
refuses a save whose number differs from the running list's.

**The durability section is present** when the scenario makes
`set_policy`, `backup` or `restore` available or unlockable, or
declares policies, an explicit `image_gb`, data targets,
`settle_after`, object storage, or an event of kind `backup_broken`,
`data_deleted`, `ransomware` or `region_outage` (a scenario with a
loss and no backups still has losses to settle and boxes encrypted;
a region outage's end is kept there even without `data_lost`). The
default image does not make it present. It holds:

- policies, with when each was last saved, and each policy's run
  reports (a count, then each);
- copies: policy, what, target, point, size, chain, expiry, lock
  end, usable (hidden), proved or failed;
- the next transfer sequence number;
- the restores and tests in progress, then the last 64 outcomes
  (section 15.3);
- transfers in progress (runs, second-target copies, tests,
  restores): phase, the phase's end tick or KB still to move, the
  reservation;
- per data: each loss not yet put back by a restore, unsettled or
  settled (its tick, share, `noticed`, whether a restore in progress
  covers it, and its settling: settled, with a restore or not, the
  achieved RPO and RTO, `b`); then whether a settled loss failed its
  `rpo_met`, then its `rto_met`;
- continuous policies: the KB waiting at the source, the restorable
  window, the broken log-segment ranges within retention (as tick
  ranges);
- removable disks: where each is, the copy it holds, and the courier
  trips in progress with their arrival tick;
- each broken backup event: active, revealed or ended; then the tick
  the region outage in progress ends (0 for none);
- the month's free egress used;
- per box: encrypted, and an image restore or reinstall in progress
  (which of the two, the box's state before it, always down, and for
  a reinstall its start and end ticks; an image restore's transfer is
  the restores' own).

**A decode check** after the durability section, matching v0.4's "up
and unable to run" (checked before that section is read): a box
decoded `up` while encrypted, or `restoring` with no restore in
progress, refuses the save.

## 23. Validator

New warnings, each with a fixture:

- the topology: a circular dependency (its boxes and journeys); a box
  or a line nothing uses (unless a workload or a policy gives it a
  role); a heavy hitter (section 11.6);
- durability: a data with no policy (`data_no_policy`, which then
  raises no tier warning); a tier no policy could meet (`tier_unmet`:
  no single policy on the data has both a worst-case RPO within the RPO
  target and an estimated restore within the RTO target, a restore that
  cannot end failing any RTO); a policy whose estimate exceeds its
  target's free space (`estimate_over_free_space`, bounded targets
  only, object storage having no bound); a `carry_to` that is not a
  site (`carry_to_not_site`, a defence only: stage 3 refuses such a
  scenario first, so a valid one never raises it).

New refusals: a conditional event naming `<box>.cpu` or `<box>.mem` on
object storage (`unknown_observable`, section 21.1); a cost on a
resource the box's kind lacks, `writes_kb`
at a box that declares no `data`, a step at object storage without
`io_ops` (section 11.2); a call tree
broken by the rules of section 7.1 (an unknown `from`, a `from` to a
later step, a duplicate `id`, a call with no line, a tree starting at
a box that cannot start it); a `requires` cycle or across segments;
caps exceeded.

The validator's report adds, on the idle run, a `durability` block:
each loss the data still carry at the run's end (one a restore put
back is gone) with its data, time, share, whether and how it was
settled, its achieved RPO and RTO (null when no restore settled it;
the idle run makes no restore, so a settled loss there reads null and
fails its tier) and its shock; each tier objective's outcome
(`rpo_met`, `rto_met`); the restores and scheduled tests that ended,
with their outcomes. It adds the omniscient figures
of section 21.5 for the author: per run an optional `map` block (per
journey that `requires` another, the most blocked in a minute; per
workload, its lowest minute's success; per third party, its events
lost in all; per I/O box, its highest busy share and backlog at a
minute's end; an I/O box is one a step with `io_ops` reaches, every
box whose kind has I/O when a backup can run: the scenario has a
policy, or offers `backup` or `set_policy`), and an optional
top-level `loads` block (each source's shares at each box two or more
sources call).

A box or line counts as used when a call tree crosses it or traffic
enters through it, or a policy reads from it or writes to it, or a
policy's copies cross it on the way from its source to its targets.

## 24. Scenarios, the game master and the playtester

- **The v0.5 reference scenario:** the owner's worked example (six
  boxes), a gated login, a nightly workload, a payment provider's
  inbound events, three segments; with data, a policy to set, and a
  data-loss event. It sets the v0.5 performance budget's reference.
- **A cap scenario,** every cap full, for `make bench`.
- **The game master's guidance** (`scenario-writing`, its tuning
  notes, the generated catalogue):
  - naming boxes (`api-gateway-1`, `db-auth-1`) as guidance only;
  - the memory and I/O arithmetic of a heavy journey;
  - **data growth:** set the start size and `writes_kb` so the yearly
    growth lands near 100 MB per active user per year (range
    12–1,200 MB), index overhead included;
  - the data-loss rates of section 17, and tiers that match the
    business each data serves;
  - the disk models' `iops` and `mb_s`, and lines' `mbps`, added to the
    hardware catalogue with sources (`hardware-catalogue`).
- **The player's reference** (`player-cli`) and the playtester's skill
  learn the new actions, observables and notices.
- The generated references (the scenario catalogue, the hardware
  references, the player reference, the schemas, the UI's types) are
  regenerated, never edited by hand.

## 25. The UI: what v0.5 adds (for ux-writer)

ux-writer designs v0.5's screens from two inputs, written as
behaviour, not screens:

- **More boxes:** section 17 of the
  [topology and call trees document](../../topology-and-call-trees.md)
  ("For ux-writer: what the player sees and does that is new"): any map
  of boxes and lines up to the caps, and the layout rule's reading for
  trees, several entry boxes and cycles; the three box kinds; third
  parties as nodes on the map's edge; lanes per traffic source,
  labelled, scaling by aggregation with no lane ceiling; what shows
  without monitoring; `<box>.disk`; the warnings the design may
  surface.
- **Data durability:** section 16 of the
  [data durability document](../../data-durability.md): the policy
  editor and its live estimate, with the data's tier beside it; the
  two buttons, the restore modes and the `restoring` state with its
  phases; image restores and reinstalls; tests; run reports, copies,
  achieved RPO and RTO; carried media; the notices; the bill's new
  lines; what stays hidden.

**The more-boxes design is done and accepted by the owner** (its
specimens in `ui_ux/specimens/*-v05.html`; the handoffs under
`ui_ux/screens/` and `ui_ux/flows/`). What it settles that this
document relies on:

- the map is laid out from the architecture alone, a box's column its
  call depth (forward calls only); sites packed in band rows, the cloud
  last; no zoom, a compact box form and scrolling;
- third parties are first-column nodes; a line whose calls only run
  back is drawn as an arc marked "calls back";
- **lanes** are a second map view, strands along the lines, one per
  group, coloured by segment (default) or journey: **three lane hues,
  the rest sharing "Other customers"; internal and third-party traffic
  told apart by pattern in a neutral ink,** at most six strands a
  line; a lanes panel shows one route at a time, with a reading slot
  marked not monitored (v0.6's hook). **The player does not choose the
  lane colours** in v0.5: showing a route is enough;
- the Box tab's DISK gauge, its Data part naming each data, its disk
  usage chart; a backups place on every box kind, filled by the
  durability part;
- the resize dialog and the costs block as section 21 says.

**The backups design is in progress** in ux-writer's worktree, from
the durability input above; the build plan's backups UI chunks wait
for it. **The omniscient view in the UI is not in v0.5:** its readings
are designed but not built; it stays unscheduled. Interface decisions
are ux-writer's; the owner reviews through component specimens before
integration. Every new term on screen comes from the lexicon.

## 26. Quality, performance and limits

- **Tests:** a golden case or a unit test for every rule of sections
  7–11 and 13–19; v0.1–v0.4 golden replays unchanged; a save
  round-trip with every durability item in flight (a run, a restore at
  each phase, a courier on the way, an encrypted box, an unsettled
  loss); the decode check's refusals; E2E parity extended to the new
  screens.
- **Performance budget:**
  - every earlier scenario keeps its budget (≤ 2 µs a tick for the
    first scenario, ≤ 5 µs for v0.3's reference);
  - **the v0.5 reference scenario:** ≤ 10 µs a tick on average
    (ceiling 30 µs);
  - **the cap scenario:** ≤ 100 µs a tick on average (ceiling 250 µs).
    At the target caps (12 journeys, 16 steps) it measured 228 µs; at
    the caps of section 6, about 76 µs. Its restores run on the data
    boxes (an image's restore needs an encrypted box); the ceiling is
    not measured, `make bench` giving the mean, the flow's cost being
    nearly flat from tick to tick. Transfers are counted at their bound
    (section 14.1).
- **The speed ladder:** the "live game at x10,000, achieved ≥ 95%"
  promise applies to a scenario whose mean tick is within 95 µs;
  beyond it, the speed shown is the achieved one. The quiescent
  macro-step's trigger is read on the reference scenarios (the first,
  v0.3's, v0.5's), not on the cap scenario; the macro-step stays
  unbuilt in v0.5.
- **Limits (input):** the caps of section 6, each a performance limit
  measured by `make bench`, refused by the validator above it.

## 27. Kinds of user, access and data

No new kind of user, no new permission: every new action is a player
action under v0.2's rules, refused to a watcher and to an ended game
with v0.2's codes; the omniscient view stays the author's. v0.2's
access model stands. The project has no data register; v0.5 adds no
personal data (the game's "data" is simulated).

## 28. Architectural decisions and their reasoning

- **More boxes before backups** (owner's ruling): backups to another
  box, object storage and restores need a map of more than two boxes.
- **Flat steps with `id` and `from`.** Every existing file reads as
  before (an absent `from` is the step before); a tree is finite by
  construction. Rejected: nested trees (a new shape for every reader).
- **Sequential children, every call hard.** Matches the flow's single
  pass; parallel fan-out and soft dependencies are v0.8's, addable
  without a format break.
- **A box used twice is its load twice** (owner's ruling): the honest
  model of a service called twice, and the memory lesson it carries.
- **Back edges read the previous tick.** A cycle in one pass, no
  iteration to a fixed point; an acyclic map has none.
- **Gates read the previous tick's success,** for the same reason;
  blocked demand is failed demand to the customer model, so its
  equations do not change.
- **The kind gives the resources, the step gives the costs** (owner's
  direction): a new kind declares its profile; a scenario's step says
  what a call costs.
- **A per-box class index.** Full scans would cost about a million
  visits a tick at the caps; the index keeps today's summing order.
- **A throughput limit beside IOPS.** Without it, 1 MB reads at 3,000
  IOPS would model 3 GB/s and a backup at peak would barely show.
- **Data named apart from its box.** Policies, sizes, restores and
  losses name the data, so v0.8 can place it with its module.
- **Caps as measured performance limits** (owner's ruling), not design
  limits.
- **The policy at the centre, with its price shown** (owner's ruling):
  the lesson is that protection is a priced choice.
- **Two buttons** (owner's ruling): tests, carrying, fixing a broken
  backup and bringing a box back are policy settings or uses of the
  restore button, not new actions.
- **Transfers progress tick by tick** with equal line shares. It
  teaches that a backup at peak takes longer, and costs a few classes
  per transfer. Rejected: a duration fixed at the start (simpler, but
  a backup's speed would ignore the load it meets).
- **A restore goes into its own box.** Without placement, data cannot
  move; another box is a test. Rejected: rebinding data to another box
  now (a v0.8 mechanism built early).
- **Encryption as "cannot run".** One test makes every existing path
  (restart, power return, part events) leave an encrypted box down,
  with no new branch in v0.4's code.
- **A broken backup is the game master's event, never a draw:**
  unfairness is the persona's boundary.
- **The loss shock settles once, at the restore or a deadline,** when
  the achieved RPO is known, and changes nothing at zero, so every
  earlier replay stays.

## 29. Definition of done

1. Formats stay at 1 (scenario, `api`, save); every v0.1–v0.4 golden
   replay passes unchanged, or each re-recording, and each scenario
   upgraded (section 5), is logged with its reason.
2. Any map up to the measured caps: call trees, the order and class
   index, reach per call, cycles, gates and blocked requests,
   workloads and third parties, resources per kind and costs per step,
   disk I/O and space, line rates, object storage, heavy hitters — each
   behaves as sections 6–11 say, covered by a golden case or a unit
   test.
3. Backups for every box kind, policies with their estimate, runs and
   transfers tick by tick, continuous backup, removable media and
   couriers, the backup and restore buttons with their modes and
   phases, image restores and reinstalls, restore tests, the data-loss
   events and the broken backup, tiers and their objectives, the
   customers' shock, and the money — each as sections 12–20 say, each
   covered.
4. The box state `restoring` and the encrypted box fit the engine's
   states as section 15.5 says; the decode check refuses an
   inconsistent save.
5. The player view, the stream, the API schema and the UI's types
   carry section 21's fields; the actions and notices work; the resize
   offer annotates sizes as section 21.3 says, and `disk_too_small`
   refuses a disk too small.
6. Every new state section is present exactly when section 22 says;
   a save resumes identically with every durability item in flight.
7. The validator's additions (section 23), each with a fixture.
8. The reference scenario and the cap scenario within budget
   (`make bench`); the caps set from it.
9. The game master's skills, tuning notes and the hardware catalogue
   updated (section 24); the generated references regenerated; the
   reference scenario validated and playtested.
10. The UI's additions built from ux-writer's design set for both
    parts, specimens reviewed by the owner; E2E parity extended.
11. The lexicon holds every new term; the recorded intent brought in
    line with this document after the owner's review.

## 30. Calls confirmed by the owner

These were the points the owner left to the spec writer. Each is
written into this document as stated; **the owner confirmed all 26 on
2026-12-14, as written.** None is open. The list stays as the record
of what was confirmed, each with what would have changed otherwise.
**Reversal cost** — *low*: a parameter or a paragraph; *medium*: a
module or a screen reworked, tests regenerated; *high*: pervasive in
the code.

**More boxes**

1. **The per-box class index, the honest cost at the caps, and the
   speed promise read for it** (sections 7.4, 26). If reversed (no
   index): the cap scenario costs about a million visits a tick and the
   caps fall far below their targets. If the speed promise is kept for
   every scenario: the caps must come down until the cap scenario runs
   at x10,000. *Medium.*
2. **A throughput limit beside IOPS** (section 11.3). If reversed: a
   backup's 1 MB reads barely load the disk, and the "backup at peak"
   lesson disappears. *Medium.*
3. **The independent review's precision fixes** (sections 6, 7.3–7.5,
   8.1, 11.3, 11.4, 22): rejection per call class; reach per call; the
   order covering workloads; a back edge from a caller now down; data
   named by its id; where trees start; v0.4's rebuild duration
   unchanged; the new state sections; `<box>.disk` capped at 1 and a
   resize below the data refused; switch models' `mbps` for lines
   within a site. Each is a precision, not a new mechanic. *Low each.*
4. **Object storage's details** (section 11.5): no CPU or memory, a
   first-byte latency, the cloud defaults, billed on the month's mean
   size, a NAS as owned hardware, an object lock in days. If reversed
   (object storage with a CPU queue): steps there would need `cpu_ms`,
   and the kind's profile changes. *Medium.*
5. **The data-loss events** (section 17): an operator's deletion of one
   data, ransomware sparing only locked copies and carried disks, a
   cloud region's outage optionally losing its data. If changed: the
   lessons each teaches shift (what an off-site copy, a lock, a carried
   disk is worth). *Medium.*

**Data durability**

6. **A server's (and a database's) copy is its image** (sections 12,
   15.4): restoring it replaces v0.4's reinstall time; cloud boxes gain
   a reinstall time for ransomware. If reversed: servers have nothing
   to back up, and a lost or encrypted server always costs its full
   reinstall. *Medium.*
7. **The policy's shape** (section 13): what, kind, schedule, one to
   three targets (the first written, the others copied from it),
   retention, lock, throttle, testing and carrying, the dump-or-image
   method, the estimate's lines. If changed: the policy editor and its
   estimate change with it. *Medium.*
8. **The research's numbers as defaults** (sections 13–15, 20): restore
   start 30 min, log replay 100 MB/s, a one-minute log segment, an
   untested copy 50% slower, a dump read at 100 GB/h and restored at
   15 GB/h, egress after 100 GB free, NAS and disk prices. *Low:*
   tuning defaults a scenario may change.
9. **Every other action folded into the two buttons** (sections 13,
   16, 17, 21.3): a test is a restore into another box or a policy
   setting; carrying is a policy setting; fixing a broken backup is
   re-saving its policy; removing a policy is editing it. If reversed:
   new actions and their screens. *Medium.*
10. **Transfers progress tick by tick, sharing a line equally**
    (section 14.1). If reversed (a duration fixed at the start from
    the rates then): simpler, cheaper to save, but a backup's speed
    ignores the load it meets. *High* once built.
11. **A restore goes into its own box; another box is a test**
    (section 15.1). If reversed: data must be rebound to another box
    and call trees follow it, a v0.8 mechanism built early. *High.*
12. **Bringing a box back with the restore button** (section 15.4):
    an image restore or a reinstall; failed disks swapped first;
    v0.4's `rebuild_array` unchanged; an encrypted box's record in
    v0.5's state; a database box has an image too. If reversed (a
    separate "reinstall" action): one more action and screen. *Medium.*
13. **A server's image moves at its system disk's rate, unqueued**
    (section 12). If reversed (a server I/O queue): servers gain an
    I/O profile. *Medium.*
14. **The broken backup names a data or an image** (section 17), every
    policy on it, with its three states, ended by a re-save after the
    reveal. If changed (naming one policy): only policies in the
    starting state could be broken. *Low.*
15. **When a data loss is settled, and its shock** (sections 18, 19):
    at the restore's end or 72 h after; the achieved RPO's definition;
    the segments that feel it; the new minute input; the tier's
    objectives judged at settling, an unsettled loss failing them at
    the end. *Medium:* the customer model's input and the objectives'
    timing follow it.
16. **Egress is charged** (section 20), as the owner ruled for this
    part, replacing an earlier "no egress in v0.5" in the first part's
    notes. *Low.*
17. **The durability state section** (section 22): what makes it
    present, what it holds, `restoring` as state code 4, defaults left
    out of the canonical form. *Medium:* save compatibility within
    v0.5.
18. **Copies on a database box use its capacity** and can make its
    writes fail (section 14.1). If reversed: a local copy is free of
    space, and the "local copies eat the disk" lesson goes. *Low.*
19. **The second review's precision fixes** (sections 13–17, 21): an
    untested copy's 50% scales the start too, a partial restore's
    share does not; a dump's read at the lower of throttle and
    100 GB/h; a point-in-time restore reading the full copy then the
    log; log segments piling on the source disk when their target is
    unreachable; a lost share not shrinking the data; incremental
    sizes as the tool's report; a broken copy's size a good copy's;
    copies after a slow corruption holding it; removable disks named
    by their box, couriered at the site's travel, fetched back to it.
    *Low each.*
20. **Encryption and `restoring` fitted to the engine's box states**
    (section 15.5): encrypted cannot run; restart and resize not
    offered; `rebuild_array` and the restore button exclusive; a
    `restoring` box judged by its power; a restore failing on power
    lost, pausing on a line down; the image restore ending with
    v0.4's reinstall effects; a `restoring` box serving only its
    restore. *High* once built: it touches v0.4's hardware paths.
21. **The shock's edges** (section 19): `b = 0` changes nothing; the
    shock after the minute's fades and stock move; an RPO of 0; a
    restore running at the deadline. *Low.*
22. **A transfer sequence number, and a cap of 16 policies** (section
    14.1). *Low.*
23. **A removable disk left in its box is online** (section 14.3).
    If reversed: an uncarried disk would survive ransomware, and
    carrying it off would teach less. *Low.*
24. **A cloud region's outage changes reach, not state** (sections
    15.5, 17), so it never overwrites `restoring`; a restore it reaches
    fails. *Low.*
25. **A decode check for an encrypted or `restoring` box** (section
    22). *Low.*
26. **This document's fill-ins at consolidation** (sections 21.5, 23,
    24): the omniscient view's per-data lost share and copies'
    usability, per-transfer rates and line shares, and the box cause
    `encrypted`; the validator's refusals spelled out from the call
    tree's rules; the reference scenario carrying data, a policy to set
    and a data-loss event. *Low.*

## 31. Known limits, deferred items and open questions

- **Ruled by the owner:** more boxes first, in its own part; box naming
  as guidance; a box used twice is its load twice; lanes show existence
  only without monitoring; caps as performance limits; the kind gives
  the resources and the step the costs; journeys' criticality through
  `requires` and the call tree; internal and third-party traffic;
  object storage for backups and static files; what makes an off-site
  copy pay off; restores from carried disks; backups for every box
  kind; the policy at the centre; the two buttons; continuous backup
  and point-in-time recovery; the restore button's modes; restore tests
  and the broken backup; what customers feel; no replicas; service
  tiers; removable media; the money; every call of section 30; the
  more-boxes design; a box's data listed by name; the resize offer
  showing current disk usage and marking the sizes that cannot hold
  it; object storage's month-to-date estimate; no choice of lane
  colours; no omniscient view in the UI; an overview of every backup
  policy (the 3-2-1 rule at a glance) in v0.6, not v0.5.
- **Calls for the owner's review, made after approval** (from the
  backups design's questions; each *low* to reverse): the unsaved
  policy's estimate as a read-only request; what the restore offer
  lists; the notice kinds and their fields, and a deleted policy's
  copies kept to their retention; an encrypted box's mark and a run's
  progress share in the player view; the durability refusal codes
  (section 21).
- **Open question, carried to v0.6:** which monitoring sensor reveals
  what of a lane (its rate and latency, a journey's request metrics),
  whether any sensor reveals `requires` (the leaning: it stays the
  briefing's), whether weight is ever shown (the leaning: never by a
  sensor), a workload's schedule and load, a third party's lost
  events, the disk's busy share, and where each sensor runs.
- **Deferred:** v0.6 — an overview of every backup policy and copy,
  the 3-2-1 rule at a glance; v0.8 — modules and placement, restoring data into
  another box, parallel fan-out, soft dependencies, bytes per call on a
  line; v0.9 — load balancers, instances, replicas, the standby and the
  delayed replica, retries, connection pools; v0.10 — start-up order,
  restore drills as maintenance; v0.11 — site loss by fire or theft;
  v0.12 — cross-region copies; v0.14 — a third party's behaviour, a
  provider's backup product, retrieval fees, minimum retention, request
  fees; later storage — burst credits, provisioned IOPS, the parity
  write penalty.
- **Known limit:** the omniscient `moved_rate_mb_s` is the rate a
  transfer moved in the last tick and is not saved, so it reads 0 on
  the first view after a save is loaded, until a tick runs. Nothing
  in the game reads it; no player view or UI shows it.
- **Known limit:** a continuous log keeps its shipped KB per UTC day,
  not per segment, so the segments lost while waiting at the source
  (ransomware, or a region outage with `data_lost` at a cloud source)
  leave an unrecorded hole once shipping resumes: the window spans it.
  A point in the hole after the loss covers no loss and puts nothing
  back; a point in it before the loss, which exists only when a
  backlog was waiting at the loss (normally a minute or two), reads an
  achieved RPO up to that backlog better than the log could give.
- **Forward compatibility:**

| v0.5 | v0.8 | v0.9 |
|---|---|---|
| Flat `steps` with `id` and `from` | a step names a module; placement resolves the machine | unchanged |
| Sequential children | parallel fan-out addable | hedged requests addable |
| A box more than once, its load counted twice | the same for a module | per-instance queues split each class |
| Each call along a line | modules on one machine call without a line | a call routed through a load balancer |
| Cycles, back edges lagged one tick | message queues break a cycle in time | pools bring exhaustion and deadlock |
| `requires` | module failure feeds the gate | retries at a failed login |
| Workloads and their drivers | on modules; fed by another module | scaled with their module; a sender's retries |
| Resource profiles by kind, costs by step | a module's costs per step, its machine's capacities | caches, pools, load balancers declare their profiles |
| Data named apart from its box; a restore into its own box | placed with its module; a restore may rebind it | replicas copy its writes |
| Lanes keyed by source, step and line | keyed by module too | an instance's line, one more entry |
