---
id: rule_objective_customers_lost_at_most
status: DRAFT
dependents:
  - [[specification_objective_mode]]
priority: 2
human_name: Objective: customers lost at most
parents:
  - [[req_winning_and_losing]]
type: RULE
layer: BUSINESS
version: 0.3
tags: [v0.3, winning-losing, objectives]
---

# Objective: customers lost at most

## INTENT
Keep the customers lost to bad service, or to anything, within a bound.

## THE RULE / LOGIC
customers_lost_at_most takes count, an optional segment (default: all) and cause (unhappy, the default; other; any). Only customers lost inside its period count: the whole game by default; with during, from from to to; with on: T, from the start to T. It fails as soon as the customers lost inside the period for that cause exceed count, and is met when the period ends with at most count lost. Contract accounts lost at renewal count, by their cause.

## TECHNICAL INTERFACE
Objective {kind: customers_lost_at_most, params: {count, segment, cause}}.

## EXPECTATION
- With count 2 and cause unhappy, the third customer lost unhappy with the service fails the objective at that tick; customers lost for other reasons do not count.
- With during a given week, customers lost before that week do not count.
