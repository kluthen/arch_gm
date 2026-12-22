---
id: specification_sim_losses
status: REVIEW
layer: ARCHITECTURE
tags: [v0.5,architecture,durability,customers,losses]
human_name: A loss's settling record and the minute's loss input
dependents: []
type: SPECIFICATION
version: 0.5
priority: 2
parents:
  - [[entity_customer_minute_inputs]]
  - [[rule_broken_backup]]
  - [[rule_data_deleted_event]]
  - [[rule_loss_settles_once]]
  - [[rule_loss_shock_on_customers]]
  - [[rule_restore_outcomes]]
  - [[rule_service_tiers_and_objectives]]
  - [[rule_slow_corruption]]
  - [[rule_zero_loss_changes_nothing]]
---

# A loss's settling record and the minute's loss input

## INTENT
A data loss is settled exactly once, at a tick every replay agrees on, and reaches the customers as one new input of the minute that every earlier game leaves at zero, so no earlier replay changes and a save keeps every unsettled loss.

## THE RULE / LOGIC
- A loss is recorded per data when it happens, as a dataLoss record in durability's loss state (durabilityState.loss, indexed as the data are, not held by the disks): its tick, its share of the data and whether the team noticed it (a lost array, a data_deleted, a ransomware, a region outage with data_lost). Losses of one data add up, capped at 1, when a restore covers them. A lost share fails that share of the calls at the data's box (its classes' admitted share times 1 minus the share) without shrinking the data's size.
- Settling is one record per loss, made once: at the end of the restore that covers it (its achieved RPO), or settle_after after the loss (72 h by default) with no restore, its RPO then the whole share. A covering restore already running at the deadline holds the settling until its end; a restore that fails lets it settle without a restore; a restore started after the settling settles nothing more. A settled loss carries its share, its achieved RPO and RTO if a restore settled it, and its b; it is judged once by the tier's objectives (rpo_met fails when the achieved RPO exceeds the target, rto_met when the achieved RTO does, both when no restore settled it; each passes at the game's end if no settled loss failed it and none is still unsettled).
- A settled loss's b = min(1, hours_lost / 24 x share) with the achieved RPO's hours and its own share, or the share when no restore settled it, and 0 when the achieved RPO is 0. The minute's losses are a new field of the customer model's minute inputs (entity_customer_minute_inputs): the b of each loss settled in that minute, in loss order, read whether or not the minute has traffic, for every active segment with a journey whose call tree has a step at the data's box. Each shock is applied in turn, after the minute's fades and stock move: asymmetric_stock multiplies its stock by 1 minus b over 2, peak_end does the same to its stock, raises its worst episode to at least b (not scaled by who was there) and adds one grievance; tickets rise in proportion to b. With no loss settled, or a b of 0, no model changes anything, so every earlier replay stays. A restore puts one shock back, not one per covered loss: its share taken from the achieved RPO is the whole data's for a full or point-in-time restore and the shares of the losses it newly settles, added and capped at 1, for a partial one (none settled, no shock); a loss settled without a restore keeps its own share as its shock.
- The broken backup is one state per backup_broken event, active, revealed or ended: active from its time (every policy on its target, one created while it is active included, makes unusable copies that report success), revealed when a test or restore meets a copy it made, ended when a policy on its target is re-saved after the reveal. A copy taken after a slow corruption holds it. Ransomware spares copies under an object lock and carried removable disks.
- Saved in the durability section: the unsettled losses and the shares a restore in progress covers per data (group 5), and each backup_broken event's state (group 8).

## TECHNICAL INTERFACE
internal/sim/durability/losses.go (the loss record dataLoss, its settling, the broken backup's states), internal/sim/durability/front.go (the front's records, the field loss), internal/sim/market/segments_minute.go (the minute's loss into the segment's inputs), internal/customers/segment.go (the field Losses) and satisfaction.go (its place after the fades), internal/content/asymmetric_stock.go and peak_end.go (the models' use), internal/content/data_loss_events.go (the four events), rpo_met.go (the rpo_met and rto_met objective kinds), internal/sim/boxlife/boxlife.go (a region outage as reach), internal/sim/objectives.go, internal/sim/durability/parts.go (groups 5 and 8) with internal/sim/encode.go and decode.go.

## EXPECTATION
- A deletion restored from a nightly copy settles with its RPO's shock; an RPO of 0 changes nothing.
- A loss is settled once; a restore after the settling settles nothing more.
- Every golden replay is unchanged.
- A broken backup is revealed by a test and ended by a re-save.
- A save with a loss unsettled resumes to the same settling tick.
