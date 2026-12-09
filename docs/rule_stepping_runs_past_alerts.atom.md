---
id: rule_stepping_runs_past_alerts
status: REVIEW
human_name: Stepping runs past a firing alert
tags: [v0.1, api, author, alerting]
parents:
  - [[req_author_path]]
version: 0.1
dependents:
  - [[api_author_commands]]
  - [[specification_author_stop_conditions]]
type: RULE
layer: BUSINESS
priority: 2
---

# Stepping runs past a firing alert

## INTENT
An author controls exactly how far a game moves; alerts do not interrupt stepping unless asked.

## THE RULE / LOGIC
On the author path an alert fires as it would live (it enters the alert log and its state is game state), but nothing drops a speed: advance runs its whole duration whatever fires, and run stops on an alert only when alert is one of its conditions.

## TECHNICAL INTERFACE
archgm author advance; archgm author run --until alert.

## EXPECTATION
advance over a firing alert runs its full duration; run --until alert stops after the firing tick.
