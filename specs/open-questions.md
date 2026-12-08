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
- **O4 (2026-12-07, reworded 2026-12-08) — how the UI tells the player an
  alert is firing.** (concept notes Q7, ux Q5.) The lifecycle is settled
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
- **O8 (2026-12-08) — does closing the UI leave the game?** v0.1 has no
  inactivity timeout: a joined game runs until its player leaves
  explicitly (D41), so an agent's thinking time never stops the clock. A
  person who closes the browser tab without leaving would leave the game
  running to its end. Options: the UI sends `leave` when it closes (best
  effort), the server leaves a game whose last stream subscriber has gone
  for a while (for UI-joined games only), or nothing. Needed for v0.2.
