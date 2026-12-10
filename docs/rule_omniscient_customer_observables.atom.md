---
id: rule_omniscient_customer_observables
status: REVIEW
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
human_name: Omniscient observables of customers in depth
tags: [v0.3, visibility, observables]
dependents:
  - [[specification_added_observable_names]]
parents:
  - [[req_full_customer_model]]
  - [[rule_two_views]]
---

# Omniscient observables of customers in depth

## INTENT
The game master and the validator can read what customers remember, while the player cannot.

## THE RULE / LOGIC
The omniscient view adds the observables <segment>.remembered, <segment>.worst, <segment>.grievances, reputation, and per journey <segment>.<journey>.apdex, <segment>.<journey>.rate and <segment>.<journey>.error_rate. The names journey.* keep their meaning, defined for a scenario of one segment with one journey. None of these is in the player view.

## TECHNICAL INTERFACE
Observable names in the omniscient view, conditional event triggers and stop conditions.

## EXPECTATION
An alert rule on <segment>.remembered is refused with unknown_observable; a conditional trigger on it is accepted.
