---
id: rule_alert_on_an_average
status: DRAFT
type: RULE
version: 0.6
priority: 2
tags: [v0.6, monitoring]
layer: BUSINESS
human_name: An alert on an average over a period
parents:
  - [[req_alert_rules]]
dependents: []
---

# An alert on an average over a period

## INTENT
One bad minute is not a bad quarter of an hour.

## THE RULE / LOGIC
- avg(<figure>,<period>), with a period of 5, 15 or 60 minutes, then a comparison. It applies to figures read as a quantity on a box or a journey, not to money, customers, signals, statuses, backups or the outside check's answer.
- It is the plain average of the minutes' readings, each minute counting the same.
- It is first judged once its period has passed since the rule was set.
- Minutes with no reading or no requests are left out; with none left, a threshold is false.
- A rule on an average follows its figure: when the last minute did not arrive, it is stopped, whatever older minutes say.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A rule on avg over 5 minutes cannot fire in the first 5 minutes after it is set.
