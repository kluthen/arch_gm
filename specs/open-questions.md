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
(by D266) and O23 (by D267). O29 was reserved there and never used. Concept-note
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

- **O24 (2026-12-10) — the shop's three marks.** The owner ruled the
  narrow reading of O23 (D267): the player's catalogue lists what can
  be bought or used now, and "more" reveals the rest. Proposed (D277):
  the GM marks each hardware model and each size `shown`, `more` (with
  the reason it cannot be bought) or `hidden` until an offer or an event
  unlocks it; unmarked sizes keep v0.3's behaviour. Confirm, or change.
  Owner, before v0.4's build plan.
- **O25 (2026-12-10) — buying protection during play (`install_part`).**
  The owner's lean list (D260) names repairs, not installs; the
  roadmap's counters (UPS, a second switch, a second internet line, a
  second power supply) and the shop of D267 imply buying hardware in
  play. Proposed (D275): `install_part` adds a PSU, a switch, a UPS or
  a line from the spares (a line by subscription); the RAID level stays
  the GM's, fixed. Alternative: only the GM's starting setup and offers
  install hardware. Owner, before v0.4's build plan.
- **O26 (2026-12-10) — how much of shared premises v0.4 carries.**
  Proposed (D278): the landlord's network repaired only on a ticket,
  and landlord outages as events; deferred: carrier-grade NAT (no
  inbound port without a paid static IP), contended bandwidth at office
  hours, a blocklisted shared IP. The first is the strongest lesson
  ("a public service from someone else's network") and costs one site
  trait and one add-on. Owner, before v0.4's build plan.
- **O27 (2026-12-10) — correcting a STABLE atom's sentence on canonical
  JSON.** `specification_scenario_canonical_json` says every omitted
  optional segment trait is written with its default model; the code
  (and its parent rule atom) leave out the fields added after v0.1
  when at their default, so v0.1's hashes hold (D284). Proposed: the
  specification atom names those exceptions; nothing in the code
  changes. A STABLE atom's revision needs your sign-off. Owner.
- **O28 (2026-12-10) — signing off v0.4's revisions of STABLE intent.**
  The declared-intent ingestion of the v0.4 draft (documentalist, commit
  ab0837d) lists 31 STABLE atoms v0.4 would revise, each with a proposed
  rule (billed in every state → rented boxes only; box states;
  `req_player_view`; a box that does not serve; the catalogue,
  listing, notices, validator, canonical JSON, game image…), and
  proposes `contract_arch_gm` 0.1.4 as a PATCH, reading the box state
  and upcoming kind's move from enum to string as a widening; a client
  validating strictly against the old enum could call it MINOR. Sign
  off (with the master spec's approval), and rule PATCH or MINOR.
  Owner, before v0.4's build plan.

- **O30 (2026-12-10) — where the player character lives.** Proposed
  (D291): a standing document,
  [player-character.md](player-character.md), outside versions like the
  personas, cited by one line in each master spec's §3 from the next
  consolidation; v0.4's draft is left as it is. Alternative: a section
  of the v0.4 master spec, consolidated per version. Owner.
- **O31 (2026-12-10) — is pricing the player character's?** Proposed:
  no; the price per month is the company's, and a change could reach
  the player only as an offer (approve or decline). Alternative: a
  pricing action, which makes revenue a lever and growth objectives
  fair game. Owner, any later version.
- **O32 (2026-12-10) — should some offers only consult the player?**
  Today every offer binds (the player is the approver, a founder's
  agreement). A *consulted* category (the player's answer is advice; a
  deal may go through despite a decline, by a draw or the scenario's
  say) would teach living with a decision you advised against, and
  warning upward in terms the business reads. A new mechanic: which
  category (business deals, campaign requests), and in which version?
  Owner.
- **O33 (2026-12-10) — launch-week's growth objective.** It asks 75
  customers from 50, reachable only through marketing's push: growth
  the player does not own (rule OW3). Options: (1) a new objective kind
  bounding the push's prospects not won to the service ("lose at most N
  of the launch's prospects"), an engine change; (2) keep the count,
  attributed to marketing in the briefing, as an accepted exception;
  (3) a floor and a bound on customers lost only, which loses the
  conversion lesson. Proposed: (1), with (2)'s wording until it is
  built. Owner.
- **O34 (2026-12-10) — the player's capacity claim as a mechanic.**
  The player character may tell the business the platform has headroom
  (D291), and marketing answers with a push offer or a push on its own
  terms and timing. Sketch: a player action "declare headroom", or an
  answer to a periodic "can we grow?" from marketing, that makes a push
  offer likely; over-claiming brings prospects to a failing service.
  The claim rests on evidence the player can see (owner, 2026-12-10:
  "without concrete numbers, how do we truly say we're strong enough?"):
  it is available, or credible, only with monitoring in place (today
  the free basic host metrics, `<box>.cpu` and `.mem`; v0.6 sells
  more), and it states a figure, such as the peak CPU of the last week
  and the headroom it leaves, in percent or in customers. Open in the
  sketch: whether an unmeasured claim is refused or only discounted by
  marketing (a smaller push, or none), and what an over-stated claim
  costs beyond the push's prospects not won (marketing's trust: fewer
  or later offers). Teaches capacity planning as a promise to the
  business, made from measured utilization at peak, not gut feeling: no
  monitoring, no promise; over-promising costs customers not won.
  Whether, and in which version (it leans on v0.6's monitoring). Owner.
