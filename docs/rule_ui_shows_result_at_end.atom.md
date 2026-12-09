---
id: rule_ui_shows_result_at_end
status: DRAFT
priority: 2
parents:
  - [[req_browser_ui]]
type: RULE
version: 0.2
human_name: The UI shows the result when a game ends
tags: [v0.2, ui, result]
dependents:
  - [[specification_game_screen_modes]]
layer: BUSINESS
---

# The UI shows the result when a game ends

## INTENT
A finished game tells the player, on screen, what happened in business terms.

## THE RULE / LOGIC
When the game ends, the game screen gives way to the result: won or lost and why, each objective's status, the customers at the end, the customers lost by cause, the customers not won, MRR and cash. The final game screen stays reachable, read-only. An ended game offers nothing that changes it.

## TECHNICAL INTERFACE
The result and the stream's end message.

## EXPECTATION
At a game's end the UI shows its result, and the final game screen is reachable and offers no action, speed or alert operation.
