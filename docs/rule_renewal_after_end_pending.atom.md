---
id: rule_renewal_after_end_pending
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
human_name: A renewal after the end is pending
tags: [v0.3, customer-model, contracts, result]
parents:
  - [[req_contract_segments]]
dependents:
  - [[specification_contract_renewal_step]]
---

# A renewal after the end is pending

## INTENT
A renewal the game does not reach is not decided by it.

## THE RULE / LOGIC
A renewal at or after the scenario's end is not decided: the result lists the account as pending.

## TECHNICAL INTERFACE
The result's account outcome pending and count pending, per contract segment.

## EXPECTATION
An account whose renewal falls after the end appears as pending in the result, neither renewed nor lost.
