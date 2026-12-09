---
id: rule_offer_requirements_are_words
status: DRAFT
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.3, offers]
parents:
  - [[req_offers]]
version: 0.3
human_name: An offer's requirements are words
dependents: []
---

# An offer's requirements are words

## INTENT
An offer is a decision about the business, not a puzzle about the actions listing, and it never leaks what the player cannot see.

## THE RULE / LOGIC
An offer's requirements are words for the player. What holds the player to them is what the effects attach: an objective. An offer has no precondition to accept, such as having a bigger server first.

## TECHNICAL INTERFACE
The offer's requirements text; the add_objective effect.

## EXPECTATION
An open offer can be accepted whatever the state of the boxes; a requirement it states is checked only through the objective it attaches.
