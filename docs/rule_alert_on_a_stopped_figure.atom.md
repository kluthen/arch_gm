---
id: rule_alert_on_a_stopped_figure
status: DRAFT
version: 0.6
tags: [v0.6, monitoring]
parents:
  - [[req_alert_rules]]
type: RULE
priority: 2
human_name: A figure that stops never resolves its alert
dependents: []
layer: BUSINESS
---

# A figure that stops never resolves its alert

## INTENT
Silence is not a problem solved.

## THE RULE / LOGIC
- A figure stopping never resolves an alert. A rule not firing says that its figure stopped, with the last observed value; a firing one stays firing, and a critical one goes on holding the speed until acknowledged. The next reading decides again.
- Going blind is silent unless a no-data rule watches for it. That rule fires on a figure that stopped, not on one with no reading yet, with no requests or no longer monitored; on the free figures it works as for any no data.
- No requests makes a threshold false, so such an alert does resolve.
- A new rule can be set only on a figure that is watched, one still in its setup included; otherwise it is refused not_monitored. A rule whose figure is no longer monitored keeps its state, says so and is not judged; a critical one that was firing holds the speed until acknowledged or deleted.
- The alert log records a figure stopping and being read again, for each rule concerned.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A firing alert whose figure stops is still firing.
- A rule set on an unwatched sold figure is refused not_monitored.
