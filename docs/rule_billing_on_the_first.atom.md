---
id: rule_billing_on_the_first
status: STABLE
type: RULE
version: 0.4
human_name: Billing on the 1st of the month
parents:
  - [[req_economy]]
layer: BUSINESS
priority: 2
tags: [v0.1, economy, billing]
dependents:
  - [[module_ledger]]
---

# Billing on the 1st of the month

## INTENT
One predictable billing moment each month.

## THE RULE / LOGIC
Billing runs in the queue phase of the tick that starts each calendar month (00:00 UTC on the 1st), in this order: subscription revenue of the segments billed on the calendar, hosting charges, recurring expenses due on the 1st (those offers added included), then, with a hardware block, the service fees (each internet line in use in the part list's order, then each support contract in the boxes' order); then the cash checks run once, on the resulting balance. In a scenario with day-level cash, this billing is the first part of the 1st's daily batch, unchanged and in its own order. The first billing is the first 1st strictly after the scenario's start: a game starting at 00:00 on a 1st has no billing at tick 0.

## TECHNICAL INTERFACE
Segment trait model monthly_calendar (no parameters); the billing notice.

## EXPECTATION
No billing at tick 0 of a game starting on a 1st; on each 1st, the three kinds are booked in that order before the cash checks.
