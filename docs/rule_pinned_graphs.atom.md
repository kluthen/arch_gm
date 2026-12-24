---
id: rule_pinned_graphs
status: DRAFT
dependents: []
version: 0.6
human_name: Pinned graphs
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.6, monitoring]
parents:
  - [[req_observability_window]]
---

# Pinned graphs

## INTENT
Each player keeps in sight the figures they care about.

## THE RULE / LOGIC
- Each box has up to three pinned graphs, shown in the side column, and a default selection holds for every box without its own. A box on the map shows its pinned figures; the default is CPU, memory and disk usage, so the map looks the same until the player changes it.
- Changing the default leaves boxes with their own pins alone; a separate Apply to all boxes replaces them.
- Pins are the player's display, not part of the game or its save.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Changing the default leaves a box with its own pins unchanged.
