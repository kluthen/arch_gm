---
id: rule_ui_shows_connection_loss
status: STABLE
version: 0.2
priority: 2
tags: [v0.2, ui, stream]
dependents:
  - [[module_ui_stream_reader]]
  - [[specification_game_screen_modes]]
type: RULE
layer: BUSINESS
human_name: The UI shows a lost connection and recovers
parents:
  - [[req_browser_ui]]
---

# The UI shows a lost connection and recovers

## INTENT
The player always knows whether what they see is live.

## THE RULE / LOGIC
If the stream drops, the UI says so at once and reconnects. After a server restart, which leaves every game, the UI shows the game as left and offers to join it again. A server that cannot be reached is shown as such, and the UI retries with a growing delay, up to every 10 seconds.

## TECHNICAL INTERFACE
The stream and the server's reachability.

## EXPECTATION
Cutting the stream shows the loss at once and the UI reconnects by itself; an unreachable server is shown and retried at most every 10 seconds once the delay has grown.
