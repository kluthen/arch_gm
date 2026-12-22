---
id: specification_contract_invoices_state
status: REVIEW
type: SPECIFICATION
version: 0.4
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
- At the start, for each file account, the invoices of its current term issued at or before the start count as issued; of those, the ones paid at a batch after the start instant are open (the receivables at the start), the others were settled before the game. An invoice due before a start that is not at 00:00 UTC is still open when its paying batch, the next 00:00 UTC, falls after the start. Invoices issued after the start are issued by the contract step (specification_contract_renewal_step); an account of a segment not active issues none.
- In the daily batch, at its place for invoice payments received (specification_daily_batch_queue_entry), every open invoice whose paying batch is this one is paid, in list order: one invoice_payment entry each, and the invoice leaves the list. A lost account's open invoices stay until paid.
- The receivables are the open list, each with its segment, account, label, amount, issue and due instants, in the list's order.
- The upcoming rows (rule_cash_timing_in_view) are computed from the state whenever asked, never stored nor hashed. They cover the batches from the tick the game is at to 30 days after it, both included, past the end too; without day-level cash only the 1sts. On one date they follow the batch's own order: on a 1st, each active monthly_calendar segment's revenue (its customers now times its price, an estimate), the hosting of the month so far per box with no site (an estimate, on the next 1st only), the first_of_month expense lines, and, with a hardware block, the service fees, each at the fee fixed when subscribed and labelled as its ledger entry (a line's model and site, a contract's model and box): each internet line in use, none on a site whose network is the landlord's, then each line subscribed in play and not yet installed, its subject its site, from the first 1st after its installation, then each support contract, every 1st alike; then each active anniversary segment's revenue (the customers now in the day's groups, and at the first batch the sign-ups pending, an estimate); then the invoice payments: the open invoices', and those of invoices of an active account's current term not yet issued, never an invoice of a term after a renewal not yet decided; then the last_working_day lines on their day. A row holds its batch's date, its ledger kind, its subject (segment, account, expense line, part, site or box), its label, its signed amount and whether it is an estimate; an invoice payment's label is the account's label alone, while the ledger entry booked when it is paid is described "<account>, invoice of <issue date>". A movement of zero, or one that rounds to 0.00 (a box's hosting of under half a cent), has no row.
- Encoding: an optional section, present when the scenario has a contract segment, registered after the accounts' section: the length of the open list, then each invoice's segment, account, amount in micro-units, issue and due instants.

## TECHNICAL INTERFACE
internal/ledger/invoices.go: the term's invoice schedule, the open list and its paying batch; internal/ledger/billing.go: the batch's invoice payments; internal/ledger/upcoming.go: the upcoming rows as a function of what the simulation gives it; internal/sim/player_reads.go: Upcoming(), the rows from the state; internal/sim/market/accounts.go: the receivables at the start, the issues and Game.Receivables(); internal/sim/market/accounts_step.go: the contract step; internal/sim/market_sections.go: the open list's optional section; internal/content/contract_invoice.go: the billing model's entry.

## EXPECTATION
- A 14-month term invoiced annually issues invoices of 12 and 2 months' value, summing to the term's total.
- A net-60 quarterly invoice is in the receivables until the first batch at or after 60 days from its issue, which books its invoice_payment.
- An invoice issued before the start is a receivable at the start when it is paid at a batch after the start instant, and was settled before the game otherwise.
- The upcoming rows are not part of the encoding: a replay's checkpoints never depend on them.
