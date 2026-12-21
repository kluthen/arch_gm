---
id: req_signals_without_monitoring
status: DRAFT
type: REQUIREMENT
layer: BUSINESS
priority: 1
tags: [v0.3, customer-model, signals]
dependents:
  - [[rule_alert_conditions_on_signals]]
  - [[rule_refund_requests]]
  - [[rule_signal_delays_fixed]]
  - [[rule_signals_are_business_observables]]
  - [[rule_social_spike]]
  - [[rule_support_tickets_notice]]
  - [[specification_signal_delay_lines]]
  - [[specification_sim_market_api]]
  - [[specification_sim_market_front]]
  - [[specification_sim_monitoring_source]]
version: 0.3
human_name: Signals without monitoring
parents:
  - [[req_full_customer_model]]
---

# Signals without monitoring

## INTENT
A business hears that its service is failing before, or without, any monitoring: through support tickets, social media and refund requests, each arriving late. The lag is the lesson, and these signals are the incomplete information the player decides on.

## THE RULE / LOGIC
- The signals trait's model delayed_signals produces, per segment, support tickets, social media mentions and refund requests; the model none produces nothing and is the self_serve default, so a scenario without signals plays as before; delayed_signals is the contract default.
- Each minute, with b the minute's badness (max(0, adequacy - Apdex felt) / adequacy, computed the same way under either satisfaction model), f the minute's active share and n the segment's customers (self_serve) or users (contract): tickets due ticket_delay later grow by n x f x b x tickets_per_hour / 60; mentions due social_delay later grow by n x f x b x mentions_per_hour / 60 plus n x baseline_mentions_per_hour / 60.
- A due amount waits in a delay line, one slot per minute up to the delay, which is part of the game state; at its minute it adds to an accumulator (one per signal per segment, starting at one half), and whole tickets and mentions arrive.
- Parameters, defaults for self_serve then contract, and ranges: ticket_delay 30m; 10m (1m to 24h); tickets_per_hour 0.5; 0.05 per user (0 to 10); social_delay 5m (1m to 6h); mentions_per_hour 0.1; 0 (0 to 10); baseline_mentions_per_hour 0.002; 0 (0 to 1); refund_share 0.5; 0 (0 to 1); refund_delay 3d (1h to 30d).
- A marketing push's visitors raise no signal.

## TECHNICAL INTERFACE
Signals trait models none and delayed_signals; observables <segment>.tickets and social; notices support_tickets, social_spike, refund_requested.

## EXPECTATION
- An outage in active hours on a segment with delayed_signals brings tickets after ticket_delay and mentions after social_delay, never before.
- A segment with the model none raises no ticket, mention or refund.
