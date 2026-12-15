---
id: rule_backup_notices
status: STABLE
layer: BUSINESS
version: 0.5
human_name: Notices of backups and losses
tags: [v0.5,durability,notices]
dependents:
  - [[specification_restore_expected_end]]
  - [[specification_ui_v05_durability_slices]]
  - [[specification_v05_durability_view]]
priority: 2
parents:
  - [[req_data_durability]]
  - [[rule_notice_kinds]]
type: RULE
---

# Notices of backups and losses

## INTENT
The player must learn of what the team would know.

## THE RULE / LOGIC
Notices are raised for: a run failed (with its reason); a continuous policy stopped shipping, and caught up; a test found a copy unusable (and so a broken backup); a restore started, paused, resumed, finished (with achieved RPO and RTO) or failed; a box encrypted; data lost by an operator's mistake, ransomware (a ransom note) or a cloud region's outage. A slow corruption raises none.

## TECHNICAL INTERFACE
Notice kinds.

## EXPECTATION
- A slow corruption raises no notice.
