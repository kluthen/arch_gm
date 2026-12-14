---
id: rule_failure_follows_call_tree
status: STABLE
parents:
  - [[req_more_boxes]]
  - [[rule_down_box_fails_every_request]]
dependents:
  - [[specification_flow_call_tree]]
version: 0.5
tags: [v0.5,call-tree,failure]
type: RULE
layer: BUSINESS
priority: 2
human_name: A failure follows the call tree
---

# A failure follows the call tree

## INTENT
The central lesson of a map of many boxes: what is down fails what depends on it, and nothing else.

## THE RULE / LOGIC
A box that is down, or that a call cannot reach, fails the journeys whose call tree reaches it, and only those; the journeys that do not reach it are served. A box whose callers are all failed looks idle and healthy. With the gateway at the entry down, every journey fails while every box behind it stays up. Journeys failing show to the player only through the business signals (customers, tickets, social), as before.

## TECHNICAL INTERFACE
Flow model; business signals.

## EXPECTATION
- With the gateway down, every journey fails and the boxes behind it show no load and no fault.
- With only an auth database down, journeys whose trees reach it fail and others are served.
