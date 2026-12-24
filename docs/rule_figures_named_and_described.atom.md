---
id: rule_figures_named_and_described
status: DRAFT
type: RULE
human_name: Figures are named by what they watch and described by the server
layer: BUSINESS
version: 0.6
priority: 2
tags: [v0.6, monitoring]
parents:
  - [[req_monitoring]]
dependents: []
---

# Figures are named by what they watch and described by the server

## INTENT
A client never has to guess what a figure is from the shape of its name.

## THE RULE / LOGIC
- Existing names stay. A new figure's name starts with the kind of thing it watches, then that thing's id.
- The server describes each figure: what it watches, its label, the question it answers, its unit, group and order, whether it can stop and whether it can be averaged.
- A figure for something that appears during a game joins the end of the list; one that goes away is hidden, never erased.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A client renders a new figure from the server's description alone.
