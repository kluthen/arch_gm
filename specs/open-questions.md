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
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305; O33 and O35 by D307 and D306; O37–O41 by D328–D333; O42 by D327. Concept-note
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
  architecture editing at the latest, which raises the same question
  for boxes. Owner.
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

## Closed on `v0.4-prep` (O36 on `v0.4-w2`), kept here for their IDs until v0.4's archive

- **O24 (2026-12-10) — the shop's three marks.** Closed by D296.
- **O25 (2026-12-10) — `install_part` during play.** Closed by D297.
- **O26 (2026-12-10) — shared premises' scope.** Closed by D298.
- **O27 (2026-12-10) — the canonical-JSON atom's wording.** Closed by D299.
- **O28 (2026-12-10) — v0.4's STABLE revisions.** Closed by D300.
- **O31 (2026-12-10) — pricing.** Closed by D303.
- **O32 (2026-12-10) — consulted-only offers.** Closed by D304.
- **O34 (2026-12-10) — the capacity claim.** Closed by D305.
- **O33 (2026-12-10) — launch-week's growth objective.** Closed by D307.
- **O35 (2026-12-10) — the contract's save guarantee.** Closed by D306.
- **O37 (2026-12-10) — v0.7's name.** Closed by D328.
- **O38 (2026-12-10) — how a roll picks its target.** Closed by D329.
- **O39 (2026-12-10) — a competitor's incident and the player.** Closed by D331.
- **O40 (2026-12-10) — the frequency budget and quiet periods.** Closed by D330, D332.
- **O41 (2026-12-10) — placeholders in an entry's wording.** Closed by D333.
- **O42 (2026-12-10) — a network delay for internet-wide events.** Closed by D327.
- **O36 (2026-12-10) — the landlord's line billed or not.** Closed by D349.
