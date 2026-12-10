---
id: rule_growth_objectives_need_a_held_lever
status: DRAFT
layer: BUSINESS
version: 0.4
tags: [v0.4, player-character, objectives]
human_name: Growth objectives need a lever the player holds
priority: 2
parents:
  - [[req_objective_wording]]
dependents:
  - [[rule_guidance_mrr_at_least_floor_unless_offer]]
type: RULE
---

# Growth objectives need a lever the player holds

## INTENT
Growth is an objective only when the player holds the lever that brings it (OW3).

## THE RULE / LOGIC
An objective above the start (an MRR above the starting MRR, a customer count above the starting customers) is set only when an offer in the scenario can bring it, and the briefing says who brings such deals. Growth from acquisition, or from a push's reach alone, is never an objective. A launch is judged by the prospects its service lost (push_prospects_lost_at_most), never by the customers it brought.

## TECHNICAL INTERFACE
Objectives mrr_at_least, customer_count and push_prospects_lost_at_most; the scenario's opportunity events; its briefing.

## EXPECTATION
- Every shipped objective above the start has an offer in its scenario that can bring it, and a briefing naming who brings such deals.
- No shipped objective asks for customers that only acquisition or a marketing push could bring.
