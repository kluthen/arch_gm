---
id: rule_journey_figures
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.6
priority: 2
tags: [v0.6, monitoring]
human_name: A journey's sold figures
dependents: []
parents:
  - [[req_monitoring]]
---

# A journey's sold figures

## INTENT
A journey is measured whole, as its customers get it.

## THE RULE / LOGIC
- journey.<segment>.<journey>.requests, .errors and .latency are those of the whole journey, every box included; a request that times out counts as an error.
- A journey is watched when its entry box, the first box it calls, is watched: the software there is what sees the whole answer.
- There is no total over all journeys and no figure per lane; a lane shows only that it exists, marked not monitored. Which journey requires which and a journey's weight are never shown.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Watching a journey's entry box gives the journey's three figures; watching only a box further down its call tree does not.
