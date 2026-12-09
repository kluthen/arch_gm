---
id: req_ui_game_screen
status: DRAFT
priority: 1
human_name: The game screen
tags: [v0.2, ui, game-screen]
type: REQUIREMENT
layer: BUSINESS
version: 0.2
parents:
  - [[req_browser_ui]]
dependents:
  - [[entity_ui_game_store]]
  - [[rule_dots_decorative_until_monitored]]
  - [[rule_gauge_shows_last_and_band]]
  - [[rule_held_speeds_shown_held]]
  - [[rule_map_laid_out_from_architecture]]
  - [[rule_no_data_never_looks_like_zero]]
  - [[rule_resize_price_shown_first]]
  - [[specification_game_screen_modes]]
  - [[ui_game_screen_regions]]
---

# The game screen

## INTENT
On one screen the player runs the service: sees its time, its architecture and its metrics, its costs, its customers and cash, its objectives and the game's notices, and acts on it.

## THE RULE / LOGIC
- The clock: game date and time in UTC with the day of the week, and each segment's local time from its UTC offset, since customers' active hours are local; the game's start and end dates.
- The speed control: the ladder x1, x10, x100, x1000, x10,000, and run until, bounded by the end of the month (the default) or an instant the player picks before the game's end. The target and the achieved speed are both shown, so a machine that cannot keep up is visible. When run until reaches its bound, the speed is back at x1 and the UI says why. There is no pause and no speed below x1.
- The map: the boxes and lines of the architecture. Each box shows its label, its kind, its size, and a gauge per metric its sensors grant.
- Selecting a box marks it on the map and in the cost panel at once and opens its details: its specs, its monthly price, its metric history and its actions. Lines are not selectable.
- The cost panel: the total monthly cost (the hosting of every box at its current size, plus the recurring expenses), the selected box's share of it, each recurring expense line, the hosting not yet billed this month, and the ledger. Every amount comes from the server's costs block; the selected box's share is its monthly hosting price set against the total monthly cost, both from that block.
- The customers and cash panel: customers in total and per segment, MRR, cash, and the overdraft (how far below zero the cash may go before bankruptcy), each with its history.
- History: a box's cpu and mem, and the business figures (customers, MRR, cash, unbilled hosting), as a time series over the last 14 game days at one-minute resolution, following the live game while it is open.
- The objectives, each with its status, always on screen.
- The notices, as they come, newest first, each with its time and its severity in words as well as colour; a notice of customers lost shows their reasons.
- An accepted action shows its progress on its box.
- The briefing stays reachable during the game.
- Leave is an explicit action: it stops the clock and returns to the games list.

## TECHNICAL INTERFACE
The player view's state, the stream, the history reads, the actions listing and actions, the speed operation, leave.

## EXPECTATION
Each element above is on the game screen, fed by the server, while a game is played; leaving returns to the games list with the game's clock stopped.
