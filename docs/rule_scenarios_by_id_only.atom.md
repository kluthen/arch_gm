---
id: rule_scenarios_by_id_only
status: REVIEW
priority: 2
human_name: Players name scenarios by id, never by path
dependents:
  - [[api_http_server]]
layer: BUSINESS
version: 0.1
tags: [v0.1, api, http, guards]
parents:
  - [[req_http_api]]
type: RULE
---

# Players name scenarios by id, never by path

## INTENT
A client cannot make the server open an arbitrary file.

## THE RULE / LOGIC
A player names a scenario by its id, resolved under the server's scenarios directory; the server never opens a file path a client sends.

## TECHNICAL INTERFACE
POST /v1/games {scenario: "<id>"}; archgm serve --scenarios <dir>.

## EXPECTATION
A file path given as a scenario is refused.
