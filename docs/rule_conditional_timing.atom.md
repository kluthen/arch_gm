---
id: rule_conditional_timing
status: REVIEW
version: 0.3
priority: 2
parents:
  - [[req_simplest_catalogue]]
dependents:
  - [[specification_conditional_event_state]]
layer: BUSINESS
human_name: Event timing: conditional
tags: [v0.3, events, timing]
type: RULE
---

# Event timing: conditional

## INTENT
Some events happen once a condition holds: the game master's trigger, which may read hidden state because nothing of it is shown.

## THE RULE / LOGIC
The timing conditional: {when: {observable, op, value, for}, delay} fires once, at the first minute's end at which the condition has held for for (1 minute to 30 days, default 1 minute), plus delay (0 to 30 days, default 0), through the queue. observable is any omniscient observable name (for example app.cpu, a segment's customers, cash, a segment's remembered satisfaction); op is <, <=, > or >=; value is a decimal, money for cash, mrr and unbilled. The condition is evaluated at each minute's end, after the customer model. It draws nothing, and the player sees nothing of it.

## TECHNICAL INTERFACE
Event timing key when {observable, op, value, for} with optional delay.

## EXPECTATION
- A conditional event on cash below an amount fires once, delay after the first minute's end at which the balance has stayed below it for for.
- It never fires twice, even if the condition holds again.
