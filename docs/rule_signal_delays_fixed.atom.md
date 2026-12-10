---
id: rule_signal_delays_fixed
status: DRAFT
type: RULE
version: 0.3
human_name: Signal delays are fixed
layer: BUSINESS
priority: 2
tags: [v0.3, signals, determinism]
parents:
  - [[req_signals_without_monitoring]]
dependents:
  - [[specification_signal_delay_lines]]
---

# Signal delays are fixed

## INTENT
Fixed lags read the same in every game, so the lag itself is what the player learns.

## THE RULE / LOGIC
Signal delays are fixed scenario parameters, never random draws, and signals carry no noise.

## TECHNICAL INTERFACE
Parameters ticket_delay, social_delay, refund_delay.

## EXPECTATION
The same outage in two games of the same scenario brings its tickets after the same delay, whatever the seed.
