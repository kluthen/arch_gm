---
id: req_visibility_and_availability
status: STABLE
type: REQUIREMENT
layer: BUSINESS
version: 0.1
priority: 1
human_name: Visibility and availability
tags: [v0.1, visibility, availability]
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[api_game_reads]]
  - [[module_availability]]
  - [[module_view]]
  - [[req_hardware_player_view]]
  - [[req_player_view]]
  - [[rule_absent_data_is_data]]
  - [[rule_availability_three_layers]]
  - [[rule_box_changes_unannounced]]
  - [[rule_listing_target_kind]]
  - [[rule_notice_kinds]]
  - [[rule_notices_are_not_alerts]]
  - [[rule_observables_granted_by_sensors]]
  - [[rule_offer_answer_actions]]
  - [[rule_player_reaches_site_box]]
  - [[rule_preconditions_depend_on_visible_state]]
  - [[rule_shop_lists_what_can_be_bought_now]]
  - [[rule_two_views]]
  - [[rule_unavailable_actions_absent]]
---

# Visibility and availability

## INTENT
A client sees only what a player can see and does only what a player can do: what the API offers is exactly what a player has, no more, no less.

## THE RULE / LOGIC
- Two filters stand between the game state and every client: visibility decides what a client can see, through a view; availability decides what it can do.
- Both are applied by the engine, once, for every client: the command line, the HTTP server, the stream and the playtester.
- Neither leaks hidden state: an action's availability and an alert rule's evaluation depend only on what the player can see.

## TECHNICAL INTERFACE
The view parameter of every read operation; the actions listing.

## EXPECTATION
Two states that differ only in hidden fields give the same player view, the same actions listing and the same alert evaluations.
