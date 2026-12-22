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
version: 0.4
priority: 2
---

# Preconditions depend only on what the player can see

## INTENT
The actions listing never announces hidden state.

## THE RULE / LOGIC
An action's precondition may depend only on what the player can see; otherwise the list would leak hidden state (a restart appearing only when a box is down would announce the crash). restart is available on a box, and resize on a box with no site, unless the player's own restart or resize is in progress on it: a box that is up, down, or restarting after running out of memory looks the same to the player, so all three allow both actions. The listing of a site box, its parts and its site is identical whether a part has failed or not, until a failure is announced: one that halts the player's rebuild sends rebuild_failed, and rebuild_array is listed again. An outcome that depends on hidden state comes back as a notice.

## TECHNICAL INTERFACE
The actions listing.

## EXPECTATION
The listing is identical for a box that is up, down, or restarting after running out of memory, and for a site box, its parts and its site whether or not a part has failed unseen.
