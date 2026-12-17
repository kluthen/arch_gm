---
id: rule_loss_settles_once
status: STABLE
tags: [v0.5,durability,customers]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_durability_front]]
  - [[specification_sim_losses]]
priority: 2
human_name: A loss settles once
type: RULE
layer: BUSINESS
version: 0.5
---

# A loss settles once

## INTENT
The customers' shock comes once, when the damage is known.

## THE RULE / LOGIC
A data loss is settled at the end of the restore that covers it, or, with no restore, settle_after (72 hours by default) after the loss. A restore covers every loss of the data since its copy's point; their shares add up, capped at 1. At the deadline a covering restore already running holds the settling until its end; if it succeeds the loss settles with its RPO, if it fails, without a restore. A restore started after the loss settled settles nothing more: it puts the data back for the calls and reports its achieved RPO and RTO.

## TECHNICAL INTERFACE
Scenario field settle_after.

## EXPECTATION
- A loss with no restore settles settle_after later.
