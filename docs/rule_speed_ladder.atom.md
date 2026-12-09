---
id: rule_speed_ladder
status: REVIEW
tags: [v0.1, live-play, speed]
parents:
  - [[req_live_play]]
layer: BUSINESS
version: 0.1
dependents: []
type: RULE
priority: 2
human_name: The speed ladder
---

# The speed ladder

## INTENT
The player chooses how fast game time passes, within honest, fixed steps.

## THE RULE / LOGIC
Speed is game seconds per real second: x1 (real time, the minimum), x10, x100, x1000, x10,000, and run until. Any other value, 0 included, is refused with invalid_speed. A speed change on a game that is not running is refused (not_joined, or game_ended). The target speed is the one set; the achieved speed is what the machine delivered, measured as ticks per real second over the last second.

## TECHNICAL INTERFACE
archgm game speed 1|10|100|1000|10000|max [--until <instant>|month-end]; PUT /v1/games/{id}/speed {speed, until?}; errors invalid_speed, not_joined, game_ended.

## EXPECTATION
A live game holds each ladder speed; a request for speed 0 or 50 is refused with invalid_speed.
