---
id: rule_objective_customer_count_per_segment
status: DRAFT
parents:
  - [[req_winning_and_losing]]
  - [[rule_objective_customer_count]]
type: RULE
layer: BUSINESS
dependents:
  - [[specification_objective_mode]]
version: 0.3
priority: 2
human_name: Objective customer_count per segment
tags: [v0.3, winning-losing, objectives]
---

# Objective customer_count per segment

## INTENT
An objective can be about one kind of customer, not only all of them.

## THE RULE / LOGIC
customer_count takes an optional segment: when given, it counts that segment's customers (a contract segment's accounts); without it, every segment's.

## TECHNICAL INTERFACE
Objective {kind: customer_count, params: {at_least, segment}}.

## EXPECTATION
A customer_count on one segment is met by that segment's customers alone, whatever the others'.
