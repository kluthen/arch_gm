---
id: rule_alert_levels
status: DRAFT
layer: BUSINESS
version: 0.6
priority: 2
tags: [v0.6, monitoring]
type: RULE
human_name: An alert rule is a warning or critical
parents:
  - [[req_alert_rules]]
dependents:
  - [[specification_sim_speed_holds_read]]
---

# An alert rule is a warning or critical

## INTENT
An alert that can wait is not one that must wake the player.

## THE RULE / LOGIC
- A rule has one level. A warning alert notifies and leaves the speed alone. A critical alert notifies, drops the speed to x1 and holds it there until it is acknowledged, resolved or its rule deleted.
- A rule given no level is critical.
- A warning does not stop a run until, and does end a wait, which is how a command-line player is notified.
- A warning value and a critical value set on one graph are two rules, each listed, acknowledged and deleted on its own, and each counted in the limit.
- A rule's level is not edited: it is deleted and set again, as its condition is.
- A game holds at most 128 rules.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A warning firing leaves the chosen speed; a critical alert holds it at x1.
