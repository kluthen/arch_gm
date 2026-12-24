---
id: req_observability_window
status: DRAFT
layer: BUSINESS
tags: [v0.6, monitoring]
human_name: The observability window
parents:
  - [[req_browser_ui]]
  - [[req_monitoring]]
type: REQUIREMENT
version: 0.6
priority: 2
dependents:
  - [[rule_pinned_graphs]]
---

# The observability window

## INTENT
Graphs read against each other, with the alerts, backups and monitoring beside them.

## THE RULE / LOGIC
- A third view beside the map's Boxes and Lanes, in the map's place, holds the graphs, the alerts, the backups and the monitoring. The alerts move there from the side column; an alert that fires still shows, and is acknowledged, from everywhere.
- Alerts are set on a graph or in the alerts section. Each graph says the question it answers, and stays readable at the end of the game.
- The monitoring section shows what is for sale and what each source shows, watches and costs before paying, and what is installed, on which box, watching which, ready when and costing what, with installing and stopping.
- It is usable by keyboard.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Everything done in the window can also be done by command.
