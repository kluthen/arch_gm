---
id: rule_alerts_and_notices_never_look_alike
status: STABLE
type: RULE
layer: BUSINESS
version: 0.2
priority: 2
human_name: Alerts and notices never look alike
tags: [v0.2, ui, alerting, notices]
parents:
  - [[req_ui_alert_rules]]
dependents: []
---

# Alerts and notices never look alike

## INTENT
The player tells at a glance their own alerts from the game's messages, so only they decide what wakes them.

## THE RULE / LOGIC
On screen, an alert and a notice never look alike: an alert is the player's own rule and holds the speed; a notice is the game's message, holds nothing, never interrupts play and never changes the speed.

## TECHNICAL INTERFACE
The notices and alerts as shown on the game screen.

## EXPECTATION
No notice is shown in an alert's form, and no notice interrupts play.
