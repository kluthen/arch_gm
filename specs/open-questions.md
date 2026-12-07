# Open questions

Only questions still open. New numbers come from `doc-ids next spec O`.
A resolved question moves to [decisions.md](decisions.md). Concept-note
IDs (C#, P#, Q#) refer to [docs/concept-notes.md](../docs/concept-notes.md);
`ux Q#` to [ui_ux/open-questions.md](../ui_ux/open-questions.md).

- **O1 (2026-12-07) — personas: who comes first, and in what context.**
  Proposed: U1 the Learner primary, U2 the Teacher-Author and U3 the
  Curious Player secondary; U1 on a laptop, alone or in a class, 30–90
  minutes. Needed settled before v0.2's UI design (ux Q2). For the owner.
- **O2 (2026-12-07) — arm64 in CI: native runner or QEMU.** Depends on
  the repository's GitHub plan (hosted arm64 runners) or a self-hosted
  machine. QEMU works either way; native is faster. For the owner, at the
  first build.
- **O3 (2026-12-07) — may a player pause?** (concept notes Q6.) The engine
  supports pause; whether the UI offers it to the player is a game-design
  choice (time pressure vs management-game convention). Needed for v0.2.
- **O4 (2026-12-07) — the alert lifecycle after the drop to x1.**
  (concept notes Q7, ux Q5.) Block speeding up, re-drop on re-fire, or
  stay quiet until cleared. Needed for v0.2 (UI) and v0.6 (alert rules).
- **O5 (2026-12-07) — calibration of the v0.1 customer defaults.** The
  defaults (fall 1 h, rise 72 h, threshold 0.7, 3% base monthly churn,
  10%/day at zero satisfaction) are first guesses; the first playtests
  should say whether outages cost a plausible number of customers. Owner
  and GM, after the first playtests.
- **O6 (2026-12-07) — do watches stay free once alerting is bought?**
  v0.1 lets `run --until` watch any visible observable for free. When
  v0.6 sells alerting, should one-off watches remain (they are what a
  vigilant player staring at the gauges does) or be limited? For v0.6's
  spec.
- **O7 (2026-12-07) — keeping scenarios from students who have the
  files.** v0.1 has one branch and no sealing (D31). When scenarios are
  handed to students as files, do they need a game-only distribution (as
  db_audit_gm's `main`), a sealed event block, or only the website? At
  the latest for v1.0.
