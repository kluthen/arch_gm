---
id: rule_watching_is_read_only
status: STABLE
layer: BUSINESS
version: 0.2
human_name: Watching a game is read-only
tags: [v0.2, ui, watching, access]
parents:
  - [[req_browser_ui]]
dependents:
  - [[module_ui_stream_reader]]
  - [[specification_game_screen_modes]]
type: RULE
priority: 2
---

# Watching a game is read-only

## INTENT
A class, or another tab, can follow a game played elsewhere without being able to disturb it.

## THE RULE / LOGIC
A game another client is playing (the command line, an agent, another tab) opens read-only: the same game screen, with every control that changes the game absent (speed, actions, alert actions, leave, delete) and a banner saying the game is played elsewhere. Every read is there, from the player view only. There is no taking over a game another client holds; when the game's player leaves, the UI offers to join it. This is the UI's own behaviour: the server, which does not know which client joined, enforces nothing more than one player per game.

## TECHNICAL INTERFACE
The player view and the player stream; the games listing's lease flag.

## EXPECTATION
A game joined from the command line opens in the UI read-only, with no control that changes it; once it is left, the UI offers to join it.
