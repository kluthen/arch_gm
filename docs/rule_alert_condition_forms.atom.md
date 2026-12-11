---
id: rule_alert_condition_forms
status: STABLE
human_name: Alert condition forms
tags: [v0.1, alerting]
parents:
  - [[req_alert_rules]]
type: RULE
layer: BUSINESS
dependents:
  - [[specification_alert_conditions]]
version: 0.3
priority: 2
---

# Alert condition forms

## INTENT
A player can express what would wake a person running the service, and nothing that would reveal hidden state.

## THE RULE / LOGIC
A condition takes one of six forms: a threshold on a metric (<box>.cpu or <box>.mem, then <, <=, > or >=, then an integer percent: app.cpu>80, db.mem>=90); no data (<box>.cpu=nodata or <box>.mem=nodata); customers (customers or <segment>.customers, an operator, an integer: customers<9); signals (<segment>.tickets or social, an operator, an integer: social>=5); money (cash, mrr, <segment>.mrr or unbilled, an operator, an amount: cash<100.00); hardware (<part>.status, <box>.array or <site>.power, an operator, an integer code as rule_hardware_health_sensor gives it) and its no data (<part>.status=nodata, <box>.array=nodata or <site>.power=nodata). A condition may name only an observable in the player's view. A threshold compared with no data is false: a box that crashed resolves its cpu>80 alert and fires its cpu=nodata one. A no-data condition is false until the game's first minute has ended: a sensor first reports at that minute's end, so a rule on no data set at the start is first judged on that first sample and fires then only if the box was down throughout that minute; the view still shows those metrics as no data meanwhile.

## TECHNICAL INTERFACE
Errors invalid_condition and unknown_observable (not in the player's view).

## EXPECTATION
A condition on a hidden observable is refused with unknown_observable; when a box crashes, its threshold alerts resolve and its nodata alerts fire; a nodata rule set at the start stays resolved through the first minute, and fires at its end only for a box down throughout it; a rule on a segment's MRR or on its tickets fires as one on mrr or customers does.
