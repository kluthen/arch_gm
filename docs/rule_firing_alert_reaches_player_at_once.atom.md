---
id: rule_firing_alert_reaches_player_at_once
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.2, ui, alerting]
version: 0.2
human_name: A firing alert reaches the player at once
parents:
  - [[req_ui_alert_rules]]
dependents: []
---

# A firing alert reaches the player at once

## INTENT
An alert the player set must reach them wherever they are looking, and whatever they can perceive.

## THE RULE / LOGIC
A firing alert reaches the player at once, anywhere on the game screen, without relying on colour: it names the rule, the observed value, when it fired, and that it holds the speed at x1. Acknowledging it is one action from there. A rule on a box metric also marks that box on the map until its alert resolves. While the browser tab is in the background, its title starts with the number of firing, unacknowledged alerts.

## TECHNICAL INTERFACE
The stream's alert messages; the acknowledge operation; the page title.

## EXPECTATION
An alert that fires is shown on every part of the game screen, in words, and can be acknowledged in one action; a background tab's title counts the firing, unacknowledged alerts.
