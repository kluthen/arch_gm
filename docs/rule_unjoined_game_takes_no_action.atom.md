---
id: rule_unjoined_game_takes_no_action
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
dependents: []
version: 0.1
human_name: A game nobody has joined takes no action
tags: [v0.1, live-play]
parents:
  - [[req_live_play]]
---

# A game nobody has joined takes no action

## INTENT
A returning player can look at a game without moving it, and nobody can change a game they have not joined.

## THE RULE / LOGIC
Reads on a game nobody has joined are answered, so a returning player sees where the game stands. Actions, alert actions and speed changes on it are refused with not_joined.

## TECHNICAL INTERFACE
Error not_joined.

## EXPECTATION
An act on a stopped game is refused with not_joined; a state read on it succeeds.
