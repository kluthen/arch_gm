---
id: rule_new_ledger_entry_kinds
status: DRAFT
layer: BUSINESS
version: 0.3
priority: 2
human_name: Ledger entry kinds for cash timing
tags: [v0.3, economy, ledger]
dependents: []
type: RULE
parents:
  - [[req_cash_at_realistic_times]]
---

# Ledger entry kinds for cash timing

## INTENT
The ledger records every new way cash moves.

## THE RULE / LOGIC
The ledger gains three entry kinds: invoice_payment (positive), the day an account's invoice is paid; refund (negative), when refund requests arrive, one month's price each, one entry (and one refund_requested notice) per segment per minute; offer_payment (either sign), at the accepting tick, an accepted offer's cash effect.

## TECHNICAL INTERFACE
Ledger entry kinds invoice_payment, refund, offer_payment.

## EXPECTATION
The balance still equals the starting cash plus the sum of every ledger entry, the new kinds included.
