---
id: rule_data_and_box_are_separate
status: STABLE
tags: [v0.5,durability]
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
human_name: Data and its box are separate
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_state_data_section]]
---

# Data and its box are separate

## INTENT
Getting the machine back and getting the data back are two jobs.

## THE RULE / LOGIC
A database whose array is lost needs its box back first (its image restored, or a reinstall), then its data restored. A lost array loses the data on it where data is declared.

## TECHNICAL INTERFACE
Restore on image.<box> then on data.<id>.

## EXPECTATION
- After an image restore of a lost-array database, its data is empty until restored.
