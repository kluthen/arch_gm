---
id: rule_leave_is_the_only_stop
status: REVIEW
type: RULE
priority: 2
human_name: No pause: leaving is the only stop
tags: [v0.1, live-play, speed]
parents:
  - [[req_live_play]]
dependents: []
layer: BUSINESS
version: 0.1
---

# No pause: leaving is the only stop

## INTENT
The player cannot step outside the game's time: the drop to x1 on an alert is pressure enough, and a pause would let a player, or an agent's thinking time, escape it.

## THE RULE / LOGIC
There is no pause and no speed 0. Leaving is the only way to stop the clock: the status returns to stopped, the speed is forgotten, and the server writes the save. The game resumes exactly where it was left at the next join.

## TECHNICAL INTERFACE
archgm game leave; POST /v1/games/{id}/leave.

## EXPECTATION
After a leave the game's tick does not move; after the next join it continues from the same tick at x1.
