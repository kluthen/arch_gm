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
  - [[rule_hardware_instants_order_in_a_tick]]
version: 0.4
priority: 2
tags: [v0.1, determinism, clock]
---

# Order of work inside a tick

## INTENT
Everything that happens in a tick happens in one fixed order, so simultaneous things always resolve the same way.

## THE RULE / LOGIC
For tick t, in this order:
1. Queue: every entry due at t, by class: billing (the contract step: renewal notices, renewals decided, invoices issued; then the billing of the 1st, or, in a scenario with day-level cash, the daily batch at 00:00 UTC with the 1st's billing inside it), then the cash checks once if it booked anything; internal completions (a restart or resize finished, auto-recovery, recovery from running out of memory, and the hardware instants, in the order rule_hardware_instants_order_in_a_tick states); scenario events, in scenario file order (each occurrence of a background event and a triggered conditional event a firing of its own; a marketing push's announcement before its firing); player actions, in log order, an accepted offer's effects applying with its answer and its payment followed at once by the cash checks. Offers still open at their deadline then lapse.
2. Flow for tick t, over every active segment's journeys and each running marketing push's visitors.
3. Minute layer, if t ends a minute ((t + 1) mod 60 = 0): the customer model of each segment on the minute's integrals, refunds requested that minute booked with their cash checks, sensor samples, the conditional events' conditions, minute notices.
4. Day layer, if t ends a UTC day: it marks t as the tick whose end records the day's checkpoint; nothing is hashed at this step.
5. Game checks: each pending objective is judged by its mode on the state now reached: at its dated instant (start + t + 1), or at each judging point of its period (a minute's end, a tick whose cash checks ran); a failed objective, or bankruptcy found by a cash check, ends the game at this tick.
6. If t + 1 is the end tick: the end-of-game evaluation.
7. Alerts, if the game is still running: the player's alert rules are evaluated.
The daily checkpoint: when t ends a UTC day (start + t + 1 is 00:00 UTC), the checkpoint is recorded once every step of t has run, the alerts included, as (t + 1, the state hash then), t + 1 being the tick the game is at. It hashes the state between two ticks, the state a snapshot restores. A game that ends on such a tick still records it.
Every layer runs inside the tick; none depends on the speed.

## TECHNICAL INTERFACE
Internal to the engine; visible through the order of notices, ledger entries and alert changes in the journals and the stream.

## EXPECTATION
An action stamped n applies before tick n's flow; billing applies before the player actions of the same tick; an offer still open at its deadline lapses after that tick's player actions; alerts are evaluated after the game checks; a game started at 00:00 UTC records its first checkpoint at tick 86400, hashing the state once tick 86399 has run, all its steps included.
