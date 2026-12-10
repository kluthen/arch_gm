---
id: rule_push_announcement
status: DRAFT
type: RULE
version: 0.3
priority: 2
tags: [v0.3, pushes, notices]
layer: BUSINESS
human_name: How a push is announced
parents:
  - [[req_marketing_pushes]]
dependents:
  - [[specification_marketing_push_state]]
---

# How a push is announced

## INTENT
The game master chooses whether the player hears of a push ahead, at its start, or only through load and sign-ups.

## THE RULE / LOGIC
With announce ahead, the notice marketing_push_announced (info) is given ahead before the start; with at_start, the notice marketing_push_started (info) at the start; with none, no notice: the push still comes, and the player meets it through load and sign-ups. A push started by an offer is announced at its start.

## TECHNICAL INTERFACE
Notices marketing_push_announced {segment, starts} and marketing_push_started {segment, ends}.

## EXPECTATION
A push with announce none gives no notice but still loads the boxes and brings sign-ups.
