---
id: rule_told_data_loss_drops_speed
status: DRAFT
dependents: []
layer: BUSINESS
priority: 2
human_name: A told data loss drops the speed once
type: RULE
version: 0.6
tags: [v0.6, monitoring]
parents:
  - [[req_data_durability]]
---

# A told data loss drops the speed once

## INTENT
A loss of data the player is told about must not pass unseen at top speed.

## THE RULE / LOGIC
- When the notice that data was lost is given, the speed drops to x1 on that tick, once, and a wait or a run until ends, with the data loss as its reason. It holds nothing: the player may speed up at once. Several losses on one tick make one drop. A silent loss changes nothing and stays silent.
- When several fall on one tick, the one reason given for the speed and for the wait alike is the first of: critical alert, data loss, offer; the offer keeps its notice and its badge. A warning alert never gives the speed's reason; for the wait it ranks after the data loss and before the offer, and the answer lists the alert either way.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A told loss leaves the speed at x1 and accepts another speed at once.
