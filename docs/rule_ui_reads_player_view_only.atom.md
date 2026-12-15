---
id: rule_ui_reads_player_view_only
status: STABLE
type: RULE
tags: [v0.2, ui, visibility]
dependents:
  - [[entity_ui_game_store]]
  - [[module_ui_api_client]]
  - [[specification_ui_v05_durability_slices]]
  - [[specification_ui_v05_store_slices]]
layer: BUSINESS
version: 0.2
priority: 2
human_name: The UI shows only the player view
parents:
  - [[req_browser_ui]]
---

# The UI shows only the player view

## INTENT
The browser shows a player exactly what the game lets a player see, no more.

## THE RULE / LOGIC
Everything the UI shows comes from the player view: nothing hidden appears. A box's state is not shown unless the player's own action is in progress on it ("restarting, up at 10:42:30"), so a crashed box shows only "no data", as it does through the API; satisfaction is not shown. Of a scenario, the UI shows only its title, start and end dates, briefing (which names the company) and objectives; its currency serves only to format amounts. The UI never asks for the omniscient view, even when an author uses it: an author reads the omniscient view through the command line.

## TECHNICAL INTERFACE
The player-view reads and the player stream of the HTTP API.

## EXPECTATION
No screen of the UI shows a quantity the player view hides, and the UI never requests the omniscient view.
