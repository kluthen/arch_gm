---
id: rule_new_game_waits_for_its_player
status: REVIEW
type: RULE
priority: 2
human_name: A new game waits for its player
dependents:
  - [[specification_server_data_directory]]
layer: BUSINESS
version: 0.1
tags: [v0.1, live-play]
parents:
  - [[req_live_play]]
---

# A new game waits for its player

## INTENT
A game's clock never starts before someone is there to play it.

## THE RULE / LOGIC
A game is created from a scenario named by its id, read from the server's scenarios directory. The new game gets the id <scenario-id>-<n> (n counting from 1 in the server's data directory) and status stopped: it waits for its player to join.

## TECHNICAL INTERFACE
archgm game new [<scenario-id>]; POST /v1/games {scenario: "<id>"} returns {id}.

## EXPECTATION
A newly created game is stopped at tick 0 until joined.
