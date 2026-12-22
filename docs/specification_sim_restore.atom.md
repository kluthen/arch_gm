---
id: specification_sim_restore
status: REVIEW
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: A restore - phases, state and outcome
parents:
  - [[rule_restore_button]]
  - [[rule_restore_modes]]
  - [[rule_restore_outcomes]]
  - [[rule_restore_phases_and_time]]
  - [[rule_restore_test]]
  - [[rule_restoring_box_state]]
  - [[rule_unusable_copy_fails_restore_at_end]]
dependents: []
type: SPECIFICATION
tags: [v0.5,architecture,durability,restore]
---

# A restore - phases, state and outcome

## INTENT
A restore moves its copy back tick by tick through the same transfers as a backup, and a box being restored serves only the restore, so a restore's time, its effect on customers and its outcome follow from the load the game has, and a save taken in any phase resumes identically.

## THE RULE / LOGIC
- A restore is one record per box: its data or image, its mode (full, partial, point_in_time), its copy or chosen point, the share it covers (all of the data for full and point_in_time, a lost share for partial), whether the copy was proved, the tick it started, its phase, and the phase's end tick or the KB still to move. Its parameters are what (the data or image), mode, policy, at (a copy's time or the chosen point) and from (the copy's target) naming the copy, and into (a test's box); a copy gone when the restore applies fails it with the reason copy_gone. At most one restore or test per box; a second is refused restore_running, a box not up box_down, a box short of space no_room. A partial restore is offered only for a data with a lost share the team told the player of, which the copy predates, and never with into; any other is refused invalid_params on mode.
- The phases run in order: start (30 min, 45 min for an untested copy, a fixed end tick, not scaled for a partial restore), fetch (a carried removable disk only: the courier's trip back through chunk 10's courier, an end tick), copy (a transfer of specification_sim_transfers from the copy's target into the box, a dump capped at 15 GB/h asked, every asked rate, the cap included, divided by 1.5 for an untested copy, a partial restore moving only its share, an incremental's whole chain, a point-in-time restore its full copy then the log segments one after the other), replay (point_in_time only: the log between the copy and the chosen time at 100 MB/s asked of the box's I/O, tick by tick). Start, fetch and replay are not paused by a line; the copy phase pauses, moving nothing, while a line on its way or the copy's target is down or unreachable, and carries on after.
- A restore fails, power_lost, when its box loses power, array_lost when its data's array is lost, and ransomware when ransomware encrypts its box, the box left down and encrypted (specification_sim_recovery_record, rule_events_during_a_restore); a crash event leaves a restoring box as it is. A restore whose copy is unusable spends its whole time and fails at its end, the data still lost. A test is a restore into another box of the source's kind that keeps serving its own data, uses space while it runs, discards its copy at the end and marks the copy proved or failed with its measured duration; a test that meets an unusable copy reveals the broken backup that made it.
- The box state restoring is appended after the engine's four box states: the box serves nothing, is billed as up and is judged by its power only. In the state encoding every earlier state keeps its code (up 0, down 1, restarting 2, resizing 3) and restoring is 4; the decoder accepts 0 to 4. In the player view its name is an open string, restoring.
- While a box is restoring, its queues serve the restore's own classes (specification_sim_class_index: classes made in play, laid out when a transfer starts and gone when it ends) at the box's full capacity and reject every other class, every call and every other workload failing there as at a box down. A partial restore leaves its box serving: the lost share stays lost until its end. Reach is re-marked when a box enters or leaves restoring, so every class but the restore's is unreached there.
- The outcome is a record made when a restore ends: its data or image, its mode, the achieved RPO (hours and GB, the GB being the covered share times the data's size at the restore's start: from the copy's point or the chosen time to the restore's start over the whole data; for a partial restore, from the copy's point to the loss over its share), the achieved RTO (from the loss to the restore's end), and whether it succeeded. It goes to the notice restore_finished or restore_failed, to the settling of the losses it covers (specification_sim_losses) and is listed by RestoreOutcomes, its last 64, which the simulation's result (restore_outcomes) and the validator's report (the idle run's durability section) read.
- The restore's state is saved in the durability section's transfers group as the restore in progress, with its phase and the tick or KB that phase needs, so a save taken in any phase resumes to the same state (specification_state_durability_section). A restore's refusals box_down, restore_running, hardware_work and no_room carry the path target, a test's the path params.into, written as given; a restore_paused notice gives its reason, line_down or unreachable. A continuous policy re-saved unchanged keeps its restorable window.
- A restore's expected end is worked out on each read from where it stands and never saved (specification_restore_expected_end); the record holds only what the phases need. restore_started tells whether it is a test. test_finished is critical when its copy is unusable and info when usable, and restore_failed is critical for every reason. The restore, its outcome and the notices that end it name the copy read by its policy, target and point in time.

## TECHNICAL INTERFACE
internal/sim/durability/restore.go (the restore, its phases, its outcome) and internal/sim/durability/restore_choices.go (the partial's loss read, toldLoss), internal/sim/boxlife/boxlife.go (the recovery records and the cloud region's outage, saved as boxlife's part of the durability section; the end of a data restore), internal/content/restore.go (the restore action, its parameters and refusals, registered in internal/registry/engine.go, whose Refusal gains a Path and whose action-failed reasons gain copy_gone), internal/session/act.go (checkRefused writes a Path as it is, params.<Param> otherwise), internal/sim/boxes.go (the restoring state in the box's state and the queues' rule), internal/sim/site/reach.go and internal/sim/traffic/marks.go (reach at a restoring box, re-marked on entering or leaving it), internal/sim/tick.go (the flow's Serves for a restoring box), internal/sim/durability/transfers.go (the copy and replay legs), internal/sim/durability/parts.go with internal/sim/durability.go, encode.go and decode.go (the saved restore and the state code), internal/sim/durability/couriers.go (the fetch through the courier of a carried disk), internal/sim/notices.go and internal/content/notice_kinds.go (test_finished, restore_started, restore_paused, restore_resumed, restore_finished, restore_failed).

## EXPECTATION
- A full restore of a copy takes its start, then the copy's size over the lowest of the asked rates, as a hand computation gives; an untested copy takes 50% longer, a proved one the nominal time.
- restoring encodes as 4 and every earlier state keeps its code; a save taken in each phase resumes identically.
- A box restoring fails every call and every other workload; a partial restore leaves its box serving.
- A restore started on a box with a restore or test running is refused restore_running, with the path target.
- A restore naming a copy that is gone when it applies fails copy_gone.
- A partial restore of a deletion the team was told of restores its share with the box serving, its RPO running from the copy to the loss; with no such deletion it is refused on mode.
- A restore or test that meets ransomware fails ransomware, its box left down and encrypted.
- A restored share's RPO reports share times size in GB.
- A test proves a copy and measures its time; one that meets an unusable copy reveals the broken backup behind it.
- A restore from a carried disk starts its copy phase only when the courier has brought the disk back.
