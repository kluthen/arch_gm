---
id: rule_scenarios_listing
status: STABLE
layer: BUSINESS
version: 0.2
tags: [v0.2, api, http, scenarios]
parents:
  - [[req_http_api]]
type: RULE
priority: 2
human_name: The scenarios a player can start are listed
dependents:
  - [[api_http_server]]
  - [[specification_v03_view_documents]]
---

# The scenarios a player can start are listed

## INTENT
A client can offer the player a choice of scenario without ever learning more about a scenario than a player may know.

## THE RULE / LOGIC
The server lists the scenarios a player can start: those that load (they pass the validator's loading stages). Each comes with its id, title, start, end, currency, briefing and objectives, in their player-view form; its segments active at the start, each with its id, label, kind and UTC offset; and every account present at the start, each with its segment, id and label. So a client can name a scenario's segments, and the accounts its objectives name, before any game exists. Nothing else of a scenario is ever sent: no events, no game master's notes, no seed. A scenario that fails to load is left out of the listing and logged on the server's console with its error. A playtest server lists only its one scenario.

## TECHNICAL INTERFACE
GET /v1/scenarios: per scenario, id, title, start, end, currency, briefing, objectives; segments[] {id, label, kind, utc_offset}; accounts[] {segment, id, label}.

## EXPECTATION
- A scenario that fails to load is absent from the listing and logged; no listed scenario carries an event, a game master's note or a seed; a playtest server lists exactly its scenario.
- A scenario with a segment declared inactive lists only the segments active at its start, and the accounts present at its start.
