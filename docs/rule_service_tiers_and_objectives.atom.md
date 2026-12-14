---
id: rule_service_tiers_and_objectives
status: STABLE
type: RULE
version: 0.5
priority: 2
layer: BUSINESS
human_name: Service tiers and recovery objectives
tags: [v0.5,durability,tiers,objectives]
parents:
  - [[req_data_durability]]
  - [[req_winning_and_losing]]
dependents:
  - [[specification_sim_losses]]
---

# Service tiers and recovery objectives

## INTENT
What the business asks of a data is part of the lesson; over-protecting a tier that does not need it is waste.

## THE RULE / LOGIC
A data may carry its tier, targets of an RPO and an RTO, the business's requirement, shown to the player. The objective kinds rpo_met and rto_met (on one data, or by default every data with targets) judge each loss when it is settled: rpo_met fails if the achieved RPO exceeds the target, rto_met if the achieved RTO does; a loss settled without a restore fails both. Each passes at the game's end if no settled loss failed it and no loss is still unsettled. There are no database replicas: a RAID mirror is the replica there is, and it copies the deletion.

## TECHNICAL INTERFACE
Data field targets {rpo, rto}; objective kinds rpo_met, rto_met.

## EXPECTATION
- A tier of one hour and a nightly copy fails rpo_met on a loss restored at 24 hours.
