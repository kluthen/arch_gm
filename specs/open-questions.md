# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Concept-note
IDs (C#, P#, Q#) refer to [docs/concept-notes.md](../docs/concept-notes.md);
`ux Q#` to [ui_ux/open-questions.md](../ui_ux/open-questions.md).

- ~~**O1 (2026-12-07) — personas: who comes first, and in what context.**~~
  **Settled 2026-12-08:** students first, CS teachers second, players
  at large third; no grading (personas.md §1).
  Proposed: U1 the Learner primary, U2 the Teacher-Author and U3 the
  Curious Player secondary; U1 on a laptop, alone or in a class, 30–90
  minutes. Needed settled before v0.2's UI design (ux Q2). For the owner.
- ~~**O2 (2026-12-07) — arm64 in CI: native runner or QEMU.**~~
  **Settled 2026-12-08 (D65):** QEMU on the amd64 runner by default, a
  native runner when the repository variable `ARM64_RUNNER` names one.
  Moot since D74: arm64 is not a supported platform, and nothing runs on
  it.
- ~~**O4 (2026-12-07, reworded 2026-12-08) — how the UI tells the player an
  alert is firing.**~~ **Settled 2026-12-08 (D86):** on screen
  everywhere, without colour alone, one action to acknowledge; no sound. (concept notes Q7, ux Q5.) The lifecycle is settled
  (D43): firing drops the speed to x1, an unacknowledged alert holds it,
  an acknowledged one stays quiet until it resolves. For the playtester
  the blocking wait returns. What the v0.2 UI shows or plays is open.
  Needed for v0.2.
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
- ~~**O8 (2026-12-08) — does closing the UI leave the game?**~~
  **Settled 2026-12-08 (D85):** through a lease; the server leaves a
  UI-joined game 30 s after its last lease-holding stream closed. v0.1 has no
  inactivity timeout: a joined game runs until its player leaves
  explicitly (D41), so an agent's thinking time never stops the clock. A
  person who closes the browser tab without leaving would leave the game
  running to its end. Options: the UI sends `leave` when it closes (best
  effort), the server leaves a game whose last stream subscriber has gone
  for a while (for UI-joined games only), or nothing. Needed for v0.2.

- **O11 (2026-12-08) — v0.1 points the v0.2 UI relies on.** For the v0.1
  wave driver; none blocks v0.1. (a) Does a reconnecting stream resume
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
