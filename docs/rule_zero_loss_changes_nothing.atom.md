---
id: rule_zero_loss_changes_nothing
status: STABLE
dependents:
  - [[specification_sim_losses]]
layer: BUSINESS
version: 0.5
priority: 2
human_name: An achieved RPO of 0 changes nothing
tags: [v0.5,durability,determinism]
parents:
  - [[req_data_durability]]
  - [[req_deterministic_simulation]]
type: RULE
---

# An achieved RPO of 0 changes nothing

## INTENT
Games without a loss must replay as before.

## THE RULE / LOGIC
b equal to 0 changes nothing in any satisfaction model, so with no loss every earlier replay stays. An achieved RPO of 0 gives b of 0: the loss is settled, judged by the tier's objectives, and felt by no one.

## TECHNICAL INTERFACE
Customer model.

## EXPECTATION
- A game with no loss computes bit for bit as before.
