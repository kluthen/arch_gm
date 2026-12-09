---
id: rule_objective_survive
status: REVIEW
layer: BUSINESS
priority: 2
tags: [v0.1, winning-losing, objectives]
parents:
  - [[req_winning_and_losing]]
dependents: []
type: RULE
version: 0.1
human_name: Objective: survive
---

# Objective: survive

## INTENT
Stay in business until the end.

## THE RULE / LOGIC
survive takes no parameters. It is met at the end if the game was not lost, and failed at bankruptcy.

## TECHNICAL INTERFACE
Objective {kind: survive}.

## EXPECTATION
A game that reaches its end without bankruptcy meets survive.
