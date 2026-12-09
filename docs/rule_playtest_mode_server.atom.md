---
id: rule_playtest_mode_server
status: REVIEW
type: RULE
version: 0.1
priority: 2
human_name: Playtest mode of the server
parents:
  - [[req_access_model]]
dependents:
  - [[api_http_server]]
  - [[specification_playtest_launch]]
layer: BUSINESS
tags: [v0.1, access, http, playtest]
---

# Playtest mode of the server

## INTENT
The playtester's server gives it a player's access to one scenario, for a bounded number of games, and nothing else.

## THE RULE / LOGIC
archgm serve --playtest <scenario-id> --max-games <n> serves player access only (--author cannot be combined with it), one scenario, at most n games created, and no game deleted; beyond the budget, or on a deletion, it refuses with playtest_limit. It reads a create body naming no source, {}, as its one scenario (what game new without an id sends: the playtester knows the briefing, not the scenario's id); any other server refuses {} with invalid_request.

## TECHNICAL INTERFACE
archgm serve --playtest <scenario-id> --max-games <n>; error playtest_limit.

## EXPECTATION
A game beyond n, or a deletion, is refused with playtest_limit; a server cannot be started with both --playtest and --author; POST /v1/games {} creates a game of the playtest's scenario, and any other server refuses it invalid_request.
