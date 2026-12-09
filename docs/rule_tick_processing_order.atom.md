---
id: rule_tick_processing_order
status: STABLE
type: RULE
layer: BUSINESS
human_name: Order of work inside a tick
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[module_alert_engine]]
  - [[module_simulation]]
version: 0.1
priority: 2
tags: [v0.1, determinism, clock]
---

# Order of work inside a tick

## INTENT
Everything that happens in a tick happens in one fixed order, so simultaneous things always resolve the same way.

## THE RULE / LOGIC
For tick t, in this order:
1. Queue: every entry due at t, by class: month billing, then the cash checks; internal completions (a restart or resize finished, auto-recovery, recovery from running out of memory); scenario events, in scenario file order; player actions, in log order.
2. Flow for tick t.
3. Minute layer, if t ends a minute ((t + 1) mod 60 = 0): the customer model on the minute's integrals, sensor samples, minute notices.
4. Day layer, if t ends a UTC day: it marks t as the tick whose end records the day's checkpoint; nothing is hashed at this step.
5. Game checks: objectives dated at the instant start + t + 1 are judged on the state now reached; a failed objective, or bankruptcy found in step 1, ends the game at this tick.
6. If t + 1 is the end tick: the end-of-game evaluation.
7. Alerts, if the game is still running: the player's alert rules are evaluated.
The daily checkpoint: when t ends a UTC day (start + t + 1 is 00:00 UTC), the checkpoint is recorded once every step of t has run, the alerts included, as (t + 1, the state hash then), t + 1 being the tick the game is at. It hashes the state between two ticks, the state a snapshot restores. A game that ends on such a tick still records it.
Every layer runs inside the tick; none depends on the speed.

## TECHNICAL INTERFACE
Internal to the engine; visible through the order of notices, ledger entries and alert changes in the journals and the stream.

## EXPECTATION
An action stamped n applies before tick n's flow; billing applies before the player actions of the same tick; alerts are evaluated after the game checks; a game started at 00:00 UTC records its first checkpoint at tick 86400, hashing the state once tick 86399 has run, all its steps included.
