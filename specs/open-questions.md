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
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300. Concept-note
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

- **O31 (2026-12-10) — is pricing the player character's?** Proposed:
  no; the price per month is the company's, and a change could reach
  the player only as an offer (approve or decline). Alternative: a
  pricing action, which makes revenue a lever and growth objectives
  fair game. Owner, any later version; a candidate board meeting
  milestone may answer it (D294).
- **O32 (2026-12-10) — should some offers only consult the player?**
  Today every offer binds (the player is the approver, a founder's
  agreement). A *consulted* category (the player's answer is advice; a
  deal may go through despite a decline, by a draw or the scenario's
  say) would teach living with a decision you advised against, and
  warning upward in terms the business reads. A new mechanic: which
  category (business deals, campaign requests), and in which version?
  A candidate board meeting milestone may answer it (D294). Owner.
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
  Whether, and in which version (it leans on v0.6's monitoring); a
  candidate board meeting milestone may answer it (D294). Owner.
