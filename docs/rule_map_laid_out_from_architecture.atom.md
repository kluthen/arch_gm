---
id: rule_map_laid_out_from_architecture
status: STABLE
tags: [v0.2, ui, game-screen, map]
parents:
  - [[req_ui_game_screen]]
layer: BUSINESS
version: 0.5
human_name: The UI lays out the map from the architecture
dependents:
  - [[specification_ui_map_layout_inputs]]
type: RULE
priority: 2
---

# The UI lays out the map from the architecture

## INTENT
The same game always draws the same map, without scenarios having to say where boxes go.

## THE RULE / LOGIC
The UI lays out the map itself, left to right along the customers' journey: the segments first, then the boxes, each box's column its call depth (forward calls only), and the third parties as first-column nodes beside the segments; a line whose calls only run back is drawn as an arc marked as calling back. The same rule serves call trees, several entry boxes and cycles. The layout depends only on the architecture and, in a game with sites, on which site each box is on: each site, and the cloud, is a frame around its boxes' columns, which keep the journey's order; a site with no box is a frame of its own. Scenarios carry no map positions.

## TECHNICAL INTERFACE
The player view's segments, boxes and lines.

## EXPECTATION
The same architecture on the same sites always gives the same layout.
