# v0.5: more boxes — any map of boxes and lines, journeys as call trees

Status: draft v4 (2026-12-14: the owner's direction D422 — the box's
kind gives its resources, each step its costs on them — worked into
§10: per-step memory and I/O, an I/O queue at a database, heavy
hitters §10.6; O63 updated). Draft v3 (2026-12-14: the owner's rulings D419 (a box used
twice is its load twice, §5.2), D420 (lanes without monitoring show
existence only, §9.1) and D421 (caps are performance limits, §3,
§9.5); how traffic loads a box's resources proposed, §10, O63; what
v0.6 must decide for lanes, O64). Draft v2 (2026-12-14: the owner's five inputs worked in —
journeys of different criticality §7, circular dependencies §5,
internal traffic and inbound traffic from a third party §8, the data
behind a lane view §9 — and O56 brought to a proposal, §3–§4; spec
D418). Draft v1 (2026-12-12, spec D415–D417). Feeds the v0.5 master
spec, which does not exist yet. Settled items are stated as fact, the
rest tagged *(proposed)*; every *(proposed)* item waits for the owner
under O56, O58, O59, O60, O61 or O62
([open-questions.md](open-questions.md)).

Read against the code on 2026-12-14: `internal/flow/flow.go` (`Run`,
`Path []Class`, `checkInput`), `internal/sim/segments.go`
(`layoutFlow`, `buildJourneys`, `buildMeterOrder`, `minuteInputs`),
`internal/sim/push.go` (`layoutPushes`, `addPushMinute`),
`internal/sim/state.go` (`meterOrder`), `internal/scenario/semantics.go`
(`topology()`), `internal/content/request_response.go`
(`journeyParams`), `internal/registry/params.go` (`Param`).

## 1. What it is, and why first in v0.5

By the owner's ruling (D415), "more boxes" is part of v0.5 (data
durability), on the hardware layer only, as its own part of the
version and the first one built: v0.5's backups to "another box" need
a map with more than two boxes. It lifts the topology limit every
version since v0.1 has kept (exactly one server and one database, two
boxes: `semantics.go` `topology()`, atoms `rule_supported_topology`,
`rule_topology_several_segments`). Load balancers and instances stay
v0.9's; modules, placement and splitting the app stay v0.8's.

At v0.5 one box **is** one part of the service: a box of kind `server`
(the owner's "service A") runs one thing, as today. No new component
kind: an **API gateway** is a `server` box whose role in the journeys
is to pass requests on.

## 2. The owner's worked example

```
customers ──▶ api-gateway-1 ──▶ service-a-1 ──┐
                   │      ├───▶ service-b-1 ──┼──▶ db-main-1
                   │      └───▶ service-c-1 ──┘
                   └──────────▶ db-auth-1 ◀── service-a-1 (the auth service)
```

Six boxes: the gateway, three services (each a `server` box), a main
database connected to the three services, and an auth database
connected to the gateway and to service A.

**"If the API gateway is down, do A, B, C still show usage?"** No.
Every journey enters through the gateway, and a box that does not
serve admits nothing (`rule_down_box_fails_every_request`), so the
arrivals downstream are 0. A, B, C and both databases stay up but
idle: busy 0, memory at its base. Customers see Apdex 0 and an error
rate of 1 on every journey. The lesson: a **single point of failure**
at the entry, and everything behind it looking healthy and quiet. A
good first scenario for v0.5's part.

Work that does not enter through the gateway is §8's (internal
traffic); retries storming the gateway when it comes back are v0.9's.

## 3. Any map of boxes and lines

- Several servers, several databases, any lines between them, within
  caps. **The caps are performance limits, not design limits**
  (owner's ruling, D421): the master spec writes them as figures
  measured by `make bench` against the per-tick budget (§9.5), and
  nothing in the design depends on their values. The targets
  *(proposed, O56)*: **64 boxes, 16 segments, 12 journeys per
  segment, 16 steps per call tree, 32 workloads, 16 third parties**
  (v0.3's 8 segments × 6 journeys are raised; the figures and their
  cost in §9.5).
- Boxes already carry `id` and `label` (`{id: app, kind: server,
  label: "App server"}`), so ids such as `api-gateway-1` work as soon
  as the topology limit goes. The `-1` suffix anticipates v0.9's
  instances; such naming is the game master's guidance, never a rule
  (D416); it lands in the `scenario-writing` skill at v0.5's build.
- **A segment may have lines to several boxes;** each journey's first
  step is a box its segment has a line to *(proposed, O56)*. The same
  holds for a third party sending inbound traffic (§8.2).
- **A line is a connection, usable by calls in either direction**
  *(proposed, O56)*: a call from A to B, or from B back to A (§5),
  needs one line between them, whichever way the file writes it. The
  map's left-to-right layout reads the calls, not the line's
  direction (ux-writer's, §9.4).
- **A call tree starts at a server; a database makes no calls** (a
  leaf) *(proposed, O56)*. A box never calls itself directly.
- **A box no journey reaches, and a line no call uses, are allowed**
  *(proposed, O56)*: the backups part needs a destination box and the
  line to it whatever the journeys do. The validator warns of each
  unless some workload (§8) or the backups part gives it a role.

## 4. Journeys as call trees

Today a journey is a chain: `steps` is a flat list, step k+1 called
`calls` times per call of step k; `flow.go` takes a `Path []Class`
whose box indices increase, each box once. At v0.5 a journey is a
**call tree**: a call may make calls to several boxes, one after the
other.

### 4.1 How it is written: a `from` on each step *(proposed, O56)*

`steps` stays a flat list. Each step may carry two new, optional
fields:

- `id`: the step's name in its journey; **defaults to its box id**.
  Ids are unique in a journey, so a box that appears twice needs an
  explicit `id` on at least one of its steps.
- `from`: the `id` of the step that makes this call. It must name an
  **earlier** step. **Absent, the step is called by the step listed
  just before it**: exactly today's meaning, so every existing file
  reads as before (an addition under format 1, no version bump).

Children of one step are called in the order they are listed.

```yaml
steps:
  - {box: api-gateway-1, cpu_ms: 2}
  - {box: db-auth-1, cpu_ms: 1}                       # called by the gateway
  - {box: service-b-1, cpu_ms: 20, from: api-gateway-1}
  - {box: db-main-1, cpu_ms: 3, calls: 2}             # called by service B
```

Why not nested children (`calls_to: [...]` inside a step): the
parameter specification (`registry.Spec`, `Param.Fields`) is a fixed
Go value with no recursion, the generated JSON schema and catalogue
would need recursive references, and a top-level list would mean "a
chain" in old files and "the root's siblings" in new ones. The flat
form keeps one meaning, one schema shape, and needs no recursion. A
tree is finite by construction: every step is listed once and calls
come only from earlier steps, so recursion without end cannot be
written; the steps cap (§3) is its depth cap.

### 4.2 The rules *(proposed, O56)*

- **Children are called one after the other** (sequential). Parallel
  fan-out (children at once, the slowest counting: the tail at scale,
  research simulation-models §3.2) is not in v0.5; a later addition
  (`parallel` on a step's children) is not blocked by anything here.
- **A box may appear more than once in a tree** (the auth database
  called by the gateway and by service A), each appearance its own
  call class at that box, sharing its one FIFO queue as v0.3's classes
  do. The flow core already allows it (`eachClass` visits every class
  at a box, journey by journey, step by step).
- **Each call follows a line** between its caller's box and its own.
- **A later sibling is not called when an earlier sibling's subtree
  reaches a box that does not serve** (the gateway does not call
  service B after the auth check failed). Decided from the boxes'
  states at the tick's start, before the flow runs, so no ordering
  problem arises. Rejections by a full queue do not stop later
  siblings: a documented approximation, as v0.1's "earlier steps' work
  is not refunded".

### 4.3 The flow, generalised *(proposed, O56)*

For a journey's steps `n = 1 … k` in file order, `p(n)` the step that
calls `n` (none for `n = 1`):

```
down(n)  = box b_n does not serve, or down(c) for some child c of n
reach(n) = 1, unless an earlier child of p(n) has down → 0
λ_1      = the journey's arrivals (§7.2 for a gated journey)
λ_n      = λadm_p(n) · calls_n                  if reach(n), else 0
R_n      = W_b(n) + D_n                          as v0.3 (flow-model §6)
hold_n   = R_n;  then for each reached child c, in list order:
           hold_n = hold_n + calls_c · hold_c
R_tot    = hold_1
p_admit  = Π_n (1 − e_b(n));  0 when down(1)
```

`L_b`, `mem_b`, Apdex and error rate are as today. **Bit for bit:** a
chain has no siblings, so `reach` is always 1, and `hold_n = R_n +
calls · hold_child` is today's expression in today's order: every
v0.1–v0.4 scenario computes exactly as before.

**The boxes' order** (`meterOrder`, which `layoutFlow` also uses to
index the flow's boxes): callers before callees — the calls graph's
topological order, ties broken by today's first-reach order (segment,
then journey, then step). On every v0.1–v0.4 map this is "the server,
then the database", so the minute sums and their encoding keep their
order. A map with a cycle is §5's.

`checkInput`'s "a path's boxes come in increasing index order" becomes
"a step's box comes after its caller's box in the boxes' order, unless
the call is a back edge (§5)".

## 5. Loops: circular dependencies

The owner expects journeys such as A → B → A → C: a service calls
another, which calls back into the first. Two levels:

- **Within a journey the call tree stays a tree.** A appears twice, as
  two call classes sharing A's one queue (§4.2). Nothing new there.
- **The box graph may have a cycle:** A → B (a call A makes) and B → A
  (a call B makes, here inside the same journey or in another one).
  The "no cycle among the box-to-box lines" of draft v1 is dropped
  *(proposed, O60)*.

### 5.1 What the flow does with a cycle *(proposed, O60)*

The difficulty: a box's queue is computed once per tick on all its
classes' arrivals. With A → B → A, A's second class arrives from B,
B's class from A's first: A needs B, B needs A.

Three ways were weighed:

| Way | Cost | Bit for bit | Verdict |
|---|---|---|---|
| Order by call class instead of by box | — | — | does not work: a box's rejection share depends on all its classes at once, so the class order still loops |
| A fixed point within the tick (repeat the pass until it settles) | several passes per tick on a cyclic map; convergence to prove; an iteration cap is a hidden parameter | yes (acyclic maps take one pass) | rejected: cost and fragility for a 1-second gain |
| **The previous tick's value on a back edge** | one pass, as today; one number of state per back-edge class | yes (an acyclic map has no back edge) | **proposed** |

**The rule:** the boxes' order (§4.3) is built by taking callers
before callees while it can; when every remaining box waits on another
(a cycle), the first-reached remaining box is placed next. A **back
edge** is a call whose callee's box comes before its caller's in that
order. The arrivals of a back-edge class are its caller's admitted
calls **of the previous tick** times its `calls` (0 at the first
tick); everything else is this tick's. Response times and holds are
computed after the forward pass, over each journey's tree, so the
back-edge class's own `R_n` is this tick's. The previous tick's
admitted rate of each back-edge caller is game state, in an optional
section present only on a map with a back edge, so every earlier save
and state hash is unchanged. Deterministic: the order comes from the
file alone; a lag of one game second is invisible at the minute layer.

### 5.2 What a cycle teaches, and when

- **v0.5: a box used twice is its load twice** (owner's ruling,
  D419). In A → B → A → C, both of A's appearances are call classes
  on A's one queue, and every resource of A counts both:
  - **CPU:** `Λ_A = λ_A1 + λ_A2`, served at their mean CPU per call;
    `busy_A = 1` while A has a backlog, else `min(1, (λadm_A1 · D_A1 +
    λadm_A2 · D_A2) / c_A)`;
  - **queue:** one backlog, one queueing wait `W_A` for both classes,
    so the second call waits behind the first's traffic too;
  - **memory:** `L_A = λadm_A1 · hold_A1 + λadm_A2 · hold_A2`, and
    `hold_A1` contains `hold_A2` (A holds the request while B works,
    and B while A works again): the capacity held twice;
  - **what the player sees:** A's `cpu` and `mem` host metrics
    (`host_metrics_basic`) are A's whole load, both appearances
    together, as for any box carrying several classes: a box's usage
    is everything it serves, whatever the journey or the appearance.
    Nothing in the player view splits it.
  Under load A's memory climbs twice as fast and the out-of-memory
  kill comes early; a slow A slows itself through B. A down A fails
  every journey through either appearance. The model already
  computes all of this (flow-model §6); v0.5 only lets a map have it.
- **v0.5: a teaching warning.** The validator names each circular
  dependency it finds (the boxes and the journeys), so the game master
  knows the map has one *(proposed, O60)*.
- **Later (v0.9): exhaustion and deadlock under load.** In a fluid
  model with only CPU and memory, a box has no fixed number of threads
  or connections, so A waiting on itself through B never jams.
  Connection pools (`max_queue`-like limits, v0.9 row) bring thread
  and connection exhaustion, and with them a deadlock under load.
- **Later: start-up order.** A box that cannot come back up because
  its dependency needs it (A needs B to boot, B needs A) needs a box's
  start to depend on another box being up: a new mechanic. Noted for
  the roadmap, its home to choose (v0.8's modules or v0.10's
  maintenance) *(proposed, O60)*.

## 6. Failure follows the tree

A box down fails the journeys whose tree reaches it, and only those:
service B down fails only the journeys through B; the gateway down
fails all. v0.8's "partial failure" narrows accordingly to a module's
failure (D415). §7 adds the case the tree does not cover: a journey
that fails because another one did.

## 7. Journeys of different criticality

The owner's input (2026-12-14): if the login journey fails, most of
the service is down for that customer, since they cannot reach the
other journeys; a less important journey failing only makes people
grumble. (The owner said "call scenarios"; the term is *journey*, a
**critical user journey** in the trade: a sequence of tasks that is a
core part of a customer's experience, ordered by business impact,
research customer-model §1.)

### 7.1 Three different things, three different tools *(proposed, O58)*

| What | The trade's name | In the game |
|---|---|---|
| How much a journey's failure hurts, on its own | the journey's business impact | `weight` (v0.3), unchanged |
| A box every request of a journey needs (each call checks the customer's token against the auth database) | a hard dependency in the request path | the call tree (§4): put the auth database in every tree that needs it |
| A journey a customer must get through before the others (logging in) | a prerequisite; the gated journeys have a hard dependency on it | **new:** `requires` on the gated journey |

A **hard dependency** is one whose failure fails what depends on it
(research sre-ha-fundamentals §3.2: in series, availabilities
multiply); a **soft dependency** is one the caller can do without.

Why not a criticality class (`critical`, `normal`, `minor`): it would
be a second weight. A journey's **criticality** is not a property to
write down; it follows from its own weight and from everything that
requires it. Login, a tiny share of the requests and of the weight,
is the most critical journey of the service once the others require
it. That is the lesson: **a quiet box, with little traffic, can be the
one everything depends on** — Google's User ID service in 2020 (INC-28:
"5xx on virtually all authenticated traffic"; incidents-catalog,
pattern 4, a single shared identity service).

Why weight alone cannot do it: a segment with login (weight 1, 0.002
requests per customer per second), browse (1, 0.4) and export (3,
0.005). Login failing alone, with no gate, moves the minute's Apdex by
0.002 / 0.417, half a percent: nobody notices. With browse and export
requiring login, the same failure makes the minute's Apdex 0: an
outage. No weight on login could give both "barely felt when slow" and
"total outage when down".

### 7.2 The gate *(proposed, O58)*

```yaml
journeys:
  - {id: login,  label: "Log in", weight: 1, requests_per_customer_per_second: 0.002, ...}
  - {id: browse, label: "Browse invoices", weight: 1, requires: login, ...}
  - {id: export, label: "Month-end export", weight: 3, requires: login, ...}
```

- `requires` names one other journey of the same segment (under
  `journey_mix`); gates may chain (export requires browse, which
  requires login); no journey requires itself, directly or through a
  chain.
- **A blocked request** is one the customer would have sent but could
  not, because a journey it requires failed. Per tick, for journey `j`
  with demand `d_j = N · r_j · A(t)` (`U` users for a `contract`
  segment):

  ```
  s_g(t)   = 1 − err_g(t)   if g had arrivals at tick t, else 1   the gate's success
  m_j(t)   = Π s_g(t − 1) over every journey j requires, through the chain
  λ_1,j(t) = d_j · m_j(t)                     what reaches the service
  β_j(t)   = d_j − λ_1,j(t)                   blocked
  ```

  `m_j` is 1 at the game's first tick. A journey without `requires`
  computes `λ_1 = d_j` exactly as today, with no `β` term.
- **Blocked requests never reach the boxes** (the flow does not see
  them: behind a failed login, the services go quiet, as behind a
  failed gateway) **and count as failed** for the customer: in the
  journey's minute integrals, `e_j += λ_1 + β_j`, `errE_j += λ_1 ·
  err_j + β_j`, `xe_j += λ_1 · X_j` (nothing for the blocked part).
- **The previous tick's success** *(proposed, O58)*: the gate and the
  journeys it gates share boxes, so their arrivals enter one flow pass;
  the gate's success of this tick is not known before it runs. Reading
  the previous tick's (one game second) keeps one pass per tick and is
  deterministic; `s_g` of each gate is state, in an optional section
  present only in a scenario with a gate. The alternative, a gate that
  blocks only when its tree reaches a box that does not serve (known
  at the tick's start, no state), was rejected: a saturated login would
  then block nobody.
- **No sessions** *(proposed, O58)*: every active customer is treated
  as needing the gate continuously, as if sessions were short. A long
  login outage then reads as a total outage, which overstates it for
  customers already logged in. A scenario that wants "already logged
  in, still working" does not gate; it puts the auth check in the call
  trees instead, or neither.
- **A marketing push's visitors** pass the same gates, judged on the
  push's own copy of the gate journey (its own flow outputs,
  `layoutPushes`).

### 7.3 What the customer model sees *(proposed, O58)*

Nothing in its equations changes. The segment's minute (`E_s`,
`XE_s`, `X_s`, customer-model §7) reads the journeys' integrals, which
now carry the blocked demand at the blocked journey's weight with
Apdex 0. Everything downstream follows: `peak_end`'s worst episode and
incidents, grievances, `remembered_hazard` churn, `logistic_renewal`,
acquisition through satisfaction and reputation. A scenario without a
gate computes bit for bit as before.

### 7.4 How a journey that only makes people grumble stays soft

It needs no new mechanic: a journey **nothing requires**, with a **low
weight**. Its failure counts only its own `w_j · λ_j` in the
segment's minute; nothing behind it is blocked. In the example above,
a "favourites" journey (weight 0.3, 0.05 requests per customer per
second) failing whole moves the minute's Apdex by about 3.5%: from
0.95 to about 0.92, still above the default `adequacy` of 0.85, so no
incident and no grievance. Grumbling, not leaving. (In the trade *soft*
is said of a dependency, not of a journey: the owner's "grumble"
journey is a *non-critical journey*, and the other journeys have no
dependency on it.)

**A soft dependency inside a call tree** (a call whose failure the
caller absorbs: the page shows without its recommendations) is not in
v0.5 *(proposed, O58)*: it needs a "degraded but answered" outcome the
customer model does not have, which is v0.8's partial failure (a
journey's `weight` the likely hook, D405) and v0.9's graceful
degradation. At v0.5 every call in a tree is a hard dependency.

## 8. Traffic that is not a customer's request

Three kinds of **traffic source** load the boxes *(proposed, O61,
O62)*, so that the model and the lane view are not customer-only by
construction:

| Source | Enters by | Felt as | v0.5 |
|---|---|---|---|
| a customer segment's journeys | a line from the segment | Apdex, satisfaction, churn (as today) | yes |
| **internal traffic** (a workload of our own) | starts at a box, no line from outside | nothing of its own; only through the boxes it loads | §8.1 |
| **inbound traffic from a third party** (a webhook) | a line from the third party | nothing of its own at v0.5; events lost are counted | §8.2 |

All three run call trees in §4's form, in the same one queue per box.

### 8.1 Internal traffic: what v0.5 takes *(proposed, O61)*

The owner's input (2026-12-14): load that does not come from a
customer's request — either unrelated to customers (scheduled jobs,
batch, maintenance) or driven by how many customers there are more
than by their requests (syncs, notifications, sessions kept alive).
The roadmap gave such *workloads* to v0.8. v0.5's own backups are
exactly this (scheduled work whose "resource costs [are] ordinary flow
load", extension-points v0.5 row), so v0.5 needs a minimal form anyway.

A **workload** is load on the boxes that is not a customer journey:
written in a new, optional `architecture.workloads` block, each with
an `id`, a `label`, `steps` in exactly the call-tree form of §4 (its
first step any box, not only a server), and a **driver**, a registry
(so later versions add drivers as entries):

- `scheduled`: runs every `every` (1h to 30d), starting `at` an
  offset in UTC, for `runs_for`, sending `rate` calls per second to
  its first step while it runs. A nightly batch, a weekly report, and
  the backups part's backup runs (which it creates from the player's
  backup policies).
- `per_active_customer`: `rate` calls per second per active customer
  of the named segments, `Σ_s N_s · A_s(t) · rate` (`U` users for a
  `contract` segment): syncs, keep-alives, notifications. Load that
  grows with the customers, not with what they do.
- `steady`: `rate` calls per second, constant, or following a named
  segment's activity table (`follows`); for §8.2's inbound traffic
  above all.

What a workload is **not**: it has no Apdex, no timeout, no weight and
no customer exposure. Its calls are call classes like any other, in
the same one queue per box: they slow the journeys that share a box,
raise its memory and can get it killed. **Its failure reaches
customers only through the boxes it loads.** Its own success share
(`p_admit`, per tick) is computed and kept for whoever owns the work:
the backups part reads it (a backup that could not run); at v0.5
nothing else does.

Who writes them: the game master in the scenario (a nightly export
that collides with a busy hour); the backups part, from the player's
policies. The player has no action on the game master's workloads at
v0.5 *(proposed, O61)*: moving the nightly batch off peak is a good
lesson, for the backups part's schedule and v0.10's maintenance.

Caps: the workloads and third parties caps of §3; their steps under
the steps cap; their classes count in §9.5's budget. A
scenario without workloads computes bit for bit as before.

### 8.2 Inbound traffic from a third party *(proposed, O62)*

The owner's input (2026-12-14): an outside service sends events into
the system — a payment provider's notifications, a partner's
integration. In the trade: a **webhook**, part of an **inbound
integration**; the sender is a **third party**, its traffic **inbound
events** (partner traffic). Not a customer: it has its own lane, its
own behaviour and its own impact.

**What v0.5 takes: the source, its lane and its load.**

- A new, optional `architecture.third_parties` block: `{id, label}`
  per third party, a node on the map outside the service, like a
  segment. v0.14 brings the outbound side on the same node (a provider
  we call), so one third party can be both.
- A line from the third party to the box its events enter by (often
  the API gateway, or a dedicated endpoint on a server).
- Its traffic is a workload (§8.1) with `source: <third party id>`
  (not `from`, which a step uses for its caller, §4.1), whose first
  step is a box the third party has a line to, and any of the
  drivers: `steady` (a partner's constant feed), `scheduled` (a
  nightly settlement file), `per_active_customer` (traffic tied to our
  customers' activity). A rate tied to the business itself (one
  payment notification per invoice, from the ledger) is left to v0.14
  *(proposed)*: it ties the flow to the billing batch.
- **What happens when we fail or are slow to accept its events, at
  v0.5:** the events rejected (a box that does not serve, a full
  queue) are **lost**, counted per third party (`third_party.<id>.lost`,
  an omniscient observable, a minute integral of `λ_1 · (1 − p_admit)`);
  the sender does not retry; slowness costs nothing of its own (no
  Apdex, no timeout). There is **no business consequence at v0.5**:
  a lost payment notification records nothing wrong in the ledger and
  harms no customer. Its impact on customers is only through the boxes
  it loads — a burst of partner events slowing the gateway every
  journey enters by — which is v0.5's lesson: **someone else's traffic
  shares your capacity.**
- Why so little: every real consequence belongs to a behaviour the
  game does not model yet. A sender that retries (with backoff, or in
  a burst on recovery) is v0.9's retries and retry storms; delayed
  events, a payment recorded late or not at all, a contract or SLA
  with the partner, a partner's rate limits are v0.14's. Giving lost
  events a ledger effect at v0.5 would be a mechanic with no sender
  behaviour behind it. The alternative (a small, explicit effect: each
  lost event of a source marked `payments` records the payment a day
  late in receivables) was weighed and left for the owner (O62).

### 8.3 What stays later *(proposed, O61, O62)*

- **v0.8:** workloads attached to modules and placed with them; a
  workload **fed by another module** (the aggregator pulling what the
  others produced); message queues between modules; notifications to a
  recipient over several channels (D409); a workload's own consequence
  for customers (a notification not sent). At v0.8 a v0.5 workload's
  steps name modules where they name boxes today, as journeys' do
  (D407): nothing is thrown away.
- **v0.9:** a sender's retries, and the burst when it comes back after
  an outage of ours (a retry storm on the inbound path).
- **v0.14:** the third party's behaviour on both sides: outbound calls
  we make (its outages, latency, prices, rate limits) and inbound
  integrations (its retry policy, delivery delays, rate limits on what
  it sends, events tied to the business such as one per invoice, what
  a lost or late event costs, a contract or SLA with the partner). A
  roadmap note records that inbound integrations belong there beside
  outbound ([roadmap](../docs/roadmap.md) v0.14).

## 9. Seeing the call trees: the data behind a lane view

The owner's input (2026-12-14): the map should show each journey's
call tree as its own **lane** of traffic, coloured per journey or per
segment, so the player sees where traffic goes; groundwork for v0.8
(modules, partial failure) and v0.9 (load balancing, redirection).
Spec-writer's part is the data and the behaviour; the screen is
ux-writer's v0.5 design, for which §9.4 is an input, not a design.

### 9.1 What the player sees at v0.5: existence only

**Without a sensor, the player sees that a lane exists, and nothing
else** (owner's ruling, D420): no latency, no volume, no priority or
criticality.

- **Shown** (existence and naming, granted by the game with the
  architecture): each lane's source and its name — the segment and
  journey labels, the workload's label, the third party's label — and
  its route: the boxes and lines it crosses, in call order (step `id`,
  box, the step that calls it). A lane that exists on a line is its
  existence; its route is no more than that.
- **Not shown without monitoring:**
  - `requires` (which journey gates which): it reveals priority;
  - `weight`, and anything else that ranks journeys;
  - rates, volumes, CPU per call, calls per request, latency, errors,
    blocked requests, Apdex thresholds, timeouts;
  - a workload's **driver and schedule** (spec-writer's reading of
    D420): when and how much it loads the boxes is volume over time.
    Its label stays, so a game master naming it "Nightly export" says
    what the name says, as a briefing may describe anything in words;
  - a third party's lost events.
- **Motion:** a lane is a part of a line, so
  `rule_dots_decorative_until_monitored` applies to it: decorative
  dots, the lane marked not monitored. v0.5 adds no sensor that grants
  a lane anything (`rule_observables_granted_by_sensors`).
- A journey's failure, or its blocked requests, show to the player only
  through what the business sees (customers, tickets, social), as
  today. This keeps v0.1's "journey parameters hidden"
  (visibility-and-availability §2) and adds only the route and the
  labels.
- **Which sensor reveals what is v0.6's design** (O64): a line's rate
  and latency per lane; per-journey request metrics (rate, errors,
  duration); whether any sensor reveals `requires` (tracing shows who
  calls whom, not which journey a customer must pass first) or
  whether it stays the briefing's; whether weight is ever shown (it is
  what customers value, not a measure: likely never by a sensor);
  a workload's schedule and load (a job scheduler's metrics?); a third
  party's lost events (a webhook delivery log?); and where each sensor
  runs (v0.6's "monitoring that fails with what it watches").
- **The omniscient view** (the author path, the validator, the game
  master, the playtest debrief) sees every lane with its numbers.

### 9.2 What the engine computes and the stream carries *(proposed, O59)*

- **Per call** (one step of one journey of one segment, or of one
  workload, and so one lane on one line): calls offered and admitted
  per second, as minute means. The flow already computes both per
  class per tick (`BoxOutput.Arrivals`, `.Admitted`); v0.5 adds two
  sums per class per tick, outputs reset each minute, not state.
- **Per journey:** demand, arrivals, blocked (§7), Apdex, error rate:
  `<segment>.<journey>.rate`, `.apdex`, `.error_rate` exist as
  omniscient observables; `.blocked` is added.
- **Per workload:** its arrivals and its success share,
  `workload.<id>.rate` and `.success`, omniscient; per third party,
  `third_party.<id>.lost` (§8.2).
- **In the stream:** a `lanes` block in the omniscient section, one
  entry per call, keyed by its **source** (kind `segment`, `internal`
  or `third_party`, and its id), journey (for a segment), step id and
  the line's two ends, each minute. Keyed by source kind, source and
  journey so the UI may colour by any; summing per line or per source
  is the UI's. The lane traffic is a display feed, not observables: no
  alert rule watches it at v0.5.

### 9.3 Left to later

- **v0.6:** sensors that grant a line's rate and latency, and per
  endpoint (per journey) RED metrics, turn the player's lanes from
  decorative to measured; the names come with those sensors.
- **v0.8:** a lane keyed by module as well (traffic attribution, D409);
  the logical view beside the physical one; a module's partial failure
  shown on its lanes.
- **v0.9:** a lane splitting at a load balancer over instances, and
  redirection (failover) moving a lane. The key (step id plus the
  line's ends) takes an instance's line as one more entry, unchanged.

### 9.4 Input for ux-writer's v0.5 design (not a design)

- Each source its own lane, along its call tree: customers' lanes
  coloured per segment (or per journey); internal traffic (§8.1) and a
  third party's inbound traffic (§8.2) each its own lane, in colours
  distinct from every segment's and from each other's kind, labelled
  by the workload or the third party.
- Where a lane stops: at a box that does not serve, or before the
  later siblings it no longer calls (§4.2); a gated journey's lane
  thinning when its gate fails (§7) — in the omniscient view only at
  v0.5.
- **The lane view scales by aggregation, with no lane ceiling in the
  spec** (owner's ruling, D421): the count follows from the caps (§3),
  which are performance limits and will grow; at the targets proposed,
  16 segments × 12 journeys, 32 workloads and 16 third parties make
  240 sources. How lanes aggregate (by segment by default, by source
  kind, one journey on focus, say) is ux-writer's call; the data keys
  (§9.2) allow every grouping.
- In the player view without monitoring a lane has no width or
  volume to show (§9.1): every lane looks alike but for its source,
  name and route.
- Third parties are nodes outside the service, like segments, on the
  map's edge.
- `rule_map_laid_out_from_architecture` ("left to right, the boxes in
  the order requests reach them") needs a reading for trees, several
  entry boxes and cycles (§5): the layout's, ux-writer's.
- Owner's review through component specimens before integration, as
  every version's UI.

### 9.5 Performance budget *(proposed, O59)*

- Every v0.1–v0.4 scenario keeps its budget (a tick ≤ 2 µs for the
  first scenario, ≤ 5 µs for v0.3's reference).
- **A v0.5 reference scenario** (the owner's six-box example, a gated
  login, a nightly workload, a payment provider's inbound events,
  three segments): a tick ≤ 10 µs on
  average (ceiling 30 µs).
- **A cap scenario** (every cap of §3 full) *(proposed, O56)*: a
  tick ≤ 100 µs on average (ceiling 250 µs). `make bench` runs both;
  if the cap scenario misses, the caps come down rather than the
  budget going up (D421).
- **What the larger caps cost, and the trade.** A tick costs one
  Erlang C per box (up to `c` steps, `c` the box's vCPUs) plus a few
  operations per call class. At the targets, up to 16 × 12 × 16 +
  (32 + 16) × 16 ≈ 3,800 classes and 64 boxes: an estimate of 50 to
  100 µs per tick on the reference machine, against 2 to 5 µs today.
  So:
  - **x10,000** (100 µs per tick) stays reachable by an ordinary
    scenario, not guaranteed by a full one: at the caps the game may
    top out at x4,000 to x10,000; the speed display already shows the
    target and the achieved speed;
  - **validation** of a full-cap scenario (its idle and healthy runs
    over weeks) takes several minutes, against v0.3's 3;
  - the alternative, v0.3-sized caps (16 boxes, 8 × 6), keeps every
    scenario at x10,000 and fits a 56-lane map, which the owner ruled
    too small.
  The caps are measured, not designed: the estimate is replaced by
  `make bench`'s figure at the build, and the caps set from it.
- The lane sums add two additions per class; the `lanes` block is sent
  on the omniscient stream only, once a minute.

## 10. How traffic loads a box's resources *(proposed, O63)*

The owner's question (2026-12-14): how is traffic itself handled, and
how are a box's CPU, memory and disk affected? Kept to what v0.5
needs; the backups part builds on it.

### 10.1 What exists today (read in `flow.go`, flow-model §2, §6)

| Resource | Today |
|---|---|
| CPU | per call class `D_c`; one FIFO queue per box, Erlang C below saturation, a backlog above; `busy_b` |
| Memory | Little's law: `base_mem + L_b · mem_per_inflight`; above the size's RAM, the out-of-memory kill |
| Disk space | `disk_gb` on a size, "no mechanic" (catalogue §2); on a site box, v0.4's disks as parts that fail in arrays, with a capacity and a rebuild rate, no space used and no performance cost |
| Disk I/O | none |
| Network | lines carry no volume and have no bandwidth; an ISP line is a part that fails, with no speed |

### 10.2 The owner's direction: the kind gives the resources, the step gives the costs

The owner (2026-12-14, D422): a box's usage model depends on its kind,
and a journey carries its own impact on each box it crosses, so that
an infrequent journey can be a heavy hitter. Both, together:

- **The component kind decides which resources a box has** and where
  their capacities come from. Kinds stay a registry: each entry
  declares its resource profile, so v0.8's and v0.9's kinds (a cache,
  a message queue, a load balancer) bring their own.

  | Kind | CPU | Memory | Disk I/O | Disk space |
  |---|---|---|---|---|
  | `server` | the size's vCPUs | the size's RAM | — | — |
  | `database` | the size's vCPUs | the size's RAM | the size's `iops`, or the array's on a site box | the size's `disk_gb`, or the array's capacity |

- **Each step carries its cost per call on each resource of its box**
  *(proposed, O63)*, as `cpu_ms` does today; every new field optional,
  its absence today's value or 0:

  | Field | Meaning | Absent |
  |---|---|---|
  | `cpu_ms` | CPU time per call | required, as today |
  | `mem_mb` | memory held per call while in flight | the box's `mem_per_inflight`, as today |
  | `io_ops` | disk I/O operations per call | 0 |
  | `writes_kb` | data added per admitted call | 0 |

  A cost on a resource the box's kind does not have (`io_ops` on a
  server) is refused by the validator.
- **Bit for bit:** a box none of whose classes sets `mem_mb` computes
  its memory as today (`base_mem + L_b · mem_per_inflight`, the
  multiplication once, not per class); a box none of whose classes
  sets `io_ops` has no I/O queue at all; no `writes_kb`, no data. Every
  earlier scenario computes as before.

### 10.3 What a call costs, per resource

- **CPU: as today.**
- **Memory:** `mem_b = base_mem_b + Σ_c λadm_c · hold_c · m_c`, with
  `m_c` the step's `mem_mb` or the box's `mem_per_inflight` *(proposed,
  O63)*. A heavy export holding 200 MB per call in flight can bring a
  box to its out-of-memory kill with a handful of requests, alone.
- **Disk space: writes grow the data.** A database box holds **data**,
  with a size: `data_gb` on the box at the start (optional, default
  0). A step at a database may carry `writes_kb`, the data each
  admitted call adds (optional, default 0; reads add none). Per
  minute, the data grows by `Σ admitted calls · writes_kb` over the
  database's classes, summed in the minute integrals (one addition per
  write class per tick), so the growth lives at the minute layer.
  Nothing shrinks it at v0.5 but what the backups part may add
  (deleting old data is not a v0.5 action). Data is the data's, not
  the box's (D407): it is named (`<box>` at v0.5, its own id when v0.8
  separates them) and the backups copy it.
- **Capacity:** a cloud box's size's `disk_gb`, which gains its
  mechanic; a site box's array's usable capacity (its disks' capacity
  by its level). Resizing a cloud box to a size with more disk frees
  room, as the resize does today, with its downtime.
- **Disk I/O: a second queue at a box whose kind has I/O** *(proposed,
  O63; draft v3's "no I/O resource" withdrawn under D422)*. Weighed
  again with the owner's framing:

  | Way | What it teaches | Cost per tick | Verdict |
  |---|---|---|---|
  | **two queues in sequence within the box:** a call is served by the CPU, then by the disk; each a FIFO queue of its own | which resource saturates first (the USE method); a slow disk with an idle CPU; both latencies add | one more queue per I/O box, a few operations per I/O class | **proposed** |
  | one queue at the slower of the two rates (`μ = min(μ_cpu, μ_io)`) | the bottleneck only | almost nothing | rejected: it hides the CPU's own wait when the disk limits, and the latencies do not add |
  | I/O folded into CPU time while a backup runs | backups at peak slow everyone | a special case | rejected: a hidden factor |

  **The proposal:** at a box with I/O, each class first meets the CPU
  queue (today's equations, unchanged), then its admitted calls with
  `io_ops > 0` meet the **I/O queue**: capacity `IOPS_b` operations per
  second, a class's service time `D^io_c = io_ops_c / IOPS_b`, one
  server (`c = 1`, M/M/1: the disk as one device, a documented
  approximation), its own backlog and maximum (the box's `max_queue`),
  its own rejections. A class's time at the box is `R_c = W_b + D_c +
  W^io_b + D^io_c`, which feeds `hold` and so memory; its admitted share
  is the product of both queues'. Classes with no `io_ops` skip the I/O
  queue. Busy CPU and busy disk are separate figures.
- **Where the I/O capacity comes from** *(proposed, O63)*: a cloud
  size gains `iops`, default 3,000 (a general-purpose cloud volume's
  baseline, research costs-and-hosting §2.2); a site box's array: its
  disk model's new `iops` field times the disks that serve reads (one
  for a lone disk, all of a mirror's or a RAID 5's), writes' parity
  penalty ignored at v0.5. The hardware catalogue's disk models gain
  `iops` with their sources (the game master's, skill
  `hardware-catalogue`). A rebuilding array lends half its IOPS to the
  rebuild *(proposed)*: v0.4's rebuild gains the cost it lacked, and
  "a rebuild slows the database" meets the backups.
- **A backup's read** is a workload (§8.1) whose step at the database
  costs CPU and I/O: the backups part derives its `io_ops` from the
  data size, read in large operations (1 MB each, *proposed*), so
  sequential reads count against the same IOPS as the customers'
  queries. "The backup at 11:00 made every query slow" now shows on
  the disk, where it happens, with the CPU looking calm. Burst credits
  (fine for weeks, then slow at the worst moment) and a provisioned
  IOPS slider wait for a version that sells storage tiers (v0.9's
  database work or v0.11's hosting models).
- **Network: bulk transfers only.** Requests use no bandwidth at v0.5.
  A line gains a **rate** (Mbit/s) used only by **bulk transfers**: a
  backup sent to another box or off site, a restore. A transfer of
  `S` GB over a line takes `S · 8000 / rate` seconds; several transfers
  on one line at once share its rate equally. Rates come from the
  site's ISP line model (a new `mbps` field on `isp_line` models) for a
  line leaving a site, and from a default for a cloud line
  *(proposed: 1,000 Mbit/s)*. Bytes per request, a line saturated by
  requests and the egress charge are later: traffic on a line
  attributed to the module sending it is v0.8's (D409), latency from
  distance v0.12's.

### 10.4 At each limit

- **Disk full** *(proposed)*: from the tick after the minute the data
  reaches the capacity, **every write class at the database is
  rejected** (its calls fail at once, `e = 1` for that class, before
  the queue), and read classes go on. The database stays up; the
  journeys that write fail; the data stops growing. Real databases
  vary (PostgreSQL can stop altogether when it cannot write its log);
  the gentler rule teaches the cause and keeps the reads. The
  alternative, the database stopping, is for the owner (O63).
  The player gets room back by resizing (cloud), by adding disks or a
  larger array (site, v0.4's parts), or by what the backups part
  brings.
- **I/O saturated:** the I/O queue's backlog grows, its wait climbs
  (disks queue early: beyond about 70% busy, research
  simulation-models §6.5), and once its queue is full the I/O classes
  are rejected; the CPU may look idle meanwhile. A backup at peak, or
  a month-end export, is the usual cause.
- **Memory:** as today, the out-of-memory kill, now reachable by one
  heavy journey's `mem_mb` alone.
- **A line saturated:** transfers slow down (they share the rate);
  requests are not affected at v0.5.

### 10.5 What the player sees

- **`<box>.disk`**, the share of a data-holding box's capacity in
  use, joins `host_metrics_basic` *(proposed)*: disk usage is a basic
  host metric in every real agent. Like `cpu` and `mem`, it is "no
  data" when the box is down or unreachable. A box that holds no data
  shows none.
- The time left before the disk is full is the player's to work out
  from the curve; a forecast is v0.6's (alert forecasts, extension
  points v0.6 row).
- **`<box>.io`, the disk's busy share, waits for v0.6** *(proposed,
  O63)*, sold as a disk sensor. The player who sees a slow service
  with a calm CPU and memory has a question that v0.6's monitoring
  answers: the USE method's "check every resource", taught by a basic
  agent that does not. At v0.5 the player knows their own backup
  schedule, and the business signals say when it hurts. The
  alternative, `io` in the basic metrics from v0.5, is for the owner.
- A transfer's progress is the backups part's to show (its own
  status), not a line metric. A line's throughput waits for v0.6's
  sensors.

### 10.6 Heavy hitters

A **heavy hitter** is a journey, or a workload, that is a small share
of the requests and a large share of a box's load: a month-end
export, a report, an admin bulk job, an expensive query. Its per-call
cost (`cpu_ms`, `mem_mb`, `io_ops`) is large, so a few of its requests
saturate a box's CPU or disk, or blow its memory, and every other
journey sharing the box waits or fails with it: a **noisy neighbour
within one box**. v0.3's traffic mix already teaches it on the CPU
(an export a fifth of the server's load from one request in eighty);
per-step memory and I/O give it two more ways to bite.

- **The validator** reports, per box, each journey's and workload's
  share of the box's work on each resource beside its share of the
  requests, and warns when one source is under a tenth of a box's
  calls but over half of a resource's use at its peak, or when its own
  calls at their peak would take the box past its capacity or its RAM
  alone *(proposed, O63)*. A warning, not a refusal: a heavy hitter is
  a lesson a scenario may want.
- **The game master's tuning notes** (`scenario-writing`'s
  `tuning-capacity.md`, "A heavy journey") gain the memory and I/O
  arithmetic: `rate × mem_mb × hold` against the RAM left, `rate ×
  io_ops` against the IOPS, and how a heavy hitter timed for a busy
  hour (the month-end export at 11:00) makes a scenario's lesson.

### 10.7 Bit for bit, budget, later versions

- A scenario with no `data_gb`, `writes_kb`, `mem_mb` or `io_ops`
  holds no data, has no I/O queue, computes memory as today and shows
  no `disk`: every earlier scenario computes and encodes as before.
  Line rates are read only by transfers, which earlier scenarios do
  not have.
- Cost: one addition per write class per tick, one comparison per
  database per minute; transfers advance at the minute layer. The I/O
  queue is one M/M/1 per I/O box (no Erlang C loop, `c = 1`) and a few
  operations per I/O class: at the caps of §3, with a quarter of the
  boxes databases, an estimated 10–20% on the tick, inside the cap
  scenario's 100 µs (§9.5). `make bench` measures it; per-step `mem_mb`
  costs one multiplication per class on a box that uses it.
- v0.8: data named apart from the box it sits on (D407); bytes per
  call on a line, attributed to the module sending it (D409), would
  add a per-step `bytes` beside `writes_kb`. v0.9: read replicas
  share the data size and replication copies the writes, which
  `writes_kb` already measures; connection pools a further resource in
  a kind's profile, a cache's hit ratio its own; each new kind (cache,
  message queue, load balancer) declares its resources in the kind
  registry.

## 11. What else stops assuming "the server, then the database"

To be scoped by the v0.5 master spec (each read in the code before it
is specified):

- the simulation's layout and order: `meterOrder` becomes the calls
  graph's order (§4.3, §5.1); `buildJourneys` refuses a box twice on a
  path today and will accept it as two classes; `boxAt` reads a box's
  own fields from its first class, which stays right;
- the validator's topology check (`topology()`) and its findings: the
  caps, the lines, `from`, `requires`, workloads, the warnings of §3
  and §5.2;
- the map's layout and the player view (§9);
- hardware placement (v0.4's sites and their boxes) and reachability
  on a larger map;
- the generated catalogues (`scenario-catalog`, `player-cli`
  references) and `scenario-writing`'s guidance (D416);
- the performance budget (§9.5).

## 12. Forward compatibility with v0.8 and v0.9

Each choice checked against v0.8 (a v0.5 box read as one module on one
box, D407) and v0.9 (instances and load balancers):

| v0.5 choice | v0.8 | v0.9 |
|---|---|---|
| Flat `steps` with `id` and `from` | a step names a `module` where it names a `box`; ids and `from` unchanged; placement resolves the machine | unchanged: a step names what is scaled, not an instance |
| Sequential children only | `parallel` fan-out addable | hedged requests, the tail at scale, addable |
| A box more than once, several classes | the same for a module | per-instance queues split each class |
| Each call follows a line | relaxed: modules on one machine call without a line, and without the network delay (D412) | widened: a call follows a route through a load balancer to an instance |
| Cycles allowed, back edges lagged one tick | message queues break a cycle in time; direct-call cycles between modules work as boxes' do | connection pools bring exhaustion and deadlock (§5.2) |
| `requires` between journeys | unchanged; module failure feeds the gate's success | blocked customers retrying login: a retry storm on the auth path |
| Workloads `scheduled`, `per_active_customer`, `steady` | attached to modules; `fed_by` another module added as a driver | scaled with their module |
| Third parties as map nodes, inbound workloads, lost events counted | unchanged | the sender's retries and the burst on recovery |
| Lanes keyed by step and line | keyed by module too | an instance's line, one more entry |
| Caps measured by `make bench` (D421) | revisited with modules | revisited with instances |
| Data size per database, `writes_kb` per call; bulk transfers on a line's rate (§10) | data named apart from the box (D407); bytes per call on a line, attributed to the module (D409) | replicas copy the writes; read replicas share the data size |

## 13. Cost and sequencing

v0.5 grows noticeably: the topology and the call trees are likely
comparable in size to the backups themselves; gates (§7), cycles (§5),
workloads and third parties (§8) each add a little to the flow layer and the
validator, and the lane data (§9) to the stream. Sequenced first in
v0.5's build plan, since "another box" as a backup destination needs
it; workloads before the backups, which are built on them.

## 14. Open

O56 (the call tree's file shape and rules, the caps' targets, §3–§4,
§9.5), O58 (journeys of different criticality, §7), O59 (the lane
data in the omniscient view and stream, §9.2), O60 (circular
dependencies, §5), O61 (internal traffic, §8.1), O62 (inbound traffic
from a third party, §8.2), O63 (how traffic loads a box's resources,
§10), O64 (for v0.6: which sensor reveals what of a lane, §9.1).
Ruled: D419, D420, D421. Spec-writer proposes; the owner confirms.
