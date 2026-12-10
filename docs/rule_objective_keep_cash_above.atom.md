---
id: rule_objective_keep_cash_above
status: STABLE
version: 0.3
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
keep_cash_above takes amount (money). By default it holds during the whole game: it fails at the first judging point (any minute's end, or after any batch of cash entries, which may fall on any day) that leaves the balance below amount, and is met at the end if it never failed. It may instead take on (judged at that instant only) or during {from, to} (held over that period), not both.

## TECHNICAL INTERFACE
Objective {kind: keep_cash_above, params: {amount, on? | during: {from, to}?}}.

## EXPECTATION
A billing that leaves the balance one micro-unit below amount fails the objective at that tick; with on, a balance below amount before that instant fails nothing.
