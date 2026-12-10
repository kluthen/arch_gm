---
id: rule_offer_added_objective_words
status: DRAFT
human_name: The words of an objective an offer adds
tags: [v0.4, player-character, objectives, offers]
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
parents:
  - [[req_objective_wording]]
  - [[rule_objectives_added_by_offers]]
dependents: []
---

# The words of an objective an offer adds

## INTENT
An objective an offer adds is announced with the player's verb: keep for a floor, reach for a deal's growth.

## THE RULE / LOGIC
The text announcing a customer-count objective an offer adds says "keep at least" when its at_least is at most the segment's customers at the start, and "reach at least" when it is above them: growth the deal brings, the one case where the player reaches rather than keeps.

## TECHNICAL INTERFACE
The add_objective offer effect's text.

## EXPECTATION
- An offer adding an objective of 8 customers in a segment that starts with none reads "A new objective: reach at least 8 customers in" its segment, followed by its instant.
- One adding an objective at or below the segment's starting customers reads "A new objective: keep at least" followed by the count, its segment and its instant.
