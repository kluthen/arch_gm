---
id: req_data_durability
status: STABLE
layer: BUSINESS
tags: [v0.5,durability,backups]
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[rule_backup_button]]
  - [[rule_backup_figures]]
  - [[rule_backup_notices]]
  - [[rule_backup_overview]]
  - [[rule_backup_policy]]
  - [[rule_backup_reports_granted]]
  - [[rule_backup_run]]
  - [[rule_backup_throttle]]
  - [[rule_bringing_a_box_back]]
  - [[rule_broken_backup]]
  - [[rule_cloud_storage_billing]]
  - [[rule_continuous_backup]]
  - [[rule_data_and_box_are_separate]]
  - [[rule_data_deleted_event]]
  - [[rule_data_named_apart_from_box]]
  - [[rule_dump_or_image_method]]
  - [[rule_egress_charged]]
  - [[rule_encrypted_box_cannot_run]]
  - [[rule_estimate_reveals_nothing_hidden]]
  - [[rule_events_during_a_restore]]
  - [[rule_loss_rates_guidance]]
  - [[rule_loss_settles_once]]
  - [[rule_loss_shock_on_customers]]
  - [[rule_lost_array_loses_declared_data]]
  - [[rule_lost_data_leaves_box_serving]]
  - [[rule_object_storage_kind]]
  - [[rule_policy_estimate]]
  - [[rule_policy_kinds]]
  - [[rule_policy_targets]]
  - [[rule_ransomware_event]]
  - [[rule_region_outage_event]]
  - [[rule_removable_media_and_courier]]
  - [[rule_restore_and_rebuild_exclusive]]
  - [[rule_restore_button]]
  - [[rule_restore_modes]]
  - [[rule_restore_outcomes]]
  - [[rule_restore_phases_and_time]]
  - [[rule_restore_test]]
  - [[rule_restoring_box_state]]
  - [[rule_retention_and_lock]]
  - [[rule_run_fails_loudly_or_silently]]
  - [[rule_saves_resume_with_backups_in_flight]]
  - [[rule_server_image]]
  - [[rule_service_tiers_and_objectives]]
  - [[rule_set_policy_action]]
  - [[rule_site_storage_prices]]
  - [[rule_slow_corruption]]
  - [[rule_three_two_one_counts]]
  - [[rule_told_data_loss_drops_speed]]
  - [[rule_transfers_progress_tick_by_tick]]
  - [[rule_untested_copy_is_slower]]
  - [[rule_unusable_copy_fails_restore_at_end]]
  - [[rule_validator_durability_warnings]]
  - [[rule_what_a_backup_holds]]
  - [[rule_zero_loss_changes_nothing]]
  - [[specification_durability_api]]
  - [[specification_sim_disks]]
  - [[specification_sim_disks_api]]
  - [[specification_sim_durability_seam]]
  - [[specification_ui_v05_durability_slices]]
  - [[specification_v05_durability_view]]
type: REQUIREMENT
version: 0.5
priority: 1
human_name: Data durability
---

# Data durability

## INTENT
Data can be lost: an operator's mistake, ransomware, a cloud region's outage, a lost array, a backup that silently stopped working. The player protects it with backup policies whose price is visible before they are saved, and gets it back with restores, learning what the protection was worth by what the restore gave back and how fast. What people want is restores: a backup is worth what its restore gives back, and an untested backup is a hope. A teacher-author gets data sizes, data-loss events, a broken backup and service tiers as levers.

## THE RULE / LOGIC
- Backups cover a database's data, object storage's files and the copies it holds, and a server's or database's image.
- Protection is a policy with a price, shown as an estimate before it is saved; over-protecting a tier that does not need it is waste.
- The player has two buttons, backup and restore; tests, carrying, fixing a broken backup and bringing a box back are policy settings or uses of the restore button, not further actions.
- A copy next to the original dies with it; a copy an attacker can reach dies too; a mirror copies the mistake.
- RPO and RTO are outcomes before they are targets: each restore reports what it achieved, and service tiers state what the business asks.
- Not here: database replicas, the standby and the delayed replica, restoring data into another box than its own, alerting on backups, restore drills as scheduled maintenance, site loss by fire or theft, cross-region copies, a provider's own backup product and its fine print.
- Formats stay 1; every new part of the state is optional and present only when the scenario uses what it holds. The game's data is simulated: no personal data is added.

## TECHNICAL INTERFACE
Scenario policies, data targets, event kinds data_deleted, ransomware, region_outage, backup_broken; actions set_policy, backup, restore; the atoms below state each rule.

## EXPECTATION
- A scenario with data, a policy to set and a data-loss event plays, and a restore reports its achieved RPO and RTO.
- A scenario that uses none of this plays exactly as before.
