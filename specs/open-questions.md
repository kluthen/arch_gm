# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Archived, with
their IDs kept: O1 and O2 (closed in v0.1) in
[archive/v0.1/open-questions-O1-O2.md](archive/v0.1/open-questions-O1-O2.md). Closed on
branch `v0.2-prep` before the merge: O4 (by D86) and O8 (by D85). Closed
at v0.2's wave 1 and archived once v0.2 was built: O11 (by D180), O18
(by D179) and O19 (by D177), one file each in
[archive/v0.2-built/](archive/v0.2-built/README.md). Concept-note
IDs (C#, P#, Q#) refer to [docs/concept-notes.md](../docs/concept-notes.md);
`ux Q#` to [ui_ux/open-questions.md](../ui_ux/open-questions.md).

- **O5 (2026-12-07, updated 2026-12-08) — calibration of the v0.1
  customer defaults.** The defaults (fall 1 h, rise 72 h, threshold 0.7,
  3% base monthly churn, 30% per active day at zero satisfaction, 5% of
  sign-ups independent of satisfaction, initial 0.95; D48) are first
  guesses; the first playtests should say whether outages, and repeated
  mild slowness, cost a plausible number of customers. Owner and GM,
  after the first playtests.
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
- **O22 (2026-12-10) — the v0.3 reference scenario's model set.** The
  reference uses `peak_end`, `linear_hazard`, `steady_rate`, monthly
  billing and `delayed_signals`, not `bass`, `remembered_hazard`,
  anniversary billing or offer `requirements`, because every valid
  fixture also seeds `FuzzCanonicalRoundTrip` against the scenario
  package's stand-in registry, which lacks them (D256). Decide whether
  the stand-in registry grows (or the fuzz seeding stops depending on
  it) and the reference takes the richest models. Spec-writer, v0.4.
- **O23 (2026-12-10) — which sizes the player view's catalogue lists.**
  v0.3 reads `req_player_view`'s "the catalogue entries the scenario
  makes available" narrowly (D257): a size an offer unlocks appears only
  once accepted, but a size no box may ever use (`resize` unavailable)
  stays listed. The broader reading lists only sizes some box can
  reach now. Owner, at v0.2's G11 or v0.4.
- **O13 (2026-12-08) — watching a playtest live.** The playtest server
  serves no UI in v0.2 (D87). A read-only UI there would let the owner
  watch the playtester play; it must then offer nothing that changes a
  game. Owner, any later version.

