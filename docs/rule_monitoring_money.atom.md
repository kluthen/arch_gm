---
id: rule_monitoring_money
status: DRAFT
priority: 2
dependents: []
type: RULE
layer: BUSINESS
tags: [v0.6, monitoring]
human_name: What monitoring costs
parents:
  - [[req_monitoring]]
version: 0.6
---

# What monitoring costs

## INTENT
Monitoring is paid for, once or every month, and stopping returns nothing.

## THE RULE / LOGIC
- An upfront price is booked when bought, as a ledger line of its own.
- A service is a service fee: at purchase, the share of the month left; then on each 1st, for the month starting. Its price is fixed at purchase.
- Stopping is possible at any time and takes effect at once. Nothing is refunded, neither the upfront price nor the month begun. Installing again is paid again.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A service bought mid-month books the share of the month left, then the full fee on each 1st until stopped.
