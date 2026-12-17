---
id: specification_state_durability_section
status: DRAFT
tags: [v0.5,architecture,durability,save]
parents:
  - [[rule_backup_policy]]
  - [[rule_saves_resume_with_backups_in_flight]]
  - [[rule_state_encoded_only_when_present]]
human_name: The durability section of the state
type: SPECIFICATION
priority: 2
dependents: []
layer: ARCHITECTURE
version: 0.5
---

# The durability section of the state

## INTENT
A save keeps every backup item in flight, so a run, a copy, a carried disk, an unsettled loss and an encrypted box replay across a save as they do uninterrupted, and a scenario that uses none of them keeps the bytes it had.

## THE RULE / LOGIC
- One optional section named durability, registered right after the data section. Present when the scenario has what the durability mechanics need, decided from the scenario alone and built: a policy action (set_policy, backup) or the restore available or unlockable, policies, an explicit image_gb, object storage, a data with targets, a settle_after other than its default, and an event of kind backup_broken, data_deleted, ransomware or region_outage (a region outage with or without data_lost, since it keeps its end tick in the section). The default image does not make it present.
- Its groups, in this order, each written as a count then its items where the scenario does not fix the count (policies, copies, transfers, removable-disk trips, continuous-policy ranges), and with nothing prefixed where it does (per data, per box, per backup_broken event):
  1. policies: each policy's fields (specification_scenario_policies) and the tick it was last saved, then its last 32 run reports, a count then each: start (a skipped run's scheduled time), end, size and outcome (succeeded; failed, with its reason and the target it names; skipped; or stopped).
  2. copies: for each, its policy and what it protects, target, point in time, size, chain (the run sequence number of the run that made the chain's full copy, negative for a starting copy's chain), expiry, lock end, usable (hidden from the player), proved or failed.
  3. the next transfer sequence number, a counter of the transfers created in the game.
  4. transfers in progress (runs, second-target copies, tests, restores), as specification_sim_transfers lays them out; each carries, besides its progress, the first failure of its run (the reason and the target it names) so a later leg's end reports it.
  5. per data in scenario order: each loss kept (its tick, share, whether noticed, whether a restore covers it, whether settled, whether restored, its achieved RPO and RTO, its b), the settled-unrestored ones included, whether the data's RPO and RTO objectives failed, and the shares a restore in progress covers; then the shocks of the losses settled and not yet felt, in loss order.
  6. continuous policies, one standing log per continuous policy in the policies' order: the tick the log started, its head, the KB waiting at the source by log segment, the tick shipped whole up to, whether shipping is stopped, the shipped log by UTC day (the day and its KB), and the broken log-segment ranges within retention as tick ranges. The restorable window is computed from the copies, not saved.
  7. removable disks: each disk's part, where it is, the policy and point of the copy it holds, and the courier trips in progress, each its disk, destination site and arrival tick.
  8. each backup_broken event: active, revealed or ended; then the tick the region outage in progress ends, 0 for none.
  9. the month's egress used, against the free 100 GB.
  10. per box in scenario order: encrypted, and an image restore or a reinstall in progress.
- A decode check follows the section: a box decoded up while encrypted, or restoring with no restore in progress, refuses the save. It comes after v0.4's check that refuses a box up and unable to run, which runs before this section is read.
- Decoding refuses a count above its cap (16 policies, 3 targets each), a value negative or not finite, and a reference to a policy, data, box or copy the scenario or the section does not hold.
- Every group is built: groups 1 to 4, 6, 7 and 9 hold what policies, runs, continuous backup, removable disks and egress need; groups 5, 8 and 10 hold losses, broken backups and recovery. A group with nothing in it is written empty, a zero count.

## TECHNICAL INTERFACE
internal/sim/durability.go (the section's registration) with internal/sim/durability/parts.go (the encoder and decoder) and internal/sim/durability/presence.go (the presence condition); internal/sim/encode.go and decode.go (its place in optionalSections, after the data section). The presence condition and every group, group 6 with internal/sim/durability/continuous.go, group 7 with couriers.go, groups 5 and 8 with losses.go and group 10 with restore.go, all in internal/sim/durability/.

## EXPECTATION
- A scenario with none of the presence conditions has no durability section and the bytes it had; a default image does not make it present.
- A save taken with a run mid-transfer, a continuous policy behind, a disk on a courier's way or a box encrypted resumes to the same state and the same checkpoints as the uninterrupted game.
- A save with a box up while encrypted, or restoring with no restore in progress, is refused on loading.
