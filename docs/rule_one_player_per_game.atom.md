---
id: rule_one_player_per_game
status: REVIEW
layer: BUSINESS
version: 0.1
human_name: One player per game; joining starts the clock at x1
tags: [v0.1, live-play]
parents:
  - [[req_live_play]]
dependents: []
type: RULE
priority: 2
---

# One player per game; joining starts the clock at x1

## INTENT
A game has one player, and always restarts gently.

## THE RULE / LOGIC
Joining takes a game as its one player and starts its clock: status running, at x1. A game always resumes at x1, whatever speed it had when it was left. Joining a game that already has a player is refused with already_joined.

## TECHNICAL INTERFACE
archgm game join; POST /v1/games/{id}/join; error already_joined.

## EXPECTATION
Joining starts the clock at x1; a second join while the game has a player is refused with already_joined.
