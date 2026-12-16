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
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305; O33 and O35 by D307 and D306; O37–O41 by D328–D333; O42 by D327; O49 and O50 (the roadmap's v0.8) by D409 and D411. Closed in
v0.5 and archived once it was built (D547), in
[archive/v0.5-built/](archive/v0.5-built/README.md): O56 (by D423) in
[open-questions-O56.md](archive/v0.5-built/open-questions-O56.md);
O58–O63 (by D424–D429) in
[open-questions-O58-O63.md](archive/v0.5-built/open-questions-O58-O63.md);
O65 (by D433–D435), O67–O76 (by D439, D440, D442, D444, D445–D452),
O78 (by D523) and O79 (by D524) in
[open-questions-O65-O79.md](archive/v0.5-built/open-questions-O65-O79.md).
O66 and O77 were never used. Concept-note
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
- **O87 (2026-12-15) — v0.5.1's definition of done item 11 with
  durability embedded (D572).** Item 11 asks the game object's excess
  methods down by half; about half of `Game`'s methods are durability's
  (258 of 498 declarations), so chunks 21 and 22a (about 57) cannot
  reach it; with 22a dropped (D576), only chunk 21's share moved. Options: count durability's embedded methods apart and
  record them as the debt (spec-writer's recommendation); keep the
  target and take the partial move of durability's methods that touch
  nothing of the cycle (about 60 to 80, still short of it, and moved
  again when v0.7.1, formerly v0.5.3 (D573), designs the ports); accept the item unmet;
  or, since D577 gives durability's extraction to the new v0.5.2, carry
  the halving into v0.5.2's definition of done. Gate
  G5 of the v0.5.1 build plan, blocks the release gate. Owner.
- **O92 (2026-12-16) — an order test's expectation under D597
  (v0.5.2).** D597 lets a cut change an accidental order or value. The
  order tests (v0.5.2 MS §14.1) pin the map's cross-subsystem orders,
  each shown to fail on its reversal. May a cut change one of those
  orders, the test's expectation updated in the golden re-record commit
  with its cause (a); or does a changed order test stay a stop (b,
  spec-writer's recommendation: those orders were pinned because a cut
  must keep them, and they are what a package written fresh under D598
  is checked against)? Until ruled, (b) holds. Blocks nothing today.
  Owner.
- **O93 (2026-12-16) — does D600's narrowing reach chunk 4 (map rows
  5–8)? (v0.5.2).** D600 names chunk 5 only, so chunk 4's Done when
  still asks every order of rows 5–8 pinned or proven to commute, and a
  senior is closing its unproven orders now. Extend D600 to chunk 4 (a:
  its remaining orders that decide no outcome, loss or charge listed as
  accidental, no proof; spec-writer's recommendation, the same reasoning
  holds, though rows 5–8 sit in restores, ransomware and an outage,
  where most orders do touch what is lost); or keep chunk 4 as written
  (b). Until ruled, (b) holds. Blocks nothing; it decides how much work
  chunk 4's senior still has. Owner.

## v0.5.2's questions, closed, kept here for their IDs until its archive

- **O89 (2026-12-15) — the per-type exceptions list's opening content
  (v0.5.2).** Closed by D589: option (a), re-evaluated at v0.5.2's end.

## v0.5.1's questions, closed, kept here for their IDs until its archive

- **O88 (2026-12-15) — the fate of v0.5.1's chunk 22a (the flow plan
  extracted).** Closed by D576: dropped.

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
