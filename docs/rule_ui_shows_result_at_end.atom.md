---
id: rule_ui_shows_result_at_end
status: STABLE
priority: 2
parents:
  - [[req_browser_ui]]
type: RULE
version: 0.3
human_name: The UI shows the result when a game ends
tags: [v0.2, v0.3, ui, result]
dependents:
  - [[specification_game_screen_modes]]
layer: BUSINESS
---

# The UI shows the result when a game ends

## INTENT
A finished game tells the player, on screen, what happened in business terms.

## THE RULE / LOGIC
When the game ends, the game screen gives way to the result: won or lost and why, each objective's status, MRR and cash, and per segment its customers at the start and at the end, the customers won in total with the parts won from acquisition, from pushes and through offers, the customers lost by cause, the customers not won, and its MRR at the start and at the end. Per contract segment, each account with its outcome (renewed, lost with its cause, pending, in term) and the counts renewed, lost and pending. A segment never activated is not listed. Every figure and outcome is read from the result document; the UI derives none. The final game screen stays reachable, read-only. An ended game offers nothing that changes it.

## TECHNICAL INTERFACE
The result document (per segment and per contract account) and the stream's end message.

## EXPECTATION
At a game's end the UI shows its result, per segment and, for a contract segment, per account, as the result document gives them; the final game screen is reachable and offers no action, speed or alert operation.
