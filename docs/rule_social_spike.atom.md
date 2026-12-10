---
id: rule_social_spike
status: DRAFT
dependents:
  - [[specification_signal_delay_lines]]
type: RULE
version: 0.3
priority: 2
human_name: A social spike
tags: [v0.3, signals, notices, reputation]
parents:
  - [[req_signals_without_monitoring]]
  - [[rule_reputation]]
layer: BUSINESS
---

# A social spike

## INTENT
A public burst of complaints is news the player hears of, and it costs the company's standing.

## THE RULE / LOGIC
A social spike happens when the company's mentions of the last 15 minutes are at least 3 and at least three times the company's baseline for 15 minutes: the sum, over every segment with delayed_signals, of its customers (self_serve) or users (contract) at that minute times its baseline_mentions_per_hour, divided by 4. At most one spike every 6 hours. Each spike gives the notice social_spike (warning) and damages the reputation by spike_damage.

## TECHNICAL INTERFACE
Notice social_spike {mentions} (the company's mentions of the last 15 minutes).

## EXPECTATION
- Two bursts of mentions two hours apart give one social_spike notice and one reputation damage.
- Two mentions in 15 minutes never make a spike.
