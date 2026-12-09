---
id: rule_api_errors_have_stable_codes
status: DRAFT
dependents:
  - [[api_http_server]]
  - [[api_session]]
parents:
  - [[req_engine_api]]
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Errors have stable codes; nothing is coerced
tags: [v0.1, api]
---

# Errors have stable codes; nothing is coerced

## INTENT
A client, human or program, can rely on what a refusal means.

## THE RULE / LOGIC
Errors are JSON documents with a stable code, a message for people and, where it applies, a path. Every refusal of a request whose body has fields (an alert rule, a speed with until, an action's parameters, a join, a game's creation) names, as its path, the field it concerns. Nothing is coerced: a bad parameter is an error, never silently replaced by a default. The codes: action_unavailable, invalid_params, already_pending, not_joined, already_joined, invalid_speed, speed_held, game_ended, invalid_condition, unknown_observable, rule_exists, too_many_rules, no_such_rule, not_firing, view_forbidden, author_only, forbidden_origin, too_large, invalid_request, playtest_limit, no_such_lease (a stream's lease id that is not the game's current lease), no_such_scenario (a game created from an id that names no scenario the server holds) and invalid_scenario (a game created from a scenario that exists but does not load); and the server's own: no_such_game (a game id the server does not hold, or a deleted one), shutting_down (a request reaching a game after the server's shutdown began) and internal_error (a failure that is no refusal, which the server also logs). forbidden_for_player is the command line's own code: the command line refuses before sending anything, and no server response carries it.

## TECHNICAL INTERFACE
Error documents in HTTP responses and in the command line's --json output; command exit statuses.

## EXPECTATION
Each refusal returns its code; a request with a bad parameter is refused, not defaulted; a refused request with body fields names the field at fault in path.
