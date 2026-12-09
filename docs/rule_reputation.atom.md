---
id: rule_reputation
status: DRAFT
parents:
  - [[req_full_customer_model]]
dependents:
  - [[rule_social_spike]]
layer: BUSINESS
version: 0.3
priority: 2
type: RULE
human_name: Company reputation
tags: [v0.3, customer-model, acquisition, signals]
---

# Company reputation

## INTENT
The company has a public standing that complaints dent and time mends, and that scales how many prospects come.

## THE RULE / LOGIC
Reputation is one company-wide figure in [0, 1], hidden from the player. It starts at customers.reputation.initial (default 1). Each social spike takes spike_damage off it (default 0.1, range 0 to 1), floored at 0. Every minute it recovers towards its initial value with a half-life of recovery_half_life (default 30 days, range 1 day to 365 days). The block customers.reputation is optional. Reputation scales the acquisition of every bass segment; without a bass segment it is still kept and read by the validator, but changes nothing in the game.

## TECHNICAL INTERFACE
Scenario block customers.reputation {initial, spike_damage, recovery_half_life}; omniscient observable reputation.

## EXPECTATION
- A social spike lowers reputation by spike_damage, and it recovers half the gap to its initial value every recovery_half_life.
- Reputation never appears in the player view.
