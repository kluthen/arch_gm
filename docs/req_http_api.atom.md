---
id: req_http_api
status: DRAFT
type: REQUIREMENT
version: 0.1
priority: 1
human_name: The local HTTP API
dependents:
  - [[rule_business_observables_history]]
  - [[rule_games_listing_fields]]
  - [[rule_host_and_origin_checked]]
  - [[rule_request_inputs_bounded]]
  - [[rule_scenarios_by_id_only]]
  - [[rule_scenarios_listing]]
  - [[rule_server_loopback_by_default]]
layer: BUSINESS
tags: [v0.1, api, http]
parents:
  - [[req_engine_api]]
---

# The local HTTP API

## INTENT
Every game is played through one local HTTP/JSON server, which any client (the player commands, the playtester, the browser UI) can drive.

## THE RULE / LOGIC
Version 1 of the API, JSON request and response bodies (application/json):
- POST /v1/games {scenario: "<id>"} returns {id}; authors may instead send {scenario_document} or {save}.
- GET /v1/games: the server's games, with status. GET /v1/games/{id}?view=: the state. DELETE /v1/games/{id}.
- POST /v1/games/{id}/join, optionally {lease: true}, answering a lease id; POST /v1/games/{id}/leave.
- GET /v1/scenarios: the scenarios a player can start.
- PUT /v1/games/{id}/speed {speed: 1|10|100|1000|10000|"max", until?: <instant>|"month-end"}.
- GET /v1/games/{id}/wait?timeout=&since=.
- GET /v1/games/{id}/actions; POST /v1/games/{id}/actions {kind, target, params}.
- GET /v1/games/{id}/alerts; POST /v1/games/{id}/alerts {rule, condition}; DELETE /v1/games/{id}/alerts/{rule}; POST /v1/games/{id}/alerts/{rule}/ack.
- GET /v1/games/{id}/history/{observable}?from=&to=; GET /v1/games/{id}/notices?since=, /ledger?since=, /alert-log?since=, /result.
- GET /v1/games/{id}/save (authors only).
- GET /v1/games/{id}/stream?view=&cadence=&lease= (text/event-stream).
- GET / and every other path outside /v1/: the browser UI (not on a playtest server).
The server has no accounts: one local player.

## TECHNICAL INTERFACE
archgm serve [--addr 127.0.0.1:8765] [--data .archgm] [--scenarios scenarios] [--author] [--playtest <scenario-id> --max-games <n>].

## EXPECTATION
End-to-end on a two-day synthetic scenario, every route answers with the documents the session returns.
