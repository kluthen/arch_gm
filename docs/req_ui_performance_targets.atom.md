---
id: req_ui_performance_targets
status: STABLE
priority: 2
human_name: The UI keeps up with the game
tags: [v0.2, ui, performance]
version: 0.2
parents:
  - [[req_browser_ui]]
dependents: []
type: REQUIREMENT
layer: BUSINESS
---

# The UI keeps up with the game

## INTENT
The UI never becomes the reason a player misses something, even at the fastest speed.

## THE RULE / LOGIC
On the reference machine:
- the game screen follows a live stream at x10,000 (about ten frames a second) without falling behind and without being dropped by the server as a slow subscriber;
- a 14-day history at one-minute resolution (20,160 points) draws in under a second;
- the UI's first load, from the local server, takes under two seconds.

## TECHNICAL INTERFACE
The game screen, the history view, the first page load.

## EXPECTATION
On the reference machine each target is met at x10,000.
