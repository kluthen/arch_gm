---
id: rule_preconditions_depend_on_visible_state
status: STABLE
human_name: Preconditions depend only on what the player can see
tags: [v0.1, availability]
dependents:
  - [[api_game_reads]]
  - [[module_availability]]
  - [[specification_offer_answer_actions]]
layer: BUSINESS
parents:
  - [[req_visibility_and_availability]]
type: RULE
version: 0.1
priority: 2
---

# Preconditions depend only on what the player can see

## INTENT
The actions listing never announces hidden state.

## THE RULE / LOGIC
An action's precondition may depend only on what the player can see; otherwise the list would leak hidden state (a restart appearing only when a box is down would announce the crash). restart and resize are available on a box unless the player's own restart or resize is in progress on it: a box that is up, down, or restarting after running out of memory looks the same to the player, so all three allow both actions.

## TECHNICAL INTERFACE
The actions listing.

## EXPECTATION
The listing is identical for a box that is up, down, or restarting after running out of memory.
