---
id: rule_no_sound_no_desktop_notification
status: STABLE
type: RULE
version: 0.2
dependents: []
layer: BUSINESS
priority: 2
human_name: A firing alert is shown
tags: [v0.2, ui, alerting]
parents:
  - [[req_ui_alert_rules]]
---

# A firing alert is shown

## INTENT
A classroom of laptops stays quiet, and the player is never asked for a permission they would have to understand first.

## THE RULE / LOGIC
The UI makes no sound and sends no desktop notification, for an alert or for anything else. The drop to x1 on a firing alert already guarantees that nothing runs fast past it.

## TECHNICAL INTERFACE
None: the absence of sound and of a notification permission request.

## EXPECTATION
The UI plays no audio and never asks the browser for notification permission.
