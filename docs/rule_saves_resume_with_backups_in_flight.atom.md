---
id: rule_saves_resume_with_backups_in_flight
status: STABLE
dependents:
  - [[specification_sim_durability_save_parts]]
  - [[specification_sim_transfers]]
  - [[specification_state_durability_section]]
type: RULE
layer: BUSINESS
version: 0.5
human_name: A save resumes with every backup item in flight
priority: 2
tags: [v0.5,durability,save]
parents:
  - [[req_data_durability]]
  - [[req_save_and_replay]]
---

# A save resumes with every backup item in flight

## INTENT
A saved game that lost a half-done restore would not replay.

## THE RULE / LOGIC
A save resumes identically with every durability item in flight: a run, a restore at each phase, a courier on the way, an encrypted box, an unsettled loss. The state of backups is present only when the scenario uses what it holds, decided from the scenario alone; a save with a box up while encrypted, or restoring with no restore in progress, is refused on loading.

## TECHNICAL INTERFACE
Save durability section.

## EXPECTATION
- A save made mid-restore resumes to the same checkpoints; an inconsistent box state is refused.
