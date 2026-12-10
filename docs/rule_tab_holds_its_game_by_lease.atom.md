---
id: rule_tab_holds_its_game_by_lease
status: STABLE
priority: 2
human_name: A tab knows it is the player by its lease
tags: [v0.2, ui, live-play, lease]
type: RULE
layer: BUSINESS
parents:
  - [[req_browser_ui]]
dependents:
  - [[module_ui_stream_reader]]
  - [[specification_game_screen_modes]]
version: 0.2
---

# A tab knows it is the player by its lease

## INTENT
The tab that plays a game keeps playing it, and no other tab can mistake itself for the player.

## THE RULE / LOGIC
A browser tab is the player of a game when it holds that game's current lease; it keeps the lease for the tab's session, so a reload keeps playing rather than watching. A tab that holds no lease on a game another client is playing watches it.

## TECHNICAL INTERFACE
The lease id returned by the join; the stream opened with it.

## EXPECTATION
After a reload, the tab that joined a game still offers its controls; a second tab on the same game watches.
