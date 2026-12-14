---
id: rule_reach_per_call
status: STABLE
tags: [v0.5,call-tree,sites,network]
parents:
  - [[req_more_boxes]]
  - [[req_sites]]
dependents: []
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
human_name: Reach is decided per call
---

# Reach is decided per call

## INTENT
A box on a site cut off from the internet is still reachable by its neighbours on the same site; reach belongs to the call, not the box.

## THE RULE / LOGIC
A call from box P (or from a segment or third party, outside) to box B on site S reaches B when P is on S and S is internally up, or when P is elsewhere and S is online. A call that cannot reach its box fails; the box's other calls are served. On a map of one server and one database, every box has one kind of caller, so per call and per box agree.

## TECHNICAL INTERFACE
Internal to the flow.

## EXPECTATION
- With a site's internet line down, a call from a box on that site to another box on it is served and a call from a cloud box to it fails.
