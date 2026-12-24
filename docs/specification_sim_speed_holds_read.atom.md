---
id: specification_sim_speed_holds_read
status: DRAFT
human_name: The engine says which alerts hold the speed
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.6, monitoring]
parents:
  - [[rule_alert_levels]]
  - [[rule_firing_alert_drops_speed_to_x1]]
  - [[rule_held_speeds_shown_held]]
version: 0.6
priority: 2
---

# The engine says which alerts hold the speed

## INTENT
What an alert does is decided by the engine; the live server only paces.

## THE RULE / LOGIC
- The engine reports the rules that hold the speed: those whose alert is critical, firing and not acknowledged. While rules have no level, every one is critical.
- The live server judges no alert's state: it takes that list and keeps only the acknowledgements and deletions accepted during the tick, which release their rule before the tick applies them.
- The held speed, the wait and the acknowledgement behave as they do when the live server judges the states itself.
- The alert rules are a type of their own within the monitoring package.

## TECHNICAL INTERFACE
monitoring.View.SpeedHolds() (internal/sim/monitoring/view.go, over the rules in rules.go), reached by internal/live through Session.SpeedHolds(); sim.Game declares no method for it.

## EXPECTATION
- Every firing, unacknowledged alert's rule is listed, in the order the rules were set, one whose figure is not monitored included: the read uses the rules' states alone.
