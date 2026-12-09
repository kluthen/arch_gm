---
id: rule_failures_on_one_tick_ordered
status: STABLE
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, winning-losing]
dependents: []
type: RULE
human_name: Several failures on one tick are ordered
parents:
  - [[req_winning_and_losing]]
---

# Several failures on one tick are ordered

## INTENT
A loss always has one stated reason, without hiding the other failures of the same moment.

## THE RULE / LOGIC
When several failures fall on one tick, bankruptcy comes first, then the failed objectives in scenario file order. The result's reason names the first; the result lists them all.

## TECHNICAL INTERFACE
The result's reason and its list of the final tick's failures.

## EXPECTATION
A billing that both bankrupts the company and fails a keep_cash_above objective gives reason bankrupt and lists both.
