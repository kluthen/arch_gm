# Open questions Q78 to Q82, as they stood when archived

> **Archived 2026-12-14.** Every question here is closed; see [README.md](README.md). Relative links were written from `ui_ux/`.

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
