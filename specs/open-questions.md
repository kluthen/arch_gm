# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Archived, with
their IDs kept: O1 and O2 (closed in v0.1) in
[archive/v0.1/open-questions-O1-O2.md](archive/v0.1/open-questions-O1-O2.md). Closed on
branch `v0.2-prep` before the merge: O4 (by D86) and O8 (by D85). Concept-note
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
- **O11 (2026-12-08, updated 2026-12-09) — v0.1 points the v0.2 UI
  relies on.** v0.1 shipped (2026-12-09) without this being answered
  point by point; the answers are read from its code at v0.2's gate G5
  (wave 1's preflight), which closes this question. (a) Does a reconnecting stream resume
  from `Last-Event-ID`, or start afresh at `seq` 1 (MS §14.6 says the
  first, §14.7 "seq from 1, per stream" suggests the second)? The UI
  re-syncs from the journals either way (ui.md §3.8). (b) Does the player
  view carry the recurring expense lines and the overdraft? MS §9.3 says
  they are visible; §13.2's list omits them. (c) Does `history` serve the
  business observables (`customers`, `mrr`, `cash`, `unbilled`)? (d) What
  does `GET /v1/games` give per game beyond its status? v0.2 adds what
  is missing (ui.md §4); an answer only moves work between versions.
  (e) Added 2026-12-08 from ux Q8–Q17 (D104): the field-by-field shapes
  of MS v0.2 §8 item 8: a live frame with no new minute sample (v0.1
  §14.7 reads as `null`, which would mean "no data"), `nodata_minutes`,
  per-segment counts in frames, the scenario text and run-until bound
  in the state, actions in progress, alert and result fields, journals'
  `n` and exclusive `since`, `no_such_game`.
  (f) Added 2026-12-08 from ux Q18 (D133), for v0.1's chunks 20 and 24,
  not yet built: serialise each notice's `fields` (the engine's
  `sim.Notice.Fields`, entity_notice) as an object in the stream's
  `notice` message and the notices journal; and refuse creating a game
  with `no_such_scenario` (unknown id, or a file path) and
  `invalid_scenario` (does not load), `path: "scenario"`, rather than
  codes of chunk 24's own choosing, which v0.2 could not rename
  additively.
- **O12 (2026-12-08) — the omniscient view in the UI, for authors.** An
  author's overlay (hidden states, rates, the event schedule) would help
  a teacher explain a game afterwards and an author tune one. Out of
  v0.2; for v1.0's post-mortem at the latest. Owner.
- **O13 (2026-12-08) — watching a playtest live.** The playtest server
  serves no UI in v0.2 (D87). A read-only UI there would let the owner
  watch the playtester play; it must then offer nothing that changes a
  game. Owner, any later version.
- **O18 (2026-12-09) — the playtest launcher's cost record has no home
  in v0.2.** D168 (accepted at v0.1's G6, D171) moved "the launcher
  records the session's cost" to v0.2, and v0.1's release notes list it
  as a v0.2 item, but the v0.2 master spec, written before D168, scopes
  v0.2 to the UI (D84) and no build-plan chunk delivers it. Proposed:
  a small chunk of its own in v0.2's wave 1 (the launcher and its
  summary, nothing in the UI), stated first in the v0.2 master spec;
  the alternative is to move it to a later version and say so in the
  release notes. Owner (or spec-writer under the delegation), before
  wave 1's dispatch.
- **O19 (2026-12-09) — v0.2's "all additive" against what v0.1
  shipped.** MS v0.2 §8 opens "All additive: no existing field or
  endpoint changes meaning", but read against the released v0.1 (the
  documentalist's merge report, 2026-12-09) four of its item-8 shapes
  change a v0.1 behaviour: journal `since` becomes exclusive (v0.1:
  at or after); a bad run-until instant is refused `invalid_speed`
  (v0.1: `invalid_params`, path `until`); the speed reason `alert`
  becomes `alert_fired`; a notice's sentence `text` becomes `message`
  and its `fields` an object (v0.1: an array of `{name, value}`). Each
  either becomes additive (keep v0.1's name or meaning, add the new
  one beside it) or is accepted as a change, which bumps
  `contract_arch_gm` to 0.2.0 with the owner's confirmation. Proposed:
  additive throughout (keep `text`, `alert`, `invalid_params`; add `n`
  and leave `since` inclusive, the UI dropping repeats by `n`; give
  `fields` as v0.1 does), so `api` stays 1 and the contract only grows.
  Spec-writer, with G5, before chunks 3 and 4.
