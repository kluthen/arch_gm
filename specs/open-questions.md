# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Archived, with
their IDs kept: O1 and O2 (closed in v0.1) in
[archive/v0.1/open-questions-O1-O2.md](archive/v0.1/open-questions-O1-O2.md). Closed on
branch `v0.2-prep` before the merge: O4 (by D86) and O8 (by D85). Closed
at v0.2's wave 1 and archived once v0.2 was built: O11 (by D180), O18
(by D179) and O19 (by D177), one file each in
[archive/v0.2-built/](archive/v0.2-built/README.md). Closed on branch
`v0.3-prep` by D216 and archived once v0.3 was built: O5, in
[archive/v0.3-built/open-questions-O5.md](archive/v0.3-built/open-questions-O5.md).
Closed on branch `v0.4-prep` by the owner's rulings of 2026-12-10: O22
(by D266) and O23 (by D267). O29 was reserved there and never used.
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305; O33 and O35 by D307 and D306; O37–O41 by D328–D333; O42 by D327; O49 and O50 (the roadmap's v0.8) by D409 and D411. Concept-note
IDs (C#, P#, Q#) refer to [docs/concept-notes.md](../docs/concept-notes.md);
`ux Q#` to [ui_ux/open-questions.md](../ui_ux/open-questions.md).

- **O6 (2026-12-07, reworded 2026-12-08) — do basic alerts stay free in
  v0.6?** v0.1 gives every player alert rules on the free basic metrics
  and the business figures (D43). When v0.6 sells monitoring (sensors,
  alert policies, silences), do the basic alert rules stay free, become
  limited (a number of rules), or move into what is bought? For v0.6's
  spec.
- **O7 (2026-12-07) — keeping scenarios from students who have the
  files.** v0.1 has one branch and no sealing (D31). When scenarios are
  handed to students as files, do they need a game-only distribution (as
  db_audit_gm's `main`), a sealed event block, or only the website? At
  the latest for v1.0.
- **O12 (2026-12-08) — the omniscient view in the UI, for authors.** An
  author's overlay (hidden states, rates, the event schedule) would help
  a teacher explain a game afterwards and an author tune one. Out of
  v0.2; for v1.0's post-mortem at the latest. Owner.
- **O21 (2026-12-09) — newcomer cohorts and a churned-customer pool.**
  v0.1's extension points foresaw customers brought by a marketing push
  keeping their own satisfaction for a while, and churned customers
  going to a pool rather than back to the market. v0.3 does neither
  (D209): converts join the segment's stock. Revisit if v0.3's
  playtests show pushes teaching the wrong lesson. Owner, any later
  version.
- **O13 (2026-12-08) — watching a playtest live.** The playtest server
  serves no UI in v0.2 (D87). A read-only UI there would let the owner
  watch the playtester play; it must then offer nothing that changes a
  game. Owner, any later version.
- **O45 (2026-12-10) — observables for parts installed in play.** In
  v0.4 the observable list is fixed at the start, so a part the player
  installs (a second line, a UPS, a PSU) has no `<part>.status` to
  alert on (D369). Should the list grow in play (the stream's hello
  and the alert rule form following it), or stay fixed? With v0.8's
  architecture editing (modules placed in play) at the latest; v0.9's
  scaling out (instances added in play) raises the same question for
  boxes. Owner.
- **O51 (2026-12-11) — taking out or cancelling a support contract in
  play.** v0.4 places a support contract from the scenario only (D390);
  office-server's brief wanted the trade-off "spares up front or a
  monthly contract" as the player's choice. An action or an offer
  effect that adds (or ends) one, with its vendor, fee and tickets?
  Meanwhile the view's shop block lists a scenario's support model
  marked `shown` with its price (the author's state prints "shown,
  25.00"), though nothing buys it; the UI's shop shows only the five
  kinds sold (D390), so no player screen shows it. Settle the mark with
  this question. Raised by chunk 24 (D413). Owner, a later version.
- **O52 (2026-12-11) — adding the hardware sensor to a site in play.**
  `hardware_health` is granted from the start or never; office-server's
  brief wanted the player to install it. An action or an offer effect,
  and its price? Likely with v0.6's monitoring, which sells sensors.
  Raised by chunk 24 (D413). Owner.
- **O53 (2026-12-11) — a scripted failure of the part installed at the
  start only.** A `part_failure` event targets a slot, so it also
  strikes a part the player swapped in before it fires, punishing the
  pre-emptive replacement a lesson on worn parts rewards. power-cut
  used the model's own draw with a use-level failure override instead.
  A parameter (`original_only`) or that as the event's meaning? Raised
  by chunk 24 (D413). Owner, a later version.
- **O54 (2026-12-11) — a UPS's battery as a part of its own, its
  runtime shrinking with age.** In v0.4 a UPS is one part with a fixed
  `runtime`: a worn battery fails outright, never shortens the cover.
  A battery that ages (shorter runtime, replaceable alone) would teach
  "the UPS that held last year may not hold now". Raised by chunk 24
  (D413). Owner, a later version.
- **O55 (2026-12-11) — does a landlord check its whole network on any
  ticket?** A ticket names one part: on the coworking space, a ticket
  on the landlord's switch while the line failed closes "no fault
  found", and the player loses a day. Accepted in coworking-space as
  its lesson (name the right part, or open both). Should a landlord's
  ticket cover its whole network on the site, as a real landlord's
  technician would look? Raised by chunk 24 (D413). Owner.
- **O56 (2026-12-12) — how a journey's call tree is written, and its
  rules.** v0.5 turns a journey from a chain into a call tree (D415);
  today `steps` is a flat list. The shape in the scenario file (nested
  children, or a `from` on each step), kept an addition under format 1;
  and the rules proposed in
  [topology-and-call-trees.md](topology-and-call-trees.md) §4:
  children called one after the other (no parallel fan-out), a box
  appearing more than once as several call classes, each call
  following a line, no cycle among the box-to-box lines. For the v0.5
  master spec; spec-writer proposes, owner confirms. **Proposal ready
  (2026-12-14,
  [topology-and-call-trees.md](topology-and-call-trees.md) draft v2
  §3–§4):** a flat `steps` list, each step an optional `id` (default
  its box id) and `from` (an earlier step; absent, the step just
  before, today's meaning); children called in list order, one after
  the other, a later sibling not called once an earlier one's subtree
  reaches a box that does not serve; a box more than once as several
  classes; each call along a line, usable either way; a tree starts at
  a server, a database makes no calls; unused boxes and lines allowed
  with a warning; caps 16 boxes, 8 steps per journey. "No cycle"
  replaced by O60. **Caps revised (2026-12-14)** after the owner's
  ruling D421 (caps are performance limits, measured by `make
  bench`): targets 64 boxes, 16 segments, 12 journeys per segment,
  16 steps per call tree, 32 workloads, 16 third parties; a cap
  scenario's tick ≤ 100 µs on average (draft v3 §3, §9.5). Owner.
- **O57 (2026-12-12) — can an account end its contract early after
  repeated SLA breaches?** Today an account leaves only at renewal
  (`logistic_renewal`, no churn between renewals), so in big-deal
  Kestrel Foods, whose 12-month term renews in March 2028 while the
  game ends 8 May 2027, cannot be lost once accepted: a server not
  resized in time costs only tickets and a lower satisfaction nothing
  reads before the end. v0.13 plans SLA penalties as service credits
  only (ledger kinds) and error-budget burn as alert rules. Real
  contracts often carry a termination-for-breach clause, which would
  make "lose an accepted contract mid-term" a lesson. Options: credits
  only (as planned); termination after N breached SLA windows in a
  row or within a period, on top of credits; termination as a
  GM-set clause per account (absent by default). Each must say how it
  sits with `logistic_renewal` (does a breach also weigh on the
  renewal, does an ended contract count as lost in the result) and
  with the account manager's outlook (a warning before termination,
  as 30 days before a renewal). For the v0.13 master spec. Owner.
- **O58 (2026-12-14) — journeys of different criticality: a journey
  that gates others.** The owner's input: a failed login makes most
  of the service unreachable, a minor journey failing only makes
  people grumble. Proposal
  ([topology-and-call-trees.md](topology-and-call-trees.md) §7):
  `requires` on a gated journey (same segment, chains allowed, no
  cycle), no criticality class (criticality follows from weight and
  what requires the journey); blocked requests kept out of the flow
  and counted failed at the blocked journey's weight; the gate's
  success read from the previous tick; no sessions modelled; a
  non-critical journey is a low weight nothing requires; soft
  dependencies inside a tree left to v0.8. Owner.
- **O59 (2026-12-14) — the data behind a lane view of the call
  trees.** The owner's input: each journey's call tree its own lane on
  the map, coloured per journey or segment, groundwork for v0.8 and
  v0.9. The player view is ruled (D420: existence only, `requires`
  and weight hidden) and the lane ceiling with it (D421). Still
  proposed (§9.2, §9.5): per-call minute means and per-journey blocked
  in the omniscient view, a `lanes` block in the omniscient stream
  keyed by source kind, source, journey, step and line; the v0.5
  reference scenario's budget (≤ 10 µs a tick). The screen is
  ux-writer's v0.5 design (§9.4, an input). Owner.
- **O60 (2026-12-14) — circular dependencies in the box graph.** The
  owner expects journeys such as A → B → A → C. Ruled: A used twice is
  A's load twice (D419). Proposal (§5): a call
  tree stays a tree, the box graph may have a cycle; the flow takes
  the previous tick's admitted calls on a back edge (one pass, state
  only on a cyclic map), a fixed point rejected; the validator warns of
  each cycle; v0.5 teaches the capacity held twice (memory, OOM);
  exhaustion and deadlock under load wait for v0.9's connection pools;
  start-up order (a box that cannot boot because its dependency needs
  it) noted for the roadmap, home to choose: v0.8 or v0.10. Owner.
- **O61 (2026-12-14) — internal traffic in v0.5.** The owner's input:
  load not from customers' requests (scheduled jobs, batch, per active
  customer). v0.5's backups need it. Proposal (§8.1): an optional
  `architecture.workloads` block, each a call tree with a driver
  (`scheduled`, `per_active_customer`, `steady`; a registry), no Apdex
  or exposure, its failure reaching customers only through the boxes
  it loads, its success share kept for the backups part; no player
  action on the game master's workloads; modules, `fed_by` and
  notifications stay v0.8's. Whether `per_active_customer` is in v0.5
  or cut if v0.5 grows too large. Owner.
- **O62 (2026-12-14) — inbound traffic from a third party.** The
  owner's input: a payment provider's notifications, a partner's
  integration (a webhook) sending events in. Proposal (§8.2):
  `architecture.third_parties` as map nodes with lines to boxes; their
  traffic a workload with `source`; rejected events lost and counted
  (`third_party.<id>.lost`), no retry, no business consequence at
  v0.5; retries and the burst on recovery v0.9's; delivery delays,
  rate limits, events tied to invoices, a partner SLA, what a lost
  event costs v0.14's, with a roadmap note that inbound integrations
  belong there beside outbound. Alternative left open: a small,
  explicit ledger effect for a `payments` source at v0.5. Owner.
- **O63 (2026-12-14) — how traffic loads a box's resources.** The
  owner's question: how a box's CPU, memory and disk are affected by
  traffic. Proposal
  ([topology-and-call-trees.md](topology-and-call-trees.md) §10): CPU
  and memory as today; a database's data size (`data_gb`) growing by
  `writes_kb` per admitted write call, at the minute layer, against
  the size's `disk_gb` or the array's capacity; disk full rejects the
  write classes, reads go on (alternative: the database stops); lines
  gain a rate (Mbit/s, `mbps` on ISP line models, a cloud default of
  1,000) used only by bulk transfers, which share it; `<box>.disk`
  joins `host_metrics_basic`. **Revised under the owner's direction
  D422 (draft v4 §10.2–§10.6):** per-step optional costs `mem_mb`
  (overriding the box's `mem_per_inflight`) and `io_ops` beside
  `cpu_ms` and `writes_kb`; at a box whose kind has I/O, a second
  FIFO queue after the CPU's (M/M/1 at the box's IOPS: a size's
  `iops`, default 3,000, or the array's from a new `iops` on disk
  models), the two latencies adding; a rebuilding array lending half
  its IOPS to the rebuild; a backup's read costing I/O in 1 MB
  operations; `<box>.io` waiting for v0.6 (alternative: a basic
  metric from v0.5); heavy hitters warned of by the validator and
  covered in the GM's tuning notes. Owner.
- **O64 (2026-12-14) — for v0.6: which sensor reveals what of a
  lane.** Without monitoring a lane shows existence only (D420). v0.6
  must decide which sensor grants a lane's rate and latency, a
  journey's request metrics (rate, errors, duration), whether any
  sensor reveals `requires` or it stays the briefing's, whether
  weight is ever shown, a workload's schedule and load, a third
  party's lost events, and where each sensor runs
  ([topology-and-call-trees.md](topology-and-call-trees.md) §9.1).
  For the v0.6 master spec. Owner.


## The roadmap's questions, closed, kept here for their IDs until their version's archive

v0.7's (O37–O42) closed on `v0.4-prep`; v0.8's (O49, O50) on
`roadmap-v0.8-architecture`.

v0.4's closed questions O24–O28 and O31–O36 are archived in
[archive/v0.4-built/open-questions-O24-O36.md](archive/v0.4-built/open-questions-O24-O36.md).

- **O37 (2026-12-10) — v0.7's name.** Closed by D328.
- **O38 (2026-12-10) — how a roll picks its target.** Closed by D329.
- **O39 (2026-12-10) — a competitor's incident and the player.** Closed by D331.
- **O40 (2026-12-10) — the frequency budget and quiet periods.** Closed by D330, D332.
- **O41 (2026-12-10) — placeholders in an entry's wording.** Closed by D333.
- **O42 (2026-12-10) — a network delay for internet-wide events.** Closed by D327 (revised by D412: a hop between machines adds one from v0.8).
- **O49 (2026-12-11) — where the network and data traffic milestone goes.** Closed by D409: folded into v0.8.
- **O50 (2026-12-11) — the word for a unit of the service's software, and v0.8's name.** Closed by D411: *module*.
