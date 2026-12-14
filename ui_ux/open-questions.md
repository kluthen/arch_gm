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
Q73 to Q77 were never issued.

v0.5's durability questions, for the owner's review (logged under the
delegation, the design proceeding on the default stated):

- **Q78 (2026-12-14), for spec-writer — the live estimate of an unsaved
  policy.** The spec has the estimate shown "before saving" and
  "recomputed as settings change", but no way for the UI to ask for it
  without saving, and the UI computes no game figure. Default: a
  read-only request with the draft policy (proposed `POST
  /v1/games/{id}/policies/estimate`, the `set_policy` params, answering
  the estimate's lines), sent after the settings rest for
  `--estimate-delay`. See screens/backup-policy/handoff.md, Estimate.
- **Q79 (2026-12-14), for spec-writer — what the restore offer lists.**
  The dialog needs, per box: the copies of each `what` (with their
  state), a continuous policy's restorable window, which modes apply
  (partial only with a known lost share), the boxes that can take a
  test, and whether an image or a reinstall is offered. Default: the
  listing's `restore` entry for the box carries them as `params`
  enums, the backup reports the copies' facts. See
  screens/restore/handoff.md, Components and Content.
- **Q80 (2026-12-14), for spec-writer — the durability notices' kinds
  and fields, and a deleted policy's copies.** The handoff words them
  under proposed kinds (`backup_failed`, `shipping_stopped`,
  `shipping_caught_up`, `test_finished`, `restore_started`,
  `restore_paused`, `restore_resumed`, `restore_finished`,
  `restore_failed`, `box_encrypted`, `data_lost`). And does deleting a
  policy keep its copies to their retention? Default: kept, and the
  delete confirmation says so. See screens/game/handoff.md, Notice
  Wording; screens/backup-policy/handoff.md, Delete.
- **Q81 (2026-12-14), for the owner — an overview of every policy.**
  Backups are read per box (the box holding what a policy copies); no
  screen shows every policy and every copy at once, the 3-2-1 rule at a
  glance. Default: none in v0.5; a rail tab would crowd the five
  already there. See screens/box-details/intent.md, Backups.
- **Q82 (2026-12-14), for spec-writer — what the player view gives for
  an encrypted box and a run in progress.** The spec puts `encrypted`
  in the omniscient box `cause` only (v0.4's cause is hidden), yet the
  map and the Box tab must say a box is encrypted, which the player
  learns from the ransom note. And a run's report grants start, end
  and size, no progress share for a bar. Default: a player-view mark
  on the box (proposed `encrypted: true`) and a run's progress share
  while it runs; without the share, the run line shows no bar. See
  screens/game/handoff.md, Map: Box (Encrypted row);
  screens/box-details/handoff.md, Backups (Policy Rows).
