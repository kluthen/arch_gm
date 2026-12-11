---
id: rule_objective_push_prospects_lost_at_most
status: DRAFT
type: RULE
version: 0.4
human_name: Objective: a push's prospects lost at most
tags: [v0.4, winning-losing, objectives, pushes]
parents:
  - [[req_winning_and_losing]]
layer: BUSINESS
priority: 2
dependents:
  - [[specification_push_prospects_lost_count]]
---

# Objective: a push's prospects lost at most

## INTENT
Judge what the player owns in a launch: how the service met a marketing push's visitors, not how many visitors marketing brought.

## THE RULE / LOGIC
push_prospects_lost_at_most takes push, the id of a marketing_push event whose timing is fixed or windowed (a push with a background or conditional timing is refused, with the code push_objective_timing), and at_most, whole prospects from 0 to 1,000,000. It counts that push's prospects not won: over the push's minutes, each minute's arrivals x conversion x (1 - q), q being the conversion factor of the service the visitors met, summed and rounded down; this is the push's own share of the segment's customers not won. It fails as soon as the count exceeds at_most, is met at the push's end otherwise, is pending before, and is unresolved if the game ends first. It refuses on and during: the push sets its period. Its words: "Lose at most {N} of {push}'s prospects to poor service", {push} named by its target segment ("the Bakeries marketing push"), never by its id. Its period is worded "from {from} to {to}", the push's start and end as the server gives them, once the push is announced, and "over the launch" before (throughout, for a push never announced), never a period the UI computes.

## TECHNICAL INTERFACE
Objective {kind: push_prospects_lost_at_most, params: {push, at_most}}; refusal code push_objective_timing.

## EXPECTATION
- With at_most 10, the push's eleventh prospect not won fails the objective at that minute's end.
- A push whose prospects are all won, or no more than at_most lost, meets the objective at the push's end.
- A game that ends before the push ends leaves the objective unresolved.
- An objective naming a background or conditional push is refused with push_objective_timing; one written with on or during is refused.
- Customers not won from another push or segment do not count.
