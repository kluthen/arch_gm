---
id: rule_objective_keep_cash_above
status: REVIEW
version: 0.1
type: RULE
priority: 2
human_name: Objective: keep cash above an amount
tags: [v0.1, winning-losing, objectives]
parents:
  - [[req_winning_and_losing]]
dependents: []
layer: BUSINESS
---

# Objective: keep cash above an amount

## INTENT
Keep a cash cushion.

## THE RULE / LOGIC
keep_cash_above takes amount (money). It fails after any cash batch that leaves the balance below amount, and is met at the end if it never failed.

## TECHNICAL INTERFACE
Objective {kind: keep_cash_above, params: {amount}}.

## EXPECTATION
A billing that leaves the balance one micro-unit below amount fails the objective at that tick.
