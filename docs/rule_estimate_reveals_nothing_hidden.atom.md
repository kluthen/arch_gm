---
id: rule_estimate_reveals_nothing_hidden
status: STABLE
human_name: The estimate reveals nothing hidden
parents:
  - [[req_data_durability]]
priority: 2
tags: [v0.5,durability,view]
dependents:
  - [[specification_ui_v05_durability_slices]]
  - [[specification_v05_durability_view]]
type: RULE
layer: BUSINESS
version: 0.5
---

# The estimate reveals nothing hidden

## INTENT
The estimate must not leak what the player has not earned.

## THE RULE / LOGIC
The estimate shows no write rate, no copy's usability and no other transfer's share of a line.

## TECHNICAL INTERFACE
Player view.

## EXPECTATION
- Nothing hidden can be read from an estimate.
