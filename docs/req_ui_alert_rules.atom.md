---
id: req_ui_alert_rules
status: STABLE
human_name: Alert rules in the UI
parents:
  - [[req_browser_ui]]
tags: [v0.2, ui, alerting]
dependents:
  - [[rule_alerts_and_notices_never_look_alike]]
  - [[rule_firing_alert_reaches_player_at_once]]
  - [[rule_no_sound_no_desktop_notification]]
type: REQUIREMENT
layer: BUSINESS
version: 0.2
priority: 1
---

# Alert rules in the UI

## INTENT
The player sets and handles their own alert rules in the browser, on what they can see, so they can play fast and still be woken in time.

## THE RULE / LOGIC
- Setting a rule: the player picks an observable among those the game's stream says the player view has, limited to those of the boxes, segments, parts and sites the game's state holds (a segment not yet active offers none), then an operator and a value, or "no data" for a box metric or a hardware observable. The UI proposes a rule id built from the condition (app-cpu-above-80), which the player may change. The UI writes the condition in the API's condition syntax; the server checks it, and a refusal shows its reason.
- A game holds at most 32 rules; when the limit is reached, the UI says so.
- The rules: each rule with its condition, its alert's state (resolved, firing, firing and acknowledged), the observed value and since when. Delete is offered on every rule; acknowledge on a firing, unacknowledged one.
- The alert log (every firing, resolution, acknowledgement and deleted rule) is reachable from the rules.

## TECHNICAL INTERFACE
The alerts routes (set, delete, acknowledge, list), the alert log, the stream's hello message and alert messages.

## EXPECTATION
A player can set, acknowledge and delete an alert rule from the UI; a rule the server refuses shows the refusal's reason; the 33rd rule is not offered as if it could be set.
