---
id: rule_ledger_append_only
status: STABLE
layer: BUSINESS
human_name: The ledger is an append-only journal
tags: [v0.1, economy, ledger]
parents:
  - [[req_economy]]
dependents:
  - [[entity_ledger_entry]]
type: RULE
version: 0.4
priority: 2
---

# The ledger is an append-only journal

## INTENT
Every money movement is recorded once, in order, and can be read back as the bill.

## THE RULE / LOGIC
The ledger is an append-only journal of cash entries (tick, kind, subject, description, signed amount, balance after). Entry kinds form a registry; the current kinds are subscription_revenue (positive, one per segment per batch: the customers billed then × their price), hosting_charge (negative, one per box with no site: the previous month's usage), recurring_expense (negative, one per expense line, for the month starting, or the month ending for a line due on the last working day), invoice_payment (positive, an account's invoice paid), refund (negative, one per segment per minute of refund requests) offer_payment (either sign, an accepted offer's cash effect), and owned hardware's: hardware_purchase (negative, an order placed: the price times the count, paid in full), travel (negative, a trip started), remote_hands_fee and contractor_fee (negative, one per intervention) and service_fee (negative, on each 1st for the month starting: one per internet line in use, none on a site whose network is the landlord's, then one per support contract). An entry whose amount is zero is still booked: it is a line of the bill.

## TECHNICAL INTERFACE
The ledger journal (ledger operation, ledger stream messages, the billing notice).

## EXPECTATION
A billing day with no customers still books a zero subscription_revenue entry.
