# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Archived, with
their IDs kept: O1 and O2 (closed in v0.1) in
[archive/v0.1/open-questions-O1-O2.md](archive/v0.1/open-questions-O1-O2.md). Closed on
branch `v0.2-prep` before the merge: O4 (by D86) and O8 (by D85). Closed
at v0.2's wave 1, listed at the end until v0.2 is archived: O11, O18,
O19. Concept-note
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
- **O13 (2026-12-08) — watching a playtest live.** The playtest server
  serves no UI in v0.2 (D87). A read-only UI there would let the owner
  watch the playtester play; it must then offer nothing that changes a
  game. Owner, any later version.

## Closed at v0.2's wave 1

Kept here, one line each, until v0.2's milestone archive.

- **O11 (2026-12-08) — v0.1 points the v0.2 UI relies on.** Closed by
  D180 (G5's read of v0.1's code).
- **O18 (2026-12-09) — the launcher's cost record has no home in
  v0.2.** Closed by D179 (chunk 18).
- **O19 (2026-12-09) — v0.2's "all additive" against what v0.1
  shipped.** Closed by D177 (additive throughout).
