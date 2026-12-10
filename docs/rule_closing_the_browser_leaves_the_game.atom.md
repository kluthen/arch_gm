---
id: rule_closing_the_browser_leaves_the_game
status: STABLE
type: RULE
layer: BUSINESS
version: 0.2
tags: [v0.2, ui, live-play, lease]
parents:
  - [[req_browser_ui]]
priority: 2
human_name: Closing the browser leaves the game
dependents:
  - [[module_ui_stream_reader]]
  - [[specification_join_lease]]
---

# Closing the browser leaves the game

## INTENT
A game played in the browser does not run on forever, unwatched, once its player has gone.

## THE RULE / LOGIC
The UI joins a game with a lease and keeps the lease alive through its stream. The server leaves the game 30 seconds of real time after the last stream holding the lease closed, exactly as a leave would. A reload, or a network drop shorter than that, reconnects in time and keeps the game. During those 30 seconds the game runs on at its speed (a tab closed at x10,000 lets about three and a half game days pass): the speed is not dropped when a stream closes, since that would change the speed without the player asking, and the drop to x1 on any firing alert still applies.

## TECHNICAL INTERFACE
The join lease; the stream holding it.

## EXPECTATION
Closing the tab of a game played in the UI leaves the game once 30 seconds have passed; reloading the tab keeps it joined.
