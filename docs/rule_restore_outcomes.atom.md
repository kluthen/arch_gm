---
id: rule_restore_outcomes
status: STABLE
human_name: Achieved RPO and RTO
tags: [v0.5,durability,restore,tiers]
parents:
  - [[req_data_durability]]
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
dependents:
  - [[specification_sim_losses]]
  - [[specification_sim_restore]]
  - [[specification_v05_durability_view]]
---

# Achieved RPO and RTO

## INTENT
RPO and RTO are outcomes before they are targets.

## THE RULE / LOGIC
The achieved RPO of a full or point-in-time restore is the time from the copy's point (or the chosen time) to the restore's start, over the whole data; for a partial restore it is from the copy's point to the loss, over its share. It is shown in hours and in GB. The achieved RTO is the time from the loss to the restore's end. Both are reported in a notice, the result and the validator's report, and they settle the loss for customers and the tier's objectives.

## TECHNICAL INTERFACE
Notice restore_finished with achieved RPO and RTO.

## EXPECTATION
- A deletion restored from a nightly copy reports an RPO near the copy's age.
