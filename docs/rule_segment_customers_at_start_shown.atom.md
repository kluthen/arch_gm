---
id: rule_segment_customers_at_start_shown
status: DRAFT
layer: BUSINESS
parents:
  - [[req_player_view]]
  - [[rule_customer_count_objective_is_a_floor]]
dependents:
  - [[specification_v04_view_documents]]
type: RULE
version: 0.4
priority: 2
human_name: Each segment shows its customers at the start
tags: [v0.4, visibility, objectives]
---

# Each segment shows its customers at the start

## INTENT
Words like keep 8 of your 10 need no counting: a client reads the starting figure from the server.

## THE RULE / LOGIC
Every segment, in the scenarios listing and in the game's state, carries its customers at the start: its accounts at the start for a contract segment, and 0 for a segment an offer activates. A customer-count objective carries of and floor as rule_customer_count_objective_is_a_floor states.

## TECHNICAL INTERFACE
Scenarios listing segments[] and the state's segments[]: customers_start, an integer.

## EXPECTATION
- A segment starting with 10 customers carries customers_start 10 in the listing and throughout the game.
- A segment an offer activates carries customers_start 0.
