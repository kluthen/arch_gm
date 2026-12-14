---
id: rule_backup_throttle
status: STABLE
tags: [v0.5,durability,policy]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_scenario_policies]]
layer: BUSINESS
priority: 2
human_name: A run's throttle
type: RULE
version: 0.5
---

# A run's throttle

## INTENT
A fast backup at peak holds the disk and slows customers; a slow one lasts longer.

## THE RULE / LOGIC
The throttle is the rate a run asks of its source, by default the source disk's throughput.

## TECHNICAL INTERFACE
Policy throttle_mb_s.

## EXPECTATION
- A throttled run holds the source disk less and takes longer.
