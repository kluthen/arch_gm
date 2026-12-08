---
id: rule_objective_customer_count
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Objective: customer count
tags: [v0.1, winning-losing, objectives]
dependents: []
parents:
  - [[req_winning_and_losing]]
---

# Objective: customer count

## INTENT
Keep enough customers.

## THE RULE / LOGIC
customer_count takes at_least (an integer) and on (an instant, the scenario's end by default; it may equal the end). It is met if the customers at the instant on are at least at_least, and failed if they are fewer.

## TECHNICAL INTERFACE
Objective {kind: customer_count, params: {at_least, on}}.

## EXPECTATION
With at_least 8 and 7 customers at the instant on, the objective fails and the game ends, lost.
