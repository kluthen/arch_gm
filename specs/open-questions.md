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
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305; O33 and O35 by D307 and D306; O37–O41 by D328–D333; O42 by D327; O49 and O50 (the roadmap's v0.8) by D409 and D411. O56 and O58–O63
(v0.5's more boxes) closed on `v0.5-prep` by the owner's rulings
D423–D429, and O65 by D433–D435; O66 was reserved there and never
used. Concept-note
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
- **O64 (2026-12-14) — for v0.6: which sensor reveals what of a
  lane.** Without monitoring a lane shows existence only (D420). v0.6
  must decide which sensor grants a lane's rate and latency, a
  journey's request metrics (rate, errors, duration), whether any
  sensor reveals `requires` or it stays the briefing's (the owner
  accepted spec-writer's leaning: likely the briefing's), whether
  weight is ever shown (leaning: never by a sensor), a workload's
  schedule and load, a third party's lost events, `<box>.io` (the
  disk's busy share, D429), and where each sensor runs
  ([topology-and-call-trees.md](topology-and-call-trees.md) §10.1).
  For the v0.6 master spec; carried as a named gap in the v0.5 master
  spec (§31). Owner.
- **O78 (2026-12-14) — does a settled data loss reach customers in a
  minute without traffic?** The STABLE atom
  `rule_no_traffic_no_satisfaction_change` says a minute with no
  traffic leaves satisfaction untouched; the approved MS §19 reads the
  settled loss `b` whether or not the minute has traffic, after the
  fades and the stock move. Raised by wave 4's preflight (32ed73d).
  Recommendation: keep MS §19 and revise the atom to except a settled
  loss: the atom guards against unseen failures (a 3 a.m. crash), while
  a loss is settled once and its customers find it whenever they come
  back; with `b = 0` every earlier expectation holds. The alternative,
  holding `b` until the segment's next minute with traffic, adds a
  pending loss to the state. Gate G8, blocking chunk 13. Owner.
- **O79 (2026-12-14) — the path of the restore button's refusals on
  its box.** MS §21.3 gives `box_down`, `restore_running` and
  `hardware_work` the path `box`, but the restore entry's box is its
  target (one entry per box), not a parameter: the request has no
  `box` field, and `set_policy`'s refusals on its target use `target`.
  Recommendation: `target`, for a client mapping a refusal to the
  field it sent; until ruled, chunks 11 and 12 build `box` as the
  master spec says. Not a gate. Owner.

## The roadmap's questions, closed, kept here for their IDs until their version's archive

v0.7's (O37–O42) closed on `v0.4-prep`; v0.8's (O49, O50) on
`roadmap-v0.8-architecture`; v0.5's more boxes (O56, O58–O63, O65) and
durability (O67–O76) on `v0.5-prep`.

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
- **O56 (2026-12-12) — how a journey's call tree is written, and its rules.** Closed by D423.
- **O58 (2026-12-14) — journeys of different criticality.** Closed by D424.
- **O59 (2026-12-14) — the data behind a lane view.** Closed by D425 (the player view by D420).
- **O60 (2026-12-14) — circular dependencies in the box graph.** Closed by D426.
- **O61 (2026-12-14) — internal traffic in v0.5.** Closed by D427.
- **O62 (2026-12-14) — inbound traffic from a third party.** Closed by D428.
- **O63 (2026-12-14) — how traffic loads a box's resources.** Closed by D429.
- **O65 (2026-12-14) — off-site backups: what holds them, what makes them pay, restoring from carried disks.** Closed by D433–D435.
- **O67 (2026-12-14) — backup policies and copies.** Closed by D439 (the policy at the centre), details D442.
- **O68 (2026-12-14) — continuous backup and point-in-time recovery.** Closed by D445.
- **O69 (2026-12-14) — the restore button: modes, duration, outcomes.** Closed by D446.
- **O70 (2026-12-14) — restore tests and broken backups.** Closed by D447.
- **O71 (2026-12-14) — what customers feel of a data loss.** Closed by D448.
- **O72 (2026-12-14) — replication in v0.5.** Closed by D449.
- **O73 (2026-12-14) — RPO, RTO and service tiers.** Closed by D450.
- **O74 (2026-12-14) — removable media and carrying them.** Closed by D451.
- **O75 (2026-12-14) — what the player sees and does.** Closed by D440 (policies and two buttons), details D444.
- **O76 (2026-12-14) — the money of backups.** Closed by D452.
