---
id: rule_offer_drops_speed_to_x1
status: DRAFT
type: RULE
layer: BUSINESS
priority: 2
human_name: An offer drops the speed to x1, once
dependents:
  - [[specification_offer_speed_wait_and_strides]]
  - [[specification_ui_v03_formats]]
  - [[specification_v03_stream_additions]]
version: 0.3
tags: [v0.3, offers, live-play, speed]
parents:
  - [[req_live_play]]
  - [[req_offers]]
---

# An offer drops the speed to x1, once

## INTENT
An offer's deadline is game time, which passes in seconds at top speed: the player must meet it, so an arriving offer pulls them back to real time once, without holding them there.

## THE RULE / LOGIC
In a live game, an offer opening drops the speed to x1 at its opening tick: the batch of ticks stops at that tick. Nothing holds the speed there: the player may set another speed at once, and an open offer never refuses a speed. The speed message gives the reason offer. When an alert fires on the tick an offer opens, the reason is alert instead: the alert's drop subsumes the offer's, and the alert may hold the speed at x1. This is the offer's own rule, applied in the alert step; notices still never change the speed.

## TECHNICAL INTERFACE
The stream's speed message with reason offer.

## EXPECTATION
- At x10,000, the game is at x1 from the tick after an offer opens, and a speed request right after it is accepted.
- An alert firing on an offer's opening tick gives one drop, with reason alert, and holds the speed until the alert is acknowledged.
- The offer_received notice itself changes nothing: the drop is the offer's own rule.
