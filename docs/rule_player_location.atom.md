---
id: rule_player_location
status: DRAFT
type: RULE
layer: BUSINESS
human_name: Where the player is
tags: [v0.4, repairs, sites]
version: 0.4
priority: 2
parents:
  - [[req_hardware_repairs]]
dependents:
  - [[rule_go_on_site_action]]
  - [[rule_pending_swap_shown]]
  - [[rule_wait_returns_on_arrival]]
  - [[specification_player_location_state]]
---

# Where the player is

## INTENT
You are the remote hands: a server in the office is repaired by whoever goes there.

## THE RULE / LOGIC
The player is on one site, travelling to one, or elsewhere. At the start the player is at hardware.player_at (a site id, or elsewhere, the default). Travelling is the player's own action in progress; it ends on arrival, and the player is then on that site. The player's time costs nothing.
The player stays on a site until they go to another; no action returns them elsewhere.
The game's state names where the player started (the site, or none for elsewhere), all game long.

## TECHNICAL INTERFACE
Scenario hardware.player_at; the player view's player {site or null, travelling to, arriving, started_at (a site id or null)}.

## EXPECTATION
A player who goes on a site with a 40-minute travel time is travelling for 40 minutes, then on that site.
