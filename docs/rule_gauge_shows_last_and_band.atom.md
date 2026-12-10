---
id: rule_gauge_shows_last_and_band
status: STABLE
layer: BUSINESS
human_name: A gauge shows the last value and the frame's band
parents:
  - [[req_ui_game_screen]]
dependents: []
type: RULE
version: 0.2
priority: 2
tags: [v0.2, ui, game-screen, sensors]
---

# A gauge shows the last value and the frame's band

## INTENT
A spike between two updates stays visible, even at the fastest speed.

## THE RULE / LOGIC
Each gauge shows the metric's last value and the minimum–maximum band of the frame it came in, so a spike that happened between two frames is still seen at x10,000.

## TECHNICAL INTERFACE
The stream's frames: per box and metric, min, max, mean and last over the span.

## EXPECTATION
A spike inside a frame's span appears in its gauge's band though the last value is low.
