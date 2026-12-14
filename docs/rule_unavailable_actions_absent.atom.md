---
id: rule_unavailable_actions_absent
status: STABLE
layer: BUSINESS
version: 0.4
type: RULE
priority: 2
human_name: Unavailable actions are absent
tags: [v0.1, availability]
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[api_session]]
  - [[entity_actions_listing]]
  - [[module_availability]]
  - [[specification_ui_v05_durability_slices]]
---

# Unavailable actions are absent

## INTENT
The player is offered only what they can do, and knows more exists.

## THE RULE / LOGIC
Unavailable actions are absent from the listing, whatever the layer that removed them; availability is the current one, as accepted offers have widened it. Each entry names its target's kind (box, offer, site or part). The listing's more_locked flag is true when the engine knows action kinds the current availability does not enable (shown as a single inert "More actions locked" entry). Submitting an action not in the current listing is rejected with action_unavailable, changes nothing and is not logged. The alert actions are not in the listing: they are always available while the game runs. Once the game has ended, the listing is empty (no actions, more_locked false), and every action or alert action is refused with game_ended before the listing is checked.

## TECHNICAL INTERFACE
Listing document: {tick, actions: [{kind, target, target_kind, label, params}], more_locked}; errors action_unavailable and game_ended.

## EXPECTATION
- An action absent from the listing is refused with action_unavailable and leaves no trace in the save.
- On an ended game the listing is empty with more_locked false, and an action or alert action is refused with game_ended.
