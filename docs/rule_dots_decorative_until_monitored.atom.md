---
id: rule_dots_decorative_until_monitored
status: STABLE
type: RULE
version: 0.2
priority: 2
human_name: Line dots are decorative while nothing monitors the line
tags: [v0.2, ui, game-screen, motion]
dependents:
  - [[rule_lanes_exist_without_monitoring]]
  - [[specification_ui_map_layout_inputs]]
  - [[specification_v05_view_documents]]
layer: BUSINESS
parents:
  - [[req_ui_game_screen]]
---

# Line dots are decorative while nothing monitors the line

## INTENT
Motion on the map never pretends to be a measure the player has not bought.

## THE RULE / LOGIC
While no sensor grants a line's request rate and latency, the dots on that line are decorative: they move at a fixed tempo, never follow the game speed, stop when the system asks for reduced motion, and the line is marked as not monitored. When a sensor grants a line's rate and latency, its dots carry them.

## TECHNICAL INTERFACE
The map's lines; the system's reduced-motion setting.

## EXPECTATION
With no sensor granting line rates, every line is marked as not monitored and its dots move at the same tempo at every game speed, and not at all under reduced motion.
