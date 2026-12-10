---
id: rule_games_listing_fields
status: STABLE
human_name: What the games listing gives per game
parents:
  - [[req_http_api]]
dependents:
  - [[api_http_server]]
type: RULE
priority: 2
tags: [v0.2, api, http]
layer: BUSINESS
version: 0.2
---

# What the games listing gives per game

## INTENT
A client can show the server's games, and what can be done with each, from one read.

## THE RULE / LOGIC
The games listing gives, per game: its id; its scenario's id and title; its status; the real time it was created, for ordering; the game time it has reached; whether a lease holds it; and once it has ended, its outcome (won or lost, with the reason). Fields the listing already gave keep their meaning.

## TECHNICAL INTERFACE
GET /v1/games.

## EXPECTATION
Each listed game carries these fields, the outcome only once ended; a client written against the earlier listing still reads it unchanged; the creation time orders the games as they were created.
