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
O30 closed there by the owner's ruling D293; O24–O28 by the owner's rulings D296–D300; O31, O32 and O34 by D303–D305. Concept-note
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

- **O33 (2026-12-10) — launch-week's growth objective.** It asks 75
  customers from 50, reachable only through marketing's push: growth
  the player does not own (rule OW3). Options: (1) a new objective kind
  bounding the push's prospects not won to the service ("lose at most N
  of the launch's prospects"), an engine change; (2) keep the count,
  attributed to marketing in the briefing, as an accepted exception;
  (3) a floor and a bound on customers lost only, which loses the
  conversion lesson. Proposed: (1), with (2)'s wording until it is
  built. Owner.
- **O35 (2026-12-10) — the contract's save guarantee after D302.**
  `contract_arch_gm` item 4 promises that across engine versions a save
  still loads and replays, and its expectation that a format-1 save
  loads in every later version; `req_save_and_replay` and
  `rule_replay_verifies_checkpoints` say the same. Your ruling D302
  ("saved games can be lost until v1.0") removes that promise; under the
  contract's own rule, narrowing a guarantee is a MINOR bump, 0.2.0.
  Proposed (documentalist): "a save is self-contained and replays
  identically under the engine version that recorded it; until v1.0 no
  later engine owes it compatibility, and a save replayed by another
  version reports a differing checkpoint naming both versions", the two
  atoms softened to match, contract 0.2.0. Confirm. Owner.

## Closed on `v0.4-prep`, kept here for their IDs until v0.4's archive

- **O24 (2026-12-10) — the shop's three marks.** Closed by D296.
- **O25 (2026-12-10) — `install_part` during play.** Closed by D297.
- **O26 (2026-12-10) — shared premises' scope.** Closed by D298.
- **O27 (2026-12-10) — the canonical-JSON atom's wording.** Closed by D299.
- **O28 (2026-12-10) — v0.4's STABLE revisions.** Closed by D300.
- **O31 (2026-12-10) — pricing.** Closed by D303.
- **O32 (2026-12-10) — consulted-only offers.** Closed by D304.
- **O34 (2026-12-10) — the capacity claim.** Closed by D305.
