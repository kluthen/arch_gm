---
id: rule_slow_subscriber_dropped
status: REVIEW
layer: BUSINESS
priority: 2
human_name: A slow subscriber never slows the game
tags: [v0.1, api, stream]
parents:
  - [[req_state_stream]]
dependents:
  - [[specification_state_stream]]
type: RULE
version: 0.1
---

# A slow subscriber never slows the game

## INTENT
Watching a game never changes how it runs.

## THE RULE / LOGIC
Each stream subscriber has a bounded buffer; one that falls behind is dropped and must reconnect. A subscriber never slows the game.

## TECHNICAL INTERFACE
Live stream connections.

## EXPECTATION
A subscriber that stops reading is disconnected while the game keeps its speed.
