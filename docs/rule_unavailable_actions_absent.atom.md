---
id: rule_unavailable_actions_absent
status: DRAFT
layer: BUSINESS
version: 0.1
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
---

# Unavailable actions are absent

## INTENT
The player is offered only what they can do, and knows more exists.

## THE RULE / LOGIC
Unavailable actions are absent from the listing, whatever the layer that removed them. The listing's more_locked flag is true when the engine knows action kinds the scenario does not enable (shown as a single inert "more options locked" entry). Submitting an action not in the current listing is rejected with action_unavailable, changes nothing and is not logged. The alert actions are not in the listing: they are always available.

## TECHNICAL INTERFACE
Listing document: {tick, actions: [{kind, target, label, params}], more_locked}; error action_unavailable.

## EXPECTATION
An action absent from the listing is refused with action_unavailable and leaves no trace in the save.
