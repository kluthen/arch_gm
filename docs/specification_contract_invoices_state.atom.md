---
id: specification_contract_invoices_state
status: DRAFT
type: SPECIFICATION
version: 0.3
priority: 2
human_name: A contract's invoices and the open list
tags: [v0.3, economy, cash-timing, contracts, state-encoding]
layer: ARCHITECTURE
parents:
  - [[rule_cash_timing_in_view]]
  - [[rule_contract_invoicing]]
  - [[rule_daily_batch]]
dependents: []
---

# A contract's invoices and the open list

## INTENT
A contract's invoices are derived from its term and kept in the state only while they are owed, so receivables, the day's payments and the next 30 days all read one list.

## THE RULE / LOGIC
- An account's current term is cut, from its start, into ceil(term_months / period) invoicing periods of 12, 3 or 1 months; invoice k is issued at the term's start plus k periods in calendar months, the day of the month clamped to the month's last day. A full period's amount is contract_value x period / 12 rounded down to the micro-unit; the last invoice's is the term's total, contract_value x term_months / 12 rounded down, less the others. The schedule is derived from the account; the state keeps only how many of the current term's invoices were issued (specification_contract_account_state).
- An issued invoice is open until paid. The open invoices are one list in the state, in issue order, ties by segment in scenario order then account in list order; each holds its segment, its account, its amount, its issue instant and its due instant (issue plus payment_terms_days days), in seconds from the start. It is paid at the first daily batch at or after its due instant.
- At the start, for each file account, the invoices of its current term issued at or before the start count as issued; of those, the ones whose paying batch falls strictly after the start are open (the receivables at the start), the others were settled before the game. Invoices issued after the start are issued by the contract step (specification_contract_renewal_step).
- In the daily batch, at its place for invoice payments received (specification_daily_batch_queue_entry), every open invoice whose paying batch is this one is paid, in list order: one invoice_payment entry each, and the invoice leaves the list. A lost account's open invoices stay until paid.
- The receivables are the open list. The upcoming 30 days (rule_cash_timing_in_view) are computed by the view from the state, never stored nor hashed; delegated (spec silent): their invoice payments are the open invoices', plus those of invoices of a current term not yet issued whose payment falls within the 30 days, never an invoice of a term after a renewal not yet decided.
- Encoding: an optional section, present when the scenario has a contract segment, registered after the accounts' section: the length of the open list, then each invoice's segment, account, amount in micro-units, issue and due instants.

## TECHNICAL INTERFACE
internal/ledger/invoices.go: the term's invoice schedule and the open list; internal/ledger/billing.go: the batch's invoice payments; internal/ledger/upcoming.go: the upcoming rows as a function of the state; internal/content/contract_invoice.go: the billing model's entry; internal/sim/accounts.go: the issues in the contract step.

## EXPECTATION
- A 14-month term invoiced annually issues invoices of 12 and 2 months' value, summing to the term's total.
- A net-60 quarterly invoice is in the receivables until the first batch at or after 60 days from its issue, which books its invoice_payment.
- An invoice issued before the start and due after it is a receivable at the start; one due at or before the start is not.
- The upcoming rows are not part of the encoding: a replay's checkpoints never depend on them.
