# Protect and restore: intent

> **New in v0.5.**

The player protects data with backup policies, reads what the backup
tool reports, tests copies, and restores after a loss. The steps and
routing are in [handoff.md](handoff.md); the screens it crosses are
[screens/box-details](../../screens/box-details/intent.md) (the Box
tab's backups part), [screens/backup-policy](../../screens/backup-policy/intent.md)
(the editor), [screens/restore](../../screens/restore/intent.md) (the
restore dialog) and [screens/game](../../screens/game/intent.md) (the
map and the notices).

## Whose Flow It Is

**U1, the Learner** first. The flow carries the durability lesson in
two halves, played hours of game time apart:

- **U1.G2, practise trade-offs.** Before anything goes wrong, the
  player decides how much protection to buy: how often, where, for how
  long, tested or not. The editor's estimate beside the service tier
  makes each choice's cost and cover visible before saving.
- **U1.G1, see why a service fails.** After a loss, the restore shows
  what that earlier choice was worth: the achieved RPO (how much data
  was lost) and RTO (how long customers waited), against the tier the
  business asked for. A broken backup that reported success, found
  only by a test, is the flow's sharpest moment.
- **U1.G3, learn from a finished game.** The Box tab's last restore
  and the notices keep the outcome, for the result and the debrief.

**U3, the Curious Player** (U3.G1) meets the trade's words here (RPO,
RTO, incremental, restorable window, object lock), each marked and
explained where it first appears. **U2, the Teacher-Author** (U2.G3)
can project the editor and the restore dialog: both say what they will
do in a sentence the class can read.

## Why It Starts From the Box

Every entry is on the Box tab of the box that holds what is protected.
In an incident the player has already selected the hurt box; its
backups and its Restore… are on the same panel. Setting a policy
starts there too, so the learner builds the habit the trade teaches:
for each box, what protects it. No separate backups screen was added
in v0.5; whether a view of every policy at once is needed is left for
the owner's review.

## Why the Order of Things

- **Estimate before saving.** A policy is a standing cost; the player
  should see it, and see whether it meets the tier, before committing.
- **Back up now without confirmation.** Running a policy early costs a
  run, already shown by the estimate, and is the safe move before a
  risky change.
- **Restore with a sentence, not a confirmation step.** The restore
  dialog is the confirmation: its consequence sentence says what is
  lost before the danger-styled button.
- **Test as a first-class path.** "Start test" is the same dialog's
  other branch, primary-styled, so proving a copy is as easy as using
  it. A failed test routes to the policy's re-save, the fix.
- **Bring the box back, then the data.** An encrypted or lost box
  takes two restores; the flow says so at the first (the consequence
  sentence) and again when the box is up empty.

## What It Does Not Do

- **No automatic restore** and no suggested copy beyond the default
  (the newest offered): choosing is the lesson.
- **No placement:** restoring into another box is a test, never a
  recovery, as call trees name boxes.
- **No reveal of hidden facts:** an untested copy's usability, a
  backup's load on a disk and a transfer's share of a line stay hidden
  without monitoring; the flow shows the tool's reports only.
