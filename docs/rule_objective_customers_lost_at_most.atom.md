---
id: rule_objective_customers_lost_at_most
status: DRAFT
dependents: []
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
customers_lost_at_most takes count, an optional segment (default: all) and cause (unhappy, the default; other; any). Over its period (the whole game by default), it fails as soon as the customers lost for that cause exceed count, and is met when the period ends with at most count lost. Contract accounts lost at renewal count, by their cause.

## TECHNICAL INTERFACE
Objective {kind: customers_lost_at_most, params: {count, segment, cause}}.

## EXPECTATION
With count 2 and cause unhappy, the third customer lost unhappy with the service fails the objective at that tick; customers lost for other reasons do not count.
