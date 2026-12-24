---
id: rule_bought_monitoring_watches_connected_boxes
status: DRAFT
priority: 2
tags: [v0.6, monitoring]
human_name: Bought monitoring watches its host and what is connected to it
parents:
  - [[req_monitoring]]
type: RULE
layer: BUSINESS
version: 0.6
dependents: []
---

# Bought monitoring watches its host and what is connected to it

## INTENT
Software on a box reaches what the network joins to it.

## THE RULE / LOGIC
- Bought monitoring watches its host and every box joined to it by any path along the map's lines between the company's boxes, whichever way calls go and whether or not a call uses the line. Customers and third parties are not a way through. A box with no line watches only itself; a spare box kept for monitoring works if the scenario gives it a line.
- A watched box is read only while the network lets the installation reach it.
- Backup storage has no line, so software on another box does not watch it.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A box joined to the host only through a chain of lines is watched; two boxes that only share their customers are not connected.
