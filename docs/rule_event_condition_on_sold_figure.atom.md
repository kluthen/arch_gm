---
id: rule_event_condition_on_sold_figure
status: DRAFT
tags: [v0.6, monitoring]
parents:
  - [[req_monitoring]]
layer: BUSINESS
priority: 2
human_name: A scenario event may depend on a sold figure
dependents: []
type: RULE
version: 0.6
---

# A scenario event may depend on a sold figure

## INTENT
Buying monitoring must not change the story.

## THE RULE / LOGIC
A scenario event's condition may name a sold figure. It fires on the same tick whether or not the player bought monitoring.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Two games differing only in what monitoring was bought fire such an event on the same tick, apart from the effect of the monitoring's own load and price.
