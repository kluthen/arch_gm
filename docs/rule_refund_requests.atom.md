---
id: rule_refund_requests
status: DRAFT
layer: BUSINESS
version: 0.3
priority: 2
type: RULE
human_name: Refund requests
tags: [v0.3, signals, economy]
parents:
  - [[req_economy]]
  - [[req_signals_without_monitoring]]
dependents:
  - [[specification_signal_delay_lines]]
---

# Refund requests

## INTENT
Unhappy customers who leave ask for their money back days later, so an outage keeps costing cash after it is over.

## THE RULE / LOGIC
Of the self-serve customers lost unhappy with the service in a minute, refund_share of them (through an accumulator) ask for a refund refund_delay later. Each refund is one month's price (with an annual plan, annual_price / 12 rounded down to the micro-unit), granted automatically; the requests of a segment that arrive in one minute are booked as one refund ledger entry, with one notice refund_requested (warning); the cash checks run at once. Self-serve only: a contract segment with refund_share above 0 is refused. Refunds are not a recovery action the player takes.

## TECHNICAL INTERFACE
Parameters refund_share, refund_delay; ledger kind refund; notice refund_requested {segment, count, amount}.

## EXPECTATION
- Customers lost to an outage bring refund entries refund_delay later, one month's price each.
- A refund that takes the balance below minus the overdraft ends the game, bankrupt, at its tick.
- Customers lost for other reasons bring no refund.
