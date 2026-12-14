---
id: rule_backup_reports_granted
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: What the backup tool reports
tags: [v0.5,durability,view]
version: 0.5
parents:
  - [[req_data_durability]]
  - [[req_player_view]]
dependents:
  - [[specification_v05_durability_view]]
---

# What the backup tool reports

## INTENT
The player sees what the backup tool would tell them, and not the hidden truth.

## THE RULE / LOGIC
The player view gives each policy with its estimate and next run; each run's report (start, end, size, succeeded or failed with its reason; an incremental run's size hints at the write rate, accepted as such); each copy (what, point in time, size, where, locked until, proved, failed test or untested); each continuous policy's restorable window; each removable disk's copy and site; each restore's and test's phase, progress and outcome; a data's tier targets. Hidden: whether an untested copy is usable, how far a slow corruption has spread, and a transfer's share of a line. A copy's usability reaches the omniscient view only.

## TECHNICAL INTERFACE
Player view backups.

## EXPECTATION
- An untested copy shows as untested whether or not it is usable.
