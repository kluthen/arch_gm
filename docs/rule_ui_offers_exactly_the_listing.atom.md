---
id: rule_ui_offers_exactly_the_listing
status: STABLE
layer: BUSINESS
version: 0.2
priority: 2
human_name: The UI offers exactly the listed actions
tags: [v0.2, ui, availability]
parents:
  - [[req_browser_ui]]
dependents:
  - [[specification_ui_v04_screen_slots]]
  - [[specification_ui_v05_durability_slices]]
type: RULE
---

# The UI offers exactly the listed actions

## INTENT
The player is offered in the browser exactly what they could do through the API: nothing missing, nothing extra.

## THE RULE / LOGIC
For the selected box, the UI offers exactly the actions listing's entries for that box, with their labels and parameters, and nothing the listing omits. When the listing says more action kinds exist than the scenario enables, the UI shows one inert "More actions locked" entry, and only then.

## TECHNICAL INTERFACE
The actions listing (entries and its more_locked flag).

## EXPECTATION
In each tested state (the starting state, an action of the player's in progress), the actions the UI offers for each box are exactly the listing's, and "More actions locked" is shown when and only when the listing says so.
