---
id: rule_alerts_listing_fields
status: STABLE
layer: BUSINESS
priority: 2
human_name: What the alerts listing gives
dependents:
  - [[api_http_server]]
type: RULE
version: 0.2
tags: [v0.2, api, alerting]
parents:
  - [[req_alert_rules]]
---

# What the alerts listing gives

## INTENT
A client can show every alert rule, its alert, and how many rules the game allows, from one read.

## THE RULE / LOGIC
The alerts listing gives, per rule: its id; its condition, and the condition's parts (the observable, the operator and the value); its alert's state and whether it is acknowledged; the observed value and since when. It also gives the game's limit on alert rules (32).

## TECHNICAL INTERFACE
GET /v1/games/{id}/alerts: per rule {rule, condition, observable, op, value, state, acknowledged, observed, since}; limit.

## EXPECTATION
Each listed rule carries these fields, and the listing's limit is 32.
