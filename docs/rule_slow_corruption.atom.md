---
id: rule_slow_corruption
status: STABLE
type: RULE
layer: BUSINESS
human_name: A slow corruption is silent
tags: [v0.5,durability,events]
dependents:
  - [[specification_sim_losses]]
version: 0.5
priority: 2
parents:
  - [[req_data_durability]]
---

# A slow corruption is silent

## INTENT
Some losses nobody sees until the tickets arrive, and the backups carry them.

## THE RULE / LOGIC
A data_deleted event with noticed false raises no notice; customers' tickets are its only sign. Copies taken after it hold the corruption: restoring them gives back none of the lost share; only a copy from before the loss does.

## TECHNICAL INTERFACE
Event field noticed.

## EXPECTATION
- Restoring a copy taken after a slow corruption restores none of the lost share.
