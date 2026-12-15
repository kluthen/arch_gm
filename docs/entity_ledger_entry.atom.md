---
id: entity_ledger_entry
status: STABLE
dependents: []
type: ENTITY
layer: ARCHITECTURE
priority: 2
version: 0.4
human_name: A ledger journal entry
tags: [v0.1, architecture, economy]
parents:
  - [[rule_ledger_append_only]]
  - [[rule_money_exact_micro_units]]
---

# A ledger journal entry

## INTENT
Every movement of cash is one immutable entry in one journal, so the balance at any moment is the starting cash plus the entries so far.

## THE RULE / LOGIC
- An entry carries: the tick it was booked at (an int64); its kind, the ledger entry kind's registry name (subscription_revenue, hosting_charge, recurring_expense, invoice_payment, refund, offer_payment, hardware_purchase, travel, remote_hands_fee, contractor_fee, service_fee); its subject, the id of the segment, box, expense line or contract account it is for (an invoice_payment's is its account), a hardware_purchase's the model ordered, a travel's, a remote_hands_fee's and a contractor_fee's the site, a service_fee's the line's part id or, for a support contract, the id of the box it covers; a description for people; its signed amount in micro-units (money.Amount); and the balance after it.
- The journal only appends, in booking order; no entry is changed or removed. Each entry's balance after is the previous balance plus its amount, the first counting from the starting cash.
- An entry whose amount is zero is booked like any other.
- The ledger names the kinds with EntryKind constants (EntryKind is its named string type), each equal to its registry name; it imports no registry entry.

## TECHNICAL INTERFACE
internal/ledger/journal.go: the entry type and the append-only journal, with the current balance.

## EXPECTATION
At every entry, the balance after equals the starting cash plus the sum of the amounts so far, over seeded runs.
