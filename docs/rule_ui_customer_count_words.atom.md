---
id: rule_ui_customer_count_words
status: DRAFT
version: 0.4
tags: [v0.4, player-character, objectives, ui]
parents:
  - [[req_objective_wording]]
  - [[req_ui_game_screen]]
type: RULE
layer: BUSINESS
priority: 2
dependents: []
human_name: The UI's words for a customer count
---

# The UI's words for a customer count

## INTENT
The UI words a customer count as customers to keep, and as a line to reach only for a deal's growth.

## THE RULE / LOGIC
The UI words a customer_count objective whose floor is true "Keep at least {customers} of your {start}{segment}{when}", {start} being the objective's of, and one whose floor is false (a count above the start that an offer can bring) "Reach at least {customers}{segment}{when}". It reads which case applies from floor, never by comparing figures itself.

## TECHNICAL INTERFACE
The UI's objective words for customer_count; the objective's of and floor in the game's data.

## EXPECTATION
- An objective of at least 8 customers by the end, in a segment that started with 10, reads "Keep at least 8 of your 10" followed by its segment and instant.
- An objective of at least 8 customers, in a segment that started with none, reads "Reach at least 8" followed by its segment and instant.
