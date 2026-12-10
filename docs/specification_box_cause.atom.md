---
id: specification_box_cause
status: REVIEW
human_name: A box's cause
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
version: 0.4
tags: [v0.4, architecture, hardware, box-states, omniscient-view]
dependents: []
parents:
  - [[rule_omniscient_box_cause]]
  - [[rule_site_box_states]]
---

# A box's cause

## INTENT
Why a box is down or does not serve is read from the state the game already holds, so the box section and its state code stay as they are.

## THE RULE / LOGIC
- A box's cause is a function of the state at the tick, never encoded: one of crash, part, power, unreachable, array_lost, or none.
- A box with no site: crash when it is down, none otherwise.
- A site box that is down: array_lost when its array is lost (through the reinstall too); else part when every one of its power supplies has failed; else power when its site's power is off; else crash.
- A site box that is up and does not serve (a caller cannot reach it, specification_site_reachability): unreachable. Up and serving, restarting or resizing: none.

## TECHNICAL INTERFACE
internal/sim/boxes.go: Game.BoxCause(box) string, empty for none, read by the omniscient view.

## EXPECTATION
- An up server behind its site's only, failed switch has cause unreachable.
- A site box whose only power supply failed has cause part; with its site's power off as well, still part.
- A box with no site, crashed, has cause crash; once up again, none.
