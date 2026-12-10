---
id: rule_api_grows_by_addition
status: STABLE
type: RULE
version: 0.2
priority: 2
human_name: The API grows by addition
tags: [v0.2, api]
dependents:
  - [[rule_open_box_state_and_upcoming_kind]]
  - [[specification_v03_stream_additions]]
layer: BUSINESS
parents:
  - [[req_engine_api]]
---

# The API grows by addition

## INTENT
Clients written against the API keep working as the game grows: the command line, the playtester and the browser UI.

## THE RULE / LOGIC
A change to the API is an addition: a new endpoint, a new field or a new optional parameter. No existing field or endpoint changes meaning, so every document still carries "api": 1 and the routes stay under /v1/. The JSON Schemas of the additions are generated with the rest.

## TECHNICAL INTERFACE
The HTTP API version 1 and its generated JSON Schemas.

## EXPECTATION
Every existing client's requests and documents read the same after an addition; the committed schemas regenerate to match.
