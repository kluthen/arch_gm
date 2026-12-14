# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes. Closed questions are archived: Q1 to Q5 in
[archive/2026-12-08-style-choice/](archive/2026-12-08-style-choice/README.md),
Q8 to Q17 in
[archive/2026-12-08-spec-answers/](archive/2026-12-08-spec-answers/README.md),
Q19 to Q22 in
[archive/2026-12-08-specimen-review/](archive/2026-12-08-specimen-review/README.md),
Q18 in [archive/v0.2/](archive/v0.2/open-questions-Q18.md), Q26 to
Q45 in [archive/v0.3/](archive/v0.3/open-questions-Q26-Q45.md)
(Q23 to Q25 and Q43 were never issued). The decisions that closed
Q26 to Q45 stay live in [decisions.md](decisions.md).

v0.3 left no question open. v0.4's questions for spec-writer, Q47 to
Q62, are closed (Q49 by D176, the rest by spec D310 to spec D312, ux D179)
and archived in
[archive/2026-12-10-v0.4-spec-answers/](archive/2026-12-10-v0.4-spec-answers/README.md),
as are Q63 to Q65 (spec D313, ux D183), Q66 (spec D349, ux D186) and
Q67 (spec D393, ux D207).

v0.5's first questions, Q68 to Q72, are closed by the owner's rulings
(D474 to D477) and archived in
[archive/2026-12-14-v0.5-more-boxes-review/](archive/2026-12-14-v0.5-more-boxes-review/README.md).
Five numbers after Q72 were reserved and never issued.

v0.5's durability questions, Q78 to Q82, are closed by spec-writer's
and the owner's answers (spec D482 to spec D487, applied by D491) and
archived in
[archive/2026-12-14-v0.5-durability-answers/](archive/2026-12-14-v0.5-durability-answers/README.md).

No question is open. Q83 is closed by spec D539, applied by D520
(2026-12-15); it stays below, verbatim, until v0.5's archive pass.

## Closed, to archive with v0.5

- **Q83 — for spec-writer: the durability notices as built fall short
  of the design** (found 2026-12-15, wave 6; handoffs aligned to the
  build by ux D519; closed by spec D539, applied by ux D520). (a) `test_finished` is always info and
  `restore_failed` a warning: the design wanted an unusable copy and
  a failed restore critical, so announced, as the moment a broken
  backup is revealed. (b) `restore_started` has no `test` field, so a
  test's start reads as a restore into another box; the row falls
  back to its text. (c) No read gives a restore's expected end: only
  the start notice's, which stops holding after a pause; the design
  meant an estimate that moves (a field on the state's and the
  frame's restore). See
  [screens/game](screens/game/handoff.md#notice-wording) (Durability
  notices) and [Stream to Screen](screens/game/handoff.md#stream-to-screen)
  (Durability re-read: Expected end).
