---
id: rule_restore_modes
status: STABLE
version: 0.5
human_name: Restore modes
tags: [v0.5,durability,restore]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_restore]]
type: RULE
layer: BUSINESS
priority: 2
---

# Restore modes

## INTENT
Partial restores serve while they run, full restores do not.

## THE RULE / LOGIC
full replaces the whole data (or image) with the copy, what was written since is lost, and the box is restoring: it serves nothing. partial restores only the share an event lost (an operator's deletion with a share); the box serves and the lost share stays lost until the end. point_in_time is a full restore to a chosen time: a full copy plus the log after it; the box is restoring.

## TECHNICAL INTERFACE
Restore mode.

## EXPECTATION
- A partial restore leaves the box serving.
