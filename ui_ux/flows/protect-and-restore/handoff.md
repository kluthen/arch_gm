# Protect and restore: handoff

> **New in v0.5.**

Set a backup policy on a box, run it, read its runs and copies, test a
copy, restore data after a loss, and bring an encrypted or lost box
back. Screens: [screens/box-details](../../screens/box-details/handoff.md)
(the Box tab's backups part and progress line),
[screens/backup-policy](../../screens/backup-policy/handoff.md) (the
policy editor), [screens/restore](../../screens/restore/handoff.md)
(the restore dialog) and [screens/game](../../screens/game/handoff.md)
(the map's progress rows and the notices feed). Reasoning:
[intent.md](intent.md).

## Flow

```mermaid
flowchart TD
  part["box-details: backups part<br/>(tiers, policy rows, Restore…, New policy…)"]
  editor["backup-policy: editor (modal)<br/>estimate beside the tier, live"]
  saved["box-details: policy row<br/>(summary, next run)"]
  runnow["POST actions: backup"]
  run["box-details: run in progress on the row"]
  report["box-details: last run as reported<br/>(succeeded, or ◆ failed: reason)"]
  failnotice["game: notice, a run failed"]
  restore["restore: dialog (modal)"]
  rec["POST actions: restore into this box"]
  restoring["box-details: progress line<br/>restoring · phase · % · expected end"]
  paused["box-details: Restore paused"]
  done["game: notice, restore finished<br/>box-details: Last restore, achieved RPO and RTO"]
  failed["game: notice, restore failed<br/>(power lost; or copy unusable at the end)"]
  test["POST actions: restore into another box (a test)"]
  testing["box-details (test box): Testing a copy"]
  proved["box-details: copy ● PROVED, measured restore time"]
  failtest["box-details: copy ◆ FAILED TEST<br/>row: broken backup revealed"]
  resave["backup-policy: Save, even unchanged"]
  lost["game: notice, box encrypted or array lost<br/>box-details: ◆ ENCRYPTED, Restore… primary"]
  bringback["restore: Bring it back by its image, or Reinstall"]
  upempty["box-details: box up, empty of its data"]

  part -->|"New policy… or Edit…"| editor
  editor -->|"Cancel or Escape"| part
  editor -->|"Save accepted"| saved
  editor -->|"Delete accepted"| part
  saved -->|"its schedule"| run
  saved -->|"Back up now"| runnow
  runnow -->|accepted| run
  run -->|"run ends"| report
  report -->|"failed"| failnotice
  failnotice -->|"fix the destination, or Edit…"| part
  part -->|"Restore…"| restore
  restore -->|"Cancel or Escape"| part
  restore -->|"Restore, into this box"| rec
  rec -->|accepted| restoring
  restoring -->|"a line or the copy's destination down"| paused
  paused -->|"the way is back"| restoring
  restoring -->|"ends"| done
  restoring -->|"power lost, region out, or copy unusable"| failed
  failed -->|"another copy"| restore
  restore -->|"Start test, into another box"| test
  saved -->|"its test_every"| testing
  test -->|accepted| testing
  testing -->|"copy usable"| proved
  testing -->|"copy unusable"| failtest
  failed -->|"copy unusable"| failtest
  failtest -->|"Edit…"| resave
  resave -->|"Save accepted: runs good from the next"| saved
  lost -->|"Restore…"| bringback
  bringback -->|"Restore or Reinstall accepted"| restoring
  restoring -->|"image or reinstall ends, then boots"| upempty
  upempty -->|"Restore… its data"| restore
```

## Setting a Policy

- **Open.** "New policy…" opens the editor with What preset to the
  box's first data (a server: its image); "Edit…" opens it on that
  policy ([screens/backup-policy](../../screens/backup-policy/handoff.md)).
  Its choices, bounds and presets are the listing's policy offer.
- **Limit reached.** When the game holds as many policies as it can,
  New policy… is disabled with that reason; Edit… stays
  ([screens/box-details](../../screens/box-details/handoff.md#restore-and-new-policy):
  New policy).
- **Estimate live.** Each change, once the settings rest for
  `--estimate-delay`, asks the server for the draft's estimate; the
  tier checks and the foot's strip follow it
  ([screens/backup-policy](../../screens/backup-policy/handoff.md#estimate)).
- **Save.** Accepted: the dialog closes; the policy applies at the
  game's next tick, so the state and the listing are re-read at once
  and again once a frame passes the answer's tick
  ([screens/backup-policy](../../screens/backup-policy/handoff.md#components-and-content):
  Applied); then the policy row shows on the source's box with its
  summary and next run, focus on its id. Refused: words under the
  field the refusal names; the dialog stays.
- **Delete.** From the editor only, with its inline confirm; accepted,
  re-read as Save is, the row leaves and its runs stop; its copies
  stay until their retention, and any lock, ends.

## Running and Reading

- **Scheduled run.** At its time the row shows the run in progress,
  then its last run as reported; a failed run also raises its notice in
  the feed ([screens/game](../../screens/game/handoff.md#notice-wording)).
- **Back up now.** Sends at once; the row shows the run once the state
  carries it.
- **Copies and runs.** The row's disclosure shows the copies (with
  their state chips) and the runs (with the tool's "Reported" result).
- **Continuous.** No run lines: the restorable window and the shipping
  chip; shipping stopped and caught up are notices. The chip reads
  stopped from the first notice until the second, the catch-up
  included.

## Restoring

- **Choose.** "Restore…" opens the dialog: what, copy or point in
  time, mode, into
  ([screens/restore](../../screens/restore/handoff.md)).
- **Recovery.** Into this box: a full, point-in-time or image restore
  leaves the box restoring, serving nothing, and the map's progress
  row says "Restoring"; a partial restore leaves it serving, and the
  row says "Partial restore"
  ([screens/game](../../screens/game/handoff.md#map)). The Box tab's
  progress line shows the phase, the server's progress and expected
  end.
- **Paused and resumed.** A line or the copy's destination down pauses
  it ("Restore paused: …"); it carries on by itself when the way is
  back. Notices for both.
- **Finished.** The notice gives the achieved RPO and RTO; the Box
  tab's Last restore keeps them.
- **Failed.** Power lost at the box or its cloud region out fails it,
  the box as it was before; a copy found unusable at the end fails it
  with "copy unusable", revealing a broken backup. The player starts
  again with another copy.

## Testing

- **By hand.** Restore… into another box: "Start test". That box shows
  "Testing a copy of Orders from Main database"; the source shows
  nothing until the copy's chip changes.
- **By the policy.** A policy with testing runs the same test on its
  schedule.
- **Result.** A usable copy becomes "● PROVED" with its measured
  restore time; an unusable one "◆ FAILED TEST", and every policy of
  that data or image shows the broken backup revealed, the same
  words as after a failed restore; re-saving any one of them fixes
  it and clears the mark from all.

## Bringing a Box Back

- **Encrypted or lost.** The notice says so; the box's header shows
  "◆ ENCRYPTED" (or the array's "◆ LOST"), restart and resize leave,
  and Restore… becomes the part's primary button.
- **Image or reinstall.** The dialog, titled "Bring Main database
  back", offers its image's copies or, with no usable image, a
  reinstall. The box restores or reinstalls, then boots.
- **Then the data.** A database comes back empty: the player opens
  Restore… again and restores its data, now that the box is up.

## Routing Rules

- **Editor entry.** New policy… or Edit… in a box's backups part, when
  the listing offers `set_policy`; never in Watching, Ended or Game
  left.
- **Restore entry.** Restore… in a box's backups part, when the
  listing offers `restore` on that box; once per box.
- **Recovery or test.** The dialog's Into decides: this box is a
  recovery (Restore, danger); another box is a test (Start test).
- **Bring back first.** A box down for a lost array or encrypted offers
  only its image or a reinstall; its data only once it is up.
- **Where a policy shows.** On its source's box: the data's box, the
  image's box, or a copied policy's first destination. Its destinations
  show it under Copies held here, with a way back to the source.
- **Mode change.** A dialog open when the game ends, or when the mode
  becomes Watching or Game left, closes without sending.
- **Reconnecting.** The sends wait (aria-disabled); nothing closes.
