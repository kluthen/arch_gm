---
id: rule_objective_mrr_at_least
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
human_name: Objective: MRR at least
tags: [v0.3, winning-losing, objectives]
parents:
  - [[req_winning_and_losing]]
dependents:
  - [[specification_objective_mode]]
---

# Objective: MRR at least

## INTENT
Keep a level of recurring revenue, or reach one through a deal.

## THE RULE / LOGIC
mrr_at_least takes amount (money) and an optional segment (default: all). Met when the monthly recurring revenue is at least amount at its instant (on the end by default), or throughout its period; failed otherwise, when seen.

## TECHNICAL INTERFACE
Objective {kind: mrr_at_least, params: {amount, segment}}.

## EXPECTATION
With amount 1,000.00 and MRR 999.99 at the end, the objective fails and the game is lost.
