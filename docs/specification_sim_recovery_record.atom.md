---
id: specification_sim_recovery_record
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
tags: [v0.5,architecture,durability,restore,box-states]
human_name: A box's recovery record - encryption and image restores
version: 0.5
parents:
  - [[rule_bringing_a_box_back]]
  - [[rule_encrypted_box_cannot_run]]
  - [[rule_events_during_a_restore]]
  - [[rule_lost_array_is_an_outage_only]]
  - [[rule_restore_and_rebuild_exclusive]]
  - [[rule_restoring_box_state]]
dependents: []
---

# A box's recovery record - encryption and image restores

## INTENT
A box that ransomware encrypted or whose array is lost comes back through one record of its own, kept apart from v0.4's hardware work, so v0.4's rebuild and reinstall behave and replay as they did and a save in the middle of a recovery resumes identically.

## THE RULE / LOGIC
- Each box has a recovery record of its own, saved per box in scenario order in the last group of the durability section: whether the box is encrypted, and the image restore or reinstall in progress on it (its source, its phase, its end tick, the state the box had before). It is never held in hwWork, the per-array record of v0.4's rebuild and reinstall, which stays as built: restore and rebuild_array exclude each other by each reading the other's record, and OwnWorkInProgress answers for v0.4's work alone.
- Encrypted is a fact of the box, site or cloud, read by the engine's can-this-box-run test before the test that lets a box with no site always run: an encrypted box cannot run, so a restart is not offered, a power return does not boot it, and only the end of an image restore or a reinstall clears it. Restart and resize are not offered on an encrypted or restoring box, and one queued when the box became so fails with action_failed, reason encrypted or restoring.
- An image restore (a restore on an image copy) or a reinstall (the box's reinstall_time, 4 h by default, a field cloud boxes gain) is offered only on a server or database box down for a lost array or encryption, refused invalid_params on what otherwise (action_failed array_ok if the array is back by the time it applies); on a site box whose array is lost, a failed member left fails it no_replacement when it applies, and from afar it needs the box's console, else it fails unreachable (a cloud box needs none). The box is restoring while it runs, judged by its power only: losing power (its site off, every power supply failed) or a cloud region's outage fails it, the box back in the state it had before; a disk failing without losing the array lets it carry on; the array lost during an image restore lets it carry on, during a data restore fails the restore; a line or copy target down pauses a restore, as for a data restore.
- An image restore's end applies v0.4's reinstall effects to a site box's array through endReinstall (every member in sync, its loss recomputed); if a member failed beyond the array's tolerance meanwhile the array is lost again and the restore fails; otherwise encryption is cleared, a database is empty of its data, and the box boots when it can run.
- The state decode check refuses a save with a box up while encrypted, and one restoring with no restore in progress; it comes after v0.4's check that refuses a box up and unable to run.

## TECHNICAL INTERFACE
internal/sim/boxlife/boxlife.go (the recovery records and the cloud region's outage, boxlife's: the commands StartRecovery, EndRecovery and EndDataRestore, the questions Encrypted and Runs, whose encryption test comes before the hardware's, and Settle, which returns that a restoring box changed), internal/sim/durability/recovery.go (the phases and the ends of a recovery, calling boxlife; the recovery type's settle, restoring judged by power, which the coordinator calls on that fact through Front.SettleRecovery), internal/sim/site/hardware.go (Hardware.Runs, the hardware's say on whether a box can run), internal/sim/site/rebuild.go (endReinstall's effects at an image restore's end, the exclusion), internal/sim/durability/restore.go (the restore it shares with specification_sim_restore), internal/content/restart.go, resize.go and rebuild_array.go (the refusals and the queued failures), internal/sim/durability/parts.go (the last group and the decode check), internal/avail/avail.go (the actions not offered).

## EXPECTATION
- A restart and a power return leave an encrypted box down.
- An image restore on a lost array ends with the array in sync.
- A power cut during a restore fails it and puts the box back in its earlier state.
- A save with an encrypted box up is refused; v0.4's rebuild tests pass unchanged.
- An image restore or a reinstall of a site box asked from afar without its console fails unreachable.
