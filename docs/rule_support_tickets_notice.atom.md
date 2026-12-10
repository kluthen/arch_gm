---
id: rule_support_tickets_notice
status: DRAFT
type: RULE
version: 0.3
priority: 2
human_name: The support tickets notice
tags: [v0.3, signals, notices]
layer: BUSINESS
parents:
  - [[req_signals_without_monitoring]]
dependents:
  - [[specification_signal_delay_lines]]
---

# The support tickets notice

## INTENT
The player is told when customers start writing in, without being flooded.

## THE RULE / LOGIC
The notice support_tickets (warning) is given at the first minute tickets arrive in a segment after an hour without any, then at most once an hour while they keep arriving, with the count of tickets since the previous such notice and since, the minute counting began: the minute after the previous notice, or the start for the first.

## TECHNICAL INTERFACE
Notice support_tickets {segment, count, since}.

## EXPECTATION
Tickets arriving every minute for three hours give three support_tickets notices; their counts, plus the tickets that arrived after the last of them and wait for the next, equal the tickets that arrived.
