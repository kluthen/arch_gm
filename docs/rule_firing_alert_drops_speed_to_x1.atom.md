---
id: rule_firing_alert_drops_speed_to_x1
status: STABLE
priority: 2
human_name: A firing alert drops the speed to x1
tags: [v0.1, alerting, speed]
parents:
  - [[req_alert_rules]]
type: RULE
version: 0.1
dependents:
  - [[module_live_driver]]
  - [[specification_sim_speed_holds_read]]
layer: BUSINESS
---

# A firing alert drops the speed to x1

## INTENT
An alert pulls the player back to real time, and keeps them there until they have seen it.

## THE RULE / LOGIC
In a live game, a firing alert drops the speed to x1 at the firing tick: the batch of ticks stops after that tick. While any alert is firing and unacknowledged, the speed stays at x1, and any other speed is refused with speed_held, listing the alerts that hold it. Acknowledging the alert or deleting its rule releases the speed; it does not restore the previous speed, which the player sets again.

## TECHNICAL INTERFACE
Error speed_held; the stream's speed message with the drop's reason; the wait reason alert.

## EXPECTATION
At x10,000 the game is at x1 from the tick after an alert fires; a speed request is refused with speed_held until the alert is acknowledged or its rule deleted.
