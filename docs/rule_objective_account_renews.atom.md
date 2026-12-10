---
id: rule_objective_account_renews
status: DRAFT
dependents:
  - [[specification_objective_mode]]
type: RULE
parents:
  - [[req_contract_segments]]
  - [[req_winning_and_losing]]
layer: BUSINESS
version: 0.3
priority: 2
human_name: Objective: an account renews
tags: [v0.3, winning-losing, objectives, contracts]
---

# Objective: an account renews

## INTENT
Keep an account: an offer's obligation, or a scenario's stake, decided at its renewal.

## THE RULE / LOGIC
account_renews takes segment and account, and neither on nor during: either is refused. It is judged at the account's renewal: met if the account renews, failed if it does not. In the scenario file it requires a renewal in [start, end); added by an offer, it judges the first renewal after the acceptance and is unresolved if none falls before the end.

## TECHNICAL INTERFACE
Objective {kind: account_renews, params: {segment, account}}.

## EXPECTATION
- An account_renews in the file on an account whose renewal falls after the end is refused.
- An account_renews with on or during is refused.
- Added by an offer whose account's first renewal falls after the end, it is unresolved.
