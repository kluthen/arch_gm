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
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305; O33 and O35 by D307 and D306. Concept-note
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

- **O36 (2026-12-10) — is the landlord's internet line billed on shared
  premises?** (ux Q66.) MS v0.4 §13 bills every internet line a monthly
  `service_fee`, and §12.3 item 1 gives every part's `monthly`; but on
  shared premises the line is the landlord's, outside the player's
  inventory as owned (§6.1), and §12.3 item 13 says only that the rent
  covers repair tickets. Proposed: the rent covers the line too: no
  `service_fee`, no Costs row, the part's `monthly` null; a GM who wants
  the player to pay for it sets a recurring expense. The alternative:
  the line bills like an office line. Blocks v0.4 build plan chunk 8
  (the service fees) and the view's `monthly` (chunk 13), gate G6.
  Owner.

v0.7's (random events, competitors and the news feed: D318; the
roadmap's numbers from D319), for its spec:

- **O37 (2026-12-10) — the milestone's name, and the library's.**
  Working title "Random events, competitors and the news feed"; the
  library's working name *random events*, the alternative *everyday
  events*. Proposed: keep *random events* for the library (it says how
  they come) and call the milestone "The world around the company".
  Owner.
- **O38 (2026-12-10) — how a roll picks its target.** Proposed: each
  roll first picks a target, the player's company or a competitor, by
  a weight the game master may tune; if the player's company is picked
  and the event does not apply to it (a dead disk where it has no
  disks), it falls to a competitor and lands as news. The draws then
  do not depend on the scenario's content. Alternative: draw only
  among the events that apply, which moves every later draw when the
  architecture changes. Owner.
- **O39 (2026-12-10) — does a competitor's incident ever touch the
  player?** Proposed: news only at first. Later, or in this milestone:
  a competitor's outage sends some of its customers looking elsewhere
  (prospects for the player's segments). Owner.
- **O40 (2026-12-10) — the frequency budget and quiet periods.** How
  many random events a game month may hold at most, and whether they
  keep away from the game master's major events (a quiet window before
  and after each, so the lesson is not muddied). Proposed: a budget
  per scenario with a default, and a quiet window around every event
  the game master declares felt, both the game master's to tune.
  Owner.
- **O41 (2026-12-10) — placeholders in an entry's wording.** Does an
  entry's text carry placeholders filled at load (the competitor, the
  part, the amount), or is each variant written whole? Proposed:
  placeholders from a closed list, filled when the scenario is
  resolved, so its canonical JSON (and a save) holds the final words.
  Owner.
- **O42 (2026-12-10) — a network delay for internet-wide events.**
  The owner's example: an internet exchange point (IXP) losing 30% of
  its capacity raises customers' response times for a few days,
  announced in the news feed. The engine has no network latency today:
  response time comes from the boxes alone, and v0.4's site lines are
  only up or down; latency from distance is in "Going global" (v0.11).
  Proposed: v0.7 brings a minimal **network delay**, a term added to
  every request's response time, zero by default (earlier scenarios
  play unchanged), which a random event or a game master's event
  raises for a while, globally or for one segment; geography and
  latency per region stay in v0.11. The lesson fits right after
  monitoring: response times rise while the servers look healthy, and
  the feed says why ("it's not us"). Alternative: such events are news
  only until v0.11. Owner.

## Closed on `v0.4-prep`, kept here for their IDs until v0.4's archive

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
