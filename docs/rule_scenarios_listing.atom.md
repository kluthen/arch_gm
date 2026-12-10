---
id: rule_scenarios_listing
status: STABLE
layer: BUSINESS
version: 0.4
tags: [v0.2, v0.3, v0.4, api, scenarios]
parents:
  - [[req_http_api]]
type: RULE
priority: 2
human_name: The scenarios a player can start are listed
dependents:
  - [[api_http_server]]
  - [[specification_v03_view_documents]]
  - [[specification_v04_view_documents]]
---

# The scenarios a player can start are listed

## INTENT
A client can offer the player a choice of scenario without ever learning more about a scenario than a player may know.

## THE RULE / LOGIC
The server lists the scenarios a player can start: those that load (they pass the validator's loading stages). Each comes with its id, title, start, end, currency, briefing and objectives, in their player-view form; its segments active at the start, each with its id, label, kind, UTC offset and customers at the start; every account present at the start, each with its segment, id and label; and, with a hardware block, its sites, each with its id, label, kind, travel time and cost, and its remote hands and its contractor, each with its cost or none, and where the player starts (a site, or none). So a client can name a scenario's segments, the accounts its objectives name, and the places the game happens before any game exists. Nothing else of a scenario is ever sent: no events, no game master's notes, no seed. A scenario that fails to load is left out of the listing and logged on the server's console with its error. A playtest server lists only its one scenario.

## TECHNICAL INTERFACE
GET /v1/scenarios: per scenario, id, title, start, end, currency, briefing, objectives; segments[] {id, label, kind, utc_offset, customers_start}; accounts[] {segment, id, label}; with a hardware block, sites[] {id, label, kind, travel time and cost, remote_hands (its cost) or null, contractor (its cost) or null} and player_at (a site id or null).

## EXPECTATION
- A scenario that fails to load is absent from the listing and logged; no listed scenario carries an event, a game master's note or a seed; a playtest server lists exactly its scenario.
- A scenario with a segment declared inactive lists only the segments active at its start, and the accounts present at its start.
- A scenario without a hardware block lists no sites and no player_at; one with an office and a shared site lists both, with their travel, remote hands and contractor.
